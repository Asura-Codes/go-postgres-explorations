package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type LogEntry struct {
	ID          int                    `json:"id"`
	TenantID    uuid.UUID              `json:"tenant_id"`
	Timestamp   time.Time              `json:"timestamp"`
	Level       string                 `json:"level"`
	ServiceName string                 `json:"service_name"`
	Message     string                 `json:"message"`
	Metadata    map[string]interface{} `json:"metadata"`
}

type QueryParams struct {
	ServiceName string
	From        *time.Time
	Search      string // Search in metadata
}

type LogRepository interface {
	Ingest(ctx context.Context, entries []LogEntry) error
	Query(ctx context.Context, params QueryParams) ([]LogEntry, error)
	Explain(ctx context.Context, params QueryParams) (string, error)
	GetStats(ctx context.Context) (map[string]int64, error)
}
