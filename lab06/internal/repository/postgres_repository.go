package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"lab06/internal/domain"
)

type PostgresLogRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresLogRepository(pool *pgxpool.Pool) domain.LogRepository {
	return &PostgresLogRepository{pool: pool}
}

func (r *PostgresLogRepository) withTenant(ctx context.Context, fn func(tx pgx.Tx) error) error {
	tenantID, err := domain.TenantFrom(ctx)
	if err != nil {
		return err
	}

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	// true: the value ends with the transaction and does not stay on the pooled connection
	_, err = tx.Exec(ctx, "SELECT set_config('app.current_tenant', $1, true)", tenantID.String())
	if err != nil {
		return fmt.Errorf("failed to set tenant context: %w", err)
	}

	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// Ingest writes the entries in one transaction with a batch of INSERT statements.
// PostgreSQL does not allow COPY FROM into a table with row-level security for this user.
func (r *PostgresLogRepository) Ingest(ctx context.Context, entries []domain.LogEntry) error {
	tenantID, err := domain.TenantFrom(ctx)
	if err != nil {
		return err
	}
	return r.withTenant(ctx, func(tx pgx.Tx) error {
		batch := &pgx.Batch{}
		for _, entry := range entries {
			metaJSON, err := json.Marshal(entry.Metadata)
			if err != nil {
				return err
			}
			batch.Queue(
				"INSERT INTO logs (tenant_id, timestamp, level, service_name, message, metadata) VALUES ($1, $2, $3, $4, $5, $6)",
				tenantID, entry.Timestamp, entry.Level, entry.ServiceName, entry.Message, metaJSON,
			)
		}
		return tx.SendBatch(ctx, batch).Close()
	})
}

func (r *PostgresLogRepository) buildQuery(params domain.QueryParams) (string, []interface{}) {
	// RLS handles tenant filtering automatically
	query := "SELECT id, tenant_id, timestamp, level, service_name, message, metadata FROM logs WHERE 1=1"
	args := []interface{}{}
	placeholder := 1

	if params.ServiceName != "" {
		query += fmt.Sprintf(" AND service_name = $%d", placeholder)
		args = append(args, params.ServiceName)
		placeholder++
	}

	if params.From != nil {
		query += fmt.Sprintf(" AND timestamp >= $%d", placeholder)
		args = append(args, *params.From)
		placeholder++
	}

	if params.Search != "" {
		query += fmt.Sprintf(" AND metadata @> $%d::jsonb", placeholder)
		args = append(args, params.Search)
		placeholder++
	}

	query += " ORDER BY timestamp DESC LIMIT 100"
	return query, args
}

func (r *PostgresLogRepository) Query(ctx context.Context, params domain.QueryParams) ([]domain.LogEntry, error) {
	sql, args := r.buildQuery(params)

	var entries []domain.LogEntry
	err := r.withTenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, sql, args...)
		if err != nil {
			return err
		}
		defer rows.Close()

		for rows.Next() {
			var entry domain.LogEntry
			var metaJSON []byte
			err := rows.Scan(
				&entry.ID,
				&entry.TenantID,
				&entry.Timestamp,
				&entry.Level,
				&entry.ServiceName,
				&entry.Message,
				&metaJSON,
			)
			if err != nil {
				return err
			}
			err = json.Unmarshal(metaJSON, &entry.Metadata)
			if err != nil {
				return err
			}
			entries = append(entries, entry)
		}
		return rows.Err()
	})

	if err != nil {
		return nil, err
	}
	return entries, nil
}

func (r *PostgresLogRepository) Explain(ctx context.Context, params domain.QueryParams) (string, error) {
	sql, args := r.buildQuery(params)
	explainSQL := "EXPLAIN (ANALYZE, BUFFERS, FORMAT TEXT) " + sql

	var plan strings.Builder
	err := r.withTenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, explainSQL, args...)
		if err != nil {
			return err
		}
		defer rows.Close()

		for rows.Next() {
			var line string
			if err := rows.Scan(&line); err != nil {
				return err
			}
			plan.WriteString(line + "\n")
		}
		return rows.Err()
	})

	if err != nil {
		return "", err
	}
	return plan.String(), nil
}

func (r *PostgresLogRepository) GetStats(ctx context.Context) (map[string]int64, error) {
	var count int64
	var size int64

	err := r.withTenant(ctx, func(tx pgx.Tx) error {
		// Count respects RLS
		if err := tx.QueryRow(ctx, "SELECT count(*) FROM logs").Scan(&count); err != nil {
			return err
		}
		// Size is physical, not logical/RLS-aware usually, but good for general info
		return tx.QueryRow(ctx, "SELECT pg_total_relation_size('logs')").Scan(&size)
	})

	if err != nil {
		return nil, err
	}

	return map[string]int64{
		"total_count": count,
		"total_size":  size,
	}, nil
}
