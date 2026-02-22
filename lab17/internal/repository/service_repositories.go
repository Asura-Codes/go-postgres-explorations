package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// FlightRepository
type FlightRepository struct {
	pool *pgxpool.Pool
}

func NewFlightRepository(pool *pgxpool.Pool) *FlightRepository {
	return &FlightRepository{pool: pool}
}

func (r *FlightRepository) BookFlight(ctx context.Context, sagaID uuid.UUID, flightCode string) error {
	query := `INSERT INTO flight_bookings (saga_id, flight_code, status) VALUES ($1, $2, 'CONFIRMED')`
	_, err := r.pool.Exec(ctx, query, sagaID, flightCode)
	if err != nil {
		return fmt.Errorf("failed to book flight: %w", err)
	}
	return nil
}

func (r *FlightRepository) CancelFlight(ctx context.Context, sagaID uuid.UUID) error {
	query := `UPDATE flight_bookings SET status = 'CANCELLED' WHERE saga_id = $1`
	_, err := r.pool.Exec(ctx, query, sagaID)
	if err != nil {
		return fmt.Errorf("failed to cancel flight: %w", err)
	}
	return nil
}

// HotelRepository
type HotelRepository struct {
	pool *pgxpool.Pool
}

func NewHotelRepository(pool *pgxpool.Pool) *HotelRepository {
	return &HotelRepository{pool: pool}
}

func (r *HotelRepository) BookHotel(ctx context.Context, sagaID uuid.UUID, hotelName string) error {
	query := `INSERT INTO hotel_bookings (saga_id, hotel_name, status) VALUES ($1, $2, 'CONFIRMED')`
	_, err := r.pool.Exec(ctx, query, sagaID, hotelName)
	if err != nil {
		return fmt.Errorf("failed to book hotel: %w", err)
	}
	return nil
}

func (r *HotelRepository) CancelHotel(ctx context.Context, sagaID uuid.UUID) error {
	query := `UPDATE hotel_bookings SET status = 'CANCELLED' WHERE saga_id = $1`
	_, err := r.pool.Exec(ctx, query, sagaID)
	if err != nil {
		return fmt.Errorf("failed to cancel hotel: %w", err)
	}
	return nil
}

// CarRepository
type CarRepository struct {
	pool *pgxpool.Pool
}

func NewCarRepository(pool *pgxpool.Pool) *CarRepository {
	return &CarRepository{pool: pool}
}

func (r *CarRepository) BookCar(ctx context.Context, sagaID uuid.UUID, carModel string) error {
	query := `INSERT INTO car_bookings (saga_id, car_model, status) VALUES ($1, $2, 'CONFIRMED')`
	_, err := r.pool.Exec(ctx, query, sagaID, carModel)
	if err != nil {
		return fmt.Errorf("failed to book car: %w", err)
	}
	return nil
}

func (r *CarRepository) CancelCar(ctx context.Context, sagaID uuid.UUID) error {
	query := `UPDATE car_bookings SET status = 'CANCELLED' WHERE saga_id = $1`
	_, err := r.pool.Exec(ctx, query, sagaID)
	if err != nil {
		return fmt.Errorf("failed to cancel car: %w", err)
	}
	return nil
}
