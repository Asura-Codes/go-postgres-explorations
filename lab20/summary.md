# Lab 20: Failover to a streaming replica behind PgBouncer

A replica receives all changes of the primary. When the primary stops, a checker promotes the replica and points
PgBouncer to it.

## Key points

- `pg_basebackup -R` copies the primary and starts the copy as a read-only standby.
- The checker calls `pg_promote()` before it sends traffic to the replica.
- The application keeps using the PgBouncer address; rows that had reached the replica are on the new primary.

## Output

```text
primary: replication streaming|async
replica: 3 orders, read-only standby: t
checker: primary does not answer (3 of 3)
checker: replica promoted, it accepts writes
checker: PgBouncer sends new traffic to the replica
orders after it: keyboard, mouse, screen, headset
server behind PgBouncer is a standby: f
```

## Notes

Replication is asynchronous, so the last commits before a failure can be lost. The old primary must not be started
again as it is, or two servers accept writes. There is only one checker, so it is a single point of failure.
