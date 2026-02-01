package service

import (
	"context"
	"fmt"

	"lab03/internal/domain"
)

type LeaderboardService struct {
	repo domain.LeaderboardRepository
}

func NewLeaderboardService(repo domain.LeaderboardRepository) *LeaderboardService {
	return &LeaderboardService{repo: repo}
}

func (s *LeaderboardService) CreatePlayer(ctx context.Context, username, region string) (*domain.Player, error) {
	return s.repo.CreatePlayer(ctx, username, region)
}

func (s *LeaderboardService) SubmitScore(ctx context.Context, playerID int, score int, gameMode string) error {
	return s.repo.AddScore(ctx, playerID, score, gameMode)
}

func (s *LeaderboardService) GetGlobalTop(ctx context.Context, limit int) ([]domain.LeaderboardEntry, error) {
	return s.repo.GetGlobalLeaderboard(ctx, limit)
}

func (s *LeaderboardService) GetRegionalTop(ctx context.Context, region string, limit int) ([]domain.LeaderboardEntry, error) {
	return s.repo.GetRegionalLeaderboard(ctx, region, limit)
}

// Watch refreshes the leaderboard after each score notification, until ctx ends.
func (s *LeaderboardService) Watch(ctx context.Context) error {
	ready := func() { fmt.Println("Listening for new scores") }
	err := s.repo.Listen(ctx, "score_update", ready, func() {
		// Every notification starts one refresh.
		if err := s.repo.RefreshLeaderboard(ctx); err != nil {
			fmt.Printf("Refresh failed: %v\n", err)
			return
		}
		fmt.Println("Score changed: leaderboard refreshed")
	})
	if ctx.Err() != nil {
		return nil
	}
	return err
}
