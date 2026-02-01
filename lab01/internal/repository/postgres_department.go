package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"lab01/internal/domain"
)

type PostgresDepartmentRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresDepartmentRepository(pool *pgxpool.Pool) domain.DepartmentRepository {
	return &PostgresDepartmentRepository{pool: pool}
}

func (r *PostgresDepartmentRepository) Create(ctx context.Context, d *domain.Department) error {
	return withTenant(ctx, r.pool, func(tx pgx.Tx) error {
		query := `
			INSERT INTO departments (tenant_id, name, location)
			VALUES ($1, $2, $3)
			RETURNING id, created_at`

		return tx.QueryRow(ctx, query, d.TenantID, d.Name, d.Location).Scan(&d.ID, &d.CreatedAt)
	})
}

func (r *PostgresDepartmentRepository) GetAll(ctx context.Context) ([]domain.Department, error) {
	var departments []domain.Department
	err := withTenant(ctx, r.pool, func(tx pgx.Tx) error {
		// No WHERE tenant_id: row-level security filters the rows.
		rows, err := tx.Query(ctx, `SELECT id, tenant_id, name, location, created_at FROM departments ORDER BY id`)
		if err != nil {
			return fmt.Errorf("list departments: %w", err)
		}
		defer rows.Close()

		for rows.Next() {
			var d domain.Department
			if err := rows.Scan(&d.ID, &d.TenantID, &d.Name, &d.Location, &d.CreatedAt); err != nil {
				return fmt.Errorf("read department: %w", err)
			}
			departments = append(departments, d)
		}
		return rows.Err()
	})
	return departments, err
}

func (r *PostgresDepartmentRepository) Delete(ctx context.Context, id int) error {
	return withTenant(ctx, r.pool, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `DELETE FROM departments WHERE id = $1`, id)
		if err != nil {
			return fmt.Errorf("delete department: %w", err)
		}
		if tag.RowsAffected() == 0 {
			return fmt.Errorf("department %d: %w", id, domain.ErrNotFound)
		}
		return nil
	})
}
