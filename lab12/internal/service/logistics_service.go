package service

import (
	"context"
	"lab12/internal/domain"
	"lab12/internal/repository"

	"github.com/google/uuid"
)

type LogisticsService struct {
	repo *repository.PostgresRepository
}

func NewLogisticsService(repo *repository.PostgresRepository) *LogisticsService {
	return &LogisticsService{repo: repo}
}

func (s *LogisticsService) CreateCourier(ctx context.Context, tenantID uuid.UUID, name string, lat, lon float64) (*domain.Courier, error) {
	c := &domain.Courier{
		ID:        uuid.New(),
		TenantID:  tenantID,
		Name:      name,
		Latitude:  lat,
		Longitude: lon,
		Status:    "active",
	}

	if err := s.repo.CreateCourier(ctx, c); err != nil {
		return nil, err
	}

	return c, nil
}

func (s *LogisticsService) FindNearby(ctx context.Context, tenantID uuid.UUID, lat, lon, radius float64) ([]domain.Courier, error) {
	return s.repo.FindNearbyCouriers(ctx, tenantID, lat, lon, radius)
}

func (s *LogisticsService) ExplainNearby(ctx context.Context, tenantID uuid.UUID, lat, lon, radius float64) ([]string, error) {
	return s.repo.ExplainNearby(ctx, tenantID, lat, lon, radius)
}
