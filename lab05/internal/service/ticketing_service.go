package service

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"lab05/internal/domain"
)

type TicketingService struct {
	repo domain.TicketingRepository
}

func NewTicketingService(repo domain.TicketingRepository) *TicketingService {
	return &TicketingService{repo: repo}
}

func (s *TicketingService) SetupEvent(ctx context.Context, name string, seatCount int) (uuid.UUID, error) {
	eventID := uuid.New()
	event := &domain.Event{
		ID:   eventID,
		Name: name,
		Date: time.Now().AddDate(0, 1, 0),
	}

	if err := s.repo.CreateEvent(ctx, event); err != nil {
		return uuid.Nil, fmt.Errorf("failed to create event: %w", err)
	}

	seats := make([]domain.Seat, seatCount)
	for i := 0; i < seatCount; i++ {
		seats[i] = domain.Seat{
			ID:         uuid.New(),
			EventID:    eventID,
			SeatNumber: fmt.Sprintf("S%03d", i+1),
			Price:      100.0,
			Status:     domain.StatusAvailable,
			Version:    1,
		}
	}

	if err := s.repo.CreateSeats(ctx, seats); err != nil {
		return uuid.Nil, fmt.Errorf("failed to create seats: %w", err)
	}

	return eventID, nil
}

func (s *TicketingService) BookSeatPessimistic(ctx context.Context, seatID uuid.UUID) error {
	return s.repo.BookSeatPessimistic(ctx, seatID)
}

func (s *TicketingService) BookSeatOptimistic(ctx context.Context, seatID uuid.UUID, version int) error {
	return s.repo.BookSeatOptimistic(ctx, seatID, version)
}

func (s *TicketingService) ListEventSeats(ctx context.Context, eventID uuid.UUID) ([]domain.Seat, error) {
	return s.repo.ListSeats(ctx, eventID)
}
