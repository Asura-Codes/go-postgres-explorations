package transport

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"

	"lab04/internal/domain"
	"lab04/internal/service"
)

type CLIHandler struct {
	svc *service.ManufacturingService
}

func NewCLIHandler(svc *service.ManufacturingService) *CLIHandler {
	return &CLIHandler{svc: svc}
}

const usage = `commands:
  inventory-add <name> <stock>
  inventory-list
  product-create <name>
  assemble <product_id> <comp_id>:<qty> ...
  assemble-race <product_id> <workers> <comp_id>:<qty> ...`

func (h *CLIHandler) Handle(args []string) error {
	if len(args) < 1 {
		return errors.New(usage)
	}

	// TENANT_ID stands for the tenant that a login would give.
	tenantID := os.Getenv("TENANT_ID")
	if tenantID == "" {
		tenantID = "00000000-0000-0000-0000-000000000001"
	}
	ctx := domain.WithTenant(context.Background(), tenantID)

	switch cmd := args[0]; {
	case cmd == "inventory-add" && len(args) == 3:
		stock, err := strconv.Atoi(args[2])
		if err != nil {
			return err
		}
		c, err := h.svc.AddInventory(ctx, args[1], stock)
		if err != nil {
			return err
		}
		fmt.Printf("Component added: ID=%d, Name=%s, Stock=%d\n", c.ID, c.Name, c.Stock)

	case cmd == "inventory-list":
		list, err := h.svc.ListInventory(ctx)
		if err != nil {
			return err
		}
		fmt.Printf("Inventory: %d components\n", len(list))
		for _, c := range list {
			fmt.Printf("- [%d] %s: %d\n", c.ID, c.Name, c.Stock)
		}

	case cmd == "product-create" && len(args) == 2:
		p, err := h.svc.CreateProduct(ctx, args[1])
		if err != nil {
			return err
		}
		fmt.Printf("Product created: ID=%d, Name=%s, Status=%s\n", p.ID, p.Name, p.Status)

	case cmd == "assemble" && len(args) >= 3:
		productID, err := strconv.Atoi(args[1])
		if err != nil {
			return err
		}
		reqs, err := parseRequirements(args[2:])
		if err != nil {
			return err
		}
		if err := h.svc.AssembleProduct(ctx, productID, reqs); err != nil {
			return fmt.Errorf("assembly failed: %w", err)
		}
		fmt.Printf("Product %d assembled\n", productID)

	case cmd == "assemble-race" && len(args) >= 4:
		productID, err := strconv.Atoi(args[1])
		if err != nil {
			return err
		}
		workers, err := strconv.Atoi(args[2])
		if err != nil {
			return err
		}
		reqs, err := parseRequirements(args[3:])
		if err != nil {
			return err
		}
		h.race(ctx, productID, workers, reqs)

	default:
		return errors.New(usage)
	}
	return nil
}

// race lets several workers assemble the same product at the same time.
func (h *CLIHandler) race(ctx context.Context, productID, workers int, reqs []domain.AssemblyRequirement) {
	results := make([]error, workers)
	var wg sync.WaitGroup
	for i := range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			results[i] = h.svc.AssembleProduct(ctx, productID, reqs)
		}()
	}
	wg.Wait()

	succeeded := 0
	for i, err := range results {
		if err != nil {
			fmt.Printf("Worker %d: rejected, %v\n", i+1, err)
			continue
		}
		succeeded++
		fmt.Printf("Worker %d: assembled\n", i+1)
	}
	fmt.Printf("Succeeded: %d of %d\n", succeeded, workers)
}

func parseRequirements(args []string) ([]domain.AssemblyRequirement, error) {
	var reqs []domain.AssemblyRequirement
	for _, arg := range args {
		id, qty, _ := strings.Cut(arg, ":")
		componentID, err1 := strconv.Atoi(id)
		quantity, err2 := strconv.Atoi(qty)
		if err1 != nil || err2 != nil {
			return nil, fmt.Errorf("invalid requirement: %s", arg)
		}
		reqs = append(reqs, domain.AssemblyRequirement{ComponentID: componentID, Quantity: quantity})
	}
	return reqs, nil
}
