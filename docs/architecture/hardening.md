# Hardening overrides

## What it is

The project's architecture follows six rules that **win wherever they conflict with
a simpler default**: Argon2id instead of a bare hash, RS256 with a locally verified JWKS instead of a symmetric token
checked on every request, a timeout plus a breaker plus a bulkhead on every service-to-service call, paged
collections with a maximum, pinned and non-root containers, and a management port that is never published
and never routed. This page is the concrete evidence for each one, in the order a request meets them; a seventh rule, the shared secret of the internal endpoints, is the last section.

## One request, six overrides

<figure class="cmn-figure">
<div class="cmn-flow" markdown="0">
<svg viewBox="0 0 760 280" role="img" aria-labelledby="hard-title" aria-describedby="hard-desc"
     xmlns="http://www.w3.org/2000/svg">
  <title id="hard-title">The six hardening overrides in the order a request meets them</title>
  <desc id="hard-desc">A request meets the container it runs in, the Argon2id password check at login, the RS256 token verified from a cached JWKS, the timeout, breaker and bulkhead on every outbound call, the paged read with a maximum size, and a management port it never reaches.</desc>

  <defs>
    <marker id="hard-arrow-flow" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="6" markerHeight="6" orient="auto-start-reverse"><path class="cmn-arrow" d="M0 0 L10 5 L0 10 z"/></marker>
  </defs>

  <!-- Stations in reading order: 1 container, 2 password, 3 token, 4 outbound call, 5 read, 6 management. -->
  <g id="hard-hops">
    <path id="hard-hop1" class="cmn-link cmn-link--flow" d="M114 132 H144" marker-end="url(#hard-arrow-flow)"/>
    <path id="hard-hop2" class="cmn-link cmn-link--flow" d="M240 132 H270" marker-end="url(#hard-arrow-flow)"/>
    <path id="hard-hop3" class="cmn-link cmn-link--flow" d="M366 132 H396" marker-end="url(#hard-arrow-flow)"/>
    <path id="hard-hop4" class="cmn-link cmn-link--flow" d="M492 132 H522" marker-end="url(#hard-arrow-flow)"/>
    <path id="hard-hop5" class="cmn-link cmn-link--flow" d="M618 132 H648" marker-end="url(#hard-arrow-flow)"/>
  </g>

  <g class="cmn-node cmn-node--entry cmn-node--flow cmn-step" id="hard-container" style="--i: 0;" aria-labelledby="hard-container-label">
    <rect x="18" y="100" width="96" height="64" rx="10"/><text id="hard-container-label" x="66" y="124">Container</text>
    <text class="cmn-sub" x="66" y="144">non-root, pinned</text></g>
  <g class="cmn-node cmn-node--flow cmn-step" id="hard-password" style="--i: 1;" aria-labelledby="hard-password-label">
    <rect x="144" y="100" width="96" height="64" rx="10"/><text id="hard-password-label" x="192" y="124">Passwords</text>
    <text class="cmn-sub" x="192" y="144">Argon2id</text></g>
  <g class="cmn-node cmn-node--flow cmn-step" id="hard-token" style="--i: 2;" aria-labelledby="hard-token-label">
    <rect x="270" y="100" width="96" height="64" rx="10"/><text id="hard-token-label" x="318" y="124">Tokens</text>
    <text class="cmn-sub" x="318" y="144">RS256 + JWKS</text></g>
  <g class="cmn-node cmn-node--flow cmn-step" id="hard-call" style="--i: 3;" aria-labelledby="hard-call-label">
    <rect x="396" y="100" width="96" height="64" rx="10"/><text id="hard-call-label" x="444" y="124">Outbound call</text>
    <text class="cmn-sub" x="444" y="144">timeout, breaker</text></g>
  <g class="cmn-node cmn-node--flow cmn-step" id="hard-read" style="--i: 4;" aria-labelledby="hard-read-label">
    <rect x="522" y="100" width="96" height="64" rx="10"/><text id="hard-read-label" x="570" y="124">Collections</text>
    <text class="cmn-sub" x="570" y="144">paged, max 100</text></g>
  <g class="cmn-node cmn-node--soft cmn-step" id="hard-management" style="--i: 5;" aria-labelledby="hard-management-label">
    <rect x="648" y="100" width="96" height="64" rx="10"/><text id="hard-management-label" x="696" y="124">Management</text>
    <text class="cmn-sub" x="696" y="144">never published</text></g>

  <circle class="cmn-packet cmn-travel" r="5" style="offset-path: path('M114 132 H144'); --cmn-travel: 0.4s; --cmn-delay: 0s;"/>
  <circle class="cmn-packet cmn-travel" r="5" style="offset-path: path('M240 132 H270'); --cmn-travel: 0.4s; --cmn-delay: 0.25s;"/>
  <circle class="cmn-packet cmn-travel" r="5" style="offset-path: path('M366 132 H396'); --cmn-travel: 0.4s; --cmn-delay: 0.5s;"/>
  <circle class="cmn-packet cmn-travel" r="5" style="offset-path: path('M492 132 H522'); --cmn-travel: 0.4s; --cmn-delay: 0.75s;"/>
  <circle class="cmn-packet cmn-travel" r="5" style="offset-path: path('M618 132 H648'); --cmn-travel: 0.4s; --cmn-delay: 1s;"/>

  <rect class="cmn-label-plate" x="300" y="52" width="240" height="16" rx="4"/><text class="cmn-label" x="420" y="64">one request, in the order it meets them</text>
  <rect class="cmn-label-plate" x="240" y="188" width="200" height="16" rx="4"/><text class="cmn-label" x="340" y="200">station 2 happens once, at login</text>
  <rect class="cmn-label-plate" x="552" y="188" width="196" height="16" rx="4"/><text class="cmn-label" x="650" y="200">station 6 is off the request path</text>
</svg>
</div>
<figcaption>The container is fixed before anything runs (step 1), the password is checked once at login
(step 2), and every console request after that is authenticated from a locally verified token (step 3);
steps 4 and 5 bound what a service may spend on a peer and on a read, and step 6 is the port the request
never reaches.</figcaption>
</figure>

<div class="cmn-legend">
  <span><i class="is-flow"></i> the request path, and the checks on it (solid)</span>
  <span>station 6 sits outside the path: metrics are scraped on the internal network</span>
</div>

1. **The container is non-root and pinned by digest** — two build stages, uid 10001, no `latest` tag.
2. **A password is checked by Argon2id, in account-service only**; no `Out` record carries the hash.
3. **A token is an RS256 JWT, verified at the gateway** against a cached JWKS, with no per-request call to
   auth-service and no shared secret that could sign one.
4. **Every service-to-service call has a timeout, a breaker and a bulkhead**, so a slow peer is refused, not
   queued. The engine call has a timeout, a bounded pool and the replica gate instead,
   and the calls of mcp-service to the gateway have their timeouts and no breaker or bulkhead.
5. **A collection is paged with a maximum**: `page`/`size`, default 20, ceiling 100 in each service that pages a list.
6. **Actuator and Prometheus answer on port 8081**, unpublished by any container and unrouted by the gateway.

## 1 · The container (override 5)

Every service's Dockerfile is the same 17 lines (the gateway's has one more: the directory of the access
log): a build stage and a runtime stage from the *same* digest-pinned base, a layered jar extraction, and an
unprivileged `USER`.

```dockerfile
FROM eclipse-temurin:25-jre-noble@sha256:398f810215757dc1926390014272579fb0e57c41ef1c8aa4f64ae761613a168b
RUN useradd --system --uid 10001 app
USER app
```

Compose pins every image it pulls by digest the same way (`postgres:17.11-bookworm`, `valkey/valkey:9.0.6`,
`vllm/vllm-openai:v0.35.0` in the GPU overlay, `prom/prometheus:v3.15.0`). The one image it does not pull is
the simulator engine, which is built locally and never pulled. Readiness is a real check: bash opens a socket to
`127.0.0.1:8081` and greps `/actuator/health/readiness` for `UP`, because the JRE image has no `curl`.
**The Kubernetes half of this override is not built** — no manifest exists, and the only resource limits are
`mem_limit` on the engines, the replica picker, the tools container, Prometheus and Grafana in the base compose file (and `cpus` on the last two). The MinIO and fleet overlays set `mem_limit` on their own containers too.

## 2 · Passwords: Argon2id (override 1)

```java
// OWASP minimum for Argon2id: m=19 MiB, t=2, p=1.
private static final Argon2PasswordEncoder ENCODER = new Argon2PasswordEncoder(16, 32, 1, 19 * 1024, 2);

// Checked when the email is unknown, so a miss costs the same Argon2 run as a hit.
private static final String DUMMY_HASH = ENCODER.encode("carmona-timing-dummy");
```

Salt 16 bytes, hash 32 bytes, parallelism 1, 19 MiB of memory, 2 iterations — the OWASP floor, in
[PasswordHashing.java](https://github.com/carmonaai/back/blob/main/api/account-service/src/main/java/ai/carmona/account/PasswordHashing.java).
`spring-security-crypto` and `bcprov-jdk18on` are its dependencies, and the encoded hash lives in
`AccountModel` only: `AccountOut` carries an id, a name and an email, which is what makes
`GET /accounts/{id}/export` safe to return to its owner. The dummy hash is what stops an unknown email
answering measurably faster than a known one.

A run holds 19 MiB, so at most 4 run at once; a caller waits up to 2 s for a turn and then gets 429
`rate_limit_exceeded` ([account-service](../services/account.md#passwords)). Every hash of the service goes through
that one class.

## 3 · Tokens: RS256, verified locally (override 2)

auth-service signs with a key derived from `carmona.jwt.private-key` (base64 PKCS#8 DER, from the
environment) and publishes the public half at `GET /auth/jwks`; the token lives 15 minutes, and its claims
are ids only — issuer `ai.carmona`, subject = the account id.

```java
NimbusReactiveJwtDecoder decoder = NimbusReactiveJwtDecoder.withJwkSetUri(jwksUri)   // http://auth:8080/auth/jwks
    .webClient(pooledClient(replicas, "jwks", JWKS_CONNECTIONS, jwksUri)).build();
decoder.setJwtValidator(JwtValidators.createDefaultWithIssuer("ai.carmona"));
```

Nimbus caches the JWKS, so the fetch happens on a cold start, about every five minutes and on an unknown key
id, never per request. The `webClient` it uses is the gateway's own pooled client with a pool of two
connections (so a flood of unknown API keys cannot starve it), a 1 s connect timeout and a 2 s response
timeout. This override names its reference: HS256 with an
`/auth/solve` call per request makes auth-service a hard dependency of every request, and a shared secret
makes every service able to mint tokens. The ceiling is one signing key — rotating it means publishing old
and new until the oldest live token expires, at most 15 minutes (`ponytail:` in `JwtService`).

## 4 · Every outbound call is bounded (override 3)

Feign clients carry explicit timeouts, per dependency, in the service that owns the call:

| Service | Client | connect | read |
|---|---|---|---|
| every service with a Feign client: `account`, `auth`, `usage`, `billing`, `batch`, `model`, `organization` (three clients), `deployment` (to `organization`) | each of its dependencies | 1000 ms | 3000 ms |
| `deployment-service` | `model-service`, `billing-service` (client `billing` in `application.yaml`) and `batch-service` | 1000 ms | 5000 ms |
| `deployment-service` | `inference-service` | 1000 ms | 3000 ms |
| `deployment-service` | Hugging Face (JDK client, a model's facts) | 3000 ms | 6 s for the whole exchange of each request, no retry; a [file of the repository](../services/catalog.md#reading-a-file-of-a-repository) is read behind at most one redirect, the API's answer behind none; four checks at once; an [image model](../services/catalog.md#image-models-by-name) takes one of them and is also read one at a time (a second one, or one beside a catalog lookup of an image model, is `model_facts_unavailable`, a 503), and no file of it is asked later than 14 s after it began (a request in flight may take its own 6 s per exchange more); bodies cut at 2 MiB and 4 MiB (`config.json`), and a body over a cap is `model_not_servable`, never a 503 (the tensor index a launch may read for [drafting](../services/catalog.md#what-a-launch-runs) is cut at 4 MiB too, and whatever goes wrong with it only means no drafting); of an [image repository](../services/catalog.md#image-models-by-name) a `README.md` over 256 KiB refuses nothing (the class's steps and guidance are used) and a safetensors header over 32 MiB is `model_facts_incomplete`; a [GGUF header](../services/catalog.md#gguf-repositories) is read in windows of at most 16 MiB, and an answer longer than its window is `model_facts_unavailable`, a 503 |
| `deployment-service` | Hugging Face for the catalog's list and lookup (own JDK client) | 3000 ms | 6 s for the whole exchange of each request, no retry, no redirect but the one of a [file's read](../services/catalog.md#reading-a-file-of-a-repository); two at a time (a third waits up to 5 s for a place, at most eight wait, then a bare 503), the operations 1 s apart; an API answer cut at 2 MiB and `config.json` at 4 MiB (`HuggingFaceReads.API_CAP`, `ModelFacts.CONFIG_CAP`); a lookup body over a cap is `model_not_servable`, never a 503 (of an image repository a `README.md` over 256 KiB refuses nothing, and a safetensors header over 32 MiB is `model_facts_incomplete`), and a list page over its cap keeps its whole rows; an [image model](../services/catalog.md#image-models-by-name) is read one at a time, and no file of it is asked later than 14 s after the request began (a request in flight may take its own 6 s per exchange more) |
| `deployment-service` | the two public price lists and the central bank's rate (JDK client) | 3000 ms | 15 s for the whole exchange, no redirect, bodies cut at 8 MiB; no retry within a read (a failed source waits 5 minutes); the catalog's own threads, never in a customer's request (`CatalogSources`) |
| `deployment-service` | the machine agent (JDK client), of a machine of your own and of a rented one | 3000 ms | 3 s for the whole exchange; 8 s for the cancel of a download, which the agent holds for up to 5 s before it answers; 5 s for the [look](../services/deployment.md#is-a-machine-there) at each machine of your own every 10 s, one open at a time for each; no retry, no redirect; bodies cut at 256 KiB, the read of an engine, which carries its log, at 2 MiB; the limits of an exchange are set in `AgentWire` |
| `deployment-service` | an engine (JDK client; the watch, the checks before going live and the measure of its speed) | 3000 ms | health 3 s, the three reads of the check 5 s each, the first completion 60 s (for an embedding or rerank model the vectors or scores instead, read up to 2 MiB; for a speech to text model the text of a short sound instead; for an image preset one picture instead, 120 s; for an image model picked by name two pictures, 120 s each), each for the whole exchange; 25 s for everything the measure of the speed asks; no retry; bodies cut at 64 KiB, the picture's answer at 16 MiB, the metrics and the measured stream at 2 MiB; of the lines of that stream at most 4,096 with data are kept |
| `gateway-service` | `auth` (WebClient, 32 connections; the JWKS fetch has 2) | 1000 ms | 2000 ms |
| `inference-service` | engine (WebClient) | 1000 ms | 30 s to the first event (a per-model prefill allowance is optional), 30 s between events, 600 s for a non-streamed answer; a stream has no total cap. For an answer of vectors the 600 s are the time to its first byte, each next piece has 30 s, and the write to the caller is cut 600 s after that byte |
| `inference-service` | `model-service` (WebClient), the list of registered models | 1000 ms | 5 s a page, 30 s a whole read, 2 s for the first read at start |
| `inference-service` | Valkey | 1000 ms | 500 ms a command |
| `mcp-service` | the gateway (JDK client), every call of a tool | 2000 ms | 30 s; no redirect, no retry, an answer cut at 8 MiB |

```yaml
resilience4j:
  circuitbreaker:
    configs:
      default:            # sliding-window-size 20, minimum-number-of-calls 10, failure-rate 50,
        wait-duration-in-open-state: 30s          # 3 half-open probes
        ignore-exceptions: [feign.FeignException$FeignClientException]   # a 4xx is an answer
  bulkhead:
    configs:
      default: { max-concurrent-calls: 25, max-wait-duration: 0 }
```

`spring.cloud.openfeign.circuitbreaker.enabled: true` puts every Feign call through that breaker.
`disable-time-limiter: true` is deliberate: the Feign timeouts above already bound the call, and a second
deadline with a different value races the first. `disable-thread-pool: true` keeps the call on the caller's
thread so a Feign error reaches the code that knows how to read it. Retries exist only where a call is safe
to repeat: [IdempotentRetryer.java](https://github.com/carmonaai/back/blob/main/api/auth-service/src/main/java/ai/carmona/auth/IdempotentRetryer.java)
retries **GETs only**, three attempts in total, backoff with full jitter. The gateway adds a breaker and a
bulkhead per `/v1` route — [resilience](resilience.md) has the numbers and the routes that have neither.
inference-service has no Resilience4j at all: its outbound calls rely on the timeouts above, a bounded
connection pool and the replica gate. mcp-service has none either: its calls to the gateway rely on the timeouts above,
and the gateway's route `mcp` holds at most 64 calls of `/mcp` at once.

## 5 · Collections are paged, with a maximum (override 4)

The read is `accountRepository.findAll(PageRequest.of(page, Math.min(size, MAX_PAGE_SIZE), Sort.by("id")))`.
`MAX_PAGE_SIZE` is 100 in five services that answer a list: account, auth, deployment, model and
organization. A sixth, usage-service, caps its deployment request list at 100 too (`MAX_PAGE`, default size 25). `GET /accounts`, `GET /organizations` and `GET /organizations/{id}/api-keys` all take `page`
(default 0) and `size` (default 20; model-service's list of registered models defaults to 100), a negative page or a size below 1 is refused rather than defaulted, and the export pages *through*
organization-service 100 at a time instead of asking for everything.

Two shapes are deliberately not paged, and both say why in the code: `GET /billing/prices` returns the whole
price history — append-only, one row per price change — and `GET /usage/organizations/{id}/summary` caps its
answer with `limit` (default 50, 1–100 groups, and more only when grouped by hour; a range of at most 31
days), because a silently truncated summary is worse than a 400.

## 6 · Management on 8081, never published and never routed (override 6)

```yaml
management:
  server: { port: 8081 }            # never published, never routed; the comment is in all eleven services
  endpoint: { health: { probes: { enabled: true } } }
  endpoints: { web: { exposure: { include: health,prometheus } } }   # billing adds reconcile; inference adds reconcile,drain
```

Compose publishes one port — `${GATEWAY_PORTS:-127.0.0.1:8080:8080}` on the gateway, bound to loopback — and no route in the gateway's predicate list
matches an `/actuator` path, so `curl http://gateway:8080/actuator/prometheus` finds no route at all: those
endpoints answer on `:8081` and nowhere else. Prometheus scrapes `:8081/actuator/prometheus` over the internal
network (finding every replica of the gateway and inference by DNS), plus the engine's own `/metrics`, and
`AccessLogFilter` skips `/actuator/` so health probes never fill the access log.

## 7 · Internal endpoints carry a shared secret (override 7)

The calls that mint or move credit (the machine-hour debit among them), write or read the usage that billing charges from, change a tier or a status, create accounts, end sessions, evict key caches, register a model or hold batches
are internal: no gateway route reaches them, and each is also marked `@InternalToken.Required`. It answers
401, before the body is read, unless the request carries exactly one `X-Internal-Token` header equal to the secret in the file named
by `carmona.internal.token-file` (`/run/secrets/internal_token`, one line `X-Internal-Token: <64 hex>`, read at start; the service
does not start without it and there is no switch to turn the check off). The gateway never holds the file and strips the header from
every inbound request; a Feign client adds it only toward a service that guards an endpoint. The secret is a second lock behind "no
gateway route", not a replacement for it. The compose network is one network, `internal`; a split into three is
designed and not built.

Nine services guard endpoints: account-service, auth-service, billing-service, organization-service, deployment-service (the
create, the engine connect or replace, the stop and the end; its two reads are open behind the gateway's membership check),
since the model registry, model-service (all five of its calls: register, mark a change of model, retire, read one, and the list inference-service follows),
batch-service (two calls, [`PUT` and `DELETE /internal/batch-holds`](../services/batch.md#batches-wait-while-a-model-is-changed)),
usage-service (five calls: the events, the refusal records, the totals and the two window reads; its customer reads are open behind the gateway's membership check)
and inference-service (one read, [`GET /internal/in-flight`](../services/inference.md#the-routes), there only with the registry on; it is
a route function, so it has no mark and compares the header itself). inference-service also holds the file as a client: it sends the header on its calls to usage-service (the events,
the refusal records and the totals) and, with the registry on, on the read of the registered models, and on no other request. `docker/init-secrets.sh` creates the file once, and the `tools` container mounts it so that `curl -H
@/run/secrets/internal_token` sends it without the value on a command line ([Running it locally](../operations/running.md)). Each
service that marks its handlers has an integration test that lists the exact set of handler methods that carry the mark, so a new endpoint is open
until it is marked and the test fails until somebody says which.

## Why it is like this

- **The overrides exist because the reference is a teaching architecture.** Unsalted SHA-256, HS256 with a
  per-request `/auth/solve` and `/<service>/actuator` routed through the gateway are all fine in a classroom
  and all wrong in front of customers. Naming the replacement keeps a reviewer from "fixing" the code back.
- **Timeouts are per dependency, not global.** Console routes hold 15 s (the catalog reads, the fit of a deployment and the swap check
  20 s, a launch, the verbs on a deployment and the change of its model 25 s, the deployment request log 30 s), batch and `/mcp` 60 s, `/v1` chat 660 s
  because it waits for a stream to *start*, and a Feign call to organization-service holds 3 s.
- **A 4xx is not a failure, and a maximum size is a control.** A 404 from organization-service must not count
  toward opening a breaker, and an unbounded read of `/accounts` is a denial of service with extra steps.

## What would change it

The gateway's breaker numbers are Java constants in `ResilienceConfiguration`, not properties, on purpose
— "a prefix nothing validates is a silent misconfiguration waiting to happen" — so changing them is a code
change with a test. The services' own breaker and bulkhead settings are in each `application.yaml`. The page
ceiling is the same 100 written in six services; a shared constant would belong in
a library, and none exists yet. The K8s manifest, tracing and an Alertmanager destination are unbuilt:
[known gaps](../reference/gaps.md) tracks them.

## Where to look

- [PasswordHashing.java](https://github.com/carmonaai/back/blob/main/api/account-service/src/main/java/ai/carmona/account/PasswordHashing.java)
  — the Argon2id encoder, the dummy hash and the turns.
- [AccountService.java](https://github.com/carmonaai/back/blob/main/api/account-service/src/main/java/ai/carmona/account/AccountService.java)
  — the export and erasure order.
- [JwtService.java](https://github.com/carmonaai/back/blob/main/api/auth-service/src/main/java/ai/carmona/auth/JwtService.java)
  — RS256, the 15-minute TTL and the JWKS it publishes.
- [GatewayApplication.java](https://github.com/carmonaai/back/blob/main/api/gateway-service/src/main/java/ai/carmona/gateway/GatewayApplication.java)
  — the local JWKS decoder and the three security chains.
- [account-service application.yaml](https://github.com/carmonaai/back/blob/main/api/account-service/src/main/resources/application.yaml)
  — the resilience4j block, the Feign timeouts and the management port in one file.
- [InternalToken.java](https://github.com/carmonaai/back/blob/main/api/model-service/src/main/java/ai/carmona/model/InternalToken.java)
  — the secret file, the `@InternalToken.Required` mark and the 401 before the body is read.
