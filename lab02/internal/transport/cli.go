package transport

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"lab02/internal/domain"
	"lab02/internal/service"
)

type CLIHandler struct {
	svc *service.DAMService
}

func NewCLIHandler(svc *service.DAMService) *CLIHandler {
	return &CLIHandler{svc: svc}
}

const usage = `commands:
  cat-create <name> [parent_id]
  cat-tree
  tag-create <name>
  tag-list
  asset-create <name> <url> <category_id> [tag_ids...]
  asset-list
  asset-get <id>
  asset-delete <id>`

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
	case cmd == "cat-create" && (len(args) == 2 || len(args) == 3):
		var parentID *int
		if len(args) == 3 {
			id, err := strconv.Atoi(args[2])
			if err != nil {
				return err
			}
			parentID = &id
		}
		cat, err := h.svc.CreateCategory(ctx, args[1], parentID)
		if err != nil {
			return err
		}
		fmt.Printf("Category created: ID=%d, Name=%s\n", cat.ID, cat.Name)

	case cmd == "cat-tree":
		nodes, err := h.svc.CategoryTree(ctx)
		if err != nil {
			return err
		}
		fmt.Printf("Categories: %d\n", len(nodes))
		for _, n := range nodes {
			fmt.Printf("%s- [%d] %s (assets: %d)\n", strings.Repeat("  ", n.Depth), n.ID, n.Name, n.Assets)
		}

	case cmd == "tag-create" && len(args) == 2:
		tag, err := h.svc.CreateTag(ctx, args[1])
		if err != nil {
			return err
		}
		fmt.Printf("Tag created: ID=%d, Name=%s\n", tag.ID, tag.Name)

	case cmd == "tag-list":
		tags, err := h.svc.ListTags(ctx)
		if err != nil {
			return err
		}
		fmt.Printf("Tags: %d\n", len(tags))
		for _, t := range tags {
			fmt.Printf("- [%d] %s\n", t.ID, t.Name)
		}

	case cmd == "asset-create" && len(args) >= 4:
		var ids []int
		for _, arg := range args[3:] {
			id, err := strconv.Atoi(arg)
			if err != nil {
				return err
			}
			ids = append(ids, id)
		}
		asset, err := h.svc.CreateAsset(ctx, domain.AssetDTO{Name: args[1], URL: args[2], CategoryID: ids[0], TagIDs: ids[1:]})
		if err != nil {
			return err
		}
		fmt.Printf("Asset created: ID=%d, Name=%s\n", asset.ID, asset.Name)

	case cmd == "asset-list":
		assets, err := h.svc.ListAssets(ctx)
		if err != nil {
			return err
		}
		fmt.Printf("Assets: %d\n", len(assets))
		for _, a := range assets {
			fmt.Printf("- [%d] %s (%s), category %s\n", a.ID, a.Name, a.URL, a.Category.Name)
		}

	case (cmd == "asset-get" || cmd == "asset-delete") && len(args) == 2:
		id, err := strconv.Atoi(args[1])
		if err != nil {
			return err
		}
		if cmd == "asset-delete" {
			if err := h.svc.DeleteAsset(ctx, id); err != nil {
				return err
			}
			fmt.Printf("Asset %d deleted\n", id)
			return nil
		}
		asset, err := h.svc.GetAsset(ctx, id)
		if err != nil {
			return err
		}
		var tags []string
		for _, t := range asset.Tags {
			tags = append(tags, t.Name)
		}
		fmt.Printf("Asset %d: %s, category %s, tags: %s\n", asset.ID, asset.Name, asset.Category.Name, strings.Join(tags, ", "))

	default:
		return errors.New(usage)
	}
	return nil
}
