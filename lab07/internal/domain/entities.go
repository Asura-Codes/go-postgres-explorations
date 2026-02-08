package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type Movie struct {
	ID          uuid.UUID              `json:"id"`
	TenantID    uuid.UUID              `json:"tenant_id"`
	Title       string                 `json:"title"`
	ReleaseYear int                    `json:"release_year"`
	Metadata    map[string]interface{} `json:"metadata"`
	CreatedAt   time.Time              `json:"created_at"`
	UpdatedAt   time.Time              `json:"updated_at"`
}

type MovieQueryParams struct {
	Title    string
	Metadata string // JSON string for containment search
}

type MovieRepository interface {
	Create(ctx context.Context, movie *Movie) error
	Search(ctx context.Context, params MovieQueryParams) ([]Movie, error)
	UpdateMetadata(ctx context.Context, id uuid.UUID, metadata map[string]interface{}) error
	Explain(ctx context.Context, params MovieQueryParams) (string, error)
}
