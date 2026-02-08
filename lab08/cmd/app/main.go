package main

import (
	"context"
	"fmt"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
	"lab08/internal/repository"
	"lab08/internal/service"
	"lab08/internal/transport"
)

func main() {
	// Connect using the dedicated application user
	connStr := "postgres://knowledge_app_user:knowledge_app_password@127.0.0.1:5432/knowledge_db?sslmode=disable"
	if os.Getenv("DATABASE_URL") != "" {
		connStr = os.Getenv("DATABASE_URL")
	}

	config, err := pgxpool.ParseConfig(connStr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Unable to parse connection string: %v\n", err)
		os.Exit(1)
	}

	pool, err := pgxpool.NewWithConfig(context.Background(), config)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Unable to create connection pool: %v\n", err)
		os.Exit(1)
	}
	defer pool.Close()

	repo := repository.NewPostgresDocumentRepository(pool)
	svc := service.NewKnowledgeService(repo)
	handler := transport.NewCLIHandler(svc)

	handler.Run()
}
