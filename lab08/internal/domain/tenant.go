package domain

import (
	"context"
	"fmt"

	"github.com/google/uuid"
)

type tenantKey struct{}

// WithTenant stores the tenant of the current request in the context.
func WithTenant(ctx context.Context, id uuid.UUID) context.Context {
	return context.WithValue(ctx, tenantKey{}, id)
}

// TenantFrom returns the tenant that WithTenant stored.
func TenantFrom(ctx context.Context) (uuid.UUID, error) {
	id, ok := ctx.Value(tenantKey{}).(uuid.UUID)
	if !ok {
		return uuid.Nil, fmt.Errorf("no tenant in context")
	}
	return id, nil
}
