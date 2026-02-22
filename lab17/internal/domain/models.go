package domain

import (
	"time"

	"github.com/google/uuid"
)

type SagaState string

const (
	SagaStarted      SagaState = "STARTED"
	SagaFlightBooked SagaState = "FLIGHT_BOOKED"
	SagaHotelBooked  SagaState = "HOTEL_BOOKED"
	SagaCarBooked    SagaState = "CAR_BOOKED"
	SagaCompleted    SagaState = "COMPLETED"
	SagaFailed       SagaState = "FAILED"
	SagaCompensating SagaState = "COMPENSATING"
	SagaRolledBack   SagaState = "ROLLED_BACK"
)

type TripRequest struct {
	FlightCode string `json:"flight_code"`
	HotelName  string `json:"hotel_name"`
	CarModel   string `json:"car_model"`
}

type Saga struct {
	ID           uuid.UUID   `json:"id"`
	State        SagaState   `json:"state"`
	Payload      TripRequest `json:"payload"`
	ErrorMessage string      `json:"error_message,omitempty"`
	CreatedAt    time.Time   `json:"created_at"`
	UpdatedAt    time.Time   `json:"updated_at"`
}
