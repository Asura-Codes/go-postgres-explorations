package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type Document struct {
	ID        uuid.UUID `json:"id"`
	TenantID  uuid.UUID `json:"tenant_id"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	Language  string    `json:"language"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Rank      float64   `json:"rank,omitempty"` // For search results
}

type SearchResult struct {
	Document
	Headline string `json:"headline"` // Fragment showing search context
}

type DocumentRepository interface {
	Create(ctx context.Context, doc *Document) error
	Search(ctx context.Context, query string, language string) ([]SearchResult, error)
	FuzzySearch(ctx context.Context, titleQuery string) ([]Document, error)
	GetByID(ctx context.Context, id uuid.UUID) (*Document, error)
}
