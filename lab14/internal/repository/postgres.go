package repository

import (
	"context"
	"fmt"
	"lab14/internal/domain"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Repository provides an interface for database operations.
type Repository struct {
	pool *pgxpool.Pool
}

// NewRepository creates a new repository with the given database connection pool.
func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

// withTenant sets the tenant ID for the current transaction.
func (r *Repository) withTenant(ctx context.Context, tenantID uuid.UUID, tx pgx.Tx) error {
	_, err := tx.Exec(ctx, "SELECT set_config('app.current_tenant', $1, true)", tenantID.String())
	if err != nil {
		return fmt.Errorf("failed to set tenant context: %w", err)
	}
	return nil
}

// CreateTenant creates a new tenant in the database.
func (r *Repository) CreateTenant(ctx context.Context, name string) (*domain.Tenant, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("could not begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	tenant := &domain.Tenant{
		Name: name,
	}
	sql := "INSERT INTO tenants (name) VALUES ($1) RETURNING id"
	err = tx.QueryRow(ctx, sql, name).Scan(&tenant.ID)
	if err != nil {
		return nil, fmt.Errorf("could not create tenant: %w", err)
	}

	return tenant, tx.Commit(ctx)
}

// CreatePartitions creates the partitions for the month of now and the next one.
func (r *Repository) CreatePartitions(ctx context.Context, now time.Time) ([]Partition, error) {
	var partitions []Partition
	for offset := 0; offset < 2; offset++ {
		p := MonthPartition(now, offset)
		sql := fmt.Sprintf("CREATE TABLE IF NOT EXISTS %s PARTITION OF sensor_readings FOR VALUES FROM ('%s') TO ('%s')",
			p.Name, p.From.Format(time.RFC3339), p.To.Format(time.RFC3339))
		if _, err := r.pool.Exec(ctx, sql); err != nil {
			return nil, fmt.Errorf("could not create partition %s: %w", p.Name, err)
		}
		partitions = append(partitions, p)
	}
	return partitions, nil
}

// InsertSensorReadings inserts the readings in one transaction: all of them or none.
func (r *Repository) InsertSensorReadings(ctx context.Context, readings []domain.SensorReading, tenantID uuid.UUID) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("could not begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	if err := r.withTenant(ctx, tenantID, tx); err != nil {
		return err
	}

	batch := &pgx.Batch{}
	sql := "INSERT INTO sensor_readings (tenant_id, sensor_id, payload, reading_time) VALUES ($1, $2, $3, $4)"
	for _, r := range readings {
		batch.Queue(sql, r.TenantID, r.SensorID, r.Payload, r.ReadingTime)
	}
	// Close reads all results and returns the first error.
	if err := tx.SendBatch(ctx, batch).Close(); err != nil {
		return fmt.Errorf("batch insert failed: %w", err)
	}

	return tx.Commit(ctx)
}

const readingsQuery = `
	SELECT id, tenant_id, sensor_id, payload, reading_time
	FROM sensor_readings
	WHERE reading_time >= $1 AND reading_time < $2
	ORDER BY reading_time DESC
`

// QuerySensorReadings retrieves sensor readings for a specific tenant and time range.
func (r *Repository) QuerySensorReadings(ctx context.Context, tenantID uuid.UUID, start, end time.Time) ([]domain.SensorReading, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("could not begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	if err := r.withTenant(ctx, tenantID, tx); err != nil {
		return nil, err
	}

	rows, err := tx.Query(ctx, readingsQuery, start, end)
	if err != nil {
		return nil, fmt.Errorf("query failed: %w", err)
	}
	defer rows.Close()

	var readings []domain.SensorReading
	for rows.Next() {
		var r domain.SensorReading
		if err := rows.Scan(&r.ID, &r.TenantID, &r.SensorID, &r.Payload, &r.ReadingTime); err != nil {
			return nil, fmt.Errorf("failed to scan row: %w", err)
		}
		readings = append(readings, r)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("query failed: %w", err)
	}

	return readings, tx.Commit(ctx)
}

// ExplainSensorReadings returns the query plan of QuerySensorReadings.
func (r *Repository) ExplainSensorReadings(ctx context.Context, tenantID uuid.UUID, start, end time.Time) ([]string, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("could not begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	if err := r.withTenant(ctx, tenantID, tx); err != nil {
		return nil, err
	}

	rows, err := tx.Query(ctx, "EXPLAIN (COSTS OFF) "+readingsQuery, start, end)
	if err != nil {
		return nil, fmt.Errorf("explain failed: %w", err)
	}
	return pgx.CollectRows(rows, pgx.RowTo[string])
}

// TryForeignAccess works as tenant and tries to update, delete and add readings of
// victim. Nothing is committed. insertErr is the answer to the INSERT.
func (r *Repository) TryForeignAccess(ctx context.Context, tenant, victim uuid.UUID, at time.Time) (updated, deleted int64, insertErr, err error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return 0, 0, nil, err
	}
	defer tx.Rollback(ctx)

	if err := r.withTenant(ctx, tenant, tx); err != nil {
		return 0, 0, nil, err
	}
	tag, err := tx.Exec(ctx, "UPDATE sensor_readings SET payload = '{}' WHERE tenant_id = $1", victim)
	if err != nil {
		return 0, 0, nil, err
	}
	updated = tag.RowsAffected()
	tag, err = tx.Exec(ctx, "DELETE FROM sensor_readings WHERE tenant_id = $1", victim)
	if err != nil {
		return 0, 0, nil, err
	}
	deleted = tag.RowsAffected()

	// The policy has only USING. PostgreSQL checks new rows with it too.
	_, insertErr = tx.Exec(ctx, "INSERT INTO sensor_readings (tenant_id, sensor_id, payload, reading_time) VALUES ($1, $2, '{}', $3)",
		victim, uuid.New(), at)
	return updated, deleted, insertErr, nil
}
