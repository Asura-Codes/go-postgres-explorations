package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	"lab03/internal/repository"
	"lab03/internal/service"
	"lab03/internal/transport"
)

func main() {
	_ = godotenv.Load()

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://game_app_user:game_app_password@localhost:5432/gaming_db?sslmode=disable"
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

	repo := repository.NewLeaderboardRepository(pool)
	svc := service.NewLeaderboardService(repo)
	handler := transport.NewCLIHandler(svc)

	// "watch" runs until it is stopped. The other commands end at once.
	if len(os.Args) > 1 && os.Args[1] == "watch" {
		err = svc.Watch(ctx)
	} else {
		err = handler.Handle(os.Args[1:])
	}
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		pool.Close()
		os.Exit(1)
	}
}
