package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"lab10/internal/domain"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresRepository struct {
	db *pgxpool.Pool
}

func NewPostgresRepository(db *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{db: db}
}

func (r *PostgresRepository) withTenant(ctx context.Context, tenantID uuid.UUID, fn func(tx pgx.Tx) error) error {
	conn, err := r.db.Acquire(ctx)
	if err != nil {
		return fmt.Errorf("failed to acquire connection: %w", err)
	}
	defer conn.Release()

	tx, err := conn.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	// true: the value ends with the transaction. PgBouncer gives the server connection
	// to another client afterwards, and that client must not get this tenant.
	_, err = tx.Exec(ctx, `SELECT set_config('app.current_tenant', $1, true)`, tenantID.String())
	if err != nil {
		return fmt.Errorf("failed to set tenant context: %w", err)
	}

	if err := fn(tx); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (r *PostgresRepository) CreateSensor(ctx context.Context, sensor *domain.Sensor) error {
	return r.withTenant(ctx, sensor.TenantID, func(tx pgx.Tx) error {
		query := `
			INSERT INTO sensors (id, tenant_id, name, type, status)
			VALUES ($1, $2, $3, $4, $5)
			RETURNING created_at, updated_at
		`
		return tx.QueryRow(ctx, query, sensor.ID, sensor.TenantID, sensor.Name, sensor.Type, sensor.Status).
			Scan(&sensor.CreatedAt, &sensor.UpdatedAt)
	})
}

// BulkInsertReadings inserts the readings as one batch of INSERT statements
func (r *PostgresRepository) BulkInsertReadings(ctx context.Context, tenantID uuid.UUID, readings []domain.Reading) (int64, error) {
	var count int64
	err := r.withTenant(ctx, tenantID, func(tx pgx.Tx) error {
		batch := &pgx.Batch{}
		query := `
			INSERT INTO readings (time, sensor_id, tenant_id, value, metadata)
			VALUES ($1, $2, $3, $4, $5::jsonb)
		`
		for _, reading := range readings {
			metaBytes, err := json.Marshal(reading.Metadata)
			if err != nil {
				return fmt.Errorf("failed to marshal metadata: %w", err)
			}
			// as a string, because the simple protocol would send []byte as bytea
			batch.Queue(query, reading.Time, reading.SensorID, reading.TenantID, reading.Value, string(metaBytes))
		}

		br := tx.SendBatch(ctx, batch)
		defer br.Close()

		for i := 0; i < len(readings); i++ {
			tag, err := br.Exec()
			if err != nil {
				return fmt.Errorf("batch execution failed at index %d: %w", i, err)
			}
			count += tag.RowsAffected()
		}
		return nil
	})
	return count, err
}

// CountSensors returns the number of sensors of the tenant.
func (r *PostgresRepository) CountSensors(ctx context.Context, tenantID uuid.UUID) (int, error) {
	var count int
	err := r.withTenant(ctx, tenantID, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, "SELECT count(*) FROM sensors").Scan(&count)
	})
	return count, err
}

// OtherClient opens its own connection, sets no tenant and reports what it can see.
func (r *PostgresRepository) OtherClient(ctx context.Context) (tenant string, sensors int, err error) {
	conn, err := pgx.ConnectConfig(ctx, r.db.Config().ConnConfig)
	if err != nil {
		return "", 0, err
	}
	defer conn.Close(ctx)

	err = conn.QueryRow(ctx,
		"SELECT coalesce(current_setting('app.current_tenant', true), ''), (SELECT count(*) FROM sensors)",
	).Scan(&tenant, &sensors)
	return tenant, sensors, err
}

// PoolStats returns the statistics of the connection pool of this program.
func (r *PostgresRepository) PoolStats() *pgxpool.Stat {
	return r.db.Stat()
}
