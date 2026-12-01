---
status: accepted
date: 2026-11-14
---

# Request records live in the usage event's table

## Context and problem statement

An organization has to be able to read what happened to its own requests: timings, stages, how each ended. The question was where that record lives.

## Considered options

- **Thirteen more columns on the usage event's table.** One row per request keeps the bill and the request's story together.
- **A second table of every request.** It would repeat the id, organization, key, model, tokens and outcome, or join on every read, and it would need partitions of its own.
- **A second reader of the stream.** The Kafka row of [Decisions](../reference/decisions.md) names a second consumer as the trigger to move.

## Decision outcome

Chosen: thirteen more columns on `usage_event`. They are written by the same relay with the same idempotence. `usage_window`, the seal and the three statements billing reads do not change. The columns are nullable, with no default and no `CHECK`, so a field the request never reached stays null and a new field never makes billing refuse an event. A refused request never becomes a row there: the seal would count it as a request of a billing window, and the totals compared with the engines' counters would be off, and nothing was generated or billed for it.

### Consequences

- Two indexes serve the reads: model id with start time, and request id.
- Records are kept 90 days, the retention of the usage partitions.
- Every timing and stage is derived from the stored moments when read, and nothing is kept twice. A request still running has no record yet.
- Batch lines are left out of every read: a batch line keeps its batch's creation time as its start.

## More information

- [Metering](../services/metering.md) describes the request record and the window read.
- Code: the migration `V2026.11.15.001__request_record.sql` in usage-service.
