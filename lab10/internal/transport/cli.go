package transport

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"math/rand"
	"sync"
	"time"

	"github.com/google/uuid"
	"lab10/internal/service"
)

const usage = "usage: simulate|leak-check -tenant <uuid> [-workers n] [-batches n] [-size n]"

func RunCLI(ctx context.Context, svc *service.IoTService, args []string) error {
	if len(args) < 1 {
		return errors.New(usage)
	}
	flags := flag.NewFlagSet(args[0], flag.ContinueOnError)
	tenant := flags.String("tenant", "", "tenant ID (UUID)")
	workers := flags.Int("workers", 20, "number of concurrent sensors")
	batches := flags.Int("batches", 5, "batches per sensor")
	size := flags.Int("size", 100, "readings per batch")
	if err := flags.Parse(args[1:]); err != nil {
		return err
	}
	tenantID, err := uuid.Parse(*tenant)
	if err != nil {
		return fmt.Errorf("invalid -tenant: %w", err)
	}

	switch args[0] {
	case "simulate":
		return simulate(ctx, svc, tenantID, *workers, *batches, *size)
	case "leak-check":
		return leakCheck(ctx, svc, tenantID)
	}
	return errors.New(usage)
}

func simulate(ctx context.Context, svc *service.IoTService, tenantID uuid.UUID, workers, batches, size int) error {
	start := time.Now()
	var wg sync.WaitGroup
	var mu sync.Mutex
	var confirmed int64
	var failures []error

	fail := func(err error) {
		mu.Lock()
		defer mu.Unlock()
		failures = append(failures, err)
	}

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			sensor, err := svc.RegisterSensor(ctx, tenantID, fmt.Sprintf("Sim-Sensor-%d", workerID), "sim")
			if err != nil {
				fail(fmt.Errorf("worker %d registration: %w", workerID, err))
				return
			}
			for b := 0; b < batches; b++ {
				values := make([]float64, size)
				for k := range values {
					values[k] = rand.Float64() * 100
				}
				count, err := svc.IngestReadings(ctx, tenantID, sensor.ID, values)
				if err != nil {
					fail(fmt.Errorf("worker %d batch %d: %w", workerID, b, err))
					continue
				}
				mu.Lock()
				confirmed += count
				mu.Unlock()
			}
		}(i)
	}
	wg.Wait()
	duration := time.Since(start)

	if len(failures) > 0 {
		return fmt.Errorf("%d errors, first: %w", len(failures), failures[0])
	}
	stats := svc.PoolStats()
	fmt.Printf("Workers: %d, readings sent: %d, confirmed: %d in %v\n",
		workers, workers*batches*size, confirmed, duration.Round(time.Millisecond))
	fmt.Printf("Client pool: max %d connections; %d of %d acquires found no idle connection; %v spent in acquire\n",
		stats.MaxConns(), stats.EmptyAcquireCount(), stats.AcquireCount(), stats.AcquireDuration().Round(time.Millisecond))
	return nil
}

// leakCheck runs one transaction for the tenant and then asks a second client what it sees.
func leakCheck(ctx context.Context, svc *service.IoTService, tenantID uuid.UUID) error {
	own, err := svc.CountSensors(ctx, tenantID)
	if err != nil {
		return err
	}
	fmt.Printf("Tenant's transaction sees %d sensors\n", own)

	tenant, sensors, err := svc.OtherClient(ctx)
	if err != nil {
		return err
	}
	if tenant == "" {
		tenant = "none"
	}
	fmt.Printf("Another client without a tenant: tenant=%s, sensors=%d\n", tenant, sensors)
	return nil
}
