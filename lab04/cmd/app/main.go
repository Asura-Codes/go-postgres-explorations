package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	"lab04/internal/repository"
	"lab04/internal/service"
	"lab04/internal/transport"
)

func main() {
	_ = godotenv.Load()

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://mfg_app_user:mfg_app_password@localhost:5432/manufacturing_db?sslmode=disable"
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigChan
		cancel()
	}()

	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		fmt.Printf("Unable to connect to database: %v\n", err)
		os.Exit(1)
	}
	defer pool.Close()

	repo := repository.NewManufacturingRepository(pool)
	svc := service.NewManufacturingService(repo)
	handler := transport.NewCLIHandler(svc)

	if err := handler.Handle(os.Args[1:]); err != nil {
		fmt.Printf("Error: %v\n", err)
		pool.Close()
		os.Exit(1)
	}
}
