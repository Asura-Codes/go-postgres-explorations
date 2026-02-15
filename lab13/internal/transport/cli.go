package transport

import (
	"context"
	"flag"
	"fmt"
	"lab13/internal/service"
	"os"
)

func RunCLI(svc *service.TenantService) {
	if len(os.Args) < 2 {
		fmt.Println("Usage: app <command> [args]")
		fmt.Println("Commands: onboard, transact, list")
		os.Exit(1)
	}

	command := os.Args[1]
	os.Args = append(os.Args[:1], os.Args[2:]...)

	ctx := context.Background()

	var name, password, target, desc string
	var amount float64
	flag.StringVar(&name, "tenant", "", "Tenant name")
	flag.StringVar(&password, "password", "", "Password of the tenant's database role")
	flag.StringVar(&target, "target", "", "Tenant whose table is used (default: the tenant itself)")
	flag.Float64Var(&amount, "amount", 0, "Transaction amount")
	flag.StringVar(&desc, "desc", "", "Description")
	flag.Parse()

	if name == "" || password == "" {
		fail("-tenant and -password are required")
	}
	if target == "" {
		target = name
	}

	switch command {
	case "onboard":
		t, err := svc.OnboardTenant(ctx, name, password)
		if err != nil {
			fail(err)
		}
		fmt.Printf("onboarded %q: schema and role %q\n", t.Name, t.SchemaName)

	case "transact":
		t, err := svc.RecordTransaction(ctx, name, password, target, amount, desc)
		if err != nil {
			fail(err)
		}
		fmt.Printf("%q recorded %.2f (%s)\n", name, t.Amount, t.Description)

	case "list":
		list, err := svc.ListTransactions(ctx, name, password, target)
		if err != nil {
			fail(err)
		}
		for _, t := range list {
			fmt.Printf("%q reads: %.2f (%s)\n", name, t.Amount, t.Description)
		}

	default:
		fail("unknown command: " + command)
	}
}

func fail(problem any) {
	fmt.Fprintln(os.Stderr, "Error:", problem)
	os.Exit(1)
}
