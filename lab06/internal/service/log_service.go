package service

import (
	"context"
	"fmt"
	"math/rand"
	"time"

	"lab06/internal/domain"
)

type LogService struct {
	repo domain.LogRepository
}

func NewLogService(repo domain.LogRepository) *LogService {
	return &LogService{repo: repo}
}

func (s *LogService) QueryLogs(ctx context.Context, params domain.QueryParams) ([]domain.LogEntry, error) {
	return s.repo.Query(ctx, params)
}

func (s *LogService) ExplainQuery(ctx context.Context, params domain.QueryParams) (string, error) {
	return s.repo.Explain(ctx, params)
}

func (s *LogService) GetStats(ctx context.Context) (map[string]int64, error) {
	return s.repo.GetStats(ctx)
}

// GenerateDummyLogs writes count entries, one every 3 seconds, the last one now.
// The times only grow, so the table is stored in time order.
func (s *LogService) GenerateDummyLogs(ctx context.Context, count int) error {
	levels := []string{"INFO", "WARN", "ERROR", "DEBUG"}
	services := []string{"auth-service", "payment-service", "inventory-service", "gateway", "worker-1"}
	const step = 3 * time.Second
	const batchSize = 1000
	start := time.Now().Add(-time.Duration(count) * step)

	for i := 0; i < count; i += batchSize {
		entries := make([]domain.LogEntry, min(batchSize, count-i))
		for j := range entries {
			svc := services[rand.Intn(len(services))]
			entries[j] = domain.LogEntry{
				Timestamp:   start.Add(time.Duration(i+j+1) * step),
				Level:       levels[rand.Intn(len(levels))],
				ServiceName: svc,
				Message:     fmt.Sprintf("Something happened in %s: %d", svc, rand.Intn(1000)),
				Metadata: map[string]interface{}{
					"request_id": fmt.Sprintf("req-%d", rand.Intn(1000000)),
					"user_id":    rand.Intn(10000),
					"status":     200 + 100*rand.Intn(4),
				},
			}
		}
		if err := s.repo.Ingest(ctx, entries); err != nil {
			return err
		}
	}
	return nil
}
