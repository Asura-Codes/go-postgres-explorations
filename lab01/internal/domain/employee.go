package domain

import (
	"context"
	"time"
)

type Employee struct {
	ID           int
	TenantID     string
	FirstName    string
	LastName     string
	Email        string
	DepartmentID *int
	Salary       float64
	HireDate     time.Time
	CreatedAt    time.Time
}

type EmployeeRepository interface {
	Create(ctx context.Context, employee *Employee) error
	GetAll(ctx context.Context) ([]Employee, error)
	Delete(ctx context.Context, id int) error
}
