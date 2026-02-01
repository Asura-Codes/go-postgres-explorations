package domain

import (
	"context"
	"time"
)

type Player struct {
	ID        int
	TenantID  string
	Username  string
	Region    string
	CreatedAt time.Time
}

type LeaderboardEntry struct {
	Rank     int
	Username string
	Region   string
	Score    int
}

type LeaderboardRepository interface {
	AddScore(ctx context.Context, playerID int, score int, gameMode string) error
	GetGlobalLeaderboard(ctx context.Context, limit int) ([]LeaderboardEntry, error)
	GetRegionalLeaderboard(ctx context.Context, region string, limit int) ([]LeaderboardEntry, error)
	CreatePlayer(ctx context.Context, username, region string) (*Player, error)
	RefreshLeaderboard(ctx context.Context) error
	Listen(ctx context.Context, channel string, ready, notified func()) error
}
