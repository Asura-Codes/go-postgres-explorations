package repository

import (
	"context"
	"strings"

	"lab18/internal/domain"

	"github.com/jackc/pgx/v5"
	"github.com/pgvector/pgvector-go"
)

const searchSQL = `
	SELECT name, embedding, 1 - (embedding <=> $1) AS similarity
	FROM products
	ORDER BY embedding <=> $1
	LIMIT $2`

type ProductRepository struct {
	conn *pgx.Conn
}

func NewProductRepository(conn *pgx.Conn) *ProductRepository {
	return &ProductRepository{conn: conn}
}

func (r *ProductRepository) Save(ctx context.Context, p domain.Product) error {
	_, err := r.conn.Exec(ctx, "INSERT INTO products (name, embedding) VALUES ($1, $2)", p.Name, p.Embedding)
	return err
}

// Generate inserts products with random vectors. The seed makes each run use the same vectors.
func (r *ProductRepository) Generate(ctx context.Context, count int) error {
	if _, err := r.conn.Exec(ctx, "SELECT setseed(0.42)"); err != nil {
		return err
	}
	_, err := r.conn.Exec(ctx, `
		INSERT INTO products (name, embedding)
		SELECT 'item ' || i, ARRAY[random(), random(), random()]::vector
		FROM generate_series(1, $1::int) AS i`, count)
	return err
}

// Analyze updates the statistics that the planner uses.
func (r *ProductRepository) Analyze(ctx context.Context) error {
	_, err := r.conn.Exec(ctx, "ANALYZE products")
	return err
}

// Search finds the nearest neighbors. With exact = true the index is switched off
// for this one query, so PostgreSQL compares the query with every row.
// It also returns the query plan.
func (r *ProductRepository) Search(ctx context.Context, query pgvector.Vector, limit int, exact bool) ([]domain.Product, string, error) {
	tx, err := r.conn.Begin(ctx)
	if err != nil {
		return nil, "", err
	}
	defer tx.Rollback(ctx) // nothing is changed; this also resets SET LOCAL

	if exact {
		if _, err := tx.Exec(ctx, "SET LOCAL enable_indexscan = off"); err != nil {
			return nil, "", err
		}
	}

	rows, err := tx.Query(ctx, "EXPLAIN (COSTS OFF) "+searchSQL, query, limit)
	if err != nil {
		return nil, "", err
	}
	plan, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, "", err
	}

	rows, err = tx.Query(ctx, searchSQL, query, limit)
	if err != nil {
		return nil, "", err
	}
	defer rows.Close()

	var products []domain.Product
	for rows.Next() {
		var p domain.Product
		if err := rows.Scan(&p.Name, &p.Embedding, &p.Similarity); err != nil {
			return nil, "", err
		}
		products = append(products, p)
	}
	return products, strings.Join(plan, "\n"), rows.Err()
}
