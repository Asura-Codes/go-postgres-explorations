package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"lab05/internal/domain"
)

type PostgresTicketingRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresTicketingRepository(pool *pgxpool.Pool) *PostgresTicketingRepository {
	return &PostgresTicketingRepository{pool: pool}
}

func (r *PostgresTicketingRepository) CreateEvent(ctx context.Context, event *domain.Event) error {
	tenantID, err := tenantUUID(ctx)
	if err != nil {
		return err
	}
	event.TenantID = tenantID

	return withTenant(ctx, r.pool, func(tx pgx.Tx) error {
		query := `INSERT INTO events (id, tenant_id, name, date) VALUES ($1, $2, $3, $4)`
		_, err := tx.Exec(ctx, query, event.ID, event.TenantID, event.Name, event.Date)
		return err
	})
}

func (r *PostgresTicketingRepository) CreateSeats(ctx context.Context, seats []domain.Seat) error {
	tenantID, err := tenantUUID(ctx)
	if err != nil {
		return err
	}

	// The batch runs inside the transaction that sets app.current_tenant.
	return withTenant(ctx, r.pool, func(tx pgx.Tx) error {
		batch := &pgx.Batch{}
		for _, s := range seats {
			batch.Queue(`INSERT INTO seats (id, tenant_id, event_id, seat_number, price, status, version) VALUES ($1, $2, $3, $4, $5, $6, $7)`,
				s.ID, tenantID, s.EventID, s.SeatNumber, s.Price, s.Status, s.Version)
		}
		// Close reads all results and returns the first error.
		return tx.SendBatch(ctx, batch).Close()
	})
}

func tenantUUID(ctx context.Context) (uuid.UUID, error) {
	id, err := domain.TenantID(ctx)
	if err != nil {
		return uuid.Nil, err
	}
	return uuid.Parse(id)
}

func (r *PostgresTicketingRepository) ListSeats(ctx context.Context, eventID uuid.UUID) ([]domain.Seat, error) {
	var seats []domain.Seat
	err := withTenant(ctx, r.pool, func(tx pgx.Tx) error {
		query := `SELECT id, tenant_id, event_id, seat_number, price, status, version, updated_at FROM seats WHERE event_id = $1 ORDER BY seat_number`
		rows, err := tx.Query(ctx, query, eventID)
		if err != nil {
			return err
		}
		defer rows.Close()

		for rows.Next() {
			var s domain.Seat
			if err := rows.Scan(&s.ID, &s.TenantID, &s.EventID, &s.SeatNumber, &s.Price, &s.Status, &s.Version, &s.UpdatedAt); err != nil {
				return err
			}
			seats = append(seats, s)
		}
		return rows.Err()
	})
	if err != nil {
		return nil, err
	}
	return seats, nil
}

// BookSeatPessimistic locks the row first (SELECT FOR UPDATE), then reads and changes it.
// Another booking of the same seat waits at the SELECT until this transaction ends.
func (r *PostgresTicketingRepository) BookSeatPessimistic(ctx context.Context, seatID uuid.UUID) error {
	return withTenant(ctx, r.pool, func(tx pgx.Tx) error {
		var status domain.SeatStatus
		err := tx.QueryRow(ctx, `SELECT status FROM seats WHERE id = $1 FOR UPDATE`, seatID).Scan(&status)
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrSeatNotFound
		}
		if err != nil {
			return err
		}
		if status != domain.StatusAvailable {
			return domain.ErrSeatAlreadyBooked
		}

		query := `UPDATE seats SET status = $1, version = version + 1, updated_at = NOW() WHERE id = $2`
		_, err = tx.Exec(ctx, query, domain.StatusSold, seatID)
		return err
	})
}

// BookSeatOptimistic takes no lock before writing. The UPDATE changes the row only
// if it still has the version that the caller has read.
func (r *PostgresTicketingRepository) BookSeatOptimistic(ctx context.Context, seatID uuid.UUID, currentVersion int) error {
	return withTenant(ctx, r.pool, func(tx pgx.Tx) error {
		query := `UPDATE seats SET status = 'sold', version = version + 1, updated_at = NOW()
			WHERE id = $1 AND version = $2 AND status = 'available'`
		tag, err := tx.Exec(ctx, query, seatID, currentVersion)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 1 {
			return nil
		}

		// No row changed. Read the seat to say why.
		var version int
		err = tx.QueryRow(ctx, `SELECT version FROM seats WHERE id = $1`, seatID).Scan(&version)
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrSeatNotFound
		}
		if err != nil {
			return err
		}
		if version != currentVersion {
			return fmt.Errorf("%w (read %d, now %d)", domain.ErrOptimisticLock, currentVersion, version)
		}
		return domain.ErrSeatAlreadyBooked
	})
}
