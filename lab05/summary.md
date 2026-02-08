# Lab 05: Pessimistic and optimistic locking

Seats of an event can be booked in two ways. Pessimistic booking locks the row before it reads it.
Optimistic booking writes only if the row still has the version that the buyer has read.

## Key points

- `SELECT ... FOR UPDATE` makes a second booking of the same seat wait until the first transaction ends.
- The optimistic `UPDATE` checks `version` and `status`; zero changed rows means the buyer lost.
- Five buyers book one seat at the same time: one wins, four get a version mismatch.

## Output

```text
Error: booking failed: seat already booked
Error: booking failed: optimistic locking failure: version mismatch (read 1, now 2)
Worker 4: won
Worker 5: lost, optimistic locking failure: version mismatch (read 1, now 2)
Winners: 1 of 5
S003: sold (version 2)
```

## Notes

Which worker wins changes from run to run. The race runs only with optimistic booking. There is no payment and
no step that reserves a seat for some time, so the status `reserved` is not used.
