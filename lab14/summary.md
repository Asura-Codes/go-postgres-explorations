# Lab 14: A table partitioned by month

Sensor readings of two tenants are stored in one table with one partition per month. Row-level security keeps the
tenants apart, and `EXPLAIN` shows which partitions a query reads.

## Key points

- A query with a range on the partition key reads only the matching partitions.
- A row for a month without a partition is refused, and its whole transaction is rolled back.
- Month bounds are counted from the first day, because `AddDate(0, 1, 0)` on 31 January gives a day in March.

## Output

```text
sensor_readings_y<month>: from <date> up to, not including, <date>
Factory A sees 3 readings, Factory B sees 1
updated 0 rows, deleted 0 rows
insert: ERROR: new row violates row-level security policy for table "sensor_readings" (SQLSTATE 42501)
refused: batch insert failed: ERROR: no partition of relation "sensor_readings" found for row (SQLSTATE 23514)
Factory A still sees 3 readings: the whole batch was rolled back
  ->  Bitmap Heap Scan on sensor_readings_y<month> sensor_readings
```

## Notes

The program creates partitions only for this month and the next one. A real system needs a job that creates them ahead
of time and removes old ones. There is no default partition.
