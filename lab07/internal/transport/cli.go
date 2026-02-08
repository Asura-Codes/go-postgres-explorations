package transport

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strconv"

	"github.com/google/uuid"
	"lab07/internal/domain"
	"lab07/internal/service"
)

type CLIHandler struct {
	svc *service.CatalogService
}

func NewCLIHandler(svc *service.CatalogService) *CLIHandler {
	return &CLIHandler{svc: svc}
}

const usage = "usage: add <title> <year> <json> | search [title] | search-meta <json> | " +
	"explain-meta <json> | update-meta <id> <json>"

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

	switch command := args[0]; {
	case command == "add" && len(args) == 4:
		year, err := strconv.Atoi(args[2])
		if err != nil {
			return fmt.Errorf("invalid year: %w", err)
		}
		metadata, err := parseObject(args[3])
		if err != nil {
			return err
		}
		movie := &domain.Movie{Title: args[1], ReleaseYear: year, Metadata: metadata}
		if err := h.svc.AddMovie(ctx, movie); err != nil {
			return err
		}
		fmt.Printf("Added movie: %s (ID: %s)\n", movie.Title, movie.ID)

	case command == "search":
		params := domain.MovieQueryParams{}
		if len(args) > 1 {
			params.Title = args[1]
		}
		return h.search(ctx, params)

	case command == "search-meta" && len(args) == 2:
		return h.search(ctx, domain.MovieQueryParams{Metadata: args[1]})

	case command == "explain-meta" && len(args) == 2:
		plan, err := h.svc.ExplainSearch(ctx, domain.MovieQueryParams{Metadata: args[1]})
		if err != nil {
			return err
		}
		fmt.Print(plan)

	case command == "update-meta" && len(args) == 3:
		id, err := uuid.Parse(args[1])
		if err != nil {
			return fmt.Errorf("invalid ID: %w", err)
		}
		metadata, err := parseObject(args[2])
		if err != nil {
			return err
		}
		if err := h.svc.UpdateMetadata(ctx, id, metadata); err != nil {
			return err
		}
		fmt.Println("Metadata updated")

	default:
		return fmt.Errorf(usage)
	}
	return nil
}

func parseObject(input string) (map[string]interface{}, error) {
	var object map[string]interface{}
	if err := json.Unmarshal([]byte(input), &object); err != nil {
		return nil, fmt.Errorf("not a JSON object: %q: %w", input, err)
	}
	return object, nil
}

func (h *CLIHandler) search(ctx context.Context, params domain.MovieQueryParams) error {
	movies, err := h.svc.SearchMovies(ctx, params)
	if err != nil {
		return err
	}
	fmt.Printf("Movies found: %d\n", len(movies))
	for _, m := range movies {
		meta, err := json.Marshal(m.Metadata)
		if err != nil {
			return err
		}
		fmt.Printf("  %s (%d) %s\n", m.Title, m.ReleaseYear, meta)
	}
	return nil
}
