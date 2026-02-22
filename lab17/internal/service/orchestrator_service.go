package service

import (
	"context"
	"errors"
	"fmt"
	"log"

	"lab17/internal/domain"
	"lab17/internal/repository"
)

// ErrRolledBack means: a step failed and all earlier steps were cancelled.
var ErrRolledBack = errors.New("trip rolled back")

type OrchestratorService struct {
	sagaRepo   *repository.SagaRepository
	flightRepo *repository.FlightRepository
	hotelRepo  *repository.HotelRepository
	carRepo    *repository.CarRepository
}

func NewOrchestratorService(
	sagaRepo *repository.SagaRepository,
	flightRepo *repository.FlightRepository,
	hotelRepo *repository.HotelRepository,
	carRepo *repository.CarRepository,
) *OrchestratorService {
	return &OrchestratorService{
		sagaRepo:   sagaRepo,
		flightRepo: flightRepo,
		hotelRepo:  hotelRepo,
		carRepo:    carRepo,
	}
}

// step is one local transaction of the saga and the action that undoes it.
type step struct {
	name   string
	state  domain.SagaState
	book   func(context.Context) error
	cancel func(context.Context) error
}

func (s *OrchestratorService) BookTrip(ctx context.Context, req domain.TripRequest) (*domain.Saga, error) {
	saga, err := s.sagaRepo.CreateSaga(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to start saga: %w", err)
	}

	steps := []step{
		{"flight", domain.SagaFlightBooked,
			func(ctx context.Context) error { return s.flightRepo.BookFlight(ctx, saga.ID, req.FlightCode) },
			func(ctx context.Context) error { return s.flightRepo.CancelFlight(ctx, saga.ID) }},
		{"hotel", domain.SagaHotelBooked,
			func(ctx context.Context) error { return s.hotelRepo.BookHotel(ctx, saga.ID, req.HotelName) },
			func(ctx context.Context) error { return s.hotelRepo.CancelHotel(ctx, saga.ID) }},
		{"car", domain.SagaCarBooked,
			func(ctx context.Context) error { return s.carRepo.BookCar(ctx, saga.ID, req.CarModel) },
			func(ctx context.Context) error { return s.carRepo.CancelCar(ctx, saga.ID) }},
	}

	var done []step
	for _, st := range steps {
		err := st.book(ctx)
		if err == nil {
			done = append(done, st)
			err = s.setState(ctx, saga, st.state, "")
		}
		if err != nil {
			return saga, s.compensate(ctx, saga, done, err)
		}
		log.Printf("%s booked", st.name)
	}

	return saga, s.setState(ctx, saga, domain.SagaCompleted, "")
}

// compensate cancels the finished steps, the last one first.
func (s *OrchestratorService) compensate(ctx context.Context, saga *domain.Saga, done []step, cause error) error {
	// The cancellations must also run if the time limit of the booking has passed.
	ctx = context.WithoutCancel(ctx)
	log.Printf("step failed: %v", cause)
	if err := s.setState(ctx, saga, domain.SagaCompensating, cause.Error()); err != nil {
		log.Print(err)
	}

	var failed []error
	for i := len(done) - 1; i >= 0; i-- {
		if err := done[i].cancel(ctx); err != nil {
			failed = append(failed, err)
			continue
		}
		log.Printf("%s cancelled", done[i].name)
	}

	if len(failed) > 0 {
		// Some booking is still active. A person has to look at this saga.
		err := errors.Join(failed...)
		if stateErr := s.setState(ctx, saga, domain.SagaFailed, err.Error()); stateErr != nil {
			log.Print(stateErr)
		}
		return fmt.Errorf("compensation failed: %w", err)
	}
	if err := s.setState(ctx, saga, domain.SagaRolledBack, cause.Error()); err != nil {
		return err
	}
	return ErrRolledBack
}

func (s *OrchestratorService) ListSagas(ctx context.Context) ([]domain.Saga, error) {
	return s.sagaRepo.ListSagas(ctx)
}

func (s *OrchestratorService) setState(ctx context.Context, saga *domain.Saga, state domain.SagaState, msg string) error {
	if err := s.sagaRepo.UpdateSagaState(ctx, saga.ID, state, msg); err != nil {
		return fmt.Errorf("failed to store state %s: %w", state, err)
	}
	saga.State = state
	return nil
}
