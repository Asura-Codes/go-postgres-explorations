package transport

import (
	"context"
	"flag"
	"fmt"
	"lab12/internal/service"
	"os"

	"github.com/google/uuid"
)

func RunCLI(svc *service.LogisticsService) {
	if len(os.Args) < 2 {
		fmt.Println("Usage: app <command> [args]")
		fmt.Println("Commands: register, find")
		os.Exit(1)
	}

	command := os.Args[1]
	os.Args = append(os.Args[:1], os.Args[2:]...)

	ctx := context.Background()

	var tenantIDStr string
	flag.StringVar(&tenantIDStr, "tenant", "", "Tenant ID (UUID)")

	switch command {
	case "register":
		var name string
		var lat, lon float64
		flag.StringVar(&name, "name", "", "Courier Name")
		flag.Float64Var(&lat, "lat", 0, "Latitude")
		flag.Float64Var(&lon, "lon", 0, "Longitude")
		flag.Parse()

		tenantID := resolveTenant(tenantIDStr)
		if name == "" {
			fmt.Println("Error: -name is required")
			os.Exit(1)
		}

		c, err := svc.CreateCourier(ctx, tenantID, name, lat, lon)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error registering courier: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("registered %s at [%f, %f]\n", c.Name, c.Latitude, c.Longitude)

	case "find":
		var lat, lon, radius float64
		var explain bool
		flag.Float64Var(&lat, "lat", 0, "Latitude")
		flag.Float64Var(&lon, "lon", 0, "Longitude")
		flag.Float64Var(&radius, "radius", 1000, "Radius in metres")
		flag.BoolVar(&explain, "explain", false, "Print the query plan instead of the couriers")
		flag.Parse()

		tenantID := resolveTenant(tenantIDStr)

		if explain {
			plan, err := svc.ExplainNearby(ctx, tenantID, lat, lon, radius)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error explaining the search: %v\n", err)
				os.Exit(1)
			}
			for _, line := range plan {
				fmt.Println(line)
			}
			return
		}

		couriers, err := svc.FindNearby(ctx, tenantID, lat, lon, radius)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error finding couriers: %v\n", err)
			os.Exit(1)
		}

		fmt.Printf("Found %d couriers within %.0f m:\n", len(couriers), radius)
		for _, c := range couriers {
			fmt.Printf("- %s: %.0f m away\n", c.Name, c.Distance)
		}

	default:
		fmt.Println("Unknown command:", command)
		os.Exit(1)
	}
}

func resolveTenant(flagTenant string) uuid.UUID {
	id, err := uuid.Parse(flagTenant)
	if err != nil {
		fmt.Println("Error: -tenant must be a UUID")
		os.Exit(1)
	}
	return id
}
