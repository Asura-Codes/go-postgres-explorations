package transport

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/google/uuid"
	"lab08/internal/domain"
	"lab08/internal/service"
)

type CLIHandler struct {
	svc *service.KnowledgeService
}

func NewCLIHandler(svc *service.KnowledgeService) *CLIHandler {
	return &CLIHandler{svc: svc}
}

func (h *CLIHandler) Run() {
	if len(os.Args) < 2 {
		h.printHelp()
		os.Exit(1)
	}

	tenantID := os.Getenv("TENANT_ID")
	if tenantID == "" {
		fmt.Println("Error: TENANT_ID environment variable not set.")
		os.Exit(1)
	}
	parsedTenantID, err := uuid.Parse(tenantID)
	if err != nil {
		fmt.Printf("Error: Invalid TENANT_ID format: %v\n", err)
		os.Exit(1)
	}

	ctx := domain.WithTenant(context.Background(), parsedTenantID)
	command := os.Args[1]

	switch command {
	case "index":
		if len(os.Args) < 5 {
			fmt.Println("Usage: index <title> <language> <content_or_file>")
			os.Exit(1)
		}
		title := os.Args[2]
		lang := os.Args[3]
		content := h.loadContent(os.Args[4])

		doc := &domain.Document{
			Title:    title,
			Language: lang,
			Content:  content,
		}
		if err := h.svc.AddDocument(ctx, doc); err != nil {
			fmt.Printf("Error: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Indexed document with ID: %s\n", doc.ID)

	case "search":
		if len(os.Args) < 3 {
			fmt.Println("Usage: search <query> [language]")
			os.Exit(1)
		}
		query := os.Args[2]
		lang := "english"
		if len(os.Args) >= 4 {
			lang = os.Args[3]
		}

		results, err := h.svc.Search(ctx, query, lang)
		if err != nil {
			fmt.Printf("Error: %v\n", err)
			os.Exit(1)
		}
		h.printResults(results)

	case "fuzzy":
		if len(os.Args) < 3 {
			fmt.Println("Usage: fuzzy <title_query>")
			os.Exit(1)
		}
		query := os.Args[2]
		docs, err := h.svc.FuzzySearchTitle(ctx, query)
		if err != nil {
			fmt.Printf("Error: %v\n", err)
			os.Exit(1)
		}
		h.printFuzzyResults(docs)

	case "get":
		if len(os.Args) < 3 {
			fmt.Println("Usage: get <document_id>")
			os.Exit(1)
		}
		docID, err := uuid.Parse(os.Args[2])
		if err != nil {
			fmt.Printf("Error: Invalid document ID format: %v\n", err)
			os.Exit(1)
		}
		doc, err := h.svc.GetDocument(ctx, docID)
		if err != nil {
			fmt.Printf("Error: %v\n", err)
			os.Exit(1)
		}
		h.printDocumentDetails(doc)

	default:
		h.printHelp()
		os.Exit(1)
	}
}

func (h *CLIHandler) loadContent(input string) string {
	if _, err := os.Stat(input); err == nil {
		content, err := os.ReadFile(input)
		if err == nil {
			return string(content)
		}
	}
	return input
}

func (h *CLIHandler) printResults(results []domain.SearchResult) {
	fmt.Printf("Results: %d\n", len(results))
	for _, res := range results {
		headline := strings.ReplaceAll(res.Headline, "\n", " ")
		fmt.Printf("  %.4f | %s | %s\n", res.Rank, res.Title, headline)
	}
}

func (h *CLIHandler) printFuzzyResults(docs []domain.Document) {
	fmt.Printf("Results: %d\n", len(docs))
	for _, doc := range docs {
		fmt.Printf("  %.4f | %s\n", doc.Rank, doc.Title)
	}
}

func (h *CLIHandler) printDocumentDetails(doc *domain.Document) {
	fmt.Printf("ID:         %s\n", doc.ID)
	fmt.Printf("Tenant ID:  %s\n", doc.TenantID)
	fmt.Printf("Title:      %s\n", doc.Title)
	fmt.Printf("Language:   %s\n", doc.Language)
	fmt.Printf("Created At: %s\n", doc.CreatedAt.Format("2006-01-02 15:04:05"))
	fmt.Printf("Updated At: %s\n", doc.UpdatedAt.Format("2006-01-02 15:04:05"))
	fmt.Println("----------------- Content -----------------")
	fmt.Println(doc.Content)
}

func (h *CLIHandler) printHelp() {
	fmt.Println("Knowledge Base CLI")
	fmt.Println("Commands:")
	fmt.Println("  index <title> <lang> <content_or_file>  - Index a document (lang: english, spanish, etc.)")
	fmt.Println("  search <query> [lang]                   - Search documents using FTS")
	fmt.Println("  fuzzy <title_query>                     - Fuzzy search documents by title")
	fmt.Println("  get <document_id>                       - Get a document by its ID")
}
