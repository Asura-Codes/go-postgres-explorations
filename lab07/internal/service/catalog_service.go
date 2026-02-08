package service

import (
	"context"

	"github.com/google/uuid"
	"lab07/internal/domain"
)

type CatalogService struct {
	repo domain.MovieRepository
}

func NewCatalogService(repo domain.MovieRepository) *CatalogService {
	return &CatalogService{repo: repo}
}

func (s *CatalogService) AddMovie(ctx context.Context, movie *domain.Movie) error {
	return s.repo.Create(ctx, movie)
}

func (s *CatalogService) SearchMovies(ctx context.Context, params domain.MovieQueryParams) ([]domain.Movie, error) {
	return s.repo.Search(ctx, params)
}

func (s *CatalogService) UpdateMetadata(ctx context.Context, id uuid.UUID, metadata map[string]interface{}) error {
	return s.repo.UpdateMetadata(ctx, id, metadata)
}

func (s *CatalogService) ExplainSearch(ctx context.Context, params domain.MovieQueryParams) (string, error) {
	return s.repo.Explain(ctx, params)
}
