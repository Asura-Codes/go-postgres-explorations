# Lab 19: A mutex for several processes with advisory locks

Three workers run jobs, and a PostgreSQL advisory lock lets only one of them work at a time. The script checks the job
times with SQL and then stops a worker that holds the lock.

## Key points

- `pg_try_advisory_lock` returns false at once if another session holds the lock.
- The lock belongs to the database session, not to a table or a row.
- PostgreSQL releases the lock when the session ends, also when the process is stopped by force.

## Output

```text
order of the jobs by worker: 1 2 3 1 2 3 1 2 3
finished jobs: 9, pairs of jobs that overlap in time: 0
locks held: 1, jobs of worker 5 while worker 4 holds the lock: 0
worker 4 stopped
worker 5: 1 jobs done
locks held: 0, jobs without an end time: worker 4
```

## Notes

This is a mutex, not leader election. The job of the stopped worker stays half done, and nothing repeats it. If the
network fails without closing the connection, the lock stays until the server notices that the session is gone. The
order of the workers can differ between runs.
