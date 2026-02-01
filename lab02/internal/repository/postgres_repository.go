package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"lab02/internal/domain"
)

type postgresCategoryRepository struct {
	db *pgxpool.Pool
}

func NewCategoryRepository(db *pgxpool.Pool) domain.CategoryRepository {
	return &postgresCategoryRepository{db: db}
}

func (r *postgresCategoryRepository) Create(ctx context.Context, c *domain.Category) error {
	return withTenant(ctx, r.db, func(tx pgx.Tx) error {
		query := `INSERT INTO categories (tenant_id, name, parent_id) VALUES ($1, $2, $3) RETURNING id`
		return tx.QueryRow(ctx, query, c.TenantID, c.Name, c.ParentID).Scan(&c.ID)
	})
}

// Tree walks the categories from the roots down with a recursive CTE.
func (r *postgresCategoryRepository) Tree(ctx context.Context) ([]domain.CategoryNode, error) {
	var nodes []domain.CategoryNode
	err := withTenant(ctx, r.db, func(tx pgx.Tx) error {
		query := `
			WITH RECURSIVE tree AS (
				SELECT id, name, 0 AS depth, ARRAY[name::text] AS path
				FROM categories
				WHERE parent_id IS NULL
				UNION ALL
				SELECT c.id, c.name, t.depth + 1, t.path || c.name::text
				FROM categories c
				JOIN tree t ON c.parent_id = t.id
			)
			SELECT id, name, depth, (SELECT count(*) FROM assets a WHERE a.category_id = tree.id)
			FROM tree
			ORDER BY path`

		rows, err := tx.Query(ctx, query)
		if err != nil {
			return err
		}
		defer rows.Close()

		for rows.Next() {
			var n domain.CategoryNode
			if err := rows.Scan(&n.ID, &n.Name, &n.Depth, &n.Assets); err != nil {
				return err
			}
			nodes = append(nodes, n)
		}
		return rows.Err()
	})
	return nodes, err
}

type postgresTagRepository struct {
	db *pgxpool.Pool
}

func NewTagRepository(db *pgxpool.Pool) domain.TagRepository {
	return &postgresTagRepository{db: db}
}

func (r *postgresTagRepository) Create(ctx context.Context, tag *domain.Tag) error {
	return withTenant(ctx, r.db, func(tx pgx.Tx) error {
		query := `INSERT INTO tags (tenant_id, name) VALUES ($1, $2) RETURNING id`
		return tx.QueryRow(ctx, query, tag.TenantID, tag.Name).Scan(&tag.ID)
	})
}

func (r *postgresTagRepository) List(ctx context.Context) ([]domain.Tag, error) {
	var tags []domain.Tag
	err := withTenant(ctx, r.db, func(tx pgx.Tx) error {
		var err error
		tags, err = queryTags(ctx, tx, `SELECT id, tenant_id, name FROM tags ORDER BY id`)
		return err
	})
	return tags, err
}

func queryTags(ctx context.Context, tx pgx.Tx, query string, args ...any) ([]domain.Tag, error) {
	rows, err := tx.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tags []domain.Tag
	for rows.Next() {
		var t domain.Tag
		if err := rows.Scan(&t.ID, &t.TenantID, &t.Name); err != nil {
			return nil, err
		}
		tags = append(tags, t)
	}
	return tags, rows.Err()
}

type postgresAssetRepository struct {
	db *pgxpool.Pool
}

func NewAssetRepository(db *pgxpool.Pool) domain.AssetRepository {
	return &postgresAssetRepository{db: db}
}

// Create stores the asset and its tags in one transaction. If one tag fails, nothing is stored.
func (r *postgresAssetRepository) Create(ctx context.Context, asset *domain.Asset, tagIDs []int) error {
	return withTenant(ctx, r.db, func(tx pgx.Tx) error {
		query := `INSERT INTO assets (tenant_id, name, url, category_id) VALUES ($1, $2, $3, $4) RETURNING id`
		if err := tx.QueryRow(ctx, query, asset.TenantID, asset.Name, asset.URL, asset.CategoryID).Scan(&asset.ID); err != nil {
			return err
		}

		for _, tagID := range tagIDs {
			_, err := tx.Exec(ctx, `INSERT INTO asset_tags (tenant_id, asset_id, tag_id) VALUES ($1, $2, $3)`,
				asset.TenantID, asset.ID, tagID)
			if err != nil {
				return err
			}
		}
		return nil
	})
}

const selectAssets = `
	SELECT a.id, a.tenant_id, a.name, a.url, a.category_id, a.created_at, a.updated_at, c.id, c.name
	FROM assets a
	JOIN categories c ON a.category_id = c.id`

func scanAsset(row pgx.Row, a *domain.Asset) error {
	return row.Scan(&a.ID, &a.TenantID, &a.Name, &a.URL, &a.CategoryID, &a.CreatedAt, &a.UpdatedAt,
		&a.Category.ID, &a.Category.Name)
}

func (r *postgresAssetRepository) GetByID(ctx context.Context, id int) (*domain.Asset, error) {
	var asset domain.Asset
	err := withTenant(ctx, r.db, func(tx pgx.Tx) error {
		err := scanAsset(tx.QueryRow(ctx, selectAssets+` WHERE a.id = $1`, id), &asset)
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("asset %d: %w", id, domain.ErrNotFound)
		}
		if err != nil {
			return err
		}

		asset.Tags, err = queryTags(ctx, tx, `
			SELECT t.id, t.tenant_id, t.name
			FROM tags t
			JOIN asset_tags at ON t.id = at.tag_id
			WHERE at.asset_id = $1
			ORDER BY t.id`, id)
		return err
	})
	if err != nil {
		return nil, err
	}
	return &asset, nil
}

func (r *postgresAssetRepository) List(ctx context.Context) ([]domain.Asset, error) {
	var assets []domain.Asset
	err := withTenant(ctx, r.db, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, selectAssets+` ORDER BY a.id`)
		if err != nil {
			return err
		}
		defer rows.Close()

		for rows.Next() {
			var asset domain.Asset
			if err := scanAsset(rows, &asset); err != nil {
				return err
			}
			assets = append(assets, asset)
		}
		return rows.Err()
	})
	return assets, err
}

func (r *postgresAssetRepository) Delete(ctx context.Context, id int) error {
	return withTenant(ctx, r.db, func(tx pgx.Tx) error {
		res, err := tx.Exec(ctx, `DELETE FROM assets WHERE id = $1`, id)
		if err != nil {
			return err
		}
		if res.RowsAffected() == 0 {
			return fmt.Errorf("asset %d: %w", id, domain.ErrNotFound)
		}
		return nil
	})
}
