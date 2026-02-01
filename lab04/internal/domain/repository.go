package domain

import (
	"context"
)

type ManufacturingRepository interface {
	// Transaction management
	WithTx(ctx context.Context, fn func(repo ManufacturingRepository) error) error

	// Locking
	AcquireAdvisoryLock(ctx context.Context, lockID int) error

	// Component methods
	CreateComponent(ctx context.Context, name string, stock int) (*Component, error)
	ListComponent(ctx context.Context) ([]Component, error)
	DecrementStock(ctx context.Context, componentID int, quantity int) error

	// Product methods
	CreateProduct(ctx context.Context, name string) (*Product, error)
	ProductStatus(ctx context.Context, id int) (string, error)
	UpdateProductStatus(ctx context.Context, id int, status string) error

	// Log methods
	LogAssembly(ctx context.Context, productID, componentID, quantity int) error
}
