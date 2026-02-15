package repository

import (
	"context"
	"fmt"
	"lab09/internal/domain"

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

// withTenant runs fn in a transaction with app.current_tenant set for this transaction only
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

	// Set RLS Context
	_, err = tx.Exec(ctx, `SELECT set_config('app.current_tenant', $1, true)`, tenantID.String())
	if err != nil {
		return fmt.Errorf("failed to set tenant context: %w", err)
	}

	if err := fn(tx); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (r *PostgresRepository) CreateProduct(ctx context.Context, product *domain.Product) error {
	return r.withTenant(ctx, product.TenantID, func(tx pgx.Tx) error {
		query := `
			INSERT INTO products (id, tenant_id, name, sku, quantity, reorder_threshold, reorder_amount)
			VALUES ($1, $2, $3, $4, $5, $6, $7)
			RETURNING created_at, updated_at
		`
		err := tx.QueryRow(ctx, query,
			product.ID,
			product.TenantID,
			product.Name,
			product.SKU,
			product.Quantity,
			product.ReorderThreshold,
			product.ReorderAmount,
		).Scan(&product.CreatedAt, &product.UpdatedAt)
		if err != nil {
			return fmt.Errorf("failed to insert product: %w", err)
		}
		return nil
	})
}

// UpdateQuantity updates the quantity of a product.
// The triggers write the log and reorder if the stock is low.
func (r *PostgresRepository) UpdateQuantity(ctx context.Context, tenantID uuid.UUID, productID uuid.UUID, newQuantity int) error {
	return r.withTenant(ctx, tenantID, func(tx pgx.Tx) error {
		query := `
			UPDATE products
			SET quantity = $1, updated_at = NOW()
			WHERE id = $2
		`
		tag, err := tx.Exec(ctx, query, newQuantity, productID)
		if err != nil {
			return fmt.Errorf("failed to update quantity: %w", err)
		}
		if tag.RowsAffected() == 0 {
			return fmt.Errorf("product not found or access denied")
		}
		return nil
	})
}

func (r *PostgresRepository) GetProduct(ctx context.Context, tenantID uuid.UUID, productID uuid.UUID) (*domain.Product, error) {
	var p domain.Product
	err := r.withTenant(ctx, tenantID, func(tx pgx.Tx) error {
		query := `
			SELECT id, tenant_id, name, sku, quantity, reorder_threshold, reorder_amount, created_at, updated_at
			FROM products
			WHERE id = $1
		`
		return tx.QueryRow(ctx, query, productID).Scan(
			&p.ID, &p.TenantID, &p.Name, &p.SKU, &p.Quantity, &p.ReorderThreshold, &p.ReorderAmount, &p.CreatedAt, &p.UpdatedAt,
		)
	})
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *PostgresRepository) GetInventoryLogs(ctx context.Context, tenantID uuid.UUID, productID uuid.UUID) ([]domain.InventoryLog, error) {
	var logs []domain.InventoryLog
	err := r.withTenant(ctx, tenantID, func(tx pgx.Tx) error {
		query := `
			SELECT id, tenant_id, product_id, change_amount, reason, created_at
			FROM inventory_logs
			WHERE product_id = $1
			ORDER BY created_at DESC
		`
		rows, err := tx.Query(ctx, query, productID)
		if err != nil {
			return err
		}
		defer rows.Close()

		for rows.Next() {
			var l domain.InventoryLog
			if err := rows.Scan(&l.ID, &l.TenantID, &l.ProductID, &l.ChangeAmount, &l.Reason, &l.CreatedAt); err != nil {
				return err
			}
			logs = append(logs, l)
		}
		return rows.Err()
	})
	if err != nil {
		return nil, err
	}
	return logs, nil
}
