# Lab 06: Log search with a BRIN index and row-level security

The program stores 200000 log lines for one tenant in time order and searches them. A second tenant sees none of them.

## Key points

- A BRIN index keeps the smallest and largest value of each block range, so it is tiny compared with a B-tree.
- It only helps when the rows are stored in the order of the column, as new log lines are.
- A user with row-level security cannot use `COPY FROM`, so the program sends batches of `INSERT` statements.

## Output

```text
->  Bitmap Heap Scan on logs  (cost=<cost>) (actual time=<time> rows=1199 loops=1)
      Rows Removed by Index Recheck: <rows>
      ->  Bitmap Index Scan on idx_logs_timestamp_brin  (cost=<cost>) (actual time=<time> rows=<rows> loops=1)
BRIN: 24 kB, B-tree: 4408 kB
Total logs: 0
Rows of tenant 1 changed by tenant 2: 0
Insert for tenant 1 by tenant 2: refused by row-level security
```

## Notes

The log lines are generated, one every 3 seconds. BRIN returns whole blocks, so PostgreSQL reads more rows than it
needs and checks them again. The search in the `metadata` column has no index and reads the table. The tenant comes
from an environment variable, which stands in for a real login.
