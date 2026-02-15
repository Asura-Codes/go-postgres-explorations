package repository

import (
	"context"
	"errors"
	"fmt"
	"lab13/internal/domain"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// PostgresRepository holds the admin connection. It creates tenants. The data of a
// tenant is read and written over a connection of the tenant's own database role.
type PostgresRepository struct {
	db *pgxpool.Pool
}

func NewPostgresRepository(db *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{db: db}
}

// SchemaName turns a tenant name into the name of its schema and of its database role.
// PostgreSQL silently cuts identifiers after 63 bytes, so two long names could end in
// the same schema. Such names are refused.
func SchemaName(name string) (string, error) {
	schema := "tenant_" + strings.ToLower(strings.ReplaceAll(name, " ", "_"))
	if len(schema) > 63 || strings.ContainsRune(schema, 0) {
		return "", fmt.Errorf("invalid tenant name: the schema name must have at most 63 bytes")
	}
	return schema, nil
}

// CreateTenant registers the tenant and creates its schema, role, table and rights
// in one transaction.
func (r *PostgresRepository) CreateTenant(ctx context.Context, name, password string) (*domain.Tenant, error) {
	schemaName, err := SchemaName(name)
	if err != nil {
		return nil, err
	}
	tenant := &domain.Tenant{ID: uuid.New(), Name: name, SchemaName: schemaName}

	migration, err := os.ReadFile(filepath.Join("migrations", "tenant", "001_init_tenant.up.sql"))
	if err != nil {
		return nil, fmt.Errorf("failed to read migration file: %w", err)
	}

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	// schema_name is UNIQUE: "Acme Corp" and "acme_corp" cannot both be tenants.
	query := `INSERT INTO public.tenants (id, name, schema_name) VALUES ($1, $2, $3) RETURNING created_at`
	err = tx.QueryRow(ctx, query, tenant.ID, tenant.Name, tenant.SchemaName).Scan(&tenant.CreatedAt)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return nil, fmt.Errorf("the name or the schema %s is already taken", schemaName)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to insert tenant: %w", err)
	}

	// Identifiers cannot be query parameters. Sanitize quotes them.
	ident := pgx.Identifier{schemaName}.Sanitize()

	// CREATE ROLE takes no parameters either: PostgreSQL builds the quoted statement.
	var createRole string
	err = tx.QueryRow(ctx, `SELECT format('CREATE ROLE %I LOGIN PASSWORD %L', $1::text, $2::text)`,
		schemaName, password).Scan(&createRole)
	if err != nil {
		return nil, fmt.Errorf("failed to build the role statement: %w", err)
	}

	for _, statement := range []string{
		createRole,
		"CREATE SCHEMA " + ident,
		"SET LOCAL search_path TO " + ident,
		string(migration),
		"GRANT USAGE ON SCHEMA " + ident + " TO " + ident,
		"GRANT SELECT, INSERT ON " + pgx.Identifier{schemaName, "transactions"}.Sanitize() + " TO " + ident,
	} {
		if _, err := tx.Exec(ctx, statement); err != nil {
			return nil, fmt.Errorf("failed to set up the tenant: %w", err)
		}
	}

	return tenant, tx.Commit(ctx)
}

// connectAs opens a connection that logs in with the role of the tenant.
func (r *PostgresRepository) connectAs(ctx context.Context, tenantName, password string) (*pgx.Conn, error) {
	role, err := SchemaName(tenantName)
	if err != nil {
		return nil, err
	}
	config := r.db.Config().ConnConfig.Copy()
	config.User = role
	config.Password = password
	return pgx.ConnectConfig(ctx, config)
}

func transactionsTable(tenantName string) (string, error) {
	schema, err := SchemaName(tenantName)
	if err != nil {
		return "", err
	}
	return pgx.Identifier{schema, "transactions"}.Sanitize(), nil
}

// CreateTransaction logs in as tenantName and inserts into the table of target.
func (r *PostgresRepository) CreateTransaction(ctx context.Context, tenantName, password, target string, amount float64, desc string) (*domain.Transaction, error) {
	table, err := transactionsTable(target)
	if err != nil {
		return nil, err
	}
	conn, err := r.connectAs(ctx, tenantName, password)
	if err != nil {
		return nil, err
	}
	defer conn.Close(ctx)

	record := &domain.Transaction{ID: uuid.New(), Amount: amount, Description: desc}
	query := "INSERT INTO " + table + " (id, amount, description) VALUES ($1, $2, $3) RETURNING created_at"
	if err := conn.QueryRow(ctx, query, record.ID, record.Amount, record.Description).Scan(&record.CreatedAt); err != nil {
		return nil, err
	}
	return record, nil
}

// ListTransactions logs in as tenantName and reads the table of target.
func (r *PostgresRepository) ListTransactions(ctx context.Context, tenantName, password, target string) ([]domain.Transaction, error) {
	table, err := transactionsTable(target)
	if err != nil {
		return nil, err
	}
	conn, err := r.connectAs(ctx, tenantName, password)
	if err != nil {
		return nil, err
	}
	defer conn.Close(ctx)

	rows, err := conn.Query(ctx, "SELECT id, amount::float8, description, created_at FROM "+table+" ORDER BY created_at")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []domain.Transaction
	for rows.Next() {
		var t domain.Transaction
		if err := rows.Scan(&t.ID, &t.Amount, &t.Description, &t.CreatedAt); err != nil {
			return nil, err
		}
		list = append(list, t)
	}
	return list, rows.Err()
}
