package repository

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"lab03/internal/domain"
)

type postgresLeaderboardRepository struct {
	db *pgxpool.Pool
}

func NewLeaderboardRepository(db *pgxpool.Pool) domain.LeaderboardRepository {
	return &postgresLeaderboardRepository{db: db}
}

func (r *postgresLeaderboardRepository) CreatePlayer(ctx context.Context, username, region string) (*domain.Player, error) {
	tenantID, err := domain.TenantID(ctx)
	if err != nil {
		return nil, err
	}

	player := &domain.Player{Username: username, Region: region, TenantID: tenantID}
	err = withTenant(ctx, r.db, func(tx pgx.Tx) error {
		query := `INSERT INTO players (tenant_id, username, region) VALUES ($1, $2, $3) RETURNING id, created_at`
		return tx.QueryRow(ctx, query, tenantID, username, region).Scan(&player.ID, &player.CreatedAt)
	})
	return player, err
}

func (r *postgresLeaderboardRepository) AddScore(ctx context.Context, playerID int, value int, gameMode string) error {
	tenantID, err := domain.TenantID(ctx)
	if err != nil {
		return err
	}

	return withTenant(ctx, r.db, func(tx pgx.Tx) error {
		query := `INSERT INTO scores (tenant_id, player_id, value, game_mode) VALUES ($1, $2, $3, $4)`
		_, err := tx.Exec(ctx, query, tenantID, playerID, value, gameMode)
		return err
	})
}

// RefreshLeaderboard computes the materialized view again.
func (r *postgresLeaderboardRepository) RefreshLeaderboard(ctx context.Context) error {
	_, err := r.db.Exec(ctx, "SELECT refresh_leaderboard_safe()")
	return err
}

// Listen calls ready after LISTEN and then notified for each notification, until ctx ends.
func (r *postgresLeaderboardRepository) Listen(ctx context.Context, channel string, ready, notified func()) error {
	conn, err := r.db.Acquire(ctx)
	if err != nil {
		return err
	}
	defer conn.Release()

	if _, err := conn.Exec(ctx, "LISTEN "+pgx.Identifier{channel}.Sanitize()); err != nil {
		return err
	}
	ready()

	for {
		if _, err := conn.Conn().WaitForNotification(ctx); err != nil {
			return err
		}
		notified()
	}
}

func (r *postgresLeaderboardRepository) GetGlobalLeaderboard(ctx context.Context, limit int) ([]domain.LeaderboardEntry, error) {
	return r.query(ctx, `
		SELECT rank, username, region, score
		FROM leaderboard
		ORDER BY rank, username
		LIMIT $1`, limit)
}

func (r *postgresLeaderboardRepository) GetRegionalLeaderboard(ctx context.Context, region string, limit int) ([]domain.LeaderboardEntry, error) {
	return r.query(ctx, `
		SELECT region_rank, username, region, score
		FROM leaderboard
		WHERE region = $1
		ORDER BY region_rank, username
		LIMIT $2`, region, limit)
}

func (r *postgresLeaderboardRepository) query(ctx context.Context, query string, args ...any) ([]domain.LeaderboardEntry, error) {
	var entries []domain.LeaderboardEntry
	err := withTenant(ctx, r.db, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, query, args...)
		if err != nil {
			return err
		}
		defer rows.Close()

		for rows.Next() {
			var e domain.LeaderboardEntry
			if err := rows.Scan(&e.Rank, &e.Username, &e.Region, &e.Score); err != nil {
				return err
			}
			entries = append(entries, e)
		}
		return rows.Err()
	})
	return entries, err
}
