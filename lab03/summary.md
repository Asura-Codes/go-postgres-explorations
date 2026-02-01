# Lab 03: Leaderboard with a materialized view and LISTEN/NOTIFY

Players and scores are written to tables, and the leaderboard is read from a materialized view.
A watcher process refreshes the view when the database sends a notification about a new score.

## Key points

- The window function `DENSE_RANK()` computes the global and the regional rank inside each tenant.
- A materialized view has no row-level security; the program may read only a view that filters by tenant.
- A trigger sends the notification when the transaction commits, and `LISTEN` receives it.

## Output

```text
Score 3000 submitted for player 1
Global leaderboard: 0 players
Score 5000 submitted for player 1
Global leaderboard: 2 players
1. ProGamer (EU) - 5000
ERROR:  permission denied for materialized view global_leaderboard_mv
Listening for new scores
Score changed: leaderboard refreshed
```

## Notes

A notification is lost when no watcher listens; the next one brings the view up to date. Every refresh computes the
whole view for all tenants, which gets slow with many scores. A refresh locks the view, so readers wait for it.
