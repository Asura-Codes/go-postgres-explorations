package service

import (
	"context"

	"lab01/internal/domain"
)

type HRService struct {
	employeeRepo   domain.EmployeeRepository
	departmentRepo domain.DepartmentRepository
}

func NewHRService(eRepo domain.EmployeeRepository, dRepo domain.DepartmentRepository) *HRService {
	return &HRService{
		employeeRepo:   eRepo,
		departmentRepo: dRepo,
	}
}

// Department methods
func (s *HRService) CreateDepartment(ctx context.Context, d *domain.Department) error {
	return s.departmentRepo.Create(ctx, d)
}

func (s *HRService) ListDepartments(ctx context.Context) ([]domain.Department, error) {
	return s.departmentRepo.GetAll(ctx)
}

func (s *HRService) DeleteDepartment(ctx context.Context, id int) error {
	return s.departmentRepo.Delete(ctx, id)
}

// Employee methods
func (s *HRService) HireEmployee(ctx context.Context, e *domain.Employee) error {
	return s.employeeRepo.Create(ctx, e)
}

func (s *HRService) ListEmployees(ctx context.Context) ([]domain.Employee, error) {
	return s.employeeRepo.GetAll(ctx)
}

func (s *HRService) FireEmployee(ctx context.Context, id int) error {
	return s.employeeRepo.Delete(ctx, id)
}
