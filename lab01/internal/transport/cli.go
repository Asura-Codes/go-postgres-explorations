package transport

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"

	"lab01/internal/domain"
	"lab01/internal/service"
)

type CLIHandler struct {
	hrService *service.HRService
}

func NewCLIHandler(hrService *service.HRService) *CLIHandler {
	return &CLIHandler{hrService: hrService}
}

const usage = `commands:
  dept-create <name> <location>
  dept-list
  dept-delete <id>
  emp-hire <first> <last> <email> <dept_id> <salary>
  emp-list
  emp-fire <id>`

func (h *CLIHandler) Run(args []string) error {
	if len(args) < 1 {
		return errors.New(usage)
	}

	// TENANT_ID stands for the tenant that a login would give.
	tenantID := os.Getenv("TENANT_ID")
	if tenantID == "" {
		tenantID = "00000000-0000-0000-0000-000000000001"
	}
	ctx := domain.WithTenant(context.Background(), tenantID)

	switch command := args[0]; {
	case command == "dept-create" && len(args) == 3:
		dept := &domain.Department{Name: args[1], Location: args[2], TenantID: tenantID}
		if err := h.hrService.CreateDepartment(ctx, dept); err != nil {
			return err
		}
		fmt.Printf("Department created with ID: %d\n", dept.ID)

	case command == "dept-list":
		depts, err := h.hrService.ListDepartments(ctx)
		if err != nil {
			return err
		}
		fmt.Printf("Departments: %d\n", len(depts))
		for _, d := range depts {
			fmt.Printf("- [%d] %s (%s)\n", d.ID, d.Name, d.Location)
		}

	case command == "dept-delete" && len(args) == 2:
		id, err := strconv.Atoi(args[1])
		if err != nil {
			return err
		}
		if err := h.hrService.DeleteDepartment(ctx, id); err != nil {
			return err
		}
		fmt.Printf("Department %d deleted\n", id)

	case command == "emp-hire" && len(args) == 6:
		deptID, err := strconv.Atoi(args[4])
		if err != nil {
			return err
		}
		salary, err := strconv.ParseFloat(args[5], 64)
		if err != nil {
			return err
		}
		emp := &domain.Employee{
			FirstName:    args[1],
			LastName:     args[2],
			Email:        args[3],
			DepartmentID: &deptID,
			Salary:       salary,
			HireDate:     time.Now(),
			TenantID:     tenantID,
		}
		if err := h.hrService.HireEmployee(ctx, emp); err != nil {
			return err
		}
		fmt.Printf("Employee hired with ID: %d\n", emp.ID)

	case command == "emp-list":
		emps, err := h.hrService.ListEmployees(ctx)
		if err != nil {
			return err
		}
		fmt.Printf("Employees: %d\n", len(emps))
		for _, e := range emps {
			dept := "none"
			if e.DepartmentID != nil {
				dept = strconv.Itoa(*e.DepartmentID)
			}
			fmt.Printf("- [%d] %s %s, department %s, salary %.2f\n", e.ID, e.FirstName, e.LastName, dept, e.Salary)
		}

	case command == "emp-fire" && len(args) == 2:
		id, err := strconv.Atoi(args[1])
		if err != nil {
			return err
		}
		if err := h.hrService.FireEmployee(ctx, id); err != nil {
			return err
		}
		fmt.Printf("Employee %d fired\n", id)

	default:
		return errors.New(usage)
	}
	return nil
}
