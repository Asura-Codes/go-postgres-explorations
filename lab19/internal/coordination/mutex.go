package coordination

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// DistributedMutex uses PostgreSQL Advisory Locks to ensure exclusive access.
type DistributedMutex struct {
	conn *pgx.Conn
	key  int64
}

func NewDistributedMutex(conn *pgx.Conn, key int64) *DistributedMutex {
	return &DistributedMutex{conn: conn, key: key}
}

// TryLock attempts to acquire the advisory lock.
// Returns true if acquired, false if already held by another session.
func (m *DistributedMutex) TryLock(ctx context.Context) (bool, error) {
	var acquired bool
	// pg_try_advisory_lock does not wait: it returns false if another session holds the lock.
	err := m.conn.QueryRow(ctx, "SELECT pg_try_advisory_lock($1)", m.key).Scan(&acquired)
	if err != nil {
		return false, fmt.Errorf("failed to execute try_lock: %w", err)
	}
	return acquired, nil
}

// Unlock releases the advisory lock. PostgreSQL also releases it when the
// session ends, for example when the program is stopped by force.
func (m *DistributedMutex) Unlock(ctx context.Context) error {
	var released bool
	err := m.conn.QueryRow(ctx, "SELECT pg_advisory_unlock($1)", m.key).Scan(&released)
	if err != nil {
		return fmt.Errorf("failed to execute unlock: %w", err)
	}
	if !released {
		return fmt.Errorf("lock was not held by this session")
	}
	return nil
}
