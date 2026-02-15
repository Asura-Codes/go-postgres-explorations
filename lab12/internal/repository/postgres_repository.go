package repository

import (
	"context"
	"fmt"
	"lab12/internal/domain"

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

	_, err = tx.Exec(ctx, `SELECT set_config('app.current_tenant', $1, true)`, tenantID.String())
	if err != nil {
		return fmt.Errorf("failed to set tenant context: %w", err)
	}

	if err := fn(tx); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (r *PostgresRepository) CreateCourier(ctx context.Context, c *domain.Courier) error {
	return r.withTenant(ctx, c.TenantID, func(tx pgx.Tx) error {
		query := `
			INSERT INTO couriers (id, tenant_id, name, current_location, status)
			VALUES ($1, $2, $3, ST_SetSRID(ST_MakePoint($4, $5), 4326), $6)
			RETURNING last_updated
		`
		// ST_MakePoint takes (longitude, latitude).
		return tx.QueryRow(ctx, query,
			c.ID, c.TenantID, c.Name, c.Longitude, c.Latitude, c.Status,
		).Scan(&c.LastUpdated)
	})
}

// nearbyQuery takes longitude, latitude and a radius. With the geography type,
// ST_DWithin and ST_Distance work in metres.
const nearbyQuery = `
	SELECT id, tenant_id, name,
	       ST_Y(current_location::geometry) AS lat, ST_X(current_location::geometry) AS lon,
	       status, last_updated,
	       ST_Distance(current_location, ST_SetSRID(ST_MakePoint($1, $2), 4326)::geography) AS distance_m
	FROM couriers
	WHERE ST_DWithin(current_location, ST_SetSRID(ST_MakePoint($1, $2), 4326)::geography, $3)
	ORDER BY distance_m
`

func (r *PostgresRepository) FindNearbyCouriers(ctx context.Context, tenantID uuid.UUID, lat, lon, radiusMeters float64) ([]domain.Courier, error) {
	var couriers []domain.Courier

	err := r.withTenant(ctx, tenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, nearbyQuery, lon, lat, radiusMeters)
		if err != nil {
			return err
		}
		defer rows.Close()

		for rows.Next() {
			var c domain.Courier
			if err := rows.Scan(&c.ID, &c.TenantID, &c.Name, &c.Latitude, &c.Longitude, &c.Status, &c.LastUpdated, &c.Distance); err != nil {
				return err
			}
			couriers = append(couriers, c)
		}
		return rows.Err()
	})

	return couriers, err
}

// ExplainNearby returns the query plan of the search for the user of this connection.
func (r *PostgresRepository) ExplainNearby(ctx context.Context, tenantID uuid.UUID, lat, lon, radiusMeters float64) ([]string, error) {
	var plan []string

	err := r.withTenant(ctx, tenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, "EXPLAIN (COSTS OFF) "+nearbyQuery, lon, lat, radiusMeters)
		if err != nil {
			return err
		}
		plan, err = pgx.CollectRows(rows, pgx.RowTo[string])
		return err
	})

	return plan, err
}
