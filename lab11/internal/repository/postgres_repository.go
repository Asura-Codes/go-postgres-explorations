package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"lab11/internal/domain"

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

// withTenant sets the app.current_tenant for the transaction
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

// CreateContentWithEvent atomically inserts content and an outbox event
func (r *PostgresRepository) CreateContentWithEvent(ctx context.Context, content *domain.ContentItem, event *domain.OutboxEvent) error {
	return r.withTenant(ctx, content.TenantID, func(tx pgx.Tx) error {
		// The event is written first on purpose: if the content is refused,
		// you can see that the event is rolled back together with it.
		payloadBytes, err := json.Marshal(event.Payload)
		if err != nil {
			return fmt.Errorf("failed to marshal event payload: %w", err)
		}

		q1 := `
			INSERT INTO outbox_events (id, tenant_id, aggregate_type, aggregate_id, event_type, payload, status)
			VALUES ($1, $2, $3, $4, $5, $6, $7)
			RETURNING created_at
		`
		err = tx.QueryRow(ctx, q1,
			event.ID, event.TenantID, event.AggregateType, event.AggregateID, event.EventType, payloadBytes, event.Status,
		).Scan(&event.CreatedAt)
		if err != nil {
			return fmt.Errorf("failed to insert outbox event: %w", err)
		}

		q2 := `
			INSERT INTO content_items (id, tenant_id, title, body, status)
			VALUES ($1, $2, $3, $4, $5)
			RETURNING created_at, updated_at
		`
		err = tx.QueryRow(ctx, q2,
			content.ID, content.TenantID, content.Title, content.Body, content.Status,
		).Scan(&content.CreatedAt, &content.UpdatedAt)
		if err != nil {
			return fmt.Errorf("failed to insert content: %w", err)
		}

		return nil
	})
}

// ProcessNextEvent locks the oldest pending event, sends it and marks it as processed,
// all in one transaction. If the processor stops before the commit, PostgreSQL releases
// the lock and the event is still pending. It returns false when nothing is pending.
func (r *PostgresRepository) ProcessNextEvent(ctx context.Context, tenantID uuid.UUID, send func(domain.OutboxEvent) error) (bool, error) {
	found := false

	err := r.withTenant(ctx, tenantID, func(tx pgx.Tx) error {
		var e domain.OutboxEvent
		var payloadBytes []byte
		query := `
			SELECT id, tenant_id, aggregate_type, aggregate_id, event_type, payload, status, created_at
			FROM outbox_events
			WHERE status = 'pending'
			ORDER BY created_at
			LIMIT 1
			FOR UPDATE SKIP LOCKED
		`
		err := tx.QueryRow(ctx, query).Scan(&e.ID, &e.TenantID, &e.AggregateType, &e.AggregateID, &e.EventType,
			&payloadBytes, &e.Status, &e.CreatedAt)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("failed to lock an event: %w", err)
		}
		if err := json.Unmarshal(payloadBytes, &e.Payload); err != nil {
			return fmt.Errorf("failed to unmarshal payload: %w", err)
		}

		if err := send(e); err != nil {
			return fmt.Errorf("failed to send event: %w", err)
		}

		_, err = tx.Exec(ctx, `UPDATE outbox_events SET status = 'processed', processed_at = NOW() WHERE id = $1`, e.ID)
		if err != nil {
			return fmt.Errorf("failed to mark event processed: %w", err)
		}
		found = true
		return nil
	})

	return found, err
}
