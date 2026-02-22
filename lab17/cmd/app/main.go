package main

import (
	"context"
	"log"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	"lab17/internal/repository"
	"lab17/internal/service"
	"lab17/internal/transport"
)

func main() {
	log.SetFlags(0)
	log.SetOutput(os.Stdout)
	_ = godotenv.Load() // the .env file is optional

	ctx := context.Background()

	// One database for the orchestrator and one for each service.
	orchPool := connectDB(ctx, "ORCHESTRATOR_DB_URL", "postgres://admin:secretpassword@127.0.0.1:5437/orchestrator")
	flightPool := connectDB(ctx, "FLIGHT_DB_URL", "postgres://admin:secretpassword@127.0.0.1:5438/flight_service")
	hotelPool := connectDB(ctx, "HOTEL_DB_URL", "postgres://admin:secretpassword@127.0.0.1:5439/hotel_service")
	carPool := connectDB(ctx, "CAR_DB_URL", "postgres://admin:secretpassword@127.0.0.1:5440/car_service")

	orchService := service.NewOrchestratorService(
		repository.NewSagaRepository(orchPool),
		repository.NewFlightRepository(flightPool),
		repository.NewHotelRepository(hotelPool),
		repository.NewCarRepository(carPool),
	)
	code := transport.NewCLIHandler(orchService).Run(os.Args[1:])

	for _, pool := range []*pgxpool.Pool{orchPool, flightPool, hotelPool, carPool} {
		pool.Close()
	}
	os.Exit(code)
}

func connectDB(ctx context.Context, envKey, defaultURL string) *pgxpool.Pool {
	url := os.Getenv(envKey)
	if url == "" {
		url = defaultURL
	}
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		log.Fatalf("Unable to connect to database (%s): %v", envKey, err)
	}
	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("Unable to ping database (%s): %v", envKey, err)
	}
	return pool
}
