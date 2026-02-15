# Lab 09: Stock that reorders itself and logs every change, with triggers

When the stock of a product falls below its threshold, a trigger adds new stock. A second trigger writes every change
into a log table, and row-level security keeps the tenants apart.

## Key points

- A trigger runs inside the transaction of the change, so the stock and its log are stored together or not at all.
- An `UPDATE` made by a trigger fires triggers again, and `pg_trigger_depth()` tells the two levels apart.
- Triggers for the same event fire in the order of their names.

## Output

```text
Product: Widget, SKU: WID-001, Qty: 55, Threshold: 10
[<time>] Change: 50, Reason: Auto-Reorder: Low Stock
[<time>] Change: -95, Reason: Manual Update
First stock 100 plus all changes in the log: 55
update by tenant 2: Error updating stock: product not found or access denied
Log entries of the Widget seen by tenant 2: 0
```

## Notes

The reorder adds the stock at once; a real shop would place an order and wait. The first stock of a new product is not
logged. The application user may insert log rows itself, so the log is no proof against a faulty program. The tenant is
a command-line flag, which stands in for a real login.
