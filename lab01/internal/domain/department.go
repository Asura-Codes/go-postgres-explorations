package domain

import (
	"context"
	"errors"
	"time"
)

// ErrNotFound also covers rows of another tenant: row-level security hides them.
var ErrNotFound = errors.New("not found")

type Department struct {
	ID        int
	TenantID  string
	Name      string
	Location  string
	CreatedAt time.Time
}

type DepartmentRepository interface {
	Create(ctx context.Context, department *Department) error
	GetAll(ctx context.Context) ([]Department, error)
	Delete(ctx context.Context, id int) error
}
