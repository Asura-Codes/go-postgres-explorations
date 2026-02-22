package main

import (
	"context"
	"fmt"
	"log"

	"lab18/internal/domain"
	"lab18/internal/repository"
	"lab18/internal/service"

	"github.com/jackc/pgx/v5"
)

func main() {
	log.SetFlags(0)
	ctx := context.Background()

	conn, err := pgx.Connect(ctx, "postgres://postgres:password@127.0.0.1:5432/vectorshop")
	if err != nil {
		log.Fatalf("connect: %v", err)
	}
	defer conn.Close(ctx)
	svc := service.NewRecommendationService(repository.NewProductRepository(conn))

	fmt.Println("--- 1. Store 6 products with hand-written vectors (electronics, clothing, books)")
	if err := svc.SeedData(ctx); err != nil {
		log.Fatalf("seed: %v", err)
	}

	fmt.Println("--- 2. The 2 nearest products for three query vectors")
	for _, q := range []struct {
		vector []float32
		want   string
	}{
		{[]float32{0.95, 0.05, 0.0}, "Smartphone"},
		{[]float32{0.05, 0.95, 0.0}, "Blue Jeans"},
		{[]float32{0.05, 0.05, 0.95}, "History of Rome"},
	} {
		found, index := search(ctx, svc, q.vector, 2, false)
		fmt.Printf("%v: %s (%.4f), %s (%.4f), index used: %v\n", q.vector,
			found[0].Name, found[0].Similarity, found[1].Name, found[1].Similarity, index)
		if found[0].Name != q.want {
			log.Fatalf("expected %s first", q.want)
		}
	}

	fmt.Println("--- 3. Add 20000 random vectors and search again")
	if err := svc.LoadGenerated(ctx, 20000); err != nil {
		log.Fatalf("generate: %v", err)
	}
	query := []float32{0.9, 0.2, 0.4}
	approx, approxIndex := search(ctx, svc, query, 10, false)
	exact, exactIndex := search(ctx, svc, query, 10, true)
	if !approxIndex || exactIndex {
		log.Fatalf("unexpected plans: index used %v and %v", approxIndex, exactIndex)
	}

	inExact := map[string]bool{}
	for _, p := range exact {
		inExact[p.Name] = true
	}
	same := 0
	for _, p := range approx {
		if inExact[p.Name] {
			same++
		}
	}
	fmt.Printf("HNSW index:   %d rows, nearest %s (%.6f)\n", len(approx), approx[0].Name, approx[0].Similarity)
	fmt.Printf("Without index: %d rows, nearest %s (%.6f)\n", len(exact), exact[0].Name, exact[0].Similarity)
	fmt.Printf("%d of the %d exact neighbors are also in the index result\n", same, len(exact))
	// The index is approximate, so a few misses are allowed.
	if same < 8 {
		log.Fatal("the index result differs too much from the exact result")
	}
}

func search(ctx context.Context, svc *service.RecommendationService, vector []float32, limit int, exact bool) ([]domain.Product, bool) {
	found, index, err := svc.FindSimilar(ctx, vector, limit, exact)
	if err != nil {
		log.Fatalf("search: %v", err)
	}
	if len(found) < 2 {
		log.Fatalf("search returned %d rows", len(found))
	}
	return found, index
}
