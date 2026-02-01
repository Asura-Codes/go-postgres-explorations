package transport

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strconv"

	"lab03/internal/domain"
	"lab03/internal/service"
)

type CLIHandler struct {
	svc *service.LeaderboardService
}

func NewCLIHandler(svc *service.LeaderboardService) *CLIHandler {
	return &CLIHandler{svc: svc}
}

const usage = `commands:
  player-create <username> <region>
  score-submit <player_id> <score> <game_mode>
  leaderboard-global
  leaderboard-regional <region>
  watch`

func (h *CLIHandler) Handle(args []string) error {
	if len(args) < 1 {
		return errors.New(usage)
	}

	// TENANT_ID stands for the tenant that a login would give.
	tenantID := os.Getenv("TENANT_ID")
	if tenantID == "" {
		tenantID = "00000000-0000-0000-0000-000000000001"
	}
	ctx := domain.WithTenant(context.Background(), tenantID)

	switch cmd := args[0]; {
	case cmd == "player-create" && len(args) == 3:
		p, err := h.svc.CreatePlayer(ctx, args[1], args[2])
		if err != nil {
			return err
		}
		fmt.Printf("Player created: ID=%d, Username=%s, Region=%s\n", p.ID, p.Username, p.Region)

	case cmd == "score-submit" && len(args) == 4:
		id, err := strconv.Atoi(args[1])
		if err != nil {
			return err
		}
		score, err := strconv.Atoi(args[2])
		if err != nil {
			return err
		}
		if err := h.svc.SubmitScore(ctx, id, score, args[3]); err != nil {
			return err
		}
		fmt.Printf("Score %d submitted for player %d\n", score, id)

	case cmd == "leaderboard-global":
		entries, err := h.svc.GetGlobalTop(ctx, 10)
		if err != nil {
			return err
		}
		printEntries("Global", entries)

	case cmd == "leaderboard-regional" && len(args) == 2:
		entries, err := h.svc.GetRegionalTop(ctx, args[1], 10)
		if err != nil {
			return err
		}
		printEntries(args[1], entries)

	default:
		return errors.New(usage)
	}
	return nil
}

func printEntries(title string, entries []domain.LeaderboardEntry) {
	fmt.Printf("%s leaderboard: %d players\n", title, len(entries))
	for _, e := range entries {
		fmt.Printf("%d. %s (%s) - %d\n", e.Rank, e.Username, e.Region, e.Score)
	}
}
