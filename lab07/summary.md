# Lab 07: A movie catalogue with JSONB, and why row-level security can block its index

Fixed columns hold title and year, a `JSONB` column holds everything else. Each tenant sees only its own movies. A GIN
index serves metadata searches for the table owner, but not for the restricted application user.

## Key points

- `@>` finds rows whose metadata contains a given part, and `||` merges new fields into the stored document.
- With row-level security, a user's condition may use an index only if its function is marked `LEAKPROOF`.
- The function behind `@>` is not marked so, therefore the application user reads the table row by row.

## Output

```text
Update of Inception by tenant 2: Error: movie not found
Plan for catalog_app_user (row-level security applies):
  ->  Seq Scan on movies
Plan for the table owner (no row-level security):
  ->  Bitmap Index Scan on idx_movies_metadata
Is the function behind @> marked LEAKPROOF? f
```

## Notes

The 20000 extra movies are generated rows, needed so that the planner has a reason to use an index. The GIN index does
not speed up the program as it is. The search by title uses `ILIKE` and has no index. The tenant comes from an
environment variable, which stands in for a real login.
