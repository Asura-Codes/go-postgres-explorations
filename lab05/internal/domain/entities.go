package domain

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
)

var (
	ErrSeatNotFound      = errors.New("seat not found")
	ErrSeatAlreadyBooked = errors.New("seat already booked")
	ErrOptimisticLock    = errors.New("optimistic locking failure: version mismatch")
)

type SeatStatus string

const (
	StatusAvailable SeatStatus = "available"
	StatusReserved  SeatStatus = "reserved"
	StatusSold      SeatStatus = "sold"
)

type Event struct {
	ID        uuid.UUID
	TenantID  uuid.UUID
	Name      string
	Date      time.Time
	CreatedAt time.Time
}

type Seat struct {
	ID         uuid.UUID
	TenantID   uuid.UUID
	EventID    uuid.UUID
	SeatNumber string
	Price      float64
	Status     SeatStatus
	Version    int
	UpdatedAt  time.Time
}

type TicketingRepository interface {
	CreateEvent(ctx context.Context, event *Event) error
	CreateSeats(ctx context.Context, seats []Seat) error
	ListSeats(ctx context.Context, eventID uuid.UUID) ([]Seat, error)

	// Pessimistic Locking
	BookSeatPessimistic(ctx context.Context, seatID uuid.UUID) error

	// Optimistic Locking
	BookSeatOptimistic(ctx context.Context, seatID uuid.UUID, currentVersion int) error
}
