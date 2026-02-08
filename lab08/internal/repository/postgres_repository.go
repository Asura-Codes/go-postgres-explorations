package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"lab08/internal/domain"
)

type PostgresDocumentRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresDocumentRepository(pool *pgxpool.Pool) domain.DocumentRepository {
	return &PostgresDocumentRepository{pool: pool}
}

func (r *PostgresDocumentRepository) withTenant(ctx context.Context, fn func(tx pgx.Tx) error) error {
	tenantID, err := domain.TenantFrom(ctx)
	if err != nil {
		return err
	}

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	// true: the value ends with the transaction and does not stay on the pooled connection
	_, err = tx.Exec(ctx, "SELECT set_config('app.current_tenant', $1, true)", tenantID.String())
	if err != nil {
		return fmt.Errorf("failed to set tenant context: %w", err)
	}

	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *PostgresDocumentRepository) Create(ctx context.Context, doc *domain.Document) error {
	tenantID, err := domain.TenantFrom(ctx)
	if err != nil {
		return err
	}
	doc.TenantID = tenantID

	return r.withTenant(ctx, func(tx pgx.Tx) error {
		// Use setweight to prioritize Title (A) over Content (B)
		query := `
			INSERT INTO documents (tenant_id, title, content, language, search_vector)
			VALUES (
				$1, 
				$2, 
				$3, 
				$4,
				setweight(to_tsvector($5::regconfig, $2), 'A') || 
				setweight(to_tsvector($5::regconfig, $3), 'B')
			)
			RETURNING id, created_at, updated_at`

		return tx.QueryRow(ctx, query, doc.TenantID, doc.Title, doc.Content, doc.Language, doc.Language).
			Scan(&doc.ID, &doc.CreatedAt, &doc.UpdatedAt)
	})
}

func (r *PostgresDocumentRepository) Search(ctx context.Context, queryStr string, language string) ([]domain.SearchResult, error) {
	var results []domain.SearchResult

	err := r.withTenant(ctx, func(tx pgx.Tx) error {
		// Using plainto_tsquery for simple search, ts_rank for ranking, and ts_headline for snippets
		sql := `
			SELECT 
				id, tenant_id, title, language, created_at, 
				ts_rank(search_vector, query) as rank,
				ts_headline($1::regconfig, content, query, 'StartSel=<b>, StopSel=</b>, MaxWords=30, MinWords=15') as headline
			FROM documents, plainto_tsquery($1::regconfig, $2) query
			WHERE search_vector @@ query AND language = $3
			ORDER BY rank DESC
			LIMIT 20`

		rows, err := tx.Query(ctx, sql, language, queryStr, language)
		if err != nil {
			return err
		}
		defer rows.Close()

		for rows.Next() {
			var res domain.SearchResult
			var rank float32 // ts_rank returns float4
			if err := rows.Scan(
				&res.ID, &res.TenantID, &res.Title, &res.Language, &res.CreatedAt,
				&rank, &res.Headline,
			); err != nil {
				return err
			}
			res.Rank = float64(rank)
			results = append(results, res)
		}
		return rows.Err()
	})

	if err != nil {
		return nil, err
	}
	return results, nil
}

func (r *PostgresDocumentRepository) FuzzySearch(ctx context.Context, titleQuery string) ([]domain.Document, error) {
	var docs []domain.Document

	err := r.withTenant(ctx, func(tx pgx.Tx) error {
		// Using pg_trgm for fuzzy matching based on similarity
		sql := `
			SELECT id, tenant_id, title, language, created_at, similarity(title, $1) as score
			FROM documents
			WHERE title % $1
			ORDER BY score DESC
			LIMIT 10`

		rows, err := tx.Query(ctx, sql, titleQuery)
		if err != nil {
			return err
		}
		defer rows.Close()

		for rows.Next() {
			var doc domain.Document
			var score float32
			if err := rows.Scan(&doc.ID, &doc.TenantID, &doc.Title, &doc.Language, &doc.CreatedAt, &score); err != nil {
				return err
			}
			doc.Rank = float64(score)
			docs = append(docs, doc)
		}
		return rows.Err()
	})

	if err != nil {
		return nil, err
	}
	return docs, nil
}

func (r *PostgresDocumentRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Document, error) {
	doc := &domain.Document{}

	err := r.withTenant(ctx, func(tx pgx.Tx) error {
		query := `SELECT id, tenant_id, title, content, language, created_at, updated_at FROM documents WHERE id = $1`
		err := tx.QueryRow(ctx, query, id).Scan(
			&doc.ID, &doc.TenantID, &doc.Title, &doc.Content, &doc.Language, &doc.CreatedAt, &doc.UpdatedAt,
		)
		if err == pgx.ErrNoRows {
			return fmt.Errorf("document not found")
		}
		return err
	})

	if err != nil {
		return nil, err
	}
	return doc, nil
}
