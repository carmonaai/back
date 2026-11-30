# Observability

This page explains what Carmona measures, what the numbers mean and, with the same weight, what is not measured yet.
Prometheus and Grafana run inside the compose network and are provisioned entirely from files in `docker/`. Which alert
fires on what, and what to do about it, is on [Alerts](alerts.md).

<figure class="cmn-figure">
<div class="cmn-flow" markdown="0">
<svg viewBox="0 0 760 280" role="img" aria-labelledby="dobs-title" aria-describedby="dobs-desc"
     xmlns="http://www.w3.org/2000/svg">
  <title id="dobs-title">A metric's path from the service to an alert nobody is sent</title>
  <desc id="dobs-desc">inference-service publishes its indicators on the management port; the engine exposes
  its own counters. Prometheus scrapes both every fifteen seconds and evaluates its rule file every sixty
  seconds, producing recording rules and twenty-four alerts. Grafana draws provisioned dashboards and lists those
  alert rules and their firing state. There is no Alertmanager, so a firing rule reaches no destination.</desc>

  <defs>
    <marker id="dobs-arrow" viewBox="0 0 10 10" refX="9" refY="5"
            markerWidth="6" markerHeight="6" orient="auto-start-reverse">
      <path class="cmn-arrow" d="M0 0 L10 5 L0 10 z"/>
    </marker>
  </defs>

  <!-- Hops in reading order: 1-3 the metric, 4 the engine's own exposition, 5 the alert with no destination. -->
  <g id="dobs-hops">
    <path id="dobs-hop1" class="cmn-link cmn-link--flow cmn-dash"
          d="M150 109 H180" marker-end="url(#dobs-arrow)"/>
    <path id="dobs-hop2" class="cmn-link cmn-link--flow cmn-dash"
          d="M320 109 H350" marker-end="url(#dobs-arrow)"/>
    <path id="dobs-hop3" class="cmn-link cmn-link--flow cmn-dash"
          d="M470 109 H500" marker-end="url(#dobs-arrow)"/>
    <path id="dobs-hop4" class="cmn-link cmn-link--quiet"
          d="M95 190 V150 H200 V138" marker-end="url(#dobs-arrow)"/>
    <path id="dobs-hop5" class="cmn-link cmn-link--quiet"
          d="M410 138 V219 H500" marker-end="url(#dobs-arrow)"/>
  </g>

  <g class="cmn-node cmn-node--entry cmn-node--flow" id="dobs-metrics"
     aria-labelledby="dobs-metrics-label">
    <rect x="20" y="80" width="130" height="58" rx="10"/>
    <text id="dobs-metrics-label" x="85" y="100">Metrics</text>
    <text class="cmn-sub" x="85" y="118">inference-service</text>
  </g>

  <g class="cmn-node cmn-node--accent" id="dobs-prometheus" aria-labelledby="dobs-prometheus-label">
    <rect x="180" y="80" width="140" height="58" rx="10"/>
    <text id="dobs-prometheus-label" x="250" y="100">Prometheus</text>
    <text class="cmn-sub" x="250" y="118">15 s scrape</text>
  </g>

  <g class="cmn-node cmn-node--accent" id="dobs-rules" aria-labelledby="dobs-rules-label">
    <rect x="350" y="80" width="120" height="58" rx="10"/>
    <text id="dobs-rules-label" x="410" y="100">rules.yml</text>
    <text class="cmn-sub" x="410" y="118">24 alerts</text>
  </g>

  <g class="cmn-node cmn-node--accent" id="dobs-grafana" aria-labelledby="dobs-grafana-label">
    <rect x="500" y="80" width="120" height="58" rx="10"/>
    <text id="dobs-grafana-label" x="560" y="100">Grafana</text>
    <text class="cmn-sub" x="560" y="118">dashboards</text>
  </g>

  <g class="cmn-node cmn-node--soft" id="dobs-engine" aria-labelledby="dobs-engine-label">
    <rect x="20" y="190" width="150" height="58" rx="10"/>
    <text id="dobs-engine-label" x="95" y="210">Engine</text>
    <text class="cmn-sub" x="95" y="228">/metrics, its own</text>
  </g>

  <g class="cmn-node cmn-node--soft" id="dobs-nowhere" aria-labelledby="dobs-nowhere-label">
    <rect x="500" y="190" width="180" height="58" rx="10"/>
    <text id="dobs-nowhere-label" x="590" y="210">No destination</text>
    <text class="cmn-sub" x="590" y="228">nobody is paged yet</text>
  </g>

  <circle class="cmn-packet cmn-travel" r="5"
          style="offset-path: path('M150 109 H180'); --cmn-travel: 0.6s; --cmn-delay: 0s;"></circle>
  <circle class="cmn-packet cmn-travel" r="5"
          style="offset-path: path('M320 109 H350'); --cmn-travel: 0.6s; --cmn-delay: 0.15s;"></circle>
  <circle class="cmn-packet cmn-travel" r="5"
          style="offset-path: path('M470 109 H500'); --cmn-travel: 0.6s; --cmn-delay: 0.3s;"></circle>
  <circle class="cmn-packet cmn-travel" r="4.5"
          style="offset-path: path('M95 190 V150 H200 V138'); --cmn-travel: 1.4s; --cmn-delay: 0.55s;"></circle>
  <circle class="cmn-packet cmn-travel" r="4"
          style="offset-path: path('M410 138 V219 H500'); --cmn-travel: 1.5s; --cmn-delay: 0.95s;"></circle>

  <rect class="cmn-label-plate" x="112" y="60" width="76" height="16" rx="4"/>
  <text class="cmn-label" x="150" y="72">every 15 s</text>
  <rect class="cmn-label-plate" x="306" y="60" width="104" height="16" rx="4"/>
  <text class="cmn-label" x="358" y="72">rules every 60 s</text>
  <rect class="cmn-label-plate" x="462" y="60" width="62" height="16" rx="4"/>
  <text class="cmn-label" x="493" y="72">lists them</text>
  <rect class="cmn-label-plate" x="120" y="142" width="110" height="16" rx="4"/>
  <text class="cmn-label" x="175" y="154">engine counters</text>
  <rect class="cmn-label-plate" x="430" y="150" width="140" height="16" rx="4"/>
  <text class="cmn-label" x="500" y="162">no destination</text>
</svg>
</div>
<figcaption>Step 1 is inference-service's own indicators on `:8081/actuator/prometheus`; step 2 is Prometheus
scraping them every 15 s; step 3 is the rule file, evaluated every 60 s; step 4 is Grafana drawing the
provisioned dashboards and listing the Prometheus alert rules. The second input is the engine's own `/metrics`,
scraped directly, so the queue-depth alert does not depend on inference-service.
Step 5 is where it stops: a firing rule reaches no destination, because none has been chosen.</figcaption>
</figure>

<div class="cmn-legend">
  <span><i class="is-flow"></i> a metric travelling (solid)</span>
  <span><i class="is-async"></i> a scrape or a scheduled evaluation (dotted)</span>
  <span><i class="is-accent"></i> the observability stack (teal outline)</span>
</div>

1. **Every service publishes on its management port**, `:8081/actuator/prometheus`, which is never published to the host
   and never routed. inference-service adds the `carmona_*` indicators below; usage-service, billing-service and
   gateway-service add one or two meters each. No other service defines a meter of its own.
2. **Prometheus scrapes every 15 s**: thirteen jobs, one per service (ten), one per engine kind (`engine` is the simulator,
   `vllm` the real engine) and Prometheus itself. `inference`, `gateway` and the engines are found through DNS, one target per replica.
3. **`rules.yml` is evaluated once a minute** (the file sets no interval, so Prometheus's default applies). It has eleven
   groups with thirteen recording rules and twenty-four alerts.
4. **Grafana draws three provisioned dashboards** and lists the alert rules and their state. Dashboards are files
   (`allowUiUpdates: false`), so a change made in the browser does not survive the next restart.
5. **Nothing leaves the machine.** There is no Alertmanager and no destination, so a firing rule is a colour on a
   dashboard and an entry in a list, and the operator has to be looking.

## What it is

Two halves that fail independently. The **service** half is Micrometer in the services, publishing timers with explicit
histogram buckets, counters and gauges. The **stack** half is Prometheus, Grafana and a rules file, all provisioned from
`docker/`. The stack half works when the service half publishes nothing: the engine's own counters
(`vllm:num_requests_running`, `vllm:num_requests_waiting`, `vllm:kv_cache_usage_perc`) are scraped from the engine itself, and
the rules in the `engine` group read them.

## The metrics Carmona publishes

Every name below is a string literal in the Java; `docker/check-dashboards.sh` fails when a dashboard or rule names one that is not.
Tags are listed as published. Timers have a `_bucket`, `_count` and `_sum` series in the exposition.

| Metric | Kind | Tags | What it says |
|---|---|---|---|
| `carmona_inference_ttft_seconds` | timer | `model`, `tier` | Gateway acceptance to first token. Buckets 0.05, 0.1, 0.25, 0.5, 1, 2, 5, 10, 20, 30 s |
| `carmona_inference_itl_seconds` | timer | `model`, `tier` | Gap between tokens of a stream. Buckets 0.005, 0.01, 0.02, 0.05, 0.1, 0.2, 0.5, 1, 5 s |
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
| `carmona_inference_body_refused_total` | counter | none | Requests refused with `503 server_busy` because the budget had no room |
| `carmona_inference_models_age_seconds` | gauge | none | Seconds since the last good read of model-service's list |
| `carmona_inference_models` | gauge | `source` (`configured`, `registered`) | Models in the roster |
| `carmona_inference_models_skipped` | gauge | none | Entries the last read refused |
| `carmona_inference_models_refresh_total` | counter | `outcome` (`ok`, `failed`, `inconsistent`) | Reads of the list by how they ended |
| `carmona_usage_seal_lag_seconds` | gauge | none | usage-service: how long the oldest window that is due has waited to be sealed; 0 when none |
| `carmona_billing_debit_lag_seconds` | gauge | none | billing-service: how long the oldest sealed window has waited to be billed; 0 when none |
| `carmona_billing_no_credit_organizations` | gauge | none | billing-service: organizations whose `no_credit` flag is set in Valkey now |
| `carmona_gateway_rate_limit_refused_total` | counter | `route` | gateway-service: requests its rate limiter refused (Micrometer name `carmona.gateway.rate_limit.refused`) |

Three of these need a sentence of their own.

- **`code` of `carmona_inference_requests_total`** is `none` for a request that reached the engine, whatever its end: that is
  `outcome`. For a request refused at admission it is the refusal's code, for example `model_busy`, `resource_unavailable`,
  `rate_limit_exceeded`, `engine_unavailable`, `credit_check_unavailable` or `insufficient_balance`, and `outcome` is `error`.
  So the error share counts admission refusals too. A request that fails to parse or names an unknown model has no `model` to
  be counted under and is not in these numbers; the ordinary HTTP metrics still see it.
- **The body budget** (`carmona.inference.body.budget`, a tenth of the JVM's maximum heap unless set) is what the two `body`
  meters read: each chat request reserves the length it declares before its body is read and gives it back when its exchange
  ends, so the gauge is 0 when nothing is in flight. A body refused for its size (`413 request_too_large`) is read to its end
  and thrown away before the reservation, so it is in neither meter. No alert or panel reads them yet ([gaps](../reference/gaps.md)).
- **The four `carmona_inference_models…` meters** exist only while the model registry is on (`carmona.inference.registry.url` is
  set). Before the first read, the age counts from the start of the process, so a model-service that never answered shows as a
  growing age and not as a missing series ([Inference](../services/inference.md#models-registered-while-the-service-runs)).

The reasoning tokens of a request are not a metric: they travel in the usage event ([Metering](../services/metering.md)), and
`carmona_inference_tokens_total` counts output tokens as the engine did, with the reasoning inside them.

### The three timers that follow a request

They take the same values the request's record stores, so a number read here and the one the app shows for the same request
agree ([Inference](../services/inference.md#the-usage-event-it-produces)).

- **`carmona_inference_ttft_seconds`** runs from the gateway's acceptance to the first token of any kind, reasoning included,
  and only for a streamed request: a whole answer has no first token and leaves no sample. The gateway's own time and the
  receiving of the body are inside it.
- **`carmona_inference_first_output_seconds`** runs from the start of the engine call to that same first token, by `cache`. The
  queue wait is not in it, so a warm prefill can land in the first bucket (under 0.1 s).
- **`carmona_inference_request_seconds`** runs from the gateway's acceptance to the end of every request that reached the
  engine, whatever its end.

The buckets are not Micrometer's defaults: a default timer stops at 30 seconds, and a TTFT past the last bucket is a p99 that
reads as the bucket edge, the one number an operator most needs during an incident. `2` is a bucket because the SLO is "TTFT
at most 2 s"; the exposition writes it `2.0`, which is how a rule selects it (`le="2"` matches nothing). The timers publish
buckets and not client-side quantiles because the quantiles would not aggregate across replicas;
`histogram_quantile()` over the buckets is what the dashboards and rules compute.

### The prompt cache

`carmona_inference_prompt_cache_tokens_total` is the request-level measure of the prefix cache: for each engine run whose final
usage chunk was seen, the prompt tokens served from the engine's cache (`hit`) and the rest (`miss`). It is counted only when
that chunk came, because the engine reports cached tokens only there: a request cut before it would read as a miss for lack of
news. A batch line cut short after the chunk is counted, and so is its re-run. It is not the billed input, which stays
`carmona_inference_tokens_total{kind="input"}`. The hit ratio is the share of `hit` in the sum, by model and mode. Capacity per
card goes with 1 / (1 − ratio), which is why the ratio decides whether one card carries few customers or many for long-prefix
traffic, and why a customer can break it without knowing (a timestamp near the top of a prompt invalidates every block after it).
The customer-side rules are in [the prompt layout contract](../inference/prompt-caching.md).

## No metric carries an organization

This is a rule, not a convention, and the class comment of `Metrics` states it: ids and counts only; an account, an API key,
a request id or a prompt never becomes a tag, and no organization's name does. Per-organization numbers live in usage data, where
they are already scoped by a membership check and already billed from.

One thing the rule has to say precisely. The `model` label of an organization's own deployment is
`org-<organization id>/<name>`, so an organization's **id**, never its name, is part of that label and reaches a metric that way.
The gateway follows the same rule: its refusal counter is tagged with the route and nothing else.

Two reasons. Cardinality: an organization id on a latency timer multiplies every series by the customer count, which is how a
512 MB Prometheus falls over. And privacy: a metric label is the hardest thing in a system to delete, and a per-organization
time series is a record of when a customer was busy.

## A value that cannot be computed is absent, not zero

The lag gauges, the engine gauges, the contract gauge and the reconcile gauge remove their series instead of publishing `0`
or `NaN` when the service cannot compute them: a `0` would say "healthy" about a check that never ran. Each carries a comment
in the Java saying so. Two consequences matter to an operator. A panel with no line means "not known", which is not "fine".
And an alert on such a gauge stays quiet when the gauge is gone, which is why `LagGaugeMissing` exists
([Alerts](alerts.md#laggaugemissing)).

## The reconciliation against the engines' own counters

`Reconciler` is the only thing that can notice usage going missing, and it is why the revenue-integrity dashboard exists. Every
`carmona.inference.reconcile-every` (1 hour), each inference-service replica compares, for each model, the increase of the
engine's token counters, summed over the model's replicas, with the tokens of the events usage-service stored in the same
interval. Input and output are compared separately, and they agree when:

```java
Math.abs(usage - engine) <= Math.max(engine / 200, slack)
```

`engine / 200` is 0.5 %. `slack` is the most tokens that were in flight during the window: the high-water mark of the sum of
the lease weights (input estimate plus `max_tokens`), sampled at every scrape. A request cut by an edge of the window is
counted by the engine and not yet, or no longer, by usage, by at most its weight. When Valkey could not give more than twelve of
the window's samples, nothing is known and the slack becomes the theoretical bound, (slots + queue places) × context window.
Without the second term the check would warn on every window boundary, and an alert that always fires is one nobody reads.

The engine counters are `vllm:prompt_tokens_total` and `vllm:generation_tokens_total`; the first includes cache hits. The first
pass, and the first one after an engine replica restarted (its counter went back), only take readings.

The verdict is published as `carmona_inference_reconcile_mismatch{model}`: `1` when the two disagree, `0` when they agree, and
**absent** until a model has two readings to compare. `GET /actuator/reconcile` on the management port runs the same check on demand.

## The Prometheus and Grafana stack

Both are in `docker/compose.yaml`, pinned by digest, on the internal network, with no published port.
`prometheus` (`prom/prometheus:v3.15.0`) scrapes every 15 s and keeps 15 days of local TSDB in a named volume, capped at 512m and
0.5 cpu. `grafana` (`grafana/grafana:13.2.3`) provisions its datasource, the three dashboards and the Prometheus alert list from
files, capped at 384m and 0.5 cpu. The datasource is provisioned with `manageAlerts: true`: Prometheus owns the rules, Grafana
lists them and their firing state and never copies them.

**Carmona — SLO & golden signals** (`carmona-slo`) has:

- availability, request rate and error share per service;
- TTFT p50, p95 and p99 against the 2 s line, and TTFT goodput, the share of streamed requests whose first token came within
  2 s (`ttft:goodput_5m`, the bucket `le="2.0"`);
- ITL p95 against 100 ms, queue wait p95, and whole-request p95 and p99;
- in-flight against capacity, engine running and waiting, engine KV cache, tokens per second by mode and kind, engine preemptions;
- a prompt cache row: the hit ratio (30 m and 15 m, against the 0.30 line of the alert) and prompt tokens per second split into hit and miss;
- the first output p95 by cache (panel 20), and a row of its own, "Refusal records (best effort: a missing row is not an outage)"
  (row 21), with the records left out by reason (panel 22) and the records lost in the last hour (panel 23, `buffer_full` and
  `post_failed` only: zero is healthy, and `cap` is not counted because it is the designed limit).

**Carmona — service RED** (`carmona-red`) has one repeated row per service: rate by route, error share, duration max and mean.
A selector at the top picks the services; a gateway row by `routeId` follows. **Carmona — revenue integrity** (`carmona-revenue`)
has the 402s served, usage events received against `/v1` requests served, usage events rejected in the last hour (`/usage/events` answering 5xx), and a collapsed row
with the reconciliation mismatches, the seal and debit lag and the organizations with `no_credit` set.

The engine's `/metrics` may want the engine key, and Prometheus expands no environment variable in a scrape config. The
container's entrypoint therefore writes `ENGINE_API_KEY` to `/tmp/engine-key` and then `exec`s Prometheus, which reads it
through `bearer_token_file`. The key is never in a repo file.

## What checks the rules and the dashboards

Two scripts in `docker/` prove the files without a running stack. CI runs both in one step, "Check the rules, their tests and the
dashboards", after "Check the copies agree" and after the modules are fetched (the second script needs the Java source):

- `docker/check-prometheus.sh` checks the config and the rules with `promtool` in the pinned Prometheus image, runs `promtool test rules`
  on `rules.test.yml` (111 test cases) and checks that `inference`, `gateway`, `engine` and `vllm` are scraped through DNS discovery.
  It needs Docker and nothing else.
- `docker/check-dashboards.sh` checks each file in `grafana/dashboards`: valid JSON, a uid, unique panel ids, every panel on the
  `prometheus` datasource with an expression, every expression parsed by `promtool`, and every `carmona_` name a panel or `rules.yml`
  uses found as a string literal in the Java of `api/*/src/main`. A metric renamed in Java therefore fails here and not on the
  operator's screen. It needs `jq` and Docker, writes no file and starts no stack. A name that ends in `_` is taken for a family
  named in prose and passes, so a truncated name inside an expression would pass both `promtool` and this check.

Neither script starts Grafana, so neither proves that a panel draws.

## The access log is a separate concern

It is deliberately not a metric and not an event. `AccessLogFilter` is a `WebFilter` at `Ordered.HIGHEST_PRECEDENCE`, outside the
security chain, so refused requests are recorded too. It writes one JSON line per request to the logger `access`: request id,
method, path without the query string, status, `duration_ms`, the client IP, and whichever of `account_id`, `organization_id` and
`api_key_id` the request had. A client that hangs up before the gateway committed a response is recorded as 499. It skips
`/actuator/**`, because readiness probes are not traffic. `logback-spring.xml` sends that logger to its own rolling file and
nowhere else (`additivity="false"`, so it never reaches stdout) and keeps **184 days** of daily files, about six months, which its
own comment gives as the retention Marco Civil da Internet art. 15 asks for.

The request id is the correlation between services: the gateway sets `X-Request-Id`, and inference-service puts the same value in
its log lines as the key `request_id`, so one search finds both.

## What is not measured

Named rather than papered over. An empty panel that says so is a finding; a substitute metric that animates is a lie.

- **A window read after a database restart.** The window read of a deployment's numbers refuses a window of more than 1,500,000
  records (`carmona.usage.numbers.record-limit`, answered `over_limit`) and every statement is cut at 5 s (`statement_timeout=5000`
  in usage-service's URL, a cut part is named `timeout`). The [Metering page](../services/metering.md#the-window-read) has the
  measurements, among them that the first read after a database restart, with empty buffers, can pass the 5 s. If a read meets
  `timeout` right after a restart, that is the first place to look.
- **Tracing.** No service has a tracing library on its classpath. The `request_id` above is the only thread between the
  gateway's access line and a service's log, and the gateway strips `traceparent`, `tracestate` and `baggage` from inbound
  requests. A real gap with a real cost: an agent, a collector, a backend, a sampling policy.
- **No Alertmanager, no email, no Slack, no PagerDuty.** No destination has been chosen, so firing state in Prometheus and Grafana is the deliverable.
- **Per-service p95 and p99 are not computable.** Micrometer publishes `http_server_requests_seconds` with `_count`, `_sum`
  and `_max` but no `_bucket`, because no service sets `management.metrics.distribution.percentiles-histogram.http.server.requests`.
  The RED dashboard shows max and mean. The inference SLOs are unaffected: those timers declare their own buckets.
- **The gateway's public traffic by route.** The RED dashboard's gateway row reads `spring_cloud_gateway_requests_seconds_*`
  by `routeId`, not `http_server_requests_seconds` by `uri`.
- **KV-cache use on the default stack.** The simulated engine reports `vllm:kv_cache_usage_perc` at 0 unless it runs with
  `--enable-kvcache`, and `docker/compose.yaml` does not set that flag, so the KV panels read a true 0 that means "not modelled". On
  the GPU stack they fill from vLLM. A gauge an engine does not expose stays absent, never 0.
- **No Postgres or Valkey exporter and no long-term storage.** The two things an exporter would show that matter, balance
  against ledger and the `no_credit` flags, are asserted by the services that own them (the flags are also a gauge, above).
- **A panel drawn in a real Grafana on a real engine.** The checks above prove the files, and the engine here is simulated unless the GPU overlay is used.

## Why it is like this

**Rules in Prometheus, not in Grafana.** One definition, one evaluator, one place a firing state can be read.

**Everything provisioned from files.** Datasource, dashboards and the alert list live in `docker/grafana/`; rules live in
`docker/prometheus/rules.yml`. A replaced container loses nothing, and a change is a pull request rather than a click.

**Buckets, not quantiles.** Explicit `le` boundaries make `histogram_quantile()` possible in PromQL, aggregate across replicas,
and let an alert read a share: `ttft:goodput_5m` is the `le="2.0"` bucket divided by the count, which is the goodput definition
the benches already use.

## What would change it

- **A destination for alerts.** Choosing one is a decision, not a default; the rules and their firing state are already there for it.
- **`percentiles-histogram` in each service.** One property per `application.yaml`, and the RED dashboard's max and mean become p95 and p99.
- **Longer metric history, or tracing.** 15 days of local TSDB is enough for one machine; tracing needs a sampling policy, a backend,
  and a decision about the gateway's header stripping.
- **A second replica.** `Reconciler` runs in every inference-service replica and reconciles every model; one reconciler per model,
  with a lock, is the upgrade the code names.

## Where to look

- [Metrics.java](https://github.com/carmonaai/back/blob/main/api/inference-service/src/main/java/ai/carmona/inference/Metrics.java)
  — most metric names, tags and bucket boundaries, with the tag rule in its comment.
- [Reconciler.java](https://github.com/carmonaai/back/blob/main/api/inference-service/src/main/java/ai/carmona/inference/Reconciler.java)
  — the tolerance, the engine counter names and the mismatch gauge.
- [rules.yml](https://github.com/carmonaai/back/blob/main/docker/prometheus/rules.yml) — the recording rules and all twenty-four
  alerts, each with what an operator should do about it.
- [prometheus.yml](https://github.com/carmonaai/back/blob/main/docker/prometheus/prometheus.yml) — the scrape jobs and the 15 s interval.
- [Alerts](alerts.md) — every alert, what it means and what to do.
