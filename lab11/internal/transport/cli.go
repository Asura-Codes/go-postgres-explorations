package transport

import (
	"context"
	"flag"
	"fmt"
	"lab11/internal/domain"
	"lab11/internal/service"
	"os"

	"github.com/google/uuid"
)

func RunCLI(svc *service.OutboxService) {
	if len(os.Args) < 2 {
		fmt.Println("Usage: app <command> [args]")
		fmt.Println("Commands: publish, process")
		os.Exit(1)
	}

	command := os.Args[1]
	os.Args = append(os.Args[:1], os.Args[2:]...)

	ctx := context.Background()

	var tenantIDStr string
	flag.StringVar(&tenantIDStr, "tenant", "", "Tenant ID (UUID)")

	switch command {
	case "publish":
		var title, body string
		flag.StringVar(&title, "title", "", "Content Title")
		flag.StringVar(&body, "body", "", "Content Body")
		flag.Parse()

		tenantID := resolveTenant(tenantIDStr)
		if title == "" {
			fmt.Println("Error: -title is required")
			os.Exit(1)
		}

		c, err := svc.PublishContent(ctx, tenantID, title, body)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error publishing content: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("published \"%s\" (content %s)\n", c.Title, c.ID)

	case "process":
		var crash bool
		flag.BoolVar(&crash, "crash", false, "Stop after sending, before confirming")
		flag.Parse()

		tenantID := resolveTenant(tenantIDStr)

		// send stands for a call to a message broker.
		send := func(e domain.OutboxEvent) error {
			fmt.Printf("sent %s \"%v\" (event %s)\n", e.EventType, e.Payload["title"], e.ID)
			if crash {
				fmt.Println("processor stops before it confirms")
				os.Exit(3)
			}
			return nil
		}
		count, err := svc.ProcessOutbox(ctx, tenantID, send)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error processing outbox: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("confirmed events: %d\n", count)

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
