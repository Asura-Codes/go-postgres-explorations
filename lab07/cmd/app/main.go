package main

import (
	"context"
	"fmt"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
	"lab07/internal/repository"
	"lab07/internal/service"
	"lab07/internal/transport"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}

func run() error {
	connStr := os.Getenv("DATABASE_URL")
	if connStr == "" {
		connStr = "postgres://catalog_app_user:catalog_app_password@127.0.0.1:5432/catalog_db?sslmode=disable"
	}

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, connStr)
	if err != nil {
		return fmt.Errorf("unable to connect to database: %w", err)
	}
	defer pool.Close()

	repo := repository.NewPostgresMovieRepository(pool)
	handler := transport.NewCLIHandler(service.NewCatalogService(repo))
	return handler.Run(ctx, os.Args[1:])
}
