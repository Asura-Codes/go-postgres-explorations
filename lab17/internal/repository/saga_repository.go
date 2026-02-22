package repository

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"lab17/internal/domain"
)

type SagaRepository struct {
	pool *pgxpool.Pool
}

func NewSagaRepository(pool *pgxpool.Pool) *SagaRepository {
	return &SagaRepository{pool: pool}
}

func (r *SagaRepository) CreateSaga(ctx context.Context, payload domain.TripRequest) (*domain.Saga, error) {
	id := uuid.New()
	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal payload: %w", err)
	}

	query := `
		INSERT INTO sagas (id, state, payload, created_at, updated_at)
		VALUES ($1, $2, $3, NOW(), NOW())
		RETURNING id, state, payload, created_at, updated_at
	`

	saga := &domain.Saga{}
	var payloadJSON []byte

	err = r.pool.QueryRow(ctx, query, id, domain.SagaStarted, payloadBytes).Scan(
		&saga.ID, &saga.State, &payloadJSON, &saga.CreatedAt, &saga.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to insert saga: %w", err)
	}

	if err := json.Unmarshal(payloadJSON, &saga.Payload); err != nil {
		return nil, fmt.Errorf("failed to unmarshal payload: %w", err)
	}

	return saga, nil
}

func (r *SagaRepository) UpdateSagaState(ctx context.Context, id uuid.UUID, state domain.SagaState, errorMessage string) error {
	query := `
		UPDATE sagas
		SET state = $1, error_message = $2, updated_at = NOW()
		WHERE id = $3
	`
	_, err := r.pool.Exec(ctx, query, state, errorMessage, id)
	if err != nil {
		return fmt.Errorf("failed to update saga state: %w", err)
	}
	return nil
}

func (r *SagaRepository) ListSagas(ctx context.Context) ([]domain.Saga, error) {
	query := `SELECT id, state, payload, error_message, created_at, updated_at FROM sagas ORDER BY created_at`
	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to query sagas: %w", err)
	}
	defer rows.Close()

	var sagas []domain.Saga
	for rows.Next() {
		var s domain.Saga
		var payloadJSON []byte
		var errMsg *string
		if err := rows.Scan(&s.ID, &s.State, &payloadJSON, &errMsg, &s.CreatedAt, &s.UpdatedAt); err != nil {
			return nil, err
		}
		if errMsg != nil {
			s.ErrorMessage = *errMsg
		}
		if err := json.Unmarshal(payloadJSON, &s.Payload); err != nil {
			return nil, err
		}
		sagas = append(sagas, s)
	}
	return sagas, rows.Err()
}
