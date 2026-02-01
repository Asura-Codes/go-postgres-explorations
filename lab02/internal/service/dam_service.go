package service

import (
	"context"

	"lab02/internal/domain"
)

type DAMService struct {
	repo *PostgresRepositoryWrapper
}

type PostgresRepositoryWrapper struct {
	AssetRepo    domain.AssetRepository
	CategoryRepo domain.CategoryRepository
	TagRepo      domain.TagRepository
}

func NewDAMService(repo *PostgresRepositoryWrapper) *DAMService {
	return &DAMService{repo: repo}
}

func (s *DAMService) CreateCategory(ctx context.Context, name string, parentID *int) (*domain.Category, error) {
	tenantID, err := domain.TenantID(ctx)
	if err != nil {
		return nil, err
	}
	cat := &domain.Category{Name: name, TenantID: tenantID, ParentID: parentID}
	return cat, s.repo.CategoryRepo.Create(ctx, cat)
}

func (s *DAMService) CategoryTree(ctx context.Context) ([]domain.CategoryNode, error) {
	return s.repo.CategoryRepo.Tree(ctx)
}

func (s *DAMService) CreateTag(ctx context.Context, name string) (*domain.Tag, error) {
	tenantID, err := domain.TenantID(ctx)
	if err != nil {
		return nil, err
	}
	tag := &domain.Tag{Name: name, TenantID: tenantID}
	return tag, s.repo.TagRepo.Create(ctx, tag)
}

func (s *DAMService) ListTags(ctx context.Context) ([]domain.Tag, error) {
	return s.repo.TagRepo.List(ctx)
}

func (s *DAMService) CreateAsset(ctx context.Context, dto domain.AssetDTO) (*domain.Asset, error) {
	tenantID, err := domain.TenantID(ctx)
	if err != nil {
		return nil, err
	}
	asset := &domain.Asset{TenantID: tenantID, Name: dto.Name, URL: dto.URL, CategoryID: dto.CategoryID}
	if err := s.repo.AssetRepo.Create(ctx, asset, dto.TagIDs); err != nil {
		return nil, err
	}
	// Read the asset again, with category and tags.
	return s.repo.AssetRepo.GetByID(ctx, asset.ID)
}

func (s *DAMService) ListAssets(ctx context.Context) ([]domain.Asset, error) {
	return s.repo.AssetRepo.List(ctx)
}

func (s *DAMService) GetAsset(ctx context.Context, id int) (*domain.Asset, error) {
	return s.repo.AssetRepo.GetByID(ctx, id)
}

func (s *DAMService) DeleteAsset(ctx context.Context, id int) error {
	return s.repo.AssetRepo.Delete(ctx, id)
}
