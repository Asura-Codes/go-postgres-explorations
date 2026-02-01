package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"lab04/internal/domain"
)

type DBExecutor interface {
	Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

type postgresRepository struct {
	db   DBExecutor
	pool *pgxpool.Pool
}

func NewManufacturingRepository(pool *pgxpool.Pool) domain.ManufacturingRepository {
	return &postgresRepository{
		db:   pool,
		pool: pool,
	}
}

func (r *postgresRepository) WithTx(ctx context.Context, fn func(repo domain.ManufacturingRepository) error) error {
	return withTenant(ctx, r.pool, func(tx pgx.Tx) error {
		txRepo := &postgresRepository{
			db:   tx,
			pool: r.pool,
		}
		return fn(txRepo)
	})
}

// AcquireAdvisoryLock waits for the lock with this number. The end of the transaction releases it.
func (r *postgresRepository) AcquireAdvisoryLock(ctx context.Context, lockID int) error {
	_, err := r.db.Exec(ctx, "SELECT pg_advisory_xact_lock($1)", lockID)
	if err != nil {
		return fmt.Errorf("failed to acquire advisory lock: %w", err)
	}
	return nil
}

func (r *postgresRepository) CreateComponent(ctx context.Context, name string, stock int) (*domain.Component, error) {
	tenantID, err := domain.TenantID(ctx)
	if err != nil {
		return nil, err
	}

	c := &domain.Component{TenantID: tenantID, Name: name, Stock: stock}
	err = withTenant(ctx, r.pool, func(tx pgx.Tx) error {
		query := `INSERT INTO components (tenant_id, name, stock) VALUES ($1, $2, $3) RETURNING id, created_at`
		return tx.QueryRow(ctx, query, tenantID, name, stock).Scan(&c.ID, &c.CreatedAt)
	})
	if err != nil {
		return nil, fmt.Errorf("create component error: %w", err)
	}
	return c, nil
}

func (r *postgresRepository) ListComponent(ctx context.Context) ([]domain.Component, error) {
	var list []domain.Component
	err := withTenant(ctx, r.pool, func(tx pgx.Tx) error {
		query := `SELECT id, tenant_id, name, stock, created_at FROM components ORDER BY id`
		rows, err := tx.Query(ctx, query)
		if err != nil {
			return err
		}
		defer rows.Close()

		for rows.Next() {
			var c domain.Component
			if err := rows.Scan(&c.ID, &c.TenantID, &c.Name, &c.Stock, &c.CreatedAt); err != nil {
				return err
			}
			list = append(list, c)
		}
		return rows.Err()
	})
	if err != nil {
		return nil, err
	}
	return list, nil
}

func (r *postgresRepository) DecrementStock(ctx context.Context, componentID int, quantity int) error {
	query := `UPDATE components SET stock = stock - $1 WHERE id = $2`
	tag, err := r.db.Exec(ctx, query, quantity, componentID)
	if err != nil {
		return fmt.Errorf("failed to decrement stock: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("component %d not found", componentID)
	}
	return nil
}

func (r *postgresRepository) CreateProduct(ctx context.Context, name string) (*domain.Product, error) {
	tenantID, err := domain.TenantID(ctx)
	if err != nil {
		return nil, err
	}

	p := &domain.Product{TenantID: tenantID, Name: name, Status: "PENDING"}
	err = withTenant(ctx, r.pool, func(tx pgx.Tx) error {
		query := `INSERT INTO products (tenant_id, name, status) VALUES ($1, $2, $3) RETURNING id, created_at`
		return tx.QueryRow(ctx, query, tenantID, name, p.Status).Scan(&p.ID, &p.CreatedAt)
	})
	if err != nil {
		return nil, fmt.Errorf("create product error: %w", err)
	}
	return p, nil
}

func (r *postgresRepository) ProductStatus(ctx context.Context, id int) (string, error) {
	var status string
	err := r.db.QueryRow(ctx, `SELECT status FROM products WHERE id = $1`, id).Scan(&status)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", fmt.Errorf("product %d not found", id)
	}
	return status, err
}

func (r *postgresRepository) UpdateProductStatus(ctx context.Context, id int, status string) error {
	query := `UPDATE products SET status = $1 WHERE id = $2`
	tag, err := r.db.Exec(ctx, query, status, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("product %d not found", id)
	}
	return nil
}

func (r *postgresRepository) LogAssembly(ctx context.Context, productID, componentID, quantity int) error {
	tenantID, err := domain.TenantID(ctx)
	if err != nil {
		return err
	}

	query := `INSERT INTO assembly_logs (tenant_id, product_id, component_id, quantity_used) VALUES ($1, $2, $3, $4)`
	_, err = r.db.Exec(ctx, query, tenantID, productID, componentID, quantity)
	return err
}
