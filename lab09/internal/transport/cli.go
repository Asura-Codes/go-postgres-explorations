package transport

import (
	"context"
	"flag"
	"fmt"
	"lab09/internal/service"
	"os"
	"time"

	"github.com/google/uuid"
)

func RunCLI(svc *service.InventoryService) {
	if len(os.Args) < 2 {
		fmt.Println("Usage: app <command> [args]")
		fmt.Println("Commands: create, update, get, history")
		os.Exit(1)
	}

	command := os.Args[1]
	// Remove command from Args so flag parsing works on remaining args
	os.Args = append(os.Args[:1], os.Args[2:]...)

	ctx := context.Background()

	// Parse Tenant ID
	var tenantIDStr string
	flag.StringVar(&tenantIDStr, "tenant", "", "Tenant ID (UUID)")

	// Create Flags
	var name, sku string
	var quantity, threshold, amount int
	var productIDStr string

	switch command {
	case "create":
		flag.StringVar(&name, "name", "", "Product Name")
		flag.StringVar(&sku, "sku", "", "Product SKU")
		flag.IntVar(&quantity, "qty", 0, "Initial Quantity")
		flag.IntVar(&threshold, "threshold", 10, "Reorder Threshold")
		flag.IntVar(&amount, "amount", 50, "Reorder Amount")
		flag.Parse()

		tenantID := resolveTenant(tenantIDStr)
		if name == "" || sku == "" {
			fmt.Println("Error: -name and -sku are required")
			os.Exit(1)
		}

		p, err := svc.CreateProduct(ctx, tenantID, name, sku, quantity, threshold, amount)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error creating product: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Product Created: %s (ID: %s)\n", p.Name, p.ID)

	case "update":
		flag.StringVar(&productIDStr, "id", "", "Product ID")
		flag.IntVar(&quantity, "qty", 0, "New Quantity")
		flag.Parse()

		tenantID := resolveTenant(tenantIDStr)
		if productIDStr == "" {
			fmt.Println("Error: -id is required")
			os.Exit(1)
		}

		productID, err := uuid.Parse(productIDStr)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Invalid Product ID: %v\n", err)
			os.Exit(1)
		}

		if err := svc.UpdateStock(ctx, tenantID, productID, quantity); err != nil {
			fmt.Fprintf(os.Stderr, "Error updating stock: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("Stock Updated")

	case "get":
		flag.StringVar(&productIDStr, "id", "", "Product ID")
		flag.Parse()

		tenantID := resolveTenant(tenantIDStr)
		if productIDStr == "" {
			fmt.Println("Error: -id is required")
			os.Exit(1)
		}

		productID, err := uuid.Parse(productIDStr)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Invalid Product ID: %v\n", err)
			os.Exit(1)
		}

		p, err := svc.GetProduct(ctx, tenantID, productID)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error getting product: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Product: %s, SKU: %s, Qty: %d, Threshold: %d\n", p.Name, p.SKU, p.Quantity, p.ReorderThreshold)

	case "history":
		flag.StringVar(&productIDStr, "id", "", "Product ID")
		flag.Parse()

		tenantID := resolveTenant(tenantIDStr)
		if productIDStr == "" {
			fmt.Println("Error: -id is required")
			os.Exit(1)
		}

		productID, err := uuid.Parse(productIDStr)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Invalid Product ID: %v\n", err)
			os.Exit(1)
		}

		logs, err := svc.GetHistory(ctx, tenantID, productID)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error getting history: %v\n", err)
			os.Exit(1)
		}

		for _, l := range logs {
			fmt.Printf("[%s] Change: %d, Reason: %s\n", l.CreatedAt.Format(time.RFC3339), l.ChangeAmount, l.Reason)
		}

	default:
		fmt.Println("Unknown command:", command)
		os.Exit(1)
	}
}

func resolveTenant(flagTenant string) uuid.UUID {
	if flagTenant != "" {
		id, err := uuid.Parse(flagTenant)
		if err == nil {
			return id
		}
	}
	envTenant := os.Getenv("TENANT_ID")
	if envTenant != "" {
		id, err := uuid.Parse(envTenant)
		if err == nil {
			return id
		}
	}
	fmt.Println("Error: Tenant ID required via -tenant flag or TENANT_ID env var")
	os.Exit(1)
	return uuid.Nil
}
