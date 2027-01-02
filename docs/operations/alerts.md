# Alerts

**On this page:** a table of all 30 rules, then nine sections, one for each kind of alert (is it up, is it fast enough, is the money right, the lease cache, the engine replicas, registered models, the request guard, refusal records, the prompt cache), which share the ten groups of `rules.yml` that hold alerts, with what to look at and the fix. It is long on purpose: other pages link to its rule headings.

Prometheus evaluates 30 alert rules in `docker/prometheus/rules.yml`. This page is the reference for them: a table of every
rule, then one entry for each saying what it means, what to look at first, the usual cause and the fix. The metrics the
rules read are listed in the [Metrics reference](metrics.md), and how they are collected is on [Observability](observability.md).

!!! warning "Nothing pages anybody"
    There is no Alertmanager and no destination, so a firing alert is only a state. You see it in Grafana (Alerting, then
    Alert rules, because the datasource is provisioned with `manageAlerts: true`) or on the `/alerts` page of Prometheus. Neither is
    published to the host: [Run it on your machine](../start/run-locally.md#8-open-grafana-prometheus-and-mailpit) shows how to open them. Someone has to be looking.

## How to read this page

- **Severity** is a label and nothing routes on it. `critical` is a stopped or unbilled service or an unreachable engine,
  `warning` is something degraded or to look at, `info` is a signal and not a failure.
- **For** is how long the condition must hold before the alert fires. A dash means it fires on the first evaluation.
- A metric of a feature that is off does not exist, so an alert on it is silent. The health gate is off by default
  (`carmona.inference.health.enabled`), and the model registry alerts need `carmona.inference.registry.url`.
- Every alert has the same text in its `description` in `rules.yml`; this page adds the order in which to look.
- Commands are run from the `docker/` folder of the repository.

## Every rule

| Alert | Group | Fires when | For | Severity |
|---|---|---|---|---|
| [`ServiceDown`](#servicedown) | `availability` | a scrape of one of the eleven services (`account`, `organization`, `model`, `deployment`, `auth`, `usage`, `billing`, `inference`, `batch`, `gateway`, `mcp`) fails | 2m | critical |
| [`ReplicatedServiceAbsent`](#replicatedserviceabsent) | `availability` | `inference` or `gateway` has no scrape target at all | 2m | critical |
| [`ReplicaMissing`](#replicamissing) | `availability` | `inference`, `gateway`, `engine` or `vllm` has fewer targets than its maximum over the last 30 minutes | 1m | warning |
| [`EngineUnreachable`](#engineunreachable) | `availability` | every `engine` or `vllm` scrape fails, or neither job has a target | 1m | critical |
| [`EngineQueueSustained`](#enginequeuesustained) | `engine` | the requests waiting at the engine, over all its replicas, reach the queue places inference-service admits | 2m | warning |
| [`ReconciliationMismatch`](#reconciliationmismatch) | `revenue-integrity` | the engine's token counters and the stored usage disagree for a model | - | critical |
| [`UsageIngestionStalled`](#usageingestionstalled) | `revenue-integrity` | chat, vectors, reranking or transcriptions are served and usage-service stores no event | 5m | critical |
| [`ErrorShareHigh`](#errorsharehigh) | `inference-slo-alerts` | more than 5% of inference requests, over 5 minutes, have outcome `error` (`model_switching` not counted) | 5m | warning |
| [`PayingTierRefusals`](#payingtierrefusals) | `inference-slo-alerts` | more than 5% of a paying tier's requests are refused `model_busy` or `rate_limit_exceeded` | 5m | warning |
| [`QueueWaitHigh`](#queuewaithigh) | `inference-slo-alerts` | the p95 queue wait of a model and tier is over 1 second | 10m | warning |
| [`LeaseStoreDown`](#leasestoredown) | `pipeline-health` | an inference-service replica cannot reach Valkey | 1m | warning |
| [`SealLagHigh`](#seallaghigh) | `pipeline-health` | `carmona_usage_seal_lag_seconds` is over 180 | 5m | warning |
| [`DebitLagHigh`](#debitlaghigh) | `pipeline-health` | `carmona_billing_debit_lag_seconds` is over 300 | 5m | critical |
| [`LagGaugeMissing`](#laggaugemissing) | `pipeline-health` | `usage` or `billing` answers its scrape and has no lag gauge | 5m | warning |
| [`DeploymentFailed`](#deploymentfailed) | `pipeline-health` | a launched deployment failed in the last 10 minutes | - | warning |
| [`OrphanEngineStopped`](#orphanenginestopped) | `pipeline-health` | the audit stopped an engine that no deployment owned, in the last 10 minutes | - | warning |
| [`MeterFailing`](#meterfailing) | `pipeline-health` | the passes of the machine meter keep failing with one reason | 5m | warning |
| [`MeterLagHigh`](#meterlaghigh) | `pipeline-health` | `carmona_deployment_meter_unbilled_seconds` is over 900 | 10m | warning |
| [`RentalStrayDeleted`](#rentalstraydeleted) | `pipeline-health` | the sweep deleted a rented machine, or a disk that bills, that no deployment owned, in the last 10 minutes | - | warning |
| [`RentalSweepFailing`](#rentalsweepfailing) | `pipeline-health` | the sweep of the providers' accounts keeps failing: a delete, a read, or no provider key while a run is open | 10m | critical |
| [`ReplicaUnhealthy`](#replicaunhealthy) | `engine-replicas` | the health gate has an engine replica out of rotation | 1m | warning |
| [`ReplicaWentUnhealthy`](#replicawentunhealthy) | `engine-replicas` | a replica was taken out of rotation at least once in the last 10 minutes | - | warning |
| [`ReplicaDrainOverdue`](#replicadrainoverdue) | `engine-replicas` | a drained replica is past its grace with requests still running | 2m | warning |
| [`EngineContractMismatch`](#enginecontractmismatch) | `engine-replicas` | a contract check of an engine replica reads 0 | 5m | warning |
| [`ModelListStale`](#modelliststale) | `model-registry` | the last good read of the registered models is over 15 seconds old | 1m | warning |
| [`ModelEntrySkipped`](#modelentryskipped) | `model-registry` | the last read refused at least one registered model | 5m | warning |
| [`ControlTokensInContent`](#controltokensincontent) | `request-guards` | a request's text held a hard control-token string in the last hour | - | info |
| [`GuardRejections`](#guardrejections) | `request-guards` | the guard refused ten or more requests with the same code in 10 minutes | - | warning |
| [`RefusalRecordsLost`](#refusalrecordslost) | `refusal-records` | a refusal record was lost (`buffer_full` or `post_failed`) in the last 10 minutes | - | info |
| [`PromptCacheHitRatioLow`](#promptcachehitratiolow) | `prompt-cache` | under 30% of the measured prompt tokens, over 30 minutes, came from the prefix cache | 15m | info |

`rules.yml` has eleven groups. Ten hold alerts, as above. Only `inference-slo` holds none: it holds four recording rules (`ttft:p95_5m`,
`ttft:goodput_5m`, `itl:p95_5m`, `first_output:p95_5m`), `engine` five (`engine:requests_running`, `engine:requests_waiting`,
`engine:requests_waiting_total`, `engine:queue_places`, `engine:cache_usage`) beside `EngineQueueSustained`, and `prompt-cache`
four (`prompt_cache:tokens_rate_15m`, `prompt_cache:hit_ratio_15m`, `prompt_cache:hit_ratio_30m`, `prompt_cache:tokens_30m`).
The thirteen recording rules and 30 alerts are 43 rules, and `docker/prometheus/rules.test.yml` has 141 test cases for them.

## Is it up

### ServiceDown

**Means:** Prometheus cannot scrape `/actuator/prometheus` on the management port of that service. For `inference` and `gateway` there is one series per replica, so the alert names the replica.
**First look:** `docker compose ps SERVICE`, then its health status and log.
**Usual cause:** the container is down, still starting, or its management port is not listening.
**Fix:** restart or repair the container. While it is down every other indicator of that service is gone too.

### ReplicatedServiceAbsent

**Means:** no replica of `inference` or `gateway` resolves in DNS, so Prometheus has no target and no `up` series for `ServiceDown` to test.
**First look:** `docker compose ps inference` and `docker compose ps gateway`.
**Usual cause:** the replicas were removed or never started.
**Fix:** start the service.

### ReplicaMissing

**Means:** the job has fewer targets than the most it had in the last 30 minutes, while the rest still answer, so no `up == 0` exists to alert on. It is the only alert that sees one of two vLLM cards go.
**First look:** compare `docker compose ps SERVICE` with the replicas you asked for.
**Usual cause:** a replica left DNS discovery.
**Fix:** bring the replica back. If you removed it on purpose, the alert fires for up to 30 minutes and then clears by itself (the rule compares with the last 30 minutes).

### EngineUnreachable

**Means:** every engine scrape fails, or neither the `engine` nor the `vllm` job has a target. Requests to a model whose replicas are all unreachable are refused with 503 `engine_unavailable`.
**First look:** the engine container and its log.
**Usual cause:** the real engine downloads its model on first start, which is slow, and the container reports starting and not failing. A changed `ENGINE_API_KEY` that no longer matches the key the engine was started with also fails the scrape.
**Fix:** wait for the model to load, or make `.env` and the running engine agree and restart.

### EngineQueueSustained

**Means:** the engine holds as many waiting requests as inference-service lets queue behind the slots, so admission is running the engine at its full stretch. It is quiet while `carmona_engine_queue_places` is absent or 0.
**First look:** TTFT p95 and the refusals on the SLO dashboard.
**Usual cause:** more load than the model's slots carry.
**Fix:** if the engine is healthy, revisit the number of slots. The engine's own cap (vLLM `--max-num-queued-reqs` counts running plus waiting) must be slots plus queue places, or the engine refuses before this fires.

### DeploymentFailed

**Means:** deployment-service failed a launched deployment in the last 10 minutes (`carmona_deployment_pipeline_failures_total`, by `reason`, the word kept on the deployment). The pipeline then retires its model, stops its engine and releases its machine by itself. The counter of every reason is at 0 from the start of deployment-service, and a value above 0 in a process younger than 10 minutes counts too, so neither the first failure of a reason nor one right after a restart is missed. Two failures are missed: one in a stretch of over 10 minutes in which Prometheus cannot scrape a running service (`ServiceDown` fires then), and one counted after the last scrape and before the process ends. A rented machine deleted as `machine_too_slow` ends `failed` and does not fire it: that end is not counted here.
**First look:** the deployment's [events](../services/deployment.md#events), which hold the tail of the engine's log when the engine failed, then the `deployment` container's log.
**Usual cause:** a state that ran out of time (the `_timeout` reasons), an engine that did not start (`engine_failed`), or an engine or machine that stopped answering (`engine_lost`, `machine_lost`). One failure can be the customer's own, such as an engine flag the machine refuses.
**Fix:** by the reason. The same reason again and again is the platform's, a provider's or the model registry's to repair.

## Is it fast enough

### ErrorShareHigh

**Means:** more than 5% of the requests counted in `carmona_inference_requests_total` ended with `outcome="error"`. A `model_switching` refusal (the model of a deployment is being changed) is left out of the errors and of the requests, so a change of model neither fires this nor thins out another fault.
**First look:** split the counter by `code`. A `code` other than `none` is a refusal at admission (429 and the like), and `none` is a request that reached the engine and failed. The HTTP statuses of the second kind are in `http_server_requests_seconds_count{job="inference"}`.
**Usual cause:** under a refusal code, `engine_unavailable` is the health gate ("No engine replica is available; retry shortly.", with `retry-after`). Under `none`, a 502 or 503 is the engine or the connection pool (the 503 reads "The model engine is unavailable; try again shortly.") and a 500 is a defect in inference-service.
**Fix:** read the engine panels (running, waiting, cache) and the service log; for refusals go to `PayingTierRefusals` and `QueueWaitHigh`.

### PayingTierRefusals

**Means:** more than 5% of the requests of the `standard` or `enterprise` tier are refused with `model_busy` or `rate_limit_exceeded`. A trial request refused is not counted.
**First look:** the SLO dashboard (in-flight against capacity) and the same counter by `tier` and `code`.
**Usual cause:** the model's capacity, a tier's share of it, or one organization holding the slots.
**Fix:** add capacity or change the tier's share.

### QueueWaitHigh

**Means:** admitted requests wait over a second, at the 95th percentile, between being understood and the engine call starting. A paying tier waits at most `admission-wait` (1500 ms) for a slot before the 429, so the p95 sits at that edge. Refused requests are not in this number.
**First look:** whether the engine is busy: `EngineQueueSustained` and the tier's refusals.
**Usual cause:** a busy engine means capacity. An idle engine means a slow Valkey (see `LeaseStoreDown`) or inference-service CPU.
**Fix:** capacity, or repair Valkey.

## Is the money right

### ReconciliationMismatch

**Means:** the hourly check found that the tokens the engine processed are not all in usage-service. They will never be billed.
**First look:** `GET /actuator/reconcile` on inference-service's management port (internal network) gives the delta.
**Usual cause:** usage-service ingestion errors, or a stuck `usage:events` stream in Valkey.
**Fix:** repair the ingestion; see `UsageIngestionStalled`. The mismatch gauge clears at the next check once the two agree.

### UsageIngestionStalled

**Means:** inference-service answers `/v1/chat/completions`, `/v1/embeddings`, `/v1/rerank` or `/v1/audio/transcriptions` with 2xx and usage-service has stored nothing for 5 minutes: no report on `/usage/events` was answered 2xx. Every one of those requests is unbilled right now. A refused request (401, 402, 429, 503) is not counted: nothing was served and nothing bills.
**First look:** the usage container and its log, then the `usage:events` stream in Valkey.
**Usual cause:** a dead relay, a full stream, or a wrong internal secret: usage-service answers 401 and logs `internal call refused`.
**Fix:** restore usage-service; for a 401, give inference-service and usage-service the same `internal_token` file and restart both. After a 401, a 5xx or no answer the events wait in the stream and inference-service sends them again, so nothing is lost yet. A 400 is the exception: inference-service sends that batch one event at a time and drops each event refused again, logged as `usage events not delivered (rejected by usage-service)`, to be replayed by hand; it is not billed until then.

### SealLagHigh

**Means:** usage-service has not sealed the windows that are due. Billing bills only sealed windows, so usage piles up unbilled and the credit check runs on old balances. Healthy is at most about 130 seconds (grace 60 s, `seal-every` 60 s, `gauge-every` 10 s).
**First look:** usage's log for seal errors, then the database.
**Usual cause:** a seal job held up behind another scheduled job, or a failing database.
**Fix:** repair the cause. Nothing is lost; billing waits.

### DebitLagHigh

**Means:** billing-service has not debited windows that usage-service sealed. Credit balances and the `no_credit` flags run late, so a customer whose credit ran out keeps being served for longer than the eight-minute bound of `Overshoot`. Healthy is at most about 190 seconds.
**First look:** billing's log for debit errors, then whether usage-service answers it.
**Usual cause:** an error in the debit, usage-service not answering, or the database.
**Fix:** repair the cause. A backlog drains 100 windows per run.

### LagGaugeMissing

**Means:** `usage` or `billing` answers its scrape but publishes no lag gauge, which means it cannot compute the lag (the database does not answer, or for billing usage-service does not). `SealLagHigh` and `DebitLagHigh` read nothing then, and a stuck pipeline would go unnoticed.
**First look:** the service's log and the database it reads.
**Usual cause:** a database or usage-service that does not answer. A service that does not answer its scrape at all is `ServiceDown`.
**Fix:** restore the database or usage-service.

### OrphanEngineStopped

**Means:** the audit of deployment-service, which every 5 minutes asks each configured machine what it runs, found an engine of the platform's shape that no deployment owned, and stopped it. The machine ran and nobody was billed for that time.
**First look:** the `deployment` container's log line that starts with `audit: stopped engine`. It names the machine and the engine, and the engine's id starts with the id of the deployment it came from.
**Usual cause:** a stop that was lost, an engine that started after its deployment was stopped, or a second stack that uses the same machine. An engine that drains for several minutes is counted again.
**Fix:** find why the deployment's stop did not reach the machine. One backend stack per machine.

### MeterFailing

**Means:** the passes of the machine meter (every 30 seconds) keep failing with one `reason` of `carmona_deployment_meter_failures_total`, so machine time is served and not debited. One failed pass does not alert.
**First look:** the lines of the `deployment` container's log that start with `meter:`.
**Usual cause:** by the reason. `billing_unavailable`: billing-service does not answer. `charge_refused`: billing answered a slice with a 400 or a 422, and that line waits for a person while the others go on. `clock_drift`: the clocks of the database and of the service are over 5 seconds apart, the whole pass is skipped and `carmona_deployment_meter_unbilled_seconds` is not updated.
**Fix:** restore billing-service (the slice keeps its key and is posted when billing is back), follow [a machine-hour line that will not advance](../data/money.md#a-machine-hour-line-that-will-not-advance), or repair the clocks. The window of 2 minutes is typed for the default `carmona.deployment.meter.pass-every`; with a longer pass, make it a few passes long.

### MeterLagHigh

**Means:** `carmona_deployment_meter_unbilled_seconds`, the served time without a debit that the meter's last pass found due, has been over 900 seconds for 10 minutes. A healthy line comes due once a slice, reads at most one slice and one pass (330 seconds at the defaults) in the pass that bills it, and nothing in the next. A stuck line grows only while its deployment still serves and the watch counts no miss: by 30 seconds a pass, so the alert fires about 20 minutes after it got stuck. The line of a stopped deployment is closed and stays at its value at the stop (at most those 330 seconds, unless it was already behind): the alert fires for it only if the sum is over 900.
**First look:** `MeterFailing`, then the lines of the `deployment` container's log that start with `meter:`.
**Usual cause:** a line that the meter skips for an error it does not count, or a fault that `MeterFailing` names. The gauge is a sum over the due lines one pass reads, at most 50, so from about 30 metered deployments (a line priced 0 is metered and adds too) a healthy meter can stay above 900.
**Fix:** repair the cause. The time stays on its lines and is debited when the meter gets through.

### RentalStrayDeleted

**Means:** the [sweep](rented-machines.md#the-sweep) of deployment-service, which every minute holds the pods of each provider's account against its rows, found a pod or a disk that bills that no deployment owned, or a second pod of a run, and deleted it (`carmona_rental_sweep_total`, `result="pod_deleted"`). It ran at the provider's price with nothing to bill it to. One is enough; a template costs nothing and does not fire it. At Verda an accepted delete of an instance that is still listed right after, and at Runcrate a delete answered `202` (not ended yet), count `delete_failed`, not `pod_deleted`, so such a stray may never fire this alert. As with `DeploymentFailed`, a delete right after a restart counts, and one in a stretch of over 10 minutes without a scrape is missed.
**First look:** the `deployment` container's log line that starts with `rental sweep: deleted the pod` (or `the disk`). It names the deployment and the run.
**Usual cause:** a delete of the run's machine that was lost, a rent whose answer was lost, a disk that its server left behind, or a second installation on the same key or account of a provider.
**Fix:** find why the run did not delete its own machine. At each provider, one key or account serves one installation ([row 83](../reference/gaps-ceilings.md)).

### RentalSweepFailing

**Means:** the sweep has failed pass after pass for 10 minutes (`result` of `carmona_rental_sweep_total`: `delete_failed`, `unreadable` or `no_key`, in any mix), so a rented machine that nothing else ends can go on costing money. One bad pass, or two in a row, does not fire it.
**First look:** the provider's own page, then the lines of the `deployment` container's log that start with `rental sweep:`.
**Usual cause:** by the result. `unreadable`: the provider's lists or the database cannot be read. `delete_failed`: the provider refuses a delete or does not answer it; a template counts too, which costs nothing, and the log line says which it is. UpCloud deletes a stopped server only, so the pass that stops one counts once. At Verda an accepted delete counts too while the instance is still listed right after it, as does a Runcrate delete answered `202`, and such a stray may never fire [`RentalStrayDeleted`](#rentalstraydeleted). `no_key`: a run is open and its provider has no readable key: Lium's is the one read at the start, that of a provider of virtual machines is read at each pass.
**Fix:** end there by hand every machine that no deployment should have. Then check the key file, and for Lium restart deployment-service (its key is read at the start), or wait for the provider. The window of 3 minutes is typed for a pass a minute.

## Is the lease cache there

### LeaseStoreDown

**Means:** this inference-service replica cannot reach Valkey. Requests are still served: the replica admits against its own share of the slots and queue places, each divided by `carmona.inference.expected-replicas` (not by the replicas that run), and does not check the lease token budget. The caps are only approximate until Valkey answers.
**First look:** the `valkey` container and its health, then the replica's log for "lease store unavailable".
**Usual cause:** Valkey restarting or down.
**Fix:** restore Valkey. It is a warning because the state is degraded and not down.

## The engine replicas

### ReplicaUnhealthy

**Means:** the health gate stopped sending requests to an engine replica because nobody answered it (three scrapes of its `/metrics` in a row, or three refused connections). It takes the most pessimistic view of the inference-service replicas. Only exists when `carmona.inference.health.enabled` is true.
**First look:** the engine container and its log.
**Usual cause:** an engine that is loading its model is unreachable for minutes and returns by itself after two answered scrapes. With one replica every request is a 503 `engine_unavailable` and `EngineUnreachable` fires too.
**Fix:** nothing to reset after a load. Otherwise repair the engine.

### ReplicaWentUnhealthy

**Means:** a replica was marked unhealthy at least once in the last 10 minutes. The gauge behind `ReplicaUnhealthy` is read every 15 seconds, so an outage can begin and end between two reads; this counter keeps it.
**First look:** the engine's restarts and uptime (`docker compose ps`) and the network between inference and the engine.
**Usual cause:** once is an incident; a repeat is a flapping engine or a flaky link.
**Fix:** find why the engine restarts or why the link drops.

### ReplicaDrainOverdue

**Means:** an operator drained this replica (`POST /actuator/drain`) and its grace has passed with requests still running on it. Carmona never cuts them: it takes no new request and waits. The engine is working; this is not a failure.
**First look:** `GET /actuator/drain` on the inference management port shows `inFlight` and `drained`.
**Usual cause:** long streams still running.
**Fix:** wait for the streams, or destroy the card and accept that the rest end with an error event: they are recorded as failed and not billed.

### EngineContractMismatch

**Means:** what Carmona assumes about the engine and what it reports disagree. Nothing is refused because of it. The `check` label says which: `models` (the served model id is not in `/v1/models`), `models_len` (the engine's `max_model_len`, `context_length` for a basalt engine, is below the context window), `metrics` (a required metric family is missing), `kv_tokens` (no KV-cache size reported), `capacity` (a full-context request takes more than the capacity ratio of the KV cache), `prefix_caching` (prefix caching is off). A model of any task but `chat` is not judged on a KV cache (an encoder states a size of 0, a speech engine runs with prefix caching off), so `kv_tokens`, `capacity` and `prefix_caching` are not checked for it.
**First look:** inference-service logs one WARN with the numbers when a check starts to fail.
**Usual cause:** for a launched deployment, `capacity` can read 0 when the context chosen at launch is above the capacity ratio (`contract.capacity-ratio`, 0.8 by default) of the engine's KV-cache tokens. The launch's fit rule asks only that one request of the whole context fits the card, not that it stays under that ratio, so it accepts contexts that this check warns about. If the KV-cache tokens in the WARN line are far below what the card should hold, look at the machine. For any other model: engine flags that do not match the model's entry in the configuration.
**Fix:** for a launched deployment, a lower context. Otherwise correct the flags. The check repeats every `recheck-every` (10 minutes), so the alert clears by itself some minutes later.

## The registered models

### ModelListStale

**Means:** this inference-service replica has not read the list of registered models from model-service for over three refresh intervals (15 s at the default 5 s). What it serves goes on. What does not reach it is a registration or a retire made since, among them the models of an organization that closed. A replica that has not read the list once since it started answers 503 `server_busy` for a name it does not know.
**First look:** `docker compose ps model` and its log.
**Usual cause:** model-service down, or the secret in `carmona.internal.token-file` is not the one model-service has (a 401 is logged as "model list refused").
**Fix:** restore model-service or correct the secret. The 15 is typed for the default refresh interval; with another `carmona.inference.registry.refresh-every`, set three times that.

### ModelEntrySkipped

**Means:** the last read found entries this replica cannot serve, so a model that model-service accepted answers 404 `model_not_found` to its callers.
**First look:** the log line of the pass, which names each entry by its id and the rule it broke.
**Usual cause:** an id that clashes with a model of the configuration, a window above `carmona.inference.registry.max-context-window`, more models than `carmona.inference.registry.max-models`, a number out of range, or a model whose readers could not be prepared. One replica alone showing it is a replica on an older build.
**Fix:** retire the model and register it again. An entry that was registered by hand has no change in place; a [deployment changes its model in place](../services/deployment.md#the-change-of-model).

## The request guard

### ControlTokensInContent

**Means:** a message, tool definition, `response_format` schema, a query or document to rerank, or the `prompt` of a transcription held a string that looks like a chat template's role marker (the hard class). For a model that reads pictures, [a string that marks a picture in its prompt](../api/reference.md#pictures) is the hard class too and fires it. By default the guard neutralizes it and the request is served (one in a schema is refused), so this is a signal. No organization is on the metric.
**First look:** the access log by time, or ask the customer.
**Usual cause:** a document that quotes a template, or an injection attempt.
**Fix:** none needed. Whether a model should reject instead is a separate decision. The soft class never alerts.

### GuardRejections

**Means:** a client keeps sending requests the guard refuses with a 400: `invalid_role`, `nesting_too_deep`, or `control_token_in_content` (for a model whose mode is `reject`, or for a control string in a `response_format` schema).
**First look:** the `code` label, then the customer's side or the access log by time.
**Usual cause:** a new SDK or a changed template.
**Fix:** tell the customer. The 400 text names the problem and never repeats the content.

## The refusal records

### RefusalRecordsLost

**Means:** a refusal record the service was allowed to keep was lost, so the customer's list of requests misses those rows and is not told. The refusal itself was answered as always. `buffer_full` means more than 10,000 records were waiting to be posted; `post_failed` means usage-service did not take a batch, and a batch is not posted again.
**First look:** usage-service and `UsageIngestionStalled`.
**Usual cause:** usage-service slow or down.
**Fix:** restore usage-service. The reason `cap` is not this alert: it is the designed limit of 60 records a minute for one deployment on each replica, drawn on the SLO dashboard.

## The prompt cache

### PromptCacheHitRatioLow

**Means:** under 30% of the prompt tokens measured over 30 minutes came from the engine's prefix cache, with at least 300000 tokens behind the ratio. Capacity per card goes with 1 / (1 - hit ratio), so this is customers the card no longer carries, and not an outage. The line, the floor and the 15 minutes are placeholders.
**Quiet when:** the series does not exist; the traffic is under the floor; no prompt token was measured in the last 5 minutes (it resolves 5 minutes after traffic stops); or the engine contract says prefix caching is off (`EngineContractMismatch` names that case).
**First look, in order:**

1. The engine flags. `carmona_engine_contract_ok{check="prefix_caching"}` must read 1 or be absent. The engine must run with `--enable-prompt-tokens-details` (the GPU overlay does): without it the engine reports no cached tokens and every request reads as a miss. No gauge flags that on its own, but `carmona_engine_prefix_cache_hit_ratio{model}` clearly above 0 while this alert's ratio is near 0 means the flag is missing, and both near 0 means a cold or dead cache.
2. Engine restarts (a restart empties the cache) and memory pressure (`engine:cache_usage` near 1, `vllm:num_preemptions_total` rising: old blocks are evicted).
3. The customer's prompt layout against [the prompt layout contract](../inference/prompt-caching.md): anything that changes per request above the shared part (a timestamp, an id, a name) breaks the cache from that point on.
4. The split of `carmona_inference_first_output_seconds` by `cache`: mostly `none` means the cache is not hit at all, `partial` means a prefix is hit and something early in the prompt changes, `full` is healthy.

**Fix:** the flag, the prompt layout, or more memory for the cache.
