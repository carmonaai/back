---
status: accepted
date: 2026-11-14
---

# Refusal records are kept apart, best effort, capped, and never counted in the error rate

## Context and problem statement

An organization should be able to see the requests that Carmona refused for one of its own deployments (a bad parameter, a guard, a limit, no slot, no replica), next to the requests that reached the engine. A refused request has no usage event, and money is charged from the usage event.

## Considered options

- **A table of its own, `refused_request`, fed from a bounded memory buffer, best effort.** Refusal records must never delay, block or endanger anything else.
- **A second Valkey stream with its own relay.** That would copy `UsageReporter`, the class billing depends on, into a Valkey that has no memory limit and holds the leases, the rate buckets and billing's stream.
- **Counting refusals in the error rate.** A capped count cannot be part of a ratio, a client that retries without a pause would move the rate by itself, and most 400s are the caller's own mistake.

## Decision outcome

Chosen: the first option.

- inference-service offers a record to a bounded buffer of 10,000 and posts it to `POST /usage/refusals` once a second.
- At most 60 records a minute for one deployment (`carmona.inference.refusal-records.per-minute`), counted by each replica.
- A record above the cap, dropped from a full buffer, or whose post failed is counted and not kept: `carmona_inference_refusal_records_left_out_total{reason}`, with the reasons `cap`, `buffer_full` and `post_failed`.
- A record exists only when Carmona knew which deployment the request was for, which is when inference-service refused it after finding the model. The gateway's own refusals (401, 402, 403 and its 429) leave none.

### Consequences

- The window read shows refusals as their own count (`refused`, a floor in a capped minute) beside the deployment's error rate. The error rate counts only the requests that reached the engine.
- The operator alert `ErrorShareHigh` is a separate ratio over `carmona_inference_requests_total`, and it does count a refusal that names a model, except `model_switching`.
- A restart without the last post loses what the buffer held.
- Refusals before the deployment is known leave no record at all. That is recorded in [known gaps](../reference/gaps.md).

## More information

- Related: [ADR 0007](0007-request-records-live-in-the-usage-events-table.md).
- Code: [RefusalRecords.java](https://github.com/carmonaai/back/blob/main/api/inference-service/src/main/java/ai/carmona/inference/RefusalRecords.java).
