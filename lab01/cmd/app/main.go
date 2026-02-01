package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	"lab01/internal/repository"
	"lab01/internal/service"
	"lab01/internal/transport"
)

func main() {
	_ = godotenv.Load()

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://hr_app_user:hr_app_password@localhost:5432/hr_db?sslmode=disable"
	}

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		log.Fatalf("Unable to connect to database: %v\n", err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("Unable to ping database: %v\n", err)
	}

	empRepo := repository.NewPostgresEmployeeRepository(pool)
	deptRepo := repository.NewPostgresDepartmentRepository(pool)

	hrService := service.NewHRService(empRepo, deptRepo)

	handler := transport.NewCLIHandler(hrService)

	if err := handler.Run(os.Args[1:]); err != nil {
		fmt.Printf("Error: %v\n", err)
		pool.Close()
		os.Exit(1)
	}
}
