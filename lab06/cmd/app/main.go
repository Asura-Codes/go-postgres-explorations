package main

import (
	"context"
	"fmt"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
	"lab06/internal/repository"
	"lab06/internal/service"
	"lab06/internal/transport"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}

func run() error {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://log_app_user:log_app_password@127.0.0.1:5432/log_db?sslmode=disable"
	}

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		return fmt.Errorf("unable to connect to database: %w", err)
	}
	defer pool.Close()

	repo := repository.NewPostgresLogRepository(pool)
	handler := transport.NewCLIHandler(service.NewLogService(repo))
	return handler.Run(ctx, os.Args[1:])
}
