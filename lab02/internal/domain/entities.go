package domain

import (
	"errors"
	"time"
)

// ErrNotFound also covers rows of another tenant: row-level security hides them.
var ErrNotFound = errors.New("not found")

type Asset struct {
	ID         int
	TenantID   string
	Name       string
	URL        string
	CategoryID int
	CreatedAt  time.Time
	UpdatedAt  time.Time
	Category   Category
	Tags       []Tag
}

type Category struct {
	ID       int
	TenantID string
	Name     string
	ParentID *int
}

// CategoryNode is one line of the category tree.
type CategoryNode struct {
	ID     int
	Name   string
	Depth  int
	Assets int
}

type Tag struct {
	ID       int
	TenantID string
	Name     string
}

type AssetDTO struct {
	Name       string
	URL        string
	CategoryID int
	TagIDs     []int
}
