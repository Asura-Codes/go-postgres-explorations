package main

import (
	"context"
	"fmt"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	"lab02/internal/repository"
	"lab02/internal/service"
	"lab02/internal/transport"
)

func main() {
	_ = godotenv.Load()

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://dam_app_user:dam_app_password@localhost:5432/dam_db?sslmode=disable"
	}

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		fmt.Printf("Unable to connect to database: %v\n", err)
		os.Exit(1)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		fmt.Printf("Unable to ping database: %v\n", err)
		os.Exit(1)
	}

	assetRepo := repository.NewAssetRepository(pool)
	catRepo := repository.NewCategoryRepository(pool)
	tagRepo := repository.NewTagRepository(pool)

	repoWrapper := &service.PostgresRepositoryWrapper{
		AssetRepo:    assetRepo,
		CategoryRepo: catRepo,
		TagRepo:      tagRepo,
	}

	damSvc := service.NewDAMService(repoWrapper)
	handler := transport.NewCLIHandler(damSvc)

	if err := handler.Handle(os.Args[1:]); err != nil {
		fmt.Printf("Error: %v\n", err)
		pool.Close()
		os.Exit(1)
	}
}
