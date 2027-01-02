# Observability

This page explains what Carmona measures, what the numbers mean and, with the same weight, what is not measured yet.
Prometheus and Grafana run inside the compose network and are provisioned entirely from files in `docker/`. Which alert
fires on what, and what to do about it, is on [Alerts](alerts.md). To open Grafana and Prometheus on your own machine, follow
[Run it on your machine](../start/run-locally.md#8-open-grafana-prometheus-and-mailpit).

<figure class="cmn-figure">
<div class="cmn-flow" markdown="0">
<svg viewBox="0 0 760 280" role="img" aria-labelledby="dobs-title" aria-describedby="dobs-desc"
     xmlns="http://www.w3.org/2000/svg">
  <title id="dobs-title">A metric's path from the service to an alert nobody is sent</title>
  <desc id="dobs-desc">inference-service publishes its indicators on the management port; the engine exposes
  its own counters. Prometheus scrapes both every fifteen seconds and evaluates its rule file every sixty
  seconds, producing recording rules and thirty alerts. Grafana draws provisioned dashboards and lists those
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
    <text class="cmn-sub" x="410" y="118">30 alerts</text>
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
<figcaption>Step 1 is inference-service's own indicators on <code>:8081/actuator/prometheus</code>; step 2 is Prometheus
scraping them every 15 s; step 3 is the rule file, evaluated every 60 s; step 4 is Grafana drawing the
provisioned dashboards and listing the Prometheus alert rules. The second input is the engine's own <code>/metrics</code>,
scraped directly. The queue-depth alert reads it, but also inference-service's queue-places gauge, so it is quiet while that is not published.
Step 5 is where it stops: a firing rule reaches no destination, because none has been chosen.</figcaption>
</figure>

<div class="cmn-legend">
  <span><i class="is-flow"></i> a metric travelling (solid)</span>
  <span><i class="is-async"></i> a scrape or a scheduled evaluation (dotted)</span>
  <span><i class="is-accent"></i> the observability stack (teal outline)</span>
</div>

1. **Every service publishes on its management port**, `:8081/actuator/prometheus`, which is never published to the host
   and never routed. inference-service adds the `carmona_*` indicators ([Metrics reference](metrics.md)); usage-service, billing-service,
   gateway-service, mcp-service, auth-service and account-service add one or two meters each, and deployment-service seven. No other service defines a meter of its own.
2. **Prometheus scrapes every 15 s**: fourteen jobs, one per service (eleven), one per engine kind (`engine` is the simulator,
   `vllm` the real engine) and Prometheus itself. `inference`, `gateway` and the engines are found through DNS, one target per replica.
3. **`rules.yml` is evaluated once a minute** (the file sets no interval, so Prometheus's default applies). It has eleven
   groups with thirteen recording rules and thirty alerts.
4. **Grafana draws three provisioned dashboards** and lists the alert rules and their state. Dashboards are files
   (`allowUiUpdates: false`), so a change made in the browser does not survive the next restart.
5. **Nothing leaves the machine.** There is no Alertmanager and no destination, so a firing rule is a colour on a
   dashboard and an entry in a list, and the operator has to be looking.

## What it is

Two halves that fail independently. The **service** half is Micrometer in the services, publishing timers with explicit
histogram buckets, counters and gauges. The **stack** half is Prometheus, Grafana and a rules file, all provisioned from
`docker/`. The stack half works when the service half publishes nothing, with one exception: the engine's own counters
(`vllm:num_requests_running`, `vllm:num_requests_waiting`, `vllm:kv_cache_usage_perc`) are scraped from the engine itself, and
the rules in the `engine` group read them. The exception is `EngineQueueSustained`, which also needs the
`carmona_engine_queue_places` gauge of inference-service and stays quiet without it.

## The metrics Carmona publishes

The list of every metric, with its kind, tags and meaning, is on [Metrics reference](metrics.md): the table, the three timers that follow a
request and the prompt-cache counter. Every name there is a string literal in the Java, and `docker/check-dashboards.sh` fails when a
dashboard or rule names one that is not.

## No metric carries an organization

This is a rule, and the class comment of `Metrics` states it: an account, an API key, a request id or a prompt never becomes a
tag, and no organization's name does. Per-organization numbers live in usage data, where a membership check already scopes them.

One thing the rule has to say precisely. The `model` label of an organization's own deployment is
`org-<organization id>/<name>`, so an organization's **id**, never its name, is part of that label and reaches a metric that way.
The gateway follows the same rule: its refusal counter is tagged with the route and nothing else.

Two reasons. Cardinality: an organization id on a latency timer multiplies every series by the customer count. And privacy: a
metric label is the hardest thing in a system to delete, and a per-organization series is a record of when a customer was busy.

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
Math.abs(usage - engine) <= Math.max(Math.max(engine / 200, slack), PLATFORM_TOKENS)
```

`engine / 200` is 0.5 %. `slack` is the most tokens that were in flight during the window: the high-water mark of the sum of
the lease weights (input estimate plus `max_tokens` counted at 8,192 at most, the sum at most the context window), sampled at every scrape. A request cut by an edge of the window is
counted by the engine and not yet, or no longer, by usage, by about its weight; an answer longer than the 8,192 its weight counts can be cut by
more and raise a warning that means nothing. When Valkey could not give more than twelve of
the window's samples, nothing is known and the slack becomes the theoretical bound, (slots + queue places) × context window.
Without the second term the check would warn on every window boundary.
`PLATFORM_TOKENS` is 1,024, for the platform's own requests, which an engine counts and no usage record holds: after a launch, a resume or a change of model the deployment service asks for one answer of 256 tokens to [measure the engine's speed](../services/deployment.md#a-launch), and the checks before `serving` ask for up to 8. So a difference of at most 1,024 tokens never warns, and a real loss under that in an hour is not seen.

The engine counters are `vllm:prompt_tokens_total` and `vllm:generation_tokens_total`; the first includes cache hits (llama.cpp's `llamacpp:prompt_tokens_total` leaves them out, so its prompt count is that family plus `llamacpp:prompt_tokens_cached_total`). The first
pass, and the first one after an engine replica restarted (its counter went back), only take readings. The names are one table per
engine word, and the comparison is made for vLLM only: a basalt or llama.cpp engine is scraped for its running, waiting and prefix cache figures and
its token counters are not compared with usage until they are measured, so the verdict stays absent for its model. A figure an engine
does not report (basalt and llama.cpp have no cache fill) is absent, never 0. An `omni` or `sdcpp` engine, which creates images, has an
empty table: inference-service reads none of its figures and compares nothing of it. A transcription model is scraped like any other, and its token counters are not compared either: its usage events have no tokens.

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
  2 s (`ttft:goodput_5m`);
- ITL p95 against 100 ms, queue wait p95, and whole-request p95 and p99;
- in-flight against capacity, the engine's running, waiting, KV cache and preemptions, and tokens per second;
- a prompt cache row: the hit ratio (30 m and 15 m, against the 0.30 line of the alert) and the prompt tokens split into hit and miss;
- the first output p95 by cache, and a row of its own, "Refusal records (best effort: a missing row is not an outage)", with
  the records left out by reason and the records lost in the last hour (`buffer_full` and `post_failed` only, because `cap` is the designed limit).

**Carmona — service RED** (`carmona-red`) has one repeated row per service: rate by route, error share, duration max and mean,
and a gateway row by `routeId`. The error share of both boards leaves the 503 `model_switching` of a
[change of model](../services/deployment.md#the-change-of-model) out of inference-service's share, as [`ErrorShareHigh`](alerts.md#errorsharehigh)
does. The count of those refusals names no route, so on the service RED board chat, embeddings and rerank are one line of the error share.
The gateway relays those answers and cannot tell them apart, so its share counts them. **Carmona — revenue integrity** (`carmona-revenue`) has the 402s served, the usage reports
stored against the `/v1` requests answered 2xx, the reports not stored in the last hour (any answer but 2xx), and a collapsed row with the
reconciliation mismatches, the seal and debit lag and the organizations with `no_credit` set.

The engine's `/metrics` may want the engine key, and Prometheus expands no environment variable in a scrape config. The
container's entrypoint therefore writes `ENGINE_API_KEY` to `/tmp/engine-key` and then `exec`s Prometheus, which reads it
through `bearer_token_file`. The key is never in a repo file.

## What checks the rules and the dashboards

Two scripts in `docker/` prove the files without a running stack. CI runs both in one step, "Check the rules, their tests and the
dashboards", after "Check the copies agree" and after the modules are fetched (the second script needs the Java source):

- `docker/check-prometheus.sh` checks the config and the rules with `promtool` in the pinned Prometheus image, runs `promtool test rules`
  on `rules.test.yml` (141 test cases) and checks that `inference`, `gateway`, `engine` and `vllm` are scraped through DNS discovery.
  It needs Docker and nothing else.
- `docker/check-dashboards.sh` checks each file in `grafana/dashboards`: valid JSON, a uid, unique panel ids, every panel on the
  `prometheus` datasource with an expression, every expression parsed by `promtool`, and every `carmona_` name a panel or `rules.yml`
  uses found as a string literal in the Java of `api/*/src/main`, and that a case of `rules.test.yml` evaluates the error share panel of the service RED board, its expression word for word. A metric renamed in Java therefore fails here and not on the
  operator's screen. It needs `jq` and Docker and starts no stack. A name that ends in `_` is taken for a family named in
  prose and passes.

Neither script starts Grafana, so neither proves that a panel draws.

## The access log is a separate concern

It is deliberately not a metric and not an event. `AccessLogFilter` is a `WebFilter` at `Ordered.HIGHEST_PRECEDENCE`, outside the
security chain, so refused requests are recorded too. It writes one JSON line per request to the logger `access`: request id,
method, path without the query string, status, `duration_ms`, the client IP, and whichever of `account_id`, `organization_id`,
`api_key_id` and `personal_token_id` the request had. A client that hangs up before the gateway committed a response is recorded as 499, and
`/actuator/**` is skipped. `logback-spring.xml` sends that logger to its own rolling file and nowhere else (never stdout) and keeps
**184 days** of daily files, which its own comment gives as the retention Marco Civil da Internet art. 15 asks for.

The request id is the correlation between services: the gateway sets `X-Request-Id`, and inference-service puts the same value in
its log lines as the key `request_id`, so one search finds both.

## What is not measured

Named rather than papered over. An empty panel that says so is a finding; a substitute metric that animates is a lie.

- **A window read that is too large or too slow.** The window read of a deployment's numbers ([Metering reads](../services/metering-reads.md#the-window-read)) refuses a window of more than 1,500,000
  records (`carmona.usage.numbers.record-limit`, answered `over_limit`) and every statement is cut at 5 s (`statement_timeout=5000`
  in usage-service's URL, a cut part is named `timeout`). Both limits are named in the
  answer, so a cut is visible.
- **Tracing.** No service has a tracing library on its classpath. The `request_id` above is the only thread between the
  gateway's access line and a service's log, and the gateway strips `traceparent`, `tracestate` and `baggage` from inbound requests.
- **Per-service p95 and p99.** Micrometer publishes `http_server_requests_seconds` with `_count`, `_sum` and `_max` but no
  `_bucket`, because no service sets `management.metrics.distribution.percentiles-histogram.http.server.requests`. The RED
  dashboard shows max and mean. The inference timers declare their own buckets and are not affected.
- **KV-cache use on the default stack.** The simulated engine reports `vllm:kv_cache_usage_perc` at 0 unless it runs with
  `--enable-kvcache`, and `docker/compose.yaml` does not set that flag, so the KV panels read a 0 that means "not modelled". On
  the GPU stack they fill from vLLM.
- **No Postgres or Valkey exporter and no long-term storage.** Balance against ledger is asserted by the service that owns it,
  and the `no_credit` flags are a gauge.
- **A panel drawn in a real Grafana on a real engine.** The checks above prove the files, and the engine here is simulated unless the GPU overlay is used.

## Why it is like this

**Rules in Prometheus, not in Grafana.** One definition, one evaluator, one place a firing state can be read.

**Everything provisioned from files.** A replaced container loses nothing, and a change is a pull request rather than a click.

**Buckets, not quantiles.** Explicit `le` boundaries aggregate across replicas and let an alert read a share:
`ttft:goodput_5m` is the `le="2.0"` bucket divided by the count.

## Where to look

- [Metrics.java](https://github.com/carmonaai/back/blob/main/api/inference-service/src/main/java/ai/carmona/inference/Metrics.java)
  — most metric names, tags and bucket boundaries, with the tag rule in its comment.
- [Reconciler.java](https://github.com/carmonaai/back/blob/main/api/inference-service/src/main/java/ai/carmona/inference/Reconciler.java)
  — the tolerance, the engine counter names and the mismatch gauge.
- [rules.yml](https://github.com/carmonaai/back/blob/main/docker/prometheus/rules.yml) — the recording rules and all thirty
  alerts, each with what an operator should do about it.
- [prometheus.yml](https://github.com/carmonaai/back/blob/main/docker/prometheus/prometheus.yml) — the scrape jobs and the 15 s interval.
- [Alerts](alerts.md) — every alert, what it means and what to do.
