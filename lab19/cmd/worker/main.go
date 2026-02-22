package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"time"

	"lab19/internal/coordination"

	"github.com/jackc/pgx/v5"
)

// lockKey is any number that all workers agree on.
const lockKey = 1001

func main() {
	workerID := flag.Int("id", 0, "worker ID")
	jobs := flag.Int("jobs", 3, "number of jobs, then the worker ends")
	work := flag.Duration("work", 300*time.Millisecond, "duration of one job")
	flag.Parse()

	log.SetFlags(0)
	if *workerID <= 0 {
		log.Fatal("worker ID is required (-id)")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	conn, err := pgx.Connect(ctx, "postgres://postgres:password@127.0.0.1:5432/coordination")
	if err != nil {
		log.Fatalf("worker %d: connect: %v", *workerID, err)
	}
	defer conn.Close(ctx)

	mutex := coordination.NewDistributedMutex(conn, lockKey)

	for done := 0; done < *jobs; {
		acquired, err := mutex.TryLock(ctx)
		if err != nil {
			log.Fatalf("worker %d: %v", *workerID, err)
		}
		if !acquired {
			time.Sleep(50 * time.Millisecond)
			continue
		}

		if err := doJob(ctx, conn, *workerID, *work); err != nil {
			log.Fatalf("worker %d: job: %v", *workerID, err)
		}
		done++
		if err := mutex.Unlock(ctx); err != nil {
			log.Fatalf("worker %d: %v", *workerID, err)
		}
		// A short pause gives the other workers a chance to take the lock.
		time.Sleep(200 * time.Millisecond)
	}
	fmt.Printf("worker %d: %d jobs done\n", *workerID, *jobs)
}

// doJob is the critical section: only one worker at a time may run it.
func doJob(ctx context.Context, conn *pgx.Conn, workerID int, work time.Duration) error {
	var id int64
	err := conn.QueryRow(ctx, "INSERT INTO job_runs (worker) VALUES ($1) RETURNING id", workerID).Scan(&id)
	if err != nil {
		return err
	}
	time.Sleep(work) // stands for real work
	_, err = conn.Exec(ctx, "UPDATE job_runs SET finished_at = clock_timestamp() WHERE id = $1", id)
	return err
}
