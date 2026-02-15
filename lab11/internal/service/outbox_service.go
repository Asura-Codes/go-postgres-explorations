package service

import (
	"context"
	"lab11/internal/domain"
	"lab11/internal/repository"
	"time"

	"github.com/google/uuid"
)

type OutboxService struct {
	repo *repository.PostgresRepository
}

func NewOutboxService(repo *repository.PostgresRepository) *OutboxService {
	return &OutboxService{repo: repo}
}

func (s *OutboxService) PublishContent(ctx context.Context, tenantID uuid.UUID, title, body string) (*domain.ContentItem, error) {
	contentID := uuid.New()
	content := &domain.ContentItem{
		ID:       contentID,
		TenantID: tenantID,
		Title:    title,
		Body:     body,
		Status:   "uploaded",
	}

	event := &domain.OutboxEvent{
		ID:            uuid.New(),
		TenantID:      tenantID,
		AggregateType: "content_item",
		AggregateID:   contentID,
		EventType:     "ContentUploaded",
		Status:        "pending",
		Payload: map[string]interface{}{
			"id":    contentID,
			"title": title,
			"ts":    time.Now().Unix(),
		},
	}

	if err := s.repo.CreateContentWithEvent(ctx, content, event); err != nil {
		return nil, err
	}

	return content, nil
}

// ProcessOutbox sends the pending events one by one and returns how many were confirmed.
func (s *OutboxService) ProcessOutbox(ctx context.Context, tenantID uuid.UUID, send func(domain.OutboxEvent) error) (int, error) {
	count := 0
	for {
		found, err := s.repo.ProcessNextEvent(ctx, tenantID, send)
		if err != nil || !found {
			return count, err
		}
		count++
	}
}
