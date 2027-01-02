# Metrics reference

This page lists every metric Carmona publishes: its kind, its tags and what it says. It is a reference to look a name up in. How the
metrics are collected, drawn and alerted on is on [Observability](observability.md), and what to do when a rule fires is on
[Alerts](alerts.md).

## The table

Every name below is a string literal in the Java; `docker/check-dashboards.sh` fails when a dashboard or rule names one that is not.
Tags are listed as published. Timers have a `_bucket`, `_count` and `_sum` series in the exposition.

| Metric | Kind | Tags | What it says |
|---|---|---|---|
| `carmona_inference_ttft_seconds` | timer | `model`, `tier` | Gateway acceptance to first token. Buckets 0.05, 0.1, 0.25, 0.5, 1, 2, 5, 10, 20, 30 s |
| `carmona_inference_itl_seconds` | timer | `model`, `tier` | Gap between the pieces of a stream, which hold more than one token where the engine drafts. Buckets 0.005, 0.01, 0.02, 0.05, 0.1, 0.2, 0.5, 1, 5 s |
| `carmona_inference_queue_wait_seconds` | timer | `model`, `tier` | Request understood to engine call started. Buckets 0.005 to 10 s (11 values) |
| `carmona_inference_request_seconds` | timer | `model`, `tier` | Gateway acceptance to the end of a request that reached the engine. Buckets 0.05 to 600 s (13 values) |
| `carmona_inference_first_output_seconds` | timer | `model`, `cache` (`none`, `partial`, `full`) | Engine call to first token. Buckets 0.1 to 90 s (12 values), wider because a cold 32k-token prefill takes tens of seconds |
| `carmona_inference_requests_total` | counter | `model`, `tier`, `outcome` (`ok`, `error`, `cancelled`), `code` | Requests by how they ended; see below for `code` |
| `carmona_inference_tokens_total` | counter | `model`, `mode`, `kind` (`input`, `output`) | The tokens usage-service stores and billing charges; input includes cached tokens |
| `carmona_inference_finish_total` | counter | `model`, `reason` (`stop`, `length`, `tool_calls`, `content_filter`, `other`, `none`) | The engine's finish reason, folded into a closed list |
| `carmona_inference_prompt_cache_tokens_total` | counter | `model`, `mode`, `result` (`hit`, `miss`) | Prompt tokens the engine served from its prefix cache and the rest |
| `carmona_inference_refusal_records_left_out_total` | counter | `model`, `reason` (`cap`, `buffer_full`, `post_failed`) | Refusal records the service did not keep |
| `carmona_inference_control_tokens_total` | counter | `model`, `class` (`hard`, `soft`), `action` (`neutralized`, `rejected`) | Requests whose text held a chat-template marker |
| `carmona_inference_guard_rejected_total` | counter | `model`, `guard` (`control_tokens`), `code` (`control_token_in_content`, `invalid_role`, `nesting_too_deep`) | Requests the request guard refused with a 400 |
| `carmona_inference_inflight` | gauge | `model` | Requests this replica runs now, read from the leases it holds |
| `carmona_inference_capacity` | gauge | `model`, `tier` | The tier's share of the model's slots |
| `carmona_inference_lease_store_unavailable` | gauge | none | 1 while this replica cannot reach Valkey, the lease store |
| `carmona_engine_requests_running`, `carmona_engine_requests_waiting`, `carmona_engine_cache_usage`, `carmona_engine_tokens_in_flight` | gauge | `model`, `replica` | One engine replica's load, read from its `/metrics` every `scrape-every` (5 s). `replica` is its place in the model's list. `…_tokens_in_flight` is the fleet-wide sum of lease weights, the same on every inference-service replica: aggregate with `max`, not `sum` |
| `carmona_engine_prefix_cache_hit_ratio` | gauge | `model` | The engine's own prefix-cache hit ratio since the last scrape; absent when no query came in |
| `carmona_engine_slots`, `carmona_engine_queue_places` | gauge | `model` | The model's total slots and queue places over its replicas |
| `carmona_engine_contract_ok` | gauge | `model`, `replica`, `check` | 1 or 0 per contract check; absent while the check cannot be made |
| `carmona_inference_reconcile_mismatch` | gauge | `model` | 1 when engine counters and stored usage disagree, 0 when they agree |
| `carmona_replica_health_state` | gauge | `model`, `replica` | 1 while the health gate has the engine replica out of rotation |
| `carmona_replica_health_transitions_total` | counter | `model`, `to` (`unhealthy`, `ready`) | Moves of the health gate, both directions created at 0 |
| `carmona_replica_drain_state`, `carmona_replica_drain_inflight`, `carmona_replica_drain_overdue` | gauge | `model`, `replica` | A drained replica's state, its running requests, and 1 when it is past its grace with requests still running |
| `carmona_inference_body_reserved_bytes` | gauge | none | Bytes of request bodies held now, against the budget |
| `carmona_inference_body_refused_total` | counter | none | Requests refused with `503 server_busy` because the budget, or the share of it of the caller's organization, had no room, or because a body of more than 100,000 JSON values, names and brackets arrived while the instance [held another](../services/inference-request-limits.md#the-size-limit) |
| `carmona_inference_models_age_seconds` | gauge | none | Seconds since the last good read of model-service's list |
| `carmona_inference_models` | gauge | `source` (`configured`, `registered`) | Models in the roster |
| `carmona_inference_models_skipped` | gauge | none | Entries the last read refused |
| `carmona_inference_models_refresh_total` | counter | `outcome` (`ok`, `failed`, `inconsistent`) | Reads of the list by how they ended |
| `carmona_usage_seal_lag_seconds` | gauge | none | usage-service: how long the oldest window that is due has waited to be sealed; 0 when none |
| `carmona_billing_debit_lag_seconds` | gauge | none | billing-service: how long the oldest sealed window has waited to be billed; 0 when none |
| `carmona_billing_no_credit_organizations` | gauge | none | billing-service: organizations whose `no_credit` flag is set in Valkey now |
| `carmona_gateway_rate_limit_refused_total` | counter | `route` | gateway-service: requests its rate limiter refused (Micrometer name `carmona.gateway.rate_limit.refused`) |
| `carmona_deployment_pipeline_failures_total` | counter | `reason` (a failure word of the deployment, such as `engine_failed`, `starting_timeout`, `registry_refused`, `engine_lost` or `machine_lost`) | deployment-service: launched deployments that failed, counted once when the move to `stopping` is made (a rented machine given back as too slow is counted by `carmona_deployment_meter_stops_total`, not here). Every reason is at 0 from the start of the service. Read by the alert [`DeploymentFailed`](alerts.md#deploymentfailed) |
| `carmona_deployment_pipeline_orphans_stopped_total` | counter | none | deployment-service: engines of the platform's shape that no deployment owned and the audit stopped. An engine that drains for several minutes can be counted again at the next audit. At 0 from the start of the service. Read by the alert [`OrphanEngineStopped`](alerts.md#orphanenginestopped) |
| `carmona_deployment_meter_unbilled_seconds` | gauge | none | deployment-service: whole seconds of served time not yet debited, over the lines the last pass found due (an open line counts to now, or to the watch's first miss while it has one); 0 when none is due; absent before the first pass. Read by the alert [`MeterLagHigh`](alerts.md#meterlaghigh) |
| `carmona_deployment_meter_slices_total` | counter | `result` (`posted`, `lost_race`) | deployment-service: slices of machine time the meter handled. `posted`: a line moved past a slice (at a price of 0 there is no call to billing); `lost_race`: the line was found already moved by another worker or by a close |
| `carmona_deployment_meter_debited_micro_brl_total` | counter | none | deployment-service: micro-BRL posted to the ledger for machine time |
| `carmona_deployment_meter_failures_total` | counter | `reason` (`billing_unavailable`, `charge_refused`, `clock_drift`) | deployment-service: `billing_unavailable`, the pass stopped because billing was not reached; `charge_refused`, billing answered a slice with a 400 or a 422 and the line waits for a person ([the way out](../data/money.md#a-machine-hour-line-that-will-not-advance)); `clock_drift`, the pass was skipped because the clocks of the database and of the service differ by over 5 s. Read by the alert [`MeterFailing`](alerts.md#meterfailing) |
| `carmona_deployment_meter_stops_total` | counter | `reason` (`no_credit`, `time_limit`, `machine_too_slow`, `idle_timeout`) | deployment-service: deployments the platform ended: `no_credit`, a debit left the balance at 0 or below ([Money](../data/money.md#stop-at-zero-credit)); the other three, a rented machine reached one of its [limits](rented-machines.md#the-limits-of-a-run) |
| `carmona_rental_sweep_total` | counter | `result` (`pod_deleted`, `template_deleted`, `delete_failed`, `unreadable`, `no_key`) | deployment-service: what the [sweep of the providers' accounts](rented-machines.md#the-sweep) deleted or could not do, all at 0 from the start of the service; a pass that finds nothing counts nothing. `pod_deleted` (a pod, or a leftover disk that bills), `template_deleted`: one for each delete the provider accepted, but for the Runcrate and Verda cases named next (a delete answered 404, of something already gone, counts nothing); `delete_failed`: one for each delete that did not happen (a Runcrate delete answered `202` is one), and, at Verda, one for an accepted delete of an instance that [its lists do not yet show done](providers/verda.md#a-rented-instance) (no `pod_deleted` for that delete, and nothing more for an instance gone by the next pass); `unreadable`: the pass of one provider stopped because a list of it or a row of the database could not be read; `no_key`: a pass with a run open and no readable provider key. Read by the alerts [`RentalStrayDeleted`](alerts.md#rentalstraydeleted) and [`RentalSweepFailing`](alerts.md#rentalsweepfailing) |
| `carmona_auth_login_refused_total` | counter | none | auth-service: sign-ins refused because the e-mail and the client address had [10 wrong passwords](../services/auth.md#wrong-passwords-at-sign-in) |
| `carmona_auth_login_uncounted_total` | counter | none | auth-service: Valkey failures of that count; while they happen sign-in goes on uncounted |
| `carmona_account_mail_failed_total` | counter | `kind` (`verify`, `reset`, `already_registered`, `email_change`, `email_change_notice`) | account-service: mails the mail server did not take, and, under `reset`, reset mails not sent because the address could not be read again; every `kind` at 0 from the start of the service. A reset is answered 202 all the same, so this is where a failing mail server shows |
| `carmona_mcp_tool_calls_total` | counter | `tool` (`unknown` for a name that is no tool), `outcome` (`ok`, `refused`, `error`) | mcp-service: the calls of a tool by an AI client; `refused` is a status below 500, `error` the rest ([MCP](../services/mcp.md#log-and-counter)) |

Three of these need a sentence of their own.

- **`code` of `carmona_inference_requests_total`** is `none` for a request that reached the engine, whatever its end: that is
  `outcome`. For a request refused at admission it is the refusal's code, for example `model_busy`, `resource_unavailable`,
  `rate_limit_exceeded`, `engine_unavailable`, `model_switching`, `credit_check_unavailable` or `insufficient_balance`, and `outcome` is
  `error`. So the error share counts admission refusals too, all but `model_switching`, which
  [`ErrorShareHigh`](alerts.md#errorsharehigh) leaves out. A request that fails to parse or names an unknown model has no `model` to
  be counted under and is not in these numbers; the ordinary HTTP metrics still see it.
- **The body budget** (`carmona.inference.body.budget`, a tenth of the JVM's maximum heap unless set, and 26 MiB at least
  where sound can be sent) is what the two `body`
  meters read: each chat request, each request for vectors, each request to rerank and each request on the transcription path reserves the length it declares
  before its body is read and gives it back when its exchange ends, so the gauge is 0 when nothing is in flight. A body
  refused for its size (`413 request_too_large`) is read to its end
  and thrown away before the reservation, so it is in neither meter. No alert or panel reads them yet ([gaps](../reference/gaps.md)).
- **The four `carmona_inference_models…` meters** exist only while the model registry is on (`carmona.inference.registry.url` is
  set). Before the first read, the age counts from the start of the process, so a model-service that never answered shows as a
  growing age and not as a missing series ([Models registered while the service runs](../services/inference-registered-models.md)).

The reasoning tokens of a request are not a metric: they travel in the usage event ([Metering](../services/metering.md)), and
`carmona_inference_tokens_total` counts output tokens as the engine did, with the reasoning inside them. The [catalog](../services/catalog.md)
publishes no metric of its own.

## The three timers that follow a request

They take the same values the request's record stores, so a number read here and the one the app shows for the same request
agree ([The usage event](../services/inference-usage-event.md)).

- **`carmona_inference_ttft_seconds`** runs from the gateway's acceptance to the first token of any kind, reasoning included,
  and only for a streamed request: a whole answer has no first token and leaves no sample. The gateway's own time and the
  receiving of the body are inside it.
- **`carmona_inference_first_output_seconds`** runs from the start of the engine call to that same first token, by `cache`. The
  queue wait is not in it, so a warm prefill can land in the first bucket (under 0.1 s).
- **`carmona_inference_request_seconds`** runs from the gateway's acceptance to the end of every request that reached the
  engine, whatever its end.

The buckets are not Micrometer's defaults. `2` is a bucket because the SLO is "TTFT at most 2 s"; the exposition writes it
`2.0`, which is how a rule selects it (`le="2"` matches nothing). The timers publish buckets and not client-side quantiles,
because quantiles would not aggregate across replicas; `histogram_quantile()` over the buckets is what the dashboards and
rules compute.

## The prompt cache

`carmona_inference_prompt_cache_tokens_total` counts, for each engine run whose final usage chunk was seen, the prompt tokens
served from the engine's cache (`hit`) and the rest (`miss`). A run cut before that chunk is not counted, because the engine
reports cached tokens only there and the run would read as a miss for lack of news. It is not the billed input, which stays
`carmona_inference_tokens_total{kind="input"}`. The hit ratio is the share of `hit`, by model and mode. Capacity per card goes
with 1 / (1 − ratio), and a customer can break the ratio without knowing it. The customer-side rules are in
[the prompt layout contract](../inference/prompt-caching.md).
