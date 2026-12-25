# Decisions: the architecture review and request records

**What the architecture review and the work on request records chose, and what they chose to leave alone.**

This page is part of the decision log. The hub, with the other areas and the open questions, is [Decisions](decisions.md).

## The architecture review (2026-11-14)

The architecture review built the points of an architecture review, each by its smallest sound step. The rows are the choices that work made about what to leave alone.

| Decision | Why | Rejected alternative |
|---|---|---|
| Every point is built with no change in behaviour: each status, error code, fixed text, header, log line, metric name and wire format stays as it was, and a guard has a test that fails when the guard is removed | The review improves structure. A behaviour change is a decision of its own | None recorded |
| The tier sets in batch-service `Caller`, in usage-service `UsageService` and, found later, in inference-service `Caller` stay as they are, although a null tier throws a `NullPointerException` in all three | Fixing it is a behaviour change, and the review changed none. It is listed on [Known gaps](gaps.md) | Fixing it inside the review |
| `AuthService` stays | The flow Resource, then Service, then Repository is a recorded rule | None recorded |
| `AccountService.provision` keeps its six parameters; the review only deleted `recordAcceptance` and moved its tests onto `client.provision` | A Service never sees a wire record | Passing the wire record to the Service |
| The internal-secret guard stays a copy in each service, held equal by `docker/check-copies.sh` | See [ADR 0010](../decisions/0010-no-shared-module-for-the-internal-secret.md) | A shared module |
| The SQL that builds the billing window grid does not depend on the session's time zone | The grid must not move when the session is not UTC. In a UTC session nothing changes | A grid computed in the session's zone |

## Request records and deployments (2026-11-14 to 2026-11-18)

This work built what an organization can read about its deployments: the request records, the refusal records, the window read and the deployment pair. The large choices have their own records: [ADR 0005](../decisions/0005-a-deployments-name-is-its-model-id.md), [ADR 0006](../decisions/0006-the-deployment-has-a-service-of-its-own.md), [ADR 0007](../decisions/0007-request-records-live-in-the-usage-events-table.md) and [ADR 0008](../decisions/0008-refusal-records-are-kept-apart-and-best-effort.md). The rest are here.

| Decision | Why | Rejected alternative |
|---|---|---|
| Request records hold metadata and timings only, never prompt or answer text | The platform keeps no personal data in logs, usage or the ledger. Storing text would reverse that recorded decision and needs legal review first | Storing the text with the record |
| A request has one clock, from the gateway accepting it to the end of the answer, kept as moments in whole milliseconds; the five stages are the spans between neighbouring moments | The stages never overlap, so their sum never exceeds the request duration, and nothing is kept twice. A timing is never stored beside the moments it comes from | A stored value for each timing |
| The numbers of a deployment are computed from the request records when they are asked for, by usage-service: no rollup, and no Prometheus in the customer's path. A window with more than 1,500,000 records is refused (`over_limit`), never sampled | Measured on Postgres 17 with its defaults: at that many records every statement of the read stays under 3.5 s warm, and the eight together under 14 s of a 20 s deadline. Every number is of the chosen window, never of this instant | Hourly rollups, which make the percentiles approximate. They are the next step for busier deployments ([gaps](gaps.md)) |
| The window read runs at most four reads of records at once in one replica, and stops starting statements 20 s after the call arrived; a list of records is paged by cursor, at most 100 rows a page | The pool has 10 connections, shared with the inserts, the seal and the partition job, and one read can hold one for the 5 s every statement is cut at | An unbounded read |
| The stack starts vLLM with `--enable-per-request-metrics`, and the simulated engine sends the same report | It is the only way the engine reports one request's own queue time and prefill. Ceiling: its CPU cost on a real engine is unmeasured | Aggregate histograms only, which cannot split one request's first output |
| A chat call that names no `max_tokens` is sent none when the default cap equals the model's `context-window`; below that it is sent the default cap, or the room the estimate leaves (the estimate plus 25%, minus a margin of up to 256 tokens, at least 1). The default cap is the model's `max-output`, at most 8,192 on an organization's own deployment, which is also sent none near the end of its window, when that room is under the margin | vLLM counts an absent number as 0 in its length check, so only a number we add can be refused, which basalt does with one that does not fit beside the prompt (vLLM from 0.32 cuts the answer instead). An engine-side default cap needs `--override-generation-config`, which the machine agent's flag list does not carry, so for a model whose cap is below its window the service sets the number. Ceiling: a model whose cap equals its window, on an engine started with a larger window, can answer with more than the cap | Always sending the cap (on a basalt engine a 400 on every short call at a context of 8192 or less); a tokenizer call per request (a GPU round trip); a recipe flag |
