# Lab 12: Searching nearby places with PostGIS

Couriers are stored with their position, and each tenant searches for its own couriers within a radius. The query plan
shows when PostgreSQL can use the spatial index.

## Key points

- With the `geography` type, `ST_DWithin` and `ST_Distance` work in metres.
- A GiST index serves `ST_DWithin`, but only if the planner may use it.
- Under row-level security the app user cannot use this index, because the PostGIS operator is not marked leakproof.

## Output

```text
- Courier A: 564 m away
- Courier B: 3683 m away
- Courier C: 4755 m away
  ->  Index Scan using idx_couriers_location on couriers
  ->  Seq Scan on couriers
```

## Notes

The first plan line is from the superuser, the second from the app user, for the same query. The app user reads the
whole table, which is slow when the table is large. Distances are straight lines on the Earth, not travel distances,
and the tenant ID is taken from the command line without a login.
