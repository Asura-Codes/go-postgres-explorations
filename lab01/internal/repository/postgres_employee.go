package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"lab01/internal/domain"
)

type PostgresEmployeeRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresEmployeeRepository(pool *pgxpool.Pool) domain.EmployeeRepository {
	return &PostgresEmployeeRepository{pool: pool}
}

func (r *PostgresEmployeeRepository) Create(ctx context.Context, e *domain.Employee) error {
	return withTenant(ctx, r.pool, func(tx pgx.Tx) error {
		query := `
			INSERT INTO employees (tenant_id, first_name, last_name, email, department_id, salary, hire_date)
			VALUES ($1, $2, $3, $4, $5, $6, $7)
			RETURNING id, created_at`

		return tx.QueryRow(ctx, query, e.TenantID, e.FirstName, e.LastName, e.Email, e.DepartmentID, e.Salary, e.HireDate).
			Scan(&e.ID, &e.CreatedAt)
	})
}

func (r *PostgresEmployeeRepository) GetAll(ctx context.Context) ([]domain.Employee, error) {
	var employees []domain.Employee
	err := withTenant(ctx, r.pool, func(tx pgx.Tx) error {
		query := `
			SELECT id, tenant_id, first_name, last_name, email, department_id, salary, hire_date, created_at
			FROM employees ORDER BY id`

		rows, err := tx.Query(ctx, query)
		if err != nil {
			return fmt.Errorf("list employees: %w", err)
		}
		defer rows.Close()

		for rows.Next() {
			var e domain.Employee
			if err := rows.Scan(&e.ID, &e.TenantID, &e.FirstName, &e.LastName, &e.Email, &e.DepartmentID, &e.Salary,
				&e.HireDate, &e.CreatedAt); err != nil {
				return fmt.Errorf("read employee: %w", err)
			}
			employees = append(employees, e)
		}
		return rows.Err()
	})
	return employees, err
}

func (r *PostgresEmployeeRepository) Delete(ctx context.Context, id int) error {
	return withTenant(ctx, r.pool, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `DELETE FROM employees WHERE id = $1`, id)
		if err != nil {
			return fmt.Errorf("delete employee: %w", err)
		}
		if tag.RowsAffected() == 0 {
			return fmt.Errorf("employee %d: %w", id, domain.ErrNotFound)
		}
		return nil
	})
}
