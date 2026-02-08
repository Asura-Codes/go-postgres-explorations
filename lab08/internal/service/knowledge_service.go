package service

import (
	"context"

	"github.com/google/uuid"
	"lab08/internal/domain"
)

type KnowledgeService struct {
	repo domain.DocumentRepository
}

func NewKnowledgeService(repo domain.DocumentRepository) *KnowledgeService {
	return &KnowledgeService{repo: repo}
}

func (s *KnowledgeService) AddDocument(ctx context.Context, doc *domain.Document) error {
	if doc.Language == "" {
		doc.Language = "english"
	}
	return s.repo.Create(ctx, doc)
}

func (s *KnowledgeService) Search(ctx context.Context, query string, language string) ([]domain.SearchResult, error) {
	if language == "" {
		language = "english"
	}
	return s.repo.Search(ctx, query, language)
}

func (s *KnowledgeService) FuzzySearchTitle(ctx context.Context, titleQuery string) ([]domain.Document, error) {
	return s.repo.FuzzySearch(ctx, titleQuery)
}

func (s *KnowledgeService) GetDocument(ctx context.Context, id uuid.UUID) (*domain.Document, error) {
	return s.repo.GetByID(ctx, id)
}
