package domain

import "context"

type AssetRepository interface {
	Create(ctx context.Context, asset *Asset, tagIDs []int) error
	GetByID(ctx context.Context, id int) (*Asset, error)
	List(ctx context.Context) ([]Asset, error)
	Delete(ctx context.Context, id int) error
}

type CategoryRepository interface {
	Create(ctx context.Context, category *Category) error
	Tree(ctx context.Context) ([]CategoryNode, error)
}

type TagRepository interface {
	Create(ctx context.Context, tag *Tag) error
	List(ctx context.Context) ([]Tag, error)
}
