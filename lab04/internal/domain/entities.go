package domain

import "time"

type Component struct {
	ID        int
	TenantID  string
	Name      string
	Stock     int
	CreatedAt time.Time
}

type Product struct {
	ID        int
	TenantID  string
	Name      string
	Status    string // PENDING, ASSEMBLED
	CreatedAt time.Time
}

type AssemblyRequirement struct {
	ComponentID int
	Quantity    int
}
