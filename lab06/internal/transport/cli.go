package transport

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/google/uuid"
	"lab06/internal/domain"
	"lab06/internal/service"
)

type CLIHandler struct {
	svc *service.LogService
}

func NewCLIHandler(svc *service.LogService) *CLIHandler {
	return &CLIHandler{svc: svc}
}

const usage = "usage: ingest <count> | query [service] | search-meta <json> | explain-last <minutes> | stats"

func (h *CLIHandler) Run(ctx context.Context, args []string) error {
	if len(args) < 1 {
		return fmt.Errorf(usage)
	}

	tenant := os.Getenv("TENANT_ID")
	if tenant == "" {
		tenant = "00000000-0000-0000-0000-000000000001"
	}
	tenantID, err := uuid.Parse(tenant)
	if err != nil {
		return fmt.Errorf("invalid TENANT_ID: %w", err)
	}
	ctx = domain.WithTenant(ctx, tenantID)

	command, arg := args[0], ""
	if len(args) > 1 {
		arg = args[1]
	}

	switch command {
	case "ingest":
		count, err := strconv.Atoi(arg)
		if err != nil {
			return fmt.Errorf(usage)
		}
		start := time.Now()
		if err := h.svc.GenerateDummyLogs(ctx, count); err != nil {
			return err
		}
		fmt.Printf("Ingested %d logs in %v\n", count, time.Since(start).Round(time.Millisecond))

	case "query":
		return h.query(ctx, domain.QueryParams{ServiceName: arg})

	case "search-meta":
		if !json.Valid([]byte(arg)) {
			return fmt.Errorf("not valid JSON: %q", arg)
		}
		return h.query(ctx, domain.QueryParams{Search: arg})

	case "explain-last":
		minutes, err := strconv.Atoi(arg)
		if err != nil {
			return fmt.Errorf(usage)
		}
		from := time.Now().Add(-time.Duration(minutes) * time.Minute)
		plan, err := h.svc.ExplainQuery(ctx, domain.QueryParams{From: &from})
		if err != nil {
			return err
		}
		fmt.Print(plan)

	case "stats":
		stats, err := h.svc.GetStats(ctx)
		if err != nil {
			return err
		}
		fmt.Printf("Total logs: %d\n", stats["total_count"])
		fmt.Printf("Table size with indexes: %.2f MB\n", float64(stats["total_size"])/(1024*1024))

	default:
		return fmt.Errorf(usage)
	}
	return nil
}

// query prints the number of rows found (at most 100) and the newest three.
func (h *CLIHandler) query(ctx context.Context, params domain.QueryParams) error {
	entries, err := h.svc.QueryLogs(ctx, params)
	if err != nil {
		return err
	}
	fmt.Printf("Rows: %d\n", len(entries))
	for _, e := range entries[:min(3, len(entries))] {
		fmt.Printf("%s | %-5s | %-17s | %s\n",
			e.Timestamp.Format("2006-01-02 15:04:05"), e.Level, e.ServiceName, e.Message)
	}
	return nil
}
