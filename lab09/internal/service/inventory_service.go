package service

import (
	"context"
	"lab09/internal/domain"
	"lab09/internal/repository"

	"github.com/google/uuid"
)

type InventoryService struct {
	repo *repository.PostgresRepository
}

func NewInventoryService(repo *repository.PostgresRepository) *InventoryService {
	return &InventoryService{repo: repo}
}

func (s *InventoryService) CreateProduct(ctx context.Context, tenantID uuid.UUID, name, sku string, quantity, threshold, amount int) (*domain.Product, error) {
	product := &domain.Product{
		ID:               uuid.New(),
		TenantID:         tenantID,
		Name:             name,
		SKU:              sku,
		Quantity:         quantity,
		ReorderThreshold: threshold,
		ReorderAmount:    amount,
	}

	if err := s.repo.CreateProduct(ctx, product); err != nil {
		return nil, err
	}
	return product, nil
}

func (s *InventoryService) UpdateStock(ctx context.Context, tenantID uuid.UUID, productID uuid.UUID, quantity int) error {
	return s.repo.UpdateQuantity(ctx, tenantID, productID, quantity)
}

func (s *InventoryService) GetProduct(ctx context.Context, tenantID uuid.UUID, productID uuid.UUID) (*domain.Product, error) {
	return s.repo.GetProduct(ctx, tenantID, productID)
}

func (s *InventoryService) GetHistory(ctx context.Context, tenantID uuid.UUID, productID uuid.UUID) ([]domain.InventoryLog, error) {
	return s.repo.GetInventoryLogs(ctx, tenantID, productID)
}
