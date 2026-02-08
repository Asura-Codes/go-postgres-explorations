package transport

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strconv"
	"sync"

	"github.com/google/uuid"
	"lab05/internal/domain"
	"lab05/internal/service"
)

type CLIHandler struct {
	svc *service.TicketingService
}

func NewCLIHandler(svc *service.TicketingService) *CLIHandler {
	return &CLIHandler{svc: svc}
}

const usage = `commands:
  setup <name> <seat_count>
  list <event_id>
  book-pessimistic <seat_id>
  book-optimistic <seat_id> <version>
  simulate-race <seat_id> <version> <workers>`

func (h *CLIHandler) Handle(args []string) error {
	if len(args) < 2 {
		return errors.New(usage)
	}

	// TENANT_ID stands for the tenant that a login would give.
	tenantID := os.Getenv("TENANT_ID")
	if tenantID == "" {
		tenantID = "00000000-0000-0000-0000-000000000001"
	}
	ctx := domain.WithTenant(context.Background(), tenantID)

	if args[0] == "setup" && len(args) == 3 {
		count, err := strconv.Atoi(args[2])
		if err != nil {
			return err
		}
		id, err := h.svc.SetupEvent(ctx, args[1], count)
		if err != nil {
			return err
		}
		fmt.Printf("Event created: ID=%s\n", id)
		return nil
	}

	// All other commands start with an event or seat ID.
	id, err := uuid.Parse(args[1])
	if err != nil {
		return err
	}

	switch cmd := args[0]; {
	case cmd == "list":
		seats, err := h.svc.ListEventSeats(ctx, id)
		if err != nil {
			return err
		}
		fmt.Printf("Seats: %d\n", len(seats))
		for _, s := range seats {
			fmt.Printf("- [%s] %s: %s (version %d)\n", s.ID, s.SeatNumber, s.Status, s.Version)
		}

	case cmd == "book-pessimistic":
		if err := h.svc.BookSeatPessimistic(ctx, id); err != nil {
			return fmt.Errorf("booking failed: %w", err)
		}
		fmt.Println("Seat booked")

	case cmd == "book-optimistic" && len(args) == 3:
		version, err := strconv.Atoi(args[2])
		if err != nil {
			return err
		}
		if err := h.svc.BookSeatOptimistic(ctx, id, version); err != nil {
			return fmt.Errorf("booking failed: %w", err)
		}
		fmt.Println("Seat booked")

	case cmd == "simulate-race" && len(args) == 4:
		version, err := strconv.Atoi(args[2])
		if err != nil {
			return err
		}
		workers, err := strconv.Atoi(args[3])
		if err != nil {
			return err
		}
		h.race(ctx, id, version, workers)

	default:
		return errors.New(usage)
	}
	return nil
}

// race lets several buyers, who all have read the same version, book one seat at the same time.
func (h *CLIHandler) race(ctx context.Context, seatID uuid.UUID, version, workers int) {
	results := make([]error, workers)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			results[i] = h.svc.BookSeatOptimistic(ctx, seatID, version)
		}()
	}
	close(start)
	wg.Wait()

	winners := 0
	for i, err := range results {
		if err != nil {
			fmt.Printf("Worker %d: lost, %v\n", i+1, err)
			continue
		}
		winners++
		fmt.Printf("Worker %d: won\n", i+1)
	}
	fmt.Printf("Winners: %d of %d\n", winners, workers)
}
