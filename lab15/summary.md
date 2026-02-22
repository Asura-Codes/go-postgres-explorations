# Lab 15: Moving to a new server with logical replication

Two tables are replicated from an old server to a new one while the program keeps writing. Then the writes stop, the
new server catches up, and the program continues there.

## Key points

- Logical replication copies the existing rows first and then sends every change.
- Sequence values are not replicated, so they are copied before the first write on the new server.
- The switch needs a pause: from the stop of the writes to the first write on the new server.

## Output

```text
2 tables are ready
sequence public.users_id_seq set to <id>
users: old <count> rows <checksum>, new <count> rows <checksum>
follows: old <count> rows <checksum>, new <count> rows <checksum>
new user got ID <id>, the last ID of the old server is <id>
replication slots left on the old server: 0
writes were not possible for <time> ms
```

## Notes

This is not a switch without downtime. The pause was short here because both servers run on one computer with little
data, and the checksum reads every row, so it grows with the tables. The program only stops its own writer: nothing
blocks other writes to the old server, and schema changes are not replicated.
