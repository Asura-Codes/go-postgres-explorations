package service

import (
	"context"
	"fmt"
	"time"

	"lab04/internal/domain"
)

type ManufacturingService struct {
	repo domain.ManufacturingRepository
}

func NewManufacturingService(repo domain.ManufacturingRepository) *ManufacturingService {
	return &ManufacturingService{repo: repo}
}

func (s *ManufacturingService) AddInventory(ctx context.Context, name string, stock int) (*domain.Component, error) {
	return s.repo.CreateComponent(ctx, name, stock)
}

func (s *ManufacturingService) ListInventory(ctx context.Context) ([]domain.Component, error) {
	return s.repo.ListComponent(ctx)
}

func (s *ManufacturingService) CreateProduct(ctx context.Context, name string) (*domain.Product, error) {
	return s.repo.CreateProduct(ctx, name)
}

// AssembleProduct consumes the components, logs them and marks the product ASSEMBLED,
// all in one transaction. A product can be assembled only once.
func (s *ManufacturingService) AssembleProduct(ctx context.Context, productID int, requirements []domain.AssemblyRequirement) error {
	return s.repo.WithTx(ctx, func(txRepo domain.ManufacturingRepository) error {
		// The lock makes a second worker for the same product wait here until the first one has committed.
		// Then it reads the new status.
		if err := txRepo.AcquireAdvisoryLock(ctx, productID); err != nil {
			return err
		}
		status, err := txRepo.ProductStatus(ctx, productID)
		if err != nil {
			return err
		}
		if status != "PENDING" {
			return fmt.Errorf("product %d is already %s", productID, status)
		}
		// Stands for the time the assembly takes.
		time.Sleep(200 * time.Millisecond)

		for _, req := range requirements {
			if err := txRepo.DecrementStock(ctx, req.ComponentID, req.Quantity); err != nil {
				return fmt.Errorf("consume component %d: %w", req.ComponentID, err)
			}
			if err := txRepo.LogAssembly(ctx, productID, req.ComponentID, req.Quantity); err != nil {
				return fmt.Errorf("log assembly: %w", err)
			}
		}

		return txRepo.UpdateProductStatus(ctx, productID, "ASSEMBLED")
	})
}
