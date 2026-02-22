# Lab 18: Nearest neighbour search with pgvector

Products are stored with vectors of three numbers, and PostgreSQL returns the ones closest to a query vector. The
vectors are written by hand or random; no AI model is used.

## Key points

- The operator `<=>` is the cosine distance; `ORDER BY` with `LIMIT` returns the nearest rows.
- With 6 rows the planner reads the whole table and does not use the HNSW index.
- With 20006 rows the query plan uses the index, and the result is compared with a search without it.

## Output

```text
[0.95 0.05 0]: Smartphone (0.9968), Wireless Earbuds (0.9860), index used: false
--- 3. Add 20000 random vectors and search again
HNSW index:   10 rows, nearest item 87 (1.000000)
Without index: 10 rows, nearest item 87 (1.000000)
10 of the 10 exact neighbors are also in the index result
```

## Notes

An HNSW search is approximate and can miss neighbours. Three random numbers per row say nothing about speed or quality
with real data. The lab does not measure query times.
