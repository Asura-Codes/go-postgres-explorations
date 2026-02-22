package transport

import (
	"context"
	"errors"
	"fmt"
	"time"

	"lab17/internal/domain"
	"lab17/internal/service"
)

// Exit codes of the program.
const (
	exitOK         = 0
	exitError      = 1
	exitRolledBack = 2
)

type CLIHandler struct {
	service *service.OrchestratorService
}

func NewCLIHandler(service *service.OrchestratorService) *CLIHandler {
	return &CLIHandler{service: service}
}

// Run executes one command and returns the exit code.
func (h *CLIHandler) Run(args []string) int {
	if len(args) > 0 {
		switch args[0] {
		case "book-trip":
			return h.handleBookTrip(args[1:])
		case "list-sagas":
			return h.handleListSagas()
		}
	}
	fmt.Println("Usage:")
	fmt.Println("  book-trip --flight <code> --hotel <name> --car <model>")
	fmt.Println("  list-sagas")
	return exitError
}

func (h *CLIHandler) handleBookTrip(args []string) int {
	req := domain.TripRequest{}
	for i := 0; i+1 < len(args); i += 2 {
		switch args[i] {
		case "--flight":
			req.FlightCode = args[i+1]
		case "--hotel":
			req.HotelName = args[i+1]
		case "--car":
			req.CarModel = args[i+1]
		}
	}
	if req.FlightCode == "" || req.HotelName == "" || req.CarModel == "" {
		fmt.Println("Error: --flight, --hotel and --car are required.")
		return exitError
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	saga, err := h.service.BookTrip(ctx, req)
	if saga != nil {
		fmt.Printf("Saga %s: %s\n", saga.ID, saga.State)
	}
	switch {
	case errors.Is(err, service.ErrRolledBack):
		return exitRolledBack
	case err != nil:
		fmt.Printf("Error: %v\n", err)
		return exitError
	}
	return exitOK
}

func (h *CLIHandler) handleListSagas() int {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	sagas, err := h.service.ListSagas(ctx)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return exitError
	}
	for _, s := range sagas {
		fmt.Printf("%-11s flight=%s hotel=%s car=%s\n", s.State, s.Payload.FlightCode, s.Payload.HotelName, s.Payload.CarModel)
	}
	return exitOK
}
