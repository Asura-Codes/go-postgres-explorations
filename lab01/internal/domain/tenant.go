package domain

import (
	"context"
	"errors"
)

type tenantKey struct{}

// WithTenant stores the tenant of the current request in the context.
func WithTenant(ctx context.Context, tenantID string) context.Context {
	return context.WithValue(ctx, tenantKey{}, tenantID)
}

// TenantID returns the tenant stored by WithTenant.
func TenantID(ctx context.Context) (string, error) {
	id, ok := ctx.Value(tenantKey{}).(string)
	if !ok {
		return "", errors.New("no tenant in context")
	}
	return id, nil
}
