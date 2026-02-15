# Lab 11: Transactional outbox

A program saves a content item and an event about it in one transaction. A second step sends the pending events and
marks each one as processed only after it was sent.

## Key points

- The content and its event are stored together or not at all.
- `FOR UPDATE SKIP LOCKED` locks one pending event, so a second processor skips it and takes another one.
- A processor that stops before the commit leaves the event pending, and it is sent a second time.

## Output

```text
--- 2. A content item that is refused (title longer than 50 characters)
rows: 1 content, 1 events
sent ContentUploaded "Hello World" (event <id>)
processor stops before it confirms
event status: pending
sent ContentUploaded "Hello World" (event <id>)
confirmed events: 1
event status: processed
```

## Notes

Sending is only a printed line, there is no message broker. Delivery is at least once, so a receiver must recognise a
repeated event ID. The transaction stays open while the event is sent, and with several processors the order of the
events is not fixed.
