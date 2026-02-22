# Lab 17: A saga over four databases

A trip books a flight, a hotel and a car, each in its own database. If one booking fails, the program cancels the
earlier ones with new transactions.

## Key points

- Each service commits its own local transaction; there is no transaction over all four databases.
- A compensation is a normal write that sets the earlier booking to `CANCELLED`.
- The exit code tells the result: 0 booked, 2 rolled back, 1 error or failed compensation.

## Output

```text
flight CONFIRMED, hotel CONFIRMED, car CONFIRMED
step failed: failed to book car: ERROR: new row for relation "car_bookings" violates check constraint <...>
hotel cancelled
flight cancelled
Saga <id>: ROLLED_BACK
exit code 2
flight CANCELLED, hotel CANCELLED, car no booking
```

## Notes

If the orchestrator stops in the middle of a saga, nothing continues it: the bookings stay as they are. A failed
cancellation is stored as `FAILED` and is not tried again. Other users can see a booking before the saga ends. The car
"sold-out" is rejected by a `CHECK` constraint to produce the failure.
