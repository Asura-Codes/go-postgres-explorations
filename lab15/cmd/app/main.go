package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"time"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"
)

const (
	sourceDSN      = "postgres://postgres:password@localhost:5432/social_graph?sslmode=disable"
	targetDSN      = "postgres://postgres:password@localhost:5433/social_graph?sslmode=disable"
	internalSource = "host=lab15_source port=5432 user=postgres password=password dbname=social_graph"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()

	source, err := pgxpool.New(ctx, sourceDSN)
	check(err, "connect to the old server")
	defer source.Close()
	target, err := pgxpool.New(ctx, targetDSN)
	check(err, "connect to the new server")
	defer target.Close()

	runMigrations(sourceDSN)
	runMigrations(targetDSN)

	fmt.Println("--- 1. Fill the old server")
	seedData(ctx, source, 1000)

	fmt.Println("--- 2. Start logical replication and wait for the initial copy")
	setupReplication(ctx, source, target)
	waitForInitialCopy(ctx, target)

	fmt.Println("--- 3. The application keeps writing to the old server")
	stop := make(chan struct{})
	done := make(chan int)
	go func() { done <- generateTraffic(ctx, source, stop) }()
	time.Sleep(3 * time.Second)

	fmt.Println("--- 4. Switch over: stop the writes, wait for the new server")
	stopped := time.Now()
	close(stop)
	fmt.Printf("users written during the replication: %d\n", <-done)
	waitForCatchUp(ctx, source)
	syncSequences(ctx, source, target)
	verifyData(ctx, source, target)
	// Dropping the subscription also removes the replication slot on the old server.
	exec(ctx, target, "DROP SUBSCRIPTION social_sub")
	exec(ctx, source, "DROP PUBLICATION social_pub")

	fmt.Println("--- 5. The application writes to the new server")
	newID, err := addUser(ctx, target, "after_switch", 1)
	check(err, "write to the new server")
	downtime := time.Since(stopped)

	var lastOldID, slots int
	check(source.QueryRow(ctx, "SELECT max(id) FROM users").Scan(&lastOldID), "read the last ID")
	check(source.QueryRow(ctx, "SELECT count(*) FROM pg_replication_slots").Scan(&slots), "count the slots")
	fmt.Printf("new user got ID %d, the last ID of the old server is %d\n", newID, lastOldID)
	fmt.Printf("replication slots left on the old server: %d\n", slots)
	fmt.Printf("writes were not possible for %d ms\n", downtime.Milliseconds())
	if newID <= lastOldID || slots != 0 {
		log.Fatal("the switch left the servers in a wrong state")
	}
}

func check(err error, what string) {
	if err != nil {
		log.Fatalf("Failed to %s: %v", what, err)
	}
}

func exec(ctx context.Context, pool *pgxpool.Pool, statement string, args ...any) {
	_, err := pool.Exec(ctx, statement, args...)
	check(err, "run "+statement[:min(len(statement), 40)])
}

func runMigrations(dsn string) {
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		log.Fatalf("Migration connect failed: %v", err)
	}
	defer db.Close()

	driver, err := postgres.WithInstance(db, &postgres.Config{})
	if err != nil {
		log.Fatalf("Migration driver failed: %v", err)
	}

	m, err := migrate.NewWithDatabaseInstance(
		"file://migrations",
		"postgres",
		driver,
	)
	if err != nil {
		log.Fatalf("Migration instance failed: %v", err)
	}

	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		log.Fatalf("Migration up failed: %v", err)
	}
}

func seedData(ctx context.Context, pool *pgxpool.Pool, count int) {
	exec(ctx, pool, "INSERT INTO users (username) SELECT 'user_' || i FROM generate_series(1, $1::int) i", count)
	exec(ctx, pool, "INSERT INTO follows (follower_id, followee_id) SELECT id, id + 1 FROM users WHERE id < $1", count)
	fmt.Printf("%d users and %d follows\n", count, count-1)
}

func setupReplication(ctx context.Context, source, target *pgxpool.Pool) {
	// Only the tables of the application. FOR ALL TABLES would also copy
	// schema_migrations, which already has its row on the new server.
	exec(ctx, source, "CREATE PUBLICATION social_pub FOR TABLE users, follows")
	// The connection string is used by the new server, inside the Docker network.
	exec(ctx, target, fmt.Sprintf("CREATE SUBSCRIPTION social_sub CONNECTION '%s' PUBLICATION social_pub", internalSource))
}

// waitForInitialCopy waits until every table of the subscription is in state 'r' (ready).
func waitForInitialCopy(ctx context.Context, target *pgxpool.Pool) {
	deadline := time.Now().Add(30 * time.Second)
	for {
		var tables, ready int
		err := target.QueryRow(ctx, "SELECT count(*), count(*) FILTER (WHERE srsubstate = 'r') FROM pg_subscription_rel").
			Scan(&tables, &ready)
		check(err, "read the state of the subscription")
		if tables > 0 && tables == ready {
			fmt.Printf("%d tables are ready\n", ready)
			return
		}
		if time.Now().After(deadline) {
			log.Fatalf("initial copy not finished: %d of %d tables are ready", ready, tables)
		}
		time.Sleep(200 * time.Millisecond)
	}
}

// addUser adds a user who follows another one, in one transaction.
func addUser(ctx context.Context, pool *pgxpool.Pool, name string, follows int) (int, error) {
	var id int
	err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, "INSERT INTO users (username) VALUES ($1) RETURNING id", name).Scan(&id); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, "INSERT INTO follows (follower_id, followee_id) VALUES ($1, $2)", id, follows)
		return err
	})
	return id, err
}

// generateTraffic adds users until stop is closed and returns how many it added.
func generateTraffic(ctx context.Context, pool *pgxpool.Pool, stop <-chan struct{}) int {
	ticker := time.NewTicker(50 * time.Millisecond)
	defer ticker.Stop()
	count := 0
	for {
		select {
		case <-stop:
			return count
		case <-ticker.C:
			_, err := addUser(ctx, pool, fmt.Sprintf("live_user_%d", count+1), count%1000+1)
			check(err, "write to the old server")
			count++
		}
	}
}

// waitForCatchUp waits until the new server has applied everything up to the
// current position in the log of the old server. PostgreSQL compares the two
// positions: as text, "0/A000000" would be greater than "0/10000000".
func waitForCatchUp(ctx context.Context, source *pgxpool.Pool) {
	var position string
	check(source.QueryRow(ctx, "SELECT pg_current_wal_lsn()::text").Scan(&position), "read the log position")

	deadline := time.Now().Add(30 * time.Second)
	for {
		var caughtUp bool
		var replayed string
		err := source.QueryRow(ctx, `SELECT COALESCE(replay_lsn >= $1::text::pg_lsn, false), COALESCE(replay_lsn::text, '')
			FROM pg_stat_replication WHERE application_name = 'social_sub'`, position).Scan(&caughtUp, &replayed)
		check(err, "read the replication state")
		if caughtUp {
			fmt.Printf("new server has applied %s (needed: %s)\n", replayed, position)
			return
		}
		if time.Now().After(deadline) {
			log.Fatalf("new server is behind: %s, needed %s", replayed, position)
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// syncSequences copies the value of every sequence: logical replication does not.
func syncSequences(ctx context.Context, source, target *pgxpool.Pool) {
	rows, err := source.Query(ctx, `SELECT format('%I.%I', schemaname, sequencename), last_value
		FROM pg_sequences WHERE last_value IS NOT NULL`)
	check(err, "read the sequences")
	type sequence struct {
		Name  string
		Value int64
	}
	sequences, err := pgx.CollectRows(rows, pgx.RowToStructByPos[sequence])
	check(err, "read the sequences")

	for _, s := range sequences {
		exec(ctx, target, "SELECT setval($1::text::regclass, $2)", s.Name, s.Value)
		fmt.Printf("sequence %s set to %d\n", s.Name, s.Value)
	}
}

// verifyData compares the number of rows and a checksum of all rows of each table.
func verifyData(ctx context.Context, source, target *pgxpool.Pool) {
	queries := []struct{ table, sql string }{
		{"users", "SELECT count(*), md5(string_agg(t::text, ';' ORDER BY id)) FROM users t"},
		{"follows", "SELECT count(*), md5(string_agg(t::text, ';' ORDER BY follower_id, followee_id)) FROM follows t"},
	}
	for _, q := range queries {
		var oldRows, newRows int
		var oldSum, newSum string
		check(source.QueryRow(ctx, q.sql).Scan(&oldRows, &oldSum), "check the old server")
		check(target.QueryRow(ctx, q.sql).Scan(&newRows, &newSum), "check the new server")
		fmt.Printf("%s: old %d rows %s, new %d rows %s\n", q.table, oldRows, oldSum[:8], newRows, newSum[:8])
		if oldRows != newRows || oldSum != newSum {
			log.Fatalf("table %s differs", q.table)
		}
	}
}
