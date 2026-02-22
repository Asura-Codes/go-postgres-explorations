package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strings"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/jackc/pgx/v5"
	_ "github.com/jackc/pgx/v5/stdlib"
)

const (
	dsnShardEU    = "postgres://postgres:password@127.0.0.1:5434/sales_db?sslmode=disable"
	dsnShardUS    = "postgres://postgres:password@127.0.0.1:5435/sales_db?sslmode=disable"
	dsnAggregator = "postgres://postgres:password@127.0.0.1:5436/sales_dw?sslmode=disable"

	euQuery    = "SELECT sum(amount) FROM sales WHERE currency = 'EUR'"
	groupQuery = "SELECT currency, sum(amount) FROM sales GROUP BY currency"
)

func main() {
	log.SetFlags(0)
	ctx := context.Background()

	fmt.Println("--- 1. Put 5000 sales on each shard and link both shards to the aggregator")
	// Exact sums, computed on the shards themselves.
	want := map[string]string{
		"EUR": setupShard(ctx, dsnShardEU, "EUR"),
		"USD": setupShard(ctx, dsnShardUS, "USD"),
	}
	runMigrations(dsnAggregator, "file://migrations/aggregator")
	fmt.Printf("Sum on shard EU: %s EUR, on shard US: %s USD\n", want["EUR"], want["USD"])

	// One connection, so that SET applies to all following queries.
	conn := connect(ctx, dsnAggregator)
	defer conn.Close(ctx)

	fmt.Println("--- 2. Sum of the EUR sales: the WHERE condition goes to the shard, the sum does not")
	show(ctx, conn, euQuery)
	var sum string
	if err := conn.QueryRow(ctx, euQuery).Scan(&sum); err != nil {
		log.Fatalf("EUR sum: %v", err)
	}
	check("EUR", sum, want["EUR"])

	fmt.Println("--- 3. Sum per currency, enable_partitionwise_aggregate = off (default)")
	if remote := show(ctx, conn, groupQuery); strings.Contains(remote, "sum(") {
		log.Fatal("expected the sum to be computed on the aggregator")
	}
	compare(ctx, conn, want)

	fmt.Println("--- 4. Sum per currency, enable_partitionwise_aggregate = on")
	if _, err := conn.Exec(ctx, "SET enable_partitionwise_aggregate = on"); err != nil {
		log.Fatalf("SET: %v", err)
	}
	if remote := show(ctx, conn, groupQuery); !strings.Contains(remote, "sum(") {
		log.Fatal("expected the sum to be computed on the shards")
	}
	compare(ctx, conn, want)
}

func connect(ctx context.Context, dsn string) *pgx.Conn {
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		log.Fatalf("connect: %v", err)
	}
	return conn
}

// setupShard creates the table, inserts 5000 rows and returns their sum.
func setupShard(ctx context.Context, dsn, currency string) string {
	runMigrations(dsn, "file://migrations/shard")
	conn := connect(ctx, dsn)
	defer conn.Close(ctx)

	_, err := conn.Exec(ctx, `INSERT INTO sales (amount, currency)
		SELECT round((random() * 100)::numeric, 2), $1 FROM generate_series(1, 5000)`, currency)
	if err != nil {
		log.Fatalf("insert: %v", err)
	}
	if _, err := conn.Exec(ctx, "ANALYZE sales"); err != nil {
		log.Fatalf("analyze: %v", err)
	}
	var sum string
	if err := conn.QueryRow(ctx, "SELECT sum(amount) FROM sales").Scan(&sum); err != nil {
		log.Fatalf("sum: %v", err)
	}
	return sum
}

func runMigrations(dsn, sourceURL string) {
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		log.Fatalf("migration connect: %v", err)
	}
	defer db.Close()

	driver, err := postgres.WithInstance(db, &postgres.Config{})
	if err != nil {
		log.Fatalf("migration driver: %v", err)
	}
	m, err := migrate.NewWithDatabaseInstance(sourceURL, "postgres", driver)
	if err != nil {
		log.Fatalf("migration instance: %v", err)
	}
	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		log.Fatalf("migration up: %v", err)
	}
}

// planNode holds the fields of EXPLAIN (FORMAT JSON) that are shown.
type planNode struct {
	Relation  string     `json:"Relation Name"`
	RemoteSQL string     `json:"Remote SQL"`
	Rows      float64    `json:"Actual Rows"`
	Plans     []planNode `json:"Plans"`
}

// show runs the query with EXPLAIN ANALYZE, prints what each shard was asked
// and how many rows it sent back, and returns the remote queries.
func show(ctx context.Context, conn *pgx.Conn, query string) string {
	var raw []byte
	err := conn.QueryRow(ctx, "EXPLAIN (ANALYZE, VERBOSE, FORMAT JSON) "+query).Scan(&raw)
	if err != nil {
		log.Fatalf("explain: %v", err)
	}
	var result []struct{ Plan planNode }
	if err := json.Unmarshal(raw, &result); err != nil {
		log.Fatalf("plan: %v", err)
	}

	var remote []string
	var walk func(n planNode)
	walk = func(n planNode) {
		if n.RemoteSQL != "" {
			name := n.Relation
			if name == "" {
				name = "shard" // an aggregate computed on the shard has no table name
			}
			fmt.Printf("%-8s sends %4.0f rows for: %s\n", name, n.Rows, n.RemoteSQL)
			remote = append(remote, n.RemoteSQL)
		}
		for _, child := range n.Plans {
			walk(child)
		}
	}
	walk(result[0].Plan)
	return strings.Join(remote, "\n")
}

func compare(ctx context.Context, conn *pgx.Conn, want map[string]string) {
	rows, err := conn.Query(ctx, groupQuery)
	if err != nil {
		log.Fatalf("query: %v", err)
	}
	defer rows.Close()

	found := 0
	for rows.Next() {
		var currency, sum string
		if err := rows.Scan(&currency, &sum); err != nil {
			log.Fatalf("scan: %v", err)
		}
		check(currency, sum, want[currency])
		found++
	}
	if err := rows.Err(); err != nil {
		log.Fatalf("rows: %v", err)
	}
	if found != len(want) {
		log.Fatalf("expected %d currencies, got %d", len(want), found)
	}
}

func check(currency, got, want string) {
	if got != want {
		log.Fatalf("wrong sum for %s: %s, shard has %s", currency, got, want)
	}
	fmt.Printf("Aggregator: %s %s, same as on the shard\n", got, currency)
}
