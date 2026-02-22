package service

import (
	"context"
	"fmt"
	"strings"

	"lab18/internal/domain"
	"lab18/internal/repository"

	"github.com/pgvector/pgvector-go"
)

type RecommendationService struct {
	repo *repository.ProductRepository
}

func NewRecommendationService(repo *repository.ProductRepository) *RecommendationService {
	return &RecommendationService{repo: repo}
}

func (s *RecommendationService) SeedData(ctx context.Context) error {
	products := []struct {
		name   string
		vector []float32 // electronics, clothing, books
	}{
		{"Smartphone", []float32{0.9, 0.1, 0.05}},
		{"Wireless Earbuds", []float32{0.85, 0.15, 0.1}},
		{"Blue Jeans", []float32{0.1, 0.9, 0.05}},
		{"Cotton T-Shirt", []float32{0.15, 0.85, 0.1}},
		{"History of Rome", []float32{0.05, 0.1, 0.9}},
		{"Sci-Fi Novel", []float32{0.1, 0.05, 0.85}},
	}
	for _, p := range products {
		if err := s.repo.Save(ctx, domain.Product{Name: p.name, Embedding: pgvector.NewVector(p.vector)}); err != nil {
			return fmt.Errorf("failed to save %s: %w", p.name, err)
		}
	}
	return s.repo.Analyze(ctx)
}

// LoadGenerated adds many random vectors, enough for the planner to use the index.
func (s *RecommendationService) LoadGenerated(ctx context.Context, count int) error {
	if err := s.repo.Generate(ctx, count); err != nil {
		return err
	}
	return s.repo.Analyze(ctx)
}

// FindSimilar returns the nearest products and tells if the HNSW index was used.
func (s *RecommendationService) FindSimilar(ctx context.Context, vector []float32, limit int, exact bool) ([]domain.Product, bool, error) {
	products, plan, err := s.repo.Search(ctx, pgvector.NewVector(vector), limit, exact)
	return products, strings.Contains(plan, "products_embedding_idx"), err
}
