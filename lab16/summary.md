# Lab 16: One sales table over two PostgreSQL servers

An aggregator database reads the sales of two other databases through `postgres_fdw`. The query plans show what work
is done on the remote servers and how many rows they send back.

## Key points

- A partitioned table can have foreign tables as partitions, one per server.
- A `WHERE` condition is sent to the shard, but a plain `sum` is still computed on the aggregator.
- With `enable_partitionwise_aggregate = on`, a sum grouped by the partition key is computed on each shard.

## Output

```text
Sum on shard EU: <sum> EUR, on shard US: <sum> USD
sales_eu sends 5000 rows for: SELECT amount FROM public.sales WHERE ((currency = 'EUR'))
--- 3. Sum per currency, enable_partitionwise_aggregate = off (default)
sales_eu sends 5000 rows for: SELECT amount, currency FROM public.sales
--- 4. Sum per currency, enable_partitionwise_aggregate = on
shard    sends    1 rows for: SELECT currency, sum(amount) FROM public.sales GROUP BY 1
Aggregator: <sum> EUR, same as on the shard
```

## Notes

The two shards hold different data; there are no copies, so a stopped shard makes queries on the whole table fail.
The setting does not push down a sum without `GROUP BY currency` over both shards. The user mappings store the
superuser password of the shards, which is acceptable only in a lab.
