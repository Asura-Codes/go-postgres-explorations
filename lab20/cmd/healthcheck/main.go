package main

import (
	"context"
	"log"
	"os"
	"time"

	"lab20/internal/monitor"
)

// The checker fails over after this many failed checks in a row.
const maxFailures = 3

func main() {
	log.SetFlags(0)
	log.SetOutput(os.Stdout)

	m := monitor.NewMonitor("config/pgbouncer.ini.template", "bin/pgbouncer/pgbouncer.ini")
	ctx := context.Background()

	if err := m.CheckPrimary(ctx); err != nil {
		log.Fatalf("primary is down at startup: %v", err)
	}
	log.Println("checker: primary is healthy")

	failures := 0
	for range time.Tick(time.Second) {
		if err := m.CheckPrimary(ctx); err == nil {
			failures = 0
			continue
		}
		failures++
		log.Printf("checker: primary does not answer (%d of %d)", failures, maxFailures)
		if failures == maxFailures {
			break
		}
	}

	if err := m.Failover(ctx); err != nil {
		log.Fatalf("failover failed: %v", err)
	}
}
