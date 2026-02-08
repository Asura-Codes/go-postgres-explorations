package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"lab07/internal/domain"
)

type PostgresMovieRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresMovieRepository(pool *pgxpool.Pool) domain.MovieRepository {
	return &PostgresMovieRepository{pool: pool}
}

func (r *PostgresMovieRepository) withTenant(ctx context.Context, fn func(tx pgx.Tx) error) error {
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

func (r *PostgresMovieRepository) Create(ctx context.Context, movie *domain.Movie) error {
	tenantID, err := domain.TenantFrom(ctx)
	if err != nil {
		return err
	}
	movie.TenantID = tenantID

	metaJSON, err := json.Marshal(movie.Metadata)
	if err != nil {
		return err
	}

	return r.withTenant(ctx, func(tx pgx.Tx) error {
		query := `
			INSERT INTO movies (tenant_id, title, release_year, metadata)
			VALUES ($1, $2, $3, $4)
			RETURNING id, created_at, updated_at
		`
		return tx.QueryRow(ctx, query, movie.TenantID, movie.Title, movie.ReleaseYear, metaJSON).
			Scan(&movie.ID, &movie.CreatedAt, &movie.UpdatedAt)
	})
}

func buildSearch(params domain.MovieQueryParams) (string, []interface{}) {
	query := "SELECT id, tenant_id, title, release_year, metadata, created_at, updated_at FROM movies WHERE 1=1"
	args := []interface{}{}

	if params.Title != "" {
		args = append(args, "%"+params.Title+"%")
		query += fmt.Sprintf(" AND title ILIKE $%d", len(args))
	}
	if params.Metadata != "" {
		args = append(args, params.Metadata)
		query += fmt.Sprintf(" AND metadata @> $%d::jsonb", len(args))
	}
	return query + " ORDER BY created_at DESC", args
}

// Explain returns the plan of the search, run as the application user.
func (r *PostgresMovieRepository) Explain(ctx context.Context, params domain.MovieQueryParams) (string, error) {
	query, args := buildSearch(params)
	var plan strings.Builder

	err := r.withTenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, "EXPLAIN (COSTS OFF) "+query, args...)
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
	return plan.String(), err
}

func (r *PostgresMovieRepository) Search(ctx context.Context, params domain.MovieQueryParams) ([]domain.Movie, error) {
	var movies []domain.Movie
	query, args := buildSearch(params)

	err := r.withTenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, query, args...)
		if err != nil {
			return err
		}
		defer rows.Close()

		for rows.Next() {
			var m domain.Movie
			var metaJSON []byte
			if err := rows.Scan(&m.ID, &m.TenantID, &m.Title, &m.ReleaseYear, &metaJSON, &m.CreatedAt, &m.UpdatedAt); err != nil {
				return err
			}
			if err := json.Unmarshal(metaJSON, &m.Metadata); err != nil {
				return err
			}
			movies = append(movies, m)
		}
		return rows.Err()
	})

	if err != nil {
		return nil, err
	}
	return movies, nil
}

func (r *PostgresMovieRepository) UpdateMetadata(ctx context.Context, id uuid.UUID, metadata map[string]interface{}) error {
	metaJSON, err := json.Marshal(metadata)
	if err != nil {
		return err
	}

	return r.withTenant(ctx, func(tx pgx.Tx) error {
		query := `
			UPDATE movies 
			SET metadata = metadata || $1::jsonb, updated_at = CURRENT_TIMESTAMP
			WHERE id = $2
		`
		ct, err := tx.Exec(ctx, query, metaJSON, id)
		if err != nil {
			return err
		}
		if ct.RowsAffected() == 0 {
			return fmt.Errorf("movie not found")
		}
		return nil
	})
}
