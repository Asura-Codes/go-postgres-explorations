package monitor

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

const (
	primaryURL = "postgres://postgres:password@127.0.0.1:5432/postgres"
	replicaURL = "postgres://postgres:password@127.0.0.1:5433/postgres"
)

type Monitor struct {
	template string // PgBouncer configuration with the placeholder PRIMARY_HOST
	config   string // generated file that PgBouncer reads
}

func NewMonitor(template, config string) *Monitor {
	return &Monitor{template: template, config: config}
}

func (m *Monitor) CheckPrimary(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	conn, err := pgx.Connect(ctx, primaryURL)
	if err != nil {
		return err
	}
	defer conn.Close(ctx)

	_, err = conn.Exec(ctx, "SELECT 1")
	return err
}

// Failover promotes the replica and then sends the traffic of PgBouncer to it.
func (m *Monitor) Failover(ctx context.Context) error {
	if err := promote(ctx); err != nil {
		return fmt.Errorf("promote: %w", err)
	}
	log.Println("checker: replica promoted, it accepts writes")

	content, err := os.ReadFile(m.template)
	if err != nil {
		return err
	}
	newContent := strings.ReplaceAll(string(content), "PRIMARY_HOST", "lab20_replica")
	if err := os.WriteFile(m.config, []byte(newContent), 0o644); err != nil {
		return err
	}

	// RELOAD is a command of the PgBouncer admin console (database "pgbouncer").
	cmd := exec.CommandContext(ctx, "docker", "exec", "-e", "PGPASSWORD=password", "lab20_pgbouncer",
		"psql", "-h", "127.0.0.1", "-p", "6432", "-U", "postgres", "-d", "pgbouncer",
		"-v", "ON_ERROR_STOP=1", "-c", "RELOAD")
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("reload PgBouncer: %s: %w", output, err)
	}
	log.Println("checker: PgBouncer sends new traffic to the replica")
	return nil
}

func promote(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 90*time.Second)
	defer cancel()

	conn, err := pgx.Connect(ctx, replicaURL)
	if err != nil {
		return err
	}
	defer conn.Close(ctx)

	// pg_promote waits until the server has left recovery.
	var promoted bool
	if err := conn.QueryRow(ctx, "SELECT pg_promote()").Scan(&promoted); err != nil {
		return err
	}
	if !promoted {
		return errors.New("pg_promote returned false")
	}
	return nil
}
