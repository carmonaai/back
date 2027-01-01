# Known gaps

**What is missing, ranked by what blocks a paying customer rather than by how long the fix would take, and
labelled for what it is: a defect, a deliberate deferral, or unbuilt scope.**

## What it is

Every honest gap in the platform, in one place, each with the concrete fix and a label that says which kind
of gap it is. The ranking is by customer impact: something that stops money changing hands, or stops a
customer being served at all, ranks above something that makes an engineer's afternoon worse. Effort is not
part of the ranking — a one-line fix that blocks launch outranks a week of work nobody notices.

<figure class="cmn-figure">
<div class="cmn-flow" markdown="0">
<svg viewBox="0 0 760 280" role="img" aria-labelledby="gap-title" aria-describedby="gap-desc"
     xmlns="http://www.w3.org/2000/svg">
  <title id="gap-title">A gap map: what runs, what waits, and what is not there</title>
  <desc id="gap-desc">Three lanes. The top lane is built and a packet runs along its rail: the gateway,
  admission, the relay to the engine, and the path from usage to ledger. The middle lane is deferred with a
  named trigger — the 4 MB batch file cap, Kafka, rolling deploys, console invitations. The bottom lane is unbuilt:
  the payment rail, embeddings and an alerting destination. Neither lower lane has a
  rail or a packet, because nothing runs there.</desc>

  <defs>
    <marker id="gap-arrow-flow" viewBox="0 0 10 10" refX="9" refY="5"
            markerWidth="6" markerHeight="6" orient="auto-start-reverse">
      <path class="cmn-arrow" d="M0 0 L10 5 L0 10 z"/>
    </marker>
  </defs>

  <!-- The rail under the built lane: structure, and the path the packet travels. -->
  <g id="gap-rail" aria-hidden="true">
    <path class="cmn-link" d="M136 94 H732" marker-end="url(#gap-arrow-flow)"/>
    <path class="cmn-link" d="M206 78 V94"/>
    <path class="cmn-link" d="M358 78 V94"/>
    <path class="cmn-link" d="M510 78 V94"/>
    <path class="cmn-link" d="M662 78 V94"/>
  </g>

  <!-- The packet: one journey along the built lane, and no journey anywhere else. -->
  <circle class="cmn-packet cmn-travel" r="5"
          style="offset-path: path('M136 94 H732'); --cmn-travel: 2.2s; --cmn-delay: 0s;"></circle>

  <!-- Lane labels -->
  <g class="cmn-node" id="gap-lane-built" aria-labelledby="gap-lane-built-label">
    <text id="gap-lane-built-label" x="64" y="54">Built</text>
  </g>
  <g class="cmn-node" id="gap-lane-deferred" aria-labelledby="gap-lane-deferred-label">
    <text id="gap-lane-deferred-label" x="64" y="128">Deferred</text>
  </g>
  <g class="cmn-node" id="gap-lane-unbuilt" aria-labelledby="gap-lane-unbuilt-label">
    <text id="gap-lane-unbuilt-label" x="64" y="202">Unbuilt</text>
  </g>

  <!-- Lane 1: built -->
  <g class="cmn-node cmn-node--flow" id="gap-gateway" aria-labelledby="gap-gateway-label">
    <rect x="136" y="30" width="140" height="48" rx="10"/>
    <text id="gap-gateway-label" x="206" y="48">Gateway</text>
    <text class="cmn-sub" x="206" y="64">the only public port</text>
  </g>
  <g class="cmn-node cmn-node--flow" id="gap-admission" aria-labelledby="gap-admission-label">
    <rect x="288" y="30" width="140" height="48" rx="10"/>
    <text id="gap-admission-label" x="358" y="48">Admission</text>
    <text class="cmn-sub" x="358" y="64">buckets, tier caps</text>
  </g>
  <g class="cmn-node cmn-node--flow" id="gap-relay" aria-labelledby="gap-relay-label">
    <rect x="440" y="30" width="140" height="48" rx="10"/>
    <text id="gap-relay-label" x="510" y="48">Relay to engine</text>
    <text class="cmn-sub" x="510" y="64">tokens stream back</text>
  </g>
  <g class="cmn-node cmn-node--flow" id="gap-ledger" aria-labelledby="gap-ledger-label">
    <rect x="592" y="30" width="140" height="48" rx="10"/>
    <text id="gap-ledger-label" x="662" y="48">Usage to ledger</text>
    <text class="cmn-sub" x="662" y="64">billed once</text>
  </g>

  <!-- Lane 2: deferred, with a named trigger -->
  <g class="cmn-node cmn-node--soft" id="gap-objectstore" aria-labelledby="gap-objectstore-label">
    <rect x="136" y="104" width="140" height="48" rx="10"/>
    <text id="gap-objectstore-label" x="206" y="122">Batch file size</text>
    <text class="cmn-sub" x="206" y="138">cap is 4 MB</text>
  </g>
  <g class="cmn-node cmn-node--soft" id="gap-kafka" aria-labelledby="gap-kafka-label">
    <rect x="288" y="104" width="140" height="48" rx="10"/>
    <text id="gap-kafka-label" x="358" y="122">Kafka</text>
    <text class="cmn-sub" x="358" y="138">a second consumer</text>
  </g>
  <g class="cmn-node cmn-node--soft" id="gap-replica" aria-labelledby="gap-replica-label">
    <rect x="440" y="104" width="140" height="48" rx="10"/>
    <text id="gap-replica-label" x="510" y="122">Rolling deploy</text>
    <text class="cmn-sub" x="510" y="138">waits for Kubernetes</text>
  </g>
  <g class="cmn-node cmn-node--soft" id="gap-invites" aria-labelledby="gap-invites-label">
    <rect x="592" y="104" width="140" height="48" rx="10"/>
    <text id="gap-invites-label" x="662" y="122">Console invites</text>
    <text class="cmn-sub" x="662" y="138">waits for hosting</text>
  </g>

  <!-- Lane 3: unbuilt -->
  <g class="cmn-node cmn-node--danger" id="gap-payments" aria-labelledby="gap-payments-label">
    <rect x="136" y="178" width="140" height="48" rx="10"/>
    <text id="gap-payments-label" x="206" y="196">Payment rail</text>
    <text class="cmn-sub" x="206" y="212">credit is a grant</text>
  </g>
  <g class="cmn-node cmn-node--danger" id="gap-embeddings" aria-labelledby="gap-embeddings-label">
    <rect x="288" y="178" width="140" height="48" rx="10"/>
    <text id="gap-embeddings-label" x="358" y="196">/v1/embeddings</text>
    <text class="cmn-sub" x="358" y="212">chat, pictures, models</text>
  </g>
  <g class="cmn-node cmn-node--danger" id="gap-alerting" aria-labelledby="gap-alerting-label">
    <rect x="440" y="178" width="140" height="48" rx="10"/>
    <text id="gap-alerting-label" x="510" y="196">Alerting</text>
    <text class="cmn-sub" x="510" y="212">no destination chosen</text>
  </g>
</svg>
</div>
<figcaption>The top lane is the only one with a rail, because it is the only one a request can travel
today: gateway, admission, relay, and the path from usage into the ledger. The middle lane holds shortcuts
that were deferred on purpose, each with a trigger written down. The bottom lane holds capabilities that do
not exist at all. A red outline marks a box in the bottom lane; the label inside it says what is missing.</figcaption>
</figure>

<div class="cmn-legend">
  <span><i class="is-flow"></i> built, and a packet travels it (solid)</span>
  <span><i class="is-async"></i> nothing there; no rail and no packet</span>
  <span>red outline: unbuilt, and the label inside says what is missing</span>
</div>

1. The top lane is what is built, and the only lane with a rail: gateway, admission, the relay to the engine, and the path from usage into the ledger — in the order a request meets them.
2. The middle lane is deliberately deferred: each box names what it waits for, so nothing there is waiting on somebody's memory.
3. The bottom lane is unbuilt: no rail and no packet, because the capability does not exist yet.
4. A box moves up a lane when its work lands. The lane a box sits in is the honest answer to "does this exist today?", and it is the first thing a reader should check before assuming a capability is present.

## The ranking, and what the ranking is not

Three tiers, in the order below: **what blocks taking money from anyone**, **what blocks the second
customer or the second engineer**, and **recorded ceilings that block nothing today**. Nothing here is
estimated in weeks, because an estimate is a different kind of number and this page is about impact.

One caveat about the sources. The ranked list the first draft started from is a snapshot from 2026-10-04, and the code has moved since: the flood brake now answers an OpenAI-shaped 429 from a shared Valkey bucket, the `api-keys/{id}/rotate` route and the customer balance and usage routes exist at the gateway, an expired key is refused from the cache, waiting requests are ordered by the virtual token counter, and a paying tier waits for a slot instead of taking an instant 429. Those are not listed below as open, and [which notes to trust](status.md) records where each source lags. Where a gap turned out to be already closed, the entry says so rather than keeping a stale row alive.

## 1 · What blocks taking money from anyone

| # | The gap | Kind | The concrete fix |
|---|---|---|---|
| 1 | **No payment rail.** Credit enters the system only through `POST /billing/grants`, an internal, idempotent staff call; there is no way for a stranger to pay | unbuilt scope, and an open decision | Choose a PSP and an NFS-e provider, then treat the webhook as a hint and re-fetch the charge before crediting the balance — [Billing](../services/billing.md) has the current grant path |
| 3 | **No DPA, acceptable-use policy, ROPA or named data-protection contact, and no decided retention periods** | unbuilt scope, waiting on counsel and on an operator decision | The plan's "before real customer data reaches any GPU" checklist, plus a retention decision per data class |
| 4 | **No Alertmanager, so nothing pages anybody.** Prometheus evaluates the rules and Grafana shows their firing state; no destination has been chosen | deliberate deferral | Pick a destination. The rules, the metrics and the on-demand `GET /actuator/reconcile` already exist — [Observability](../operations/observability.md) explains them and [Alerts](../operations/alerts.md) lists each rule |
| 7 | **No Kubernetes, so no rolling deploy and no availability target that means anything.** The stack runs one replica of each service by default; `INFERENCE_REPLICAS` and `GATEWAY_REPLICAS` start several in compose, which is what the fleet drills use | unbuilt scope, platform decision deferred | The phase-7 decision: Kubernetes with KEDA autoscaling and nginx at the edge. The observability half is already provisioned from files in `docker/` |
| 8 | **Tracing is not wired.** No `micrometer-tracing`, no OpenTelemetry agent or collector, no backend; the request id (header and access log line) is the only correlation | deliberate deferral that became permanent | The OTel Java agent in each image with `OTEL_EXPORTER_OTLP_ENDPOINT` and a 0.1 sampler, body and header capture off — and a backend to look at |
| 9 | **Batch files are capped at 4 MB**; OpenAI allows 200 MB, so a real batch upload fails at the gateway. The files are in S3-compatible object storage and are kept 7 days as shipped (`carmona.batch.file-retention`) | deliberate deferral | Raise the cap. It is one setting ([Configuration](../operations/configuration.md#gateway-service)), `carmona.gateway.request-body.max-size` (a chat completion has its own, `chat-max-size`), and batch-service's multipart limits (4MB) have to rise with it; [Batch API design](../operations/batch-api.md) covers the rest of the surface. Production does not offer batch at all while `batch-enabled` is false ([ADR 0009](../decisions/0009-the-batch-api-is-built-and-hidden-in-production.md)) |
| 10 | **`POST /v1/embeddings` does not exist.** `/v1` of inference-service has four routes: `POST /v1/chat/completions`, `POST /v1/images/generations`, `GET /v1/models` and `GET /v1/models/{id}`, so any other OpenAI path is not served (its fifth route, `GET /internal/in-flight`, is internal and there only with the registry on) — see [Inference](../services/inference.md) | unbuilt scope, out of scope until there is a reason | A decision first, then an engine that serves it. Note that a batch file whose `endpoint` is `/v1/embeddings` is already refused at creation with `invalid_line` |

## 2 · What blocks the second customer, or the second engineer

| # | The gap | Kind | The concrete fix |
|---|---|---|---|
| 12 | **Invitations are not built, and the SMTP credentials for a real provider wait for hosting.** An organization's manager can add an account that already exists, by its email, as a member; nobody is mailed and there is no way to invite someone who has no account. Registration, verification, reset and the "already registered" notice all work, through Mailpit in compose | unbuilt scope | Invitations, and a real SMTP provider — the mail path itself already exists |
| 14 | **Per-service p95/p99 is not computable**: Micrometer publishes `http_server_requests_seconds` with `_count`, `_sum` and `_max` and no `_bucket` | deliberate deferral, recorded with the exact property | `management.metrics.distribution.percentiles-histogram.http.server.requests: true` in each `api/*/application.yaml`. The inference SLOs are unaffected; those timers publish their own buckets |
| 16 | **The gateway's `uri` tag is `UNKNOWN` for every public request**, so `http_server_requests_seconds` cannot break public traffic down by route | deliberate deferral | Set the route pattern on the exchange in gateway-service; the gateway's own `spring_cloud_gateway_requests_seconds_count{routeId,…}` covers route-level RED meanwhile |
| 18 | **vLLM's own key protects only `/v1`, `/v2`, `/inference` and `/cohere`**; `/invocations`, `/pause`, `/abort_requests` and `/update_weights` ask no key. The agent's door closes them to the network on an own machine and on a rented one. Still open: an engine run without the agent on a network that is not internal; a process or another container on the machine itself; an engine an older agent started, until it is started again | deliberate deferral | A path allowlist at the edge of any other host where the engine is not on an internal network |
| 19 | **The bench's workers ignore `retry-after-ms`.** The service side is fixed — a paying tier now waits up to 1.5 s for a slot — but `docker/bench.sh`'s curl workers retry immediately, so a start race can still show a goodput number the service did not cause | deliberate deferral, offered as the next fix | Make the bench workers honour the header, as an SDK does, and re-run the three-tier check |

## 3 · Recorded ceilings that block nothing today

These rows, 22 to 28, 30, 32 to 38, 40 to 43, 45, 46, 49 to 56, 58 to 67, 76 to 79, 81 to 89, 95 to 97 and 99 to 171, are on [Known gaps: recorded ceilings](gaps-ceilings.md). They are a ceiling, a deferral or a defect that blocks nothing today, and each has its fix and its trigger.

## 4 · Closed rows

The numbers above are ids: a row that closed keeps its number and leaves the list, so a link to "row 6" still means the same thing. These are the ones this page used to carry and the code has since closed.

| # | What the row said | What the code does now |
|---|---|---|
| 2 | No customer console: the only UI here was `demo/`, and nothing let a customer mint a key, rotate it, read usage or see a balance | The website, in a private repository of its own, is the customer console: it creates, rotates and revokes API keys, and shows usage and the balance, over the console routes of this repository. `demo/` is still the only UI in this one |
| 5 | One engine endpoint per model, no replica routing | A model can list `replicas` (`InferenceProperties.Model`); `lease-take.lua` takes a slot on the replica with room, picked from two random candidates, and a replica that fails its health checks is taken out ([Inference](../services/inference.md)) |
| 6 | In-flight caps live in one JVM's memory | They are slot leases in Valkey, sorted sets `lease:{model}:…` taken, renewed and released by four Lua scripts, with a `lease-ttl` of 30 s; what stays in each JVM's memory is a working copy (the virtual in-flight token counters and the leases that JVM holds), not the cap itself ([ADR 0001](../decisions/0001-slot-leases-in-shared-store.md)) |
| 11 | Password-reset mail has no per-email throttle | At most 3 unspent reset links per account in one hour; the next request mails nothing and answers the same (`AccountService`, `MAX_RESETS`) |
| 13 | No `last_used_at` on API keys, so a customer could not tell which key is safe to revoke | auth-service stamps the key at its lookup, at most once a minute; the gateway's 60 s cache of the lookup already bounds the writes, so no usage event and no write on the request path is needed |
| 15 | Three revenue panels have no metric behind them | `UsageGauges` publishes `carmona_usage_seal_lag_seconds`; `BillingGauges` publishes `carmona_billing_debit_lag_seconds` and `carmona_billing_no_credit_organizations` |
| 17 | Two advisories against pinned versions were never checked: a vLLM error-message path leak and a Netty request-smuggling family | Checked in the GitHub Advisory Database on 2026-12-24: neither applies. The path leak is `GHSA-hwrm-c4cx-rf4j`, fixed in vLLM 0.26.0, and the pinned image is 0.35.0. The request-smuggling advisories (`GHSA-pwqr-wmgm-9rr8`, `GHSA-fghv-69vj-qj49`, `GHSA-38f8-5428-x5cv`, `GHSA-xxqh-mfjm-7mv9`, `GHSA-m4cv-j2px-7723`, `GHSA-v8h7-rr48-vmmv`) are all fixed by Netty 4.2.13.Final; gateway-service and inference-service run 4.2.19.Final, and of the other services only auth-service and billing-service carry Netty at all, 4.2.15.Final from Spring Boot and without its HTTP codec. The check was of these two only |
| 20 | The engine gauges refresh once an hour | inference-service scrapes its replicas' `/metrics` every 5 s (`scrape-every`) |
| 21 | A new organization can call `/v1` until its first debit | A new organization starts with a zero balance, which is out of credit: its first call to a public model gets a 402 until a grant lifts it (`BillingService.open`) |
| 29 | A cancelled stream on the CPU engine is estimated | There is no CPU engine in the code; the engine is vLLM, or the simulator that stands in for it ([ADR 0002](../decisions/0002-gpu-engines-only-simulator-for-dev-and-ci.md)) |
| 31 | `BillingJobs` logged only the exception class, which hid the cause | Its warnings name the class of the root cause too |
| 39 | A streamed request to an engine that answers 200 and sends no event was a 200 with an empty stream, billed as `ok` on the input estimate | A stream that ends with no event, or with `[DONE]` alone, is the engine's failure: 502 `engine_error`, an `error` event that nobody is billed for ([the usage event](../services/inference-usage-event.md)) |
| 44 | An organization with no credit cannot call its own model | At zero credit the gateway lets chat, picture requests and the model reads through with `credit: none`, and inference-service refuses public models only ([the credit gate](../services/gateway.md#the-credit-gate-and-the-brake-that-does-not-gate)) |
| 47 | A request or a usage event with no tier threw a `NullPointerException`, a 500 | batch-service and inference-service answer 401 `invalid_api_key` for a request with no tier, and usage-service 400 for an event with none |
| 48 | No alert rule read the two counters of the launch pipeline | `DeploymentFailed` and `OrphanEngineStopped` read them ([Alerts](../operations/alerts.md)) |
| 57 | No alert rule read the meter's gauge or its failures counter | `MeterFailing` and `MeterLagHigh` read them ([Alerts](../operations/alerts.md)) |
| 80 | The price ceiling of a launch or a resume was compared before the call, in the MCP server, so a price that changed in between was charged at the new one | Both routes take `maxPricePerHourMicroUsd` and refuse a rented machine above it, `price_changed` ([launch](../api/reference-usage.md#post-organizationsorgdeploymentslaunch)); the ceiling is held again at the rent and on the running machine. Without one, the rent allows one cent an hour over the price of the launch and the running machine one cent more |
| 98 | Once, in CI, a request to the gateway got no answer within 10 s, and the cause was not known | The cause was reactor-netty 1.3.6, which Spring Boot 4.1.0 brings: it could stop reading a kept-alive connection. gateway-service and inference-service now run 1.3.8, with the Netty it needs, in place of the parent's ([decision](decisions.md)), and `McpIT` and `BodyDrainIT` each hold a test of it |

What else is not built, and what the observability work chose to leave out, is on [What is not built](not-built.md).

## Why it is like this

- **A gap is labelled by kind, because "future work" flattens three different things.** A **defect** is a bug
  and should be fixed. A **deliberate deferral** is a decision with a trigger, and it should be revisited when
  the trigger fires rather than when somebody notices the note. **Unbuilt scope** is a product that does not
  exist, and the only question worth asking is whether to build it at all.
- **A deferral is not a defect.** Row 9 (the 4 MB batch file cap) and row 28 (the proxy is not trusted until its network is listed) are
  shortcuts taken on purpose, with their ceilings written into the code as `ponytail:` comments. Calling them
  bugs would make the honest rows harder to find.
- **Dates are kept because a closed gap is information.** "This was broken and now is not" is worth as much to the next engineer as an open row, so a closed gap stays on the page for a while instead of vanishing.
- **Nothing is worked around in a dashboard.** Where a panel has no metric behind it, the panel is empty and says which metric it is waiting for, rather than animating a substitute.

## What would change it

A gap leaves this page when the code changes, and the rows name their own triggers: a hosting decision closes rows 12 and 28 and unblocks row 18; a payment provider closes row 1; an alerting destination closes rows 4 and 26 at once; and the legal checklist closes row 3, the only row here that no amount of engineering can close.

## Where to look

- [docker/prometheus/rules.yml](https://github.com/carmonaai/back/blob/main/docker/prometheus/rules.yml) — the alerts that fire into nothing.
- [docker/revenue-check.sh](https://github.com/carmonaai/back/blob/main/docker/revenue-check.sh) — the check that exits non-zero when the books and the ledger disagree.
