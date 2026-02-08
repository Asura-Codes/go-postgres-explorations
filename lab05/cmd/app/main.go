package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/jackc/pgx/v5/pgxpool"
	"lab05/internal/repository"
	"lab05/internal/service"
	"lab05/internal/transport"
)

func main() {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://ticketing_app_user:ticketing_app_password@localhost:5432/ticketing_db?sslmode=disable"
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

	repo := repository.NewPostgresTicketingRepository(pool)
	svc := service.NewTicketingService(repo)
	handler := transport.NewCLIHandler(svc)

	if err := handler.Handle(os.Args[1:]); err != nil {
		fmt.Printf("Error: %v\n", err)
		pool.Close()
		os.Exit(1)
	}
}
