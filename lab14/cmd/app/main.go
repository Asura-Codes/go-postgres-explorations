package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"lab14/internal/domain"
	"lab14/internal/repository"
	"log"
	"strings"
	"time"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {
	log.SetFlags(0)
	ctx := context.Background()
	appUserDbURL := "postgres://app_user:password@localhost:5432/postgres?sslmode=disable"
	adminDbURL := "postgres://postgres:postgres@localhost:5432/postgres?sslmode=disable"

	// The admin creates the tables, the partitions and the tenants.
	runMigrations(adminDbURL)
	adminPool, err := pgxpool.New(ctx, adminDbURL)
	if err != nil {
		log.Fatalf("Unable to connect as admin: %v", err)
	}
	defer adminPool.Close()
	admin := repository.NewRepository(adminPool)

	now := time.Now().UTC()
	fmt.Println("--- 1. Create the partitions for this month and the next one")
	partitions, err := admin.CreatePartitions(ctx, now)
	if err != nil {
		log.Fatalf("Failed to create partitions: %v", err)
	}
	for _, p := range partitions {
		fmt.Printf("%s: from %s up to, not including, %s\n", p.Name, p.From.Format(time.DateOnly), p.To.Format(time.DateOnly))
	}
	thisMonth, nextMonth := partitions[0], partitions[1]

	tenantA, err := admin.CreateTenant(ctx, "Factory A")
	if err != nil {
		log.Fatalf("Could not create tenant A: %v", err)
	}
	tenantB, err := admin.CreateTenant(ctx, "Factory B")
	if err != nil {
		log.Fatalf("Could not create tenant B: %v", err)
	}

	// All data is written and read as app_user, so row-level security applies.
	appPool, err := pgxpool.New(ctx, appUserDbURL)
	if err != nil {
		log.Fatalf("Unable to connect as app_user: %v", err)
	}
	defer appPool.Close()
	app := repository.NewRepository(appPool)

	reading := func(tenant *domain.Tenant, payload string, at time.Time) domain.SensorReading {
		return domain.SensorReading{TenantID: tenant.ID, SensorID: uuid.New(), Payload: json.RawMessage(payload), ReadingTime: at}
	}

	fmt.Println("--- 2. Insert readings as app_user")
	err = app.InsertSensorReadings(ctx, []domain.SensorReading{
		reading(tenantA, `{"temp": 25.5}`, thisMonth.From.Add(1*time.Hour)),
		reading(tenantA, `{"temp": 26.1}`, thisMonth.From.Add(2*time.Hour)),
		reading(tenantA, `{"temp": 30.0}`, nextMonth.From.Add(1*time.Hour)),
	}, tenantA.ID)
	if err != nil {
		log.Fatalf("Failed to insert data for tenant A: %v", err)
	}
	err = app.InsertSensorReadings(ctx, []domain.SensorReading{
		reading(tenantB, `{"pressure": 1012}`, thisMonth.From.Add(1*time.Hour)),
	}, tenantB.ID)
	if err != nil {
		log.Fatalf("Failed to insert data for tenant B: %v", err)
	}
	count := func(tenant *domain.Tenant, from, to time.Time) int {
		list, err := app.QuerySensorReadings(ctx, tenant.ID, from, to)
		if err != nil {
			log.Fatalf("Query failed: %v", err)
		}
		return len(list)
	}
	a, b := count(tenantA, thisMonth.From, nextMonth.To), count(tenantB, thisMonth.From, nextMonth.To)
	fmt.Printf("Factory A sees %d readings, Factory B sees %d\n", a, b)
	if a != 3 || b != 1 {
		log.Fatal("expected 3 and 1")
	}

	fmt.Println("--- 3. Factory B tries to change and add readings of Factory A")
	updated, deleted, insertErr, err := app.TryForeignAccess(ctx, tenantB.ID, tenantA.ID, thisMonth.From)
	if err != nil {
		log.Fatalf("Isolation test failed: %v", err)
	}
	fmt.Printf("updated %d rows, deleted %d rows\n", updated, deleted)
	fmt.Printf("insert: %v\n", insertErr)
	if updated != 0 || deleted != 0 || !hasCode(insertErr, "42501") {
		log.Fatal("tenant isolation is broken")
	}

	fmt.Println("--- 4. A batch with one reading for a month without a partition")
	err = app.InsertSensorReadings(ctx, []domain.SensorReading{
		reading(tenantA, `{"temp": 20.0}`, thisMonth.From.Add(3*time.Hour)),
		reading(tenantA, `{"temp": 21.0}`, nextMonth.To.Add(1*time.Hour)),
	}, tenantA.ID)
	if !hasCode(err, "23514") {
		log.Fatalf("expected a missing partition, got: %v", err)
	}
	fmt.Println("refused:", err)
	a = count(tenantA, thisMonth.From, nextMonth.To)
	fmt.Printf("Factory A still sees %d readings: the whole batch was rolled back\n", a)
	if a != 3 {
		log.Fatal("expected 3")
	}

	fmt.Println("--- 5. Plan of a query for next month only")
	plan, err := app.ExplainSensorReadings(ctx, tenantA.ID, nextMonth.From, nextMonth.To)
	if err != nil {
		log.Fatalf("EXPLAIN failed: %v", err)
	}
	fmt.Println(strings.Join(plan, "\n"))
	text := strings.Join(plan, " ")
	if !strings.Contains(text, nextMonth.Name) || strings.Contains(text, thisMonth.Name) {
		log.Fatal("the other partition was not pruned")
	}
	if n := count(tenantA, nextMonth.From, nextMonth.To); n != 1 {
		log.Fatalf("expected 1 reading in next month, got %d", n)
	}
}

// hasCode reports whether err is a PostgreSQL error with this SQLSTATE code.
func hasCode(err error, code string) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == code
}

func runMigrations(dbURL string) {
	db, err := sql.Open("pgx", dbURL)
	if err != nil {
		log.Fatalf("Could not open DB connection for migration: %v", err)
	}
	defer db.Close()

	driver, err := postgres.WithInstance(db, &postgres.Config{})
	if err != nil {
		log.Fatalf("Could not create migrate driver: %v", err)
	}

	m, err := migrate.NewWithDatabaseInstance(
		"file://migrations",
		"postgres",
		driver,
	)
	if err != nil {
		log.Fatalf("Could not create migrate instance: %v", err)
	}

	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		log.Fatalf("An error occurred while migrating: %v", err)
	}
}
