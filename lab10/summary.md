# Lab 10: Many workers, few connections: pgxpool and PgBouncer

Twenty workers store sensor readings, first over a pool of 5 direct connections, then through PgBouncer in transaction
mode with 5 server connections. Both connect as a restricted user with row-level security.

## Key points

- When all connections are busy, a worker waits, in the program's pool or inside PgBouncer.
- In transaction mode PgBouncer gives a server connection to the next client as soon as a transaction ends.
- The tenant must be set with `set_config(..., true)`, or it stays on the server connection for another client.

## Output

```text
Workers: 20, readings sent: 10000, confirmed: 10000 in <time>
Client pool: max 5 connections; 120 of 120 acquires found no idle connection; <time> spent in acquire
Server connections of iot_app_user: 5
Time clients waited inside PgBouncer for a server connection: <time>
Another client without a tenant: tenant=none, sensors=0
Rows seen: 0, rows changed: 0
```

## Notes

The times of the two scenarios are too short to compare their speed, and the database runs on the same machine as the
program. The pooled scenario uses `default_query_exec_mode=simple_protocol`, so pgx keeps no prepared statements on a
server connection. A client can set any tenant ID itself: the policy relies on the program to choose it correctly.
