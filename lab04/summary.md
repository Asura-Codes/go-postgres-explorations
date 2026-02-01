# Lab 04: One transaction and an advisory lock

An assembly takes components from the stock, writes a log and marks the product as assembled.
All of this happens in one transaction, and an advisory lock lets only one worker assemble a product.

## Key points

- If one component is missing, the rollback also returns the components that were already taken.
- `pg_advisory_xact_lock` locks a number chosen by the program, here the product ID, until the transaction ends.
- The worker checks the status after it has the lock, so the second worker sees `ASSEMBLED` and stops.

## Output

```text
Error: assembly failed: consume component 3: failed to decrement stock: ERROR: new row for relation
  "components" violates check constraint "components_stock_check" (SQLSTATE 23514)
- [3] Motor: 9
PENDING|3
Worker 1: rejected, product 2 is already ASSEMBLED
Worker 2: assembled
Succeeded: 1 of 3
```

## Notes

An advisory lock works only if every writer takes it; `SELECT ... FOR UPDATE` on the product row is another way.
Two assemblies that list the same components in a different order can deadlock, and PostgreSQL then stops one.
A sleep of 200 ms stands for the assembly work.
