package service

import (
	"context"
	"lab13/internal/domain"
	"lab13/internal/repository"
)

type TenantService struct {
	repo *repository.PostgresRepository
}

func NewTenantService(repo *repository.PostgresRepository) *TenantService {
	return &TenantService{repo: repo}
}

func (s *TenantService) OnboardTenant(ctx context.Context, name, password string) (*domain.Tenant, error) {
	return s.repo.CreateTenant(ctx, name, password)
}

func (s *TenantService) RecordTransaction(ctx context.Context, tenant, password, target string, amount float64, desc string) (*domain.Transaction, error) {
	return s.repo.CreateTransaction(ctx, tenant, password, target, amount, desc)
}

func (s *TenantService) ListTransactions(ctx context.Context, tenant, password, target string) ([]domain.Transaction, error) {
	return s.repo.ListTransactions(ctx, tenant, password, target)
}
