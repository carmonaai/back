# Carmona — verified fact sheet

Everything here was read from the code or measured. **Write from this file, not from guesswork.** If a page
needs a fact that is not here, open the file and read it — do not invent a number, a name or a behaviour.
Where a figure is a prototype value rather than a commercial one, say so.

Paths are relative to the repository root (`carmonaai/back`).

---

## What the product is

OpenAI-compatible LLM inference, sold as a service in Brazil: prepaid credit in BRL, LGPD by design, tiers
rather than a free plan. Today it is a prototype that runs as a Docker Compose stack. The default engine is a
simulator; the real engine is vLLM on a GPU overlay (ADR 0002, `docker/compose.gpu.yaml`).

## Repository shape

One Git repository per module, so `back` holds 18 git submodules under `api/` (`.gitmodules`, and the 18
`<module>` lines of the root `pom.xml`): eleven services and seven libraries.

| Submodule | Kind | Owns |
|---|---|---|
| `api/gateway-service` | service | the only public port |
| `api/auth` + `api/auth-service` | library + service | login, JWTs, API keys, console sessions |
| `api/account` + `api/account-service` | library + service | the person: password, email, export, erasure |
| `api/organization` + `api/organization-service` | library + service | the tenant: status, tier, memberships |
| `api/model` + `api/model-service` | library + service | the models registered while the stack runs, and their sealed engine keys |
| `api/usage` + `api/usage-service` | library + service | what was consumed |
| `api/billing` + `api/billing-service` | library + service | what it costs, and the ledger |
| `api/deployment` + `api/deployment-service` | library + service | an organization's own deployments of a model |
| `api/inference-service` | service | the OpenAI-compatible surface and the engines |
| `api/batch-service` | service | Files and Batch API |
| `api/mcp-service` | service | the MCP endpoint, `POST /mcp`: the tools an AI client calls |

A **library** holds a module's `XController` Feign interface and its `In`/`Out` records — the contract that
the service implements and other services call. A **service** is a Spring Boot application with its own
Postgres schema (`gateway-service`, `inference-service` and `mcp-service` have none). `gateway-service`, `inference-service`,
`batch-service` and `mcp-service` have no library. No Java code has a client of `mcp-service` (`gateway-service` proxies `/mcp` to it) or needs a type of
`gateway-service`, and Java callers pass the OpenAI requests to `inference-service` and `batch-service` on as they are.
deployment-service alone calls one internal path of each of those two, with its own client and records: one path
with one caller was not worth a library.

Also in `back`: `docker/` (compose files, `smoke.sh`, `bench.sh`, `batch-bench.sh`, `revenue-check.sh`),
`.github/workflows/`, the aggregator `pom.xml`, and `.claude/skills/` (working notes for the people and agents
who change the repository; see the Knowledge base page).

---

## Services, file by file

Migration counts are the files in each service's `src/main/resources/db/migration`.

### gateway-service — the only public port
`api/gateway-service/src/main/java/ai/carmona/gateway/`

| Class | What it does |
|---|---|
| `V1RequestFilter` | `/v1` checks that run *before* authentication: refuses `Transfer-Encoding` and HTTP/1.0 (a body must not be readable two ways), refuses credentials in the query string, requires `Content-Length`, caps the body at **4 MB** (`request-body.max-size`), **32 MB** (`chat-max-size`) for `POST /v1/chat/completions` only, **26,000,000 bytes** for `POST /v1/audio/transcriptions`, and **32 KiB** for `/v1/images/generations`. Every route outside `/v1`: **1 MB**, no other check. |
| `ApiKeyAuthenticationManager` | Bearer `cmn_…` → format + CRC check (no I/O) → SHA-256 → Valkey `apikey:{hash}` (60 s TTL) → on a miss, auth-service. Caches misses too, so garbage keys cannot hammer auth-service. Refuses an expired key from the cache. Then the `no_credit:{org}` flag → 402, except on the chat, picture, vector, reranking, transcription and model paths, where it adds `credit: none` and inference-service decides by the model. |
| `ApiKeyFormat` | The key's shape and its checksum, so an obviously malformed key never costs a round trip. |
| `McpAuthenticationManager` | `/mcp` only: Bearer `cmn_pat_…` → format + CRC check → SHA-256 → auth-service `POST /personal-tokens/exchange`, no cache, a pool of 8. |
| `McpScopeFilter` | A JWT with the claim `mcp` may do only what the route's `mcp` metadata says for the method; otherwise 403 `not_for_personal_tokens`. |
| `IdentityHeadersFilter` | Strips every inbound identity header, then sets `id-account` (from the JWT) or `id-organization` + `id-api-key` + `tier` (from the API key, plus `credit: none` on the chat, picture, vector, reranking, transcription and model paths when its organization's balance is used up), or for a personal token `id-account`, `id-personal-token`, `mcp-scope` and the minted JWT as `Authorization`. Also strips `Cookie` except on the two session endpoints, and sets `client-address` on `POST /auth/login` alone. About who is calling, services trust these headers and nothing else. |
| `RateLimitFilter` | Per-caller token bucket in Valkey (`application.yaml` `rate-limit`): an API key gets 100 req/s with burst 6000, a console user (JWT) 10 req/s burst 20, a personal token on `/mcp` 5 req/s burst 30, a call that needs no token (login, register), with one or without, 1 req/s burst 20 by client address. The key's burst is sized so the tier limits, not this brake, are what a paying key meets. Replicas share the bucket; it fails **open** if Valkey is down, because nothing here is the last line of defence. |
| `RegistrationFilter` | `POST /auth/register` is a **403** unless `carmona.gateway.registration-open` is true (default `false`; true only in the test harness). |
| `BatchHiddenFilter` | With `carmona.gateway.batch-enabled=false` (the `prod` profile) `/v1/files` and `/v1/batches` answer 404; batch-service keeps running. Default `true` outside production (ADR 0009). |
| `AccessLogFilter` | One JSON line per request — refusals included — to its own file: request id, method, path without query, status, duration, client IP, ids. Daily files kept **184 days** (Marco Civil art. 15). Nothing goes to stdout. |
| `OriginFilter` | Refuses a POST to login/register/refresh/logout/logout-all from a foreign `Origin` (CSRF defence for the cookie endpoints), and any method on `/mcp` from a foreign `Origin`. |
| `OpenAiErrors` | The single error writer: `{"error":{"message","type","code"}}`. Messages are fixed strings; nothing from the request is echoed. |
| `ResilienceConfiguration`, `RouteBulkheadFilter`, `UpstreamFailureHandler` | Per-route circuit breaker, bulkhead and timeouts; the OpenAI-shaped 503 when an upstream's breaker is open or it cannot be reached, the 504 `upstream_timeout` when it takes the call and does not answer within the route's `response-timeout`, and the 429 `gateway_busy` when a route's bulkhead, or an organization's share of it, sheds a call. |

Routes live in `src/main/resources/application.yaml`. Management port **8081**, never published and never
routed.

### auth-service — authentication and API keys
`api/auth-service/src/main/java/ai/carmona/auth/` (schema `auth`, 6 migrations)

- `AuthResource` implements `api/auth/.../AuthController`: `/auth/register`, `/auth/login`, `/auth/refresh`,
  `/auth/logout`, `/auth/logout-all`, `/auth/whoami`, `/auth/jwks`, the API-key endpoints, `POST` and `GET /auth/personal-tokens`, `DELETE /auth/personal-tokens/{id}`, and the internal
  `GET /api-keys/{hash}` and `POST /personal-tokens/exchange`.
- `JwtService`: **RS256**, access token **15 minutes**, JWKS published. The gateway verifies locally from the
  cached JWKS, so no request-path call to auth-service.
- `LoginBrake`: 10 wrong passwords per e-mail and client address (the gateway's `client-address`), then 429 until 15 minutes after
  the first; a right password clears the address's count, a password reset all of them, best effort; Valkey down, uncounted.
- `SessionService` + `SessionModel`: the console session behind the `__Host-carmona-rt` refresh cookie
  (HttpOnly, Secure, SameSite=Strict). Only the secret's SHA-256 is stored. Every refresh rotates it; a
  reused cookie means it was copied, and **every** copy is ended, except the secret the last refresh spent for
  **10 seconds** after it (the loser of a two-tab race: a token and no cookie, `previous_hash`). Idle limit
  **7 days**, absolute **30 days**. Logout ends the session whichever secret the cookie shows. `closeSessions` leaves
  `session:closed:{account}` in Valkey for **2 minutes** (Valkey's `TIME`); a sign-in that began before it opens none.
- `ApiKeyService`: new keys start with `carmona.keys.prefix` (`cmn_test_` by default, `cmn_live_` in the `prod`
  profile: `auth-service` `application.yaml` 57, `application-prod.yaml`); SHA-256 at rest; at most **50** live keys per organization;
  an optional `expires_at` (null = never); `create` / `revoke` / `rotate`, where rotate issues the new key and
  revokes the old one **in one transaction** so a customer never has zero live keys.
- `IdempotentRetryer`: the retry policy for calls that may be repeated.

### account-service — the person
`api/account-service/src/main/java/ai/carmona/account/` (schema `accounts`, 7 migrations)

- `AccountResource`: register (the service answers **202** whether or not the email is known, so nobody can
  probe who has an account, after it checked that `termsVersion` and `privacyVersion` are the current ones: 400 `terms_required`, known email or not, before the email is looked up; the gateway answers 403 first unless `registration-open` is true), verify-email and
  its resend and the password-reset request (202 for every address; the mail goes after the answer), password-reset confirm,
  `PUT /accounts/{id}` (name only), `POST /accounts/{id}/email-change` and the public `POST /accounts/confirm-email` (the login moves
  only when the link mailed to the new address is used; other sessions stay), `GET /accounts/{id}/export`, `DELETE /accounts/{id}`.
- Passwords: **Argon2id**. The hash never leaves this service and no `Out` record carries it. At most 4 checks run at once;
  one that gets no turn within 2 s is 429 `rate_limit_exceeded` (`PasswordHashing`).
- Verification, reset and e-mail change links: 24 h, 1 h and 24 h, single use, only the SHA-256 of the token stored. At most 3 unspent
  reset links exist per account in an hour, and the same number of verification links (the resend); the next request
  mails nothing (`AccountService.java` 36-44). A reset or a change of address ends the other reset links. The e-mail change has its own 3 an hour, and there the next request answers 429
  `rate_limit_exceeded`; a wrong password uses a place too.
- Erasure removes memberships, then sessions, then the account, and answers **409** while the account is the
  sole owner of an organization that is not closed (the body names each one).
- Email goes out through SMTP (Mailpit locally).

### organization-service — the tenant
`api/organization-service/src/main/java/ai/carmona/organization/` (schema `organizations`, 1 migration)

- `OrganizationResource`: create, list mine, find by id (members only), close (`DELETE` → status `closed`),
  the internal `member(id, idAccount)` and `tenant(id)` lookups, and the erasure sweep endpoint.
- Membership roles: `owner`, `admin`, `member`.
- `tenant(id)` answers status and tier for API-key authentication — ids only, no name.

### inference-service — the OpenAI surface and the engines
`api/inference-service/src/main/java/ai/carmona/inference/` (no database of its own)

| Class | What it does |
|---|---|
| `InferenceApplication` | The seven routes: `GET /v1/models`, `GET /v1/models/{*id}` (an id has a slash in it), `POST /v1/chat/completions`, `/v1/images/generations`, `/v1/embeddings`, `/v1/audio/transcriptions` and `/v1/rerank` (`InferenceApplication.java` 23-31). |
| `ChatRequest` | The untrusted body is reduced to an **allowlist**: `messages`, `temperature`, `top_p`, `stop`, `presence_penalty`, `frequency_penalty`, `seed`, `tools`, `tool_choice`, `parallel_tool_calls`, and `response_format` `json_object` or `json_schema` on a model served by vLLM. `model`, `n=1`, `max_tokens` and `stream_options` are set by the service. `service_tier: "flex"` selects the half-price spare-capacity lane. |
| `Admission` | Rate buckets in Valkey (one Lua script, `buckets.lua`, keys `rl:{orgId:modelId}:requests|input|output`), then in-flight caps as slot leases in Valkey (`Leases`, ADR 0001), so they hold across every inference-service replica; with Valkey down each replica admits against its share of the slots (`expected-replicas`, `application.yaml` 120). **The tier figure is a shed threshold, not a reservation:** the check compares the tier's ceiling against the *model's total* in-flight count, so `trial = C/2` means "a trial request is admitted only while the whole model is below C/2" (`Admission.java` 331). The per-organization `max-in-flight` (2/4/16) is checked *after* that; read [Admission](../requests/admission.md) for when it binds. A paying tier waits up to `admission-wait` (1.5 s) for a slot; trial, flex and batch lines are refused at once. Waiting requests are ordered by their organization's virtual token counter, kept in memory per replica. |
| `Engine` | The engine client: its own connection pool (**64**), `cache_salt` = organization id and, on a chat request, priority per tier (a vLLM engine only), and the time limits — first token 30 s, silence between tokens 30 s (counted only while the next one is asked for; a caller that takes nothing for that long of what waits to be written to it is disconnected and ends `cancelled`, or `ok` where the engine's stream had been read to its end (a non-streamed chat, rerank, transcription or picture answer stays `ok`); an answer that fits in the buffers on the way makes no write wait and ends `ok`), whole non-streamed chat, rerank, transcription or picture answer 600 s (an answer of vectors: 600 s to its first byte, then 30 s for each next piece, and the write is cut 600 s after that byte). One retry of a chat or rerank call, and only before the first byte (`Engine.java`); a picture request, a request for vectors and a transcription are one call each, never retried, the picture and the transcription by a second client that reads at most 16 MiB. A connection failure becomes 503 `engine_unavailable` with `Retry-After: 5`. `ReplicaHealth` takes a replica nobody answers out of rotation after `dead-after` unanswered scrapes; the gate is `health.enabled`, which defaults to false (`HealthProperties.java` 18) and which `docker/compose.fleet.yaml` 65 turns on. |
| `ChatHandler` | Relays the stream, and *how the request ends* (ok / error / cancelled) decides the usage event; the permit is held with `usingWhen` so it is released however the request ends. Settlement of the buckets happens **before** the usage event, deliberately. |
| `Tracker` | Follows one request without keeping its text: first token, time between two pieces of a stream, usage reported by the engine, and the outcome. Its `event_id` is a random **UUID v4, minted when the request ends** (not at admission); only a batch line's id is fixed in advance, which is what makes a re-run bill once. |
| `UsageReporter` | Writes usage events to the Valkey stream `usage:events`; a relay delivers batches to usage-service each second and deletes them once stored. A killed instance loses nothing (append-only file; unconfirmed entries are claimed again after 60 s). |
| `Reconciler` | Every `reconcile-every` (1 h) compares each vLLM engine's own token counters (not a transcription model's) with the usage stored meanwhile, and warns past max(0.5%, the tokens that can be in flight, 1,024 for the platform's own requests). Same check on demand at `/actuator/reconcile`. |
| `Metrics` | The SLIs: TTFT, time between two pieces of a stream, queue wait, whole request, request/token counters, in-flight and capacity gauges, engine saturation gauges, `reconcile_mismatch`. Tagged `model` and `tier` only — never an organization. |
| `Caller` | Reads the identity headers the gateway set (or the `batch-line` marker batch-service sends). |

**`Retry-After` is not one number.** A 503 raised *inside* inference-service carries `Retry-After: 5`, except `model_switching`, whose `Retry-After` is half of the seconds left of the change (5 to 60); a 503 raised by the *gateway* for an open breaker or an unreachable upstream carries `Retry-After: 30`. Both are `api_error`. An SDK sees the same status and a different wait, so a page that quotes one value for "the 503" is wrong. A bulkhead that sheds a call is not a 503: the gateway answers 429 `gateway_busy` with `Retry-After: 1`.

**Two engine queue numbers disagree.** `docker/compose.gpu.yaml` starts vLLM with `--max-num-seqs 4 --max-num-queued-reqs 8` (an engine backstop of 12), while `application-gpu.yaml` declares `slots: 4, queue: 2` (C+q = 6). Nothing breaks — the service refuses before the engine sees a request — but the engine's stop is looser than the service's and the plan's "C+q as the engine-side backstop" does not hold as written. Recorded as an open item, not silently reconciled.

Configuration (`application.yaml`): models come from `carmona.inference.models` and, when `registry.url` is set,
from model-service while the stack runs (`application.yaml` 110-116). A model has either one `url` or a `replicas`
list, each replica with its own `slots`, `queue` and `kv-tokens` if it wants (`application.yaml` 128-137). A request
takes the better of two random replicas that have room, by the used fraction of the KV token budget (`Leases`,
`lease-take.lua`). Pages: [Which replicas may take work](../inference/replicas.md).

### usage-service — what was consumed
`api/usage-service/src/main/java/ai/carmona/usage/` (schema `usage`, 6 migrations)

- `UsageResource`: internal `POST /usage/events` (idempotent on `(event_id, started_at)`), the internal
  `GET /usage/windows/next` and `GET /usage/totals`, and the customer-facing
  `GET /usage/organizations/{id}/summary`.
- `SealJob` seals 5-minute windows by arrival, after a 60 s grace period (compose: 10 s windows, 2 s grace, so
  billing shows within seconds).
- `PartitionJob` keeps daily partitions for **90 days**.
- Events carry ids and counts: organization, API key, model, mode (`sync`/`batch`), tier, input, cached input,
  output, status, start time, TTFT, duration. **Never a prompt or an answer.**

### billing-service — what it costs
`api/billing-service/src/main/java/ai/carmona/billing/` (schema `billing`, 4 migrations)

- `BillingService` pulls the next sealed window (cursor), prices it **at the window's start**, and in one
  transaction writes one ledger entry per (organization, model, mode) and updates the balance in the same
  transaction. A charge with no price is set aside in `unpriced_charge` and never billed at zero.
- The ledger and the price table are **append-only**, enforced by database triggers that refuse UPDATE, DELETE
  and TRUNCATE.
- `CreditFlags` sets `no_credit:{org}` in Valkey when `balance + credit_limit ≤ 0`; the gateway turns that
  into **402**, and on the chat, picture, vector, reranking, transcription and model paths leaves it to inference-service, which refuses
  public models only.
- `reconcile()` re-syncs every flag and checks every balance against the sum of its ledger — a `FULL OUTER
  JOIN`, so an organization with ledger entries but no balance row is **loud instead of invisible**. Every
  10 minutes, and on demand at `GET /actuator/reconcile`. `docker/revenue-check.sh` exits non-zero when the
  books disagree.
- Customer-facing `GET /billing/organizations/{id}/balance` and `.../ledger` (the credit history); internal `POST /billing/grants` (idempotent by
  `idempotencyKey`) and `GET /billing/prices`.
- `Price` (record + `cost`) lives in the **library**, so both services use one arithmetic.

### batch-service — Files and Batch API
`api/batch-service/src/main/java/ai/carmona/batch/` (schema `batch`, 4 migrations)

- `BatchResource`: `/v1/files`, `/v1/files/{id}/content`, `/v1/batches`, `/v1/batches/{id}`,
  `/v1/batches/{id}/cancel`, and the internal `PUT` and `DELETE /internal/batch-holds` (no gateway route).
- Upload stores the content in S3-compatible object storage (MinIO in compose; `storage.*` in
  `application.yaml` 50-59), deletes it **7 days** after it was written (`file-retention: 7d`, line 60; the
  `expire-cron` sweep, line 49), never logs it, and is capped by the gateway's **4 MB** `/v1` body limit
  (OpenAI allows 200 MB — a known gap). In production the gateway hides the whole API behind a 404
  (`batch-enabled: false`, ADR 0009).
- `BatchService` validates the whole file at creation: unique `custom_id`s, POST to `/v1/chat/completions`, one
  model, at most 50,000 lines, a 24 h window.
- `BatchWorker`: two workers claim a line with `FOR UPDATE SKIP LOCKED` and **hold the row lock for the whole
  call** — the lock is the lease, so a crash just makes the line claimable again.
- A hold (`batch_hold`, released when the change ends, else ended 2 minutes after the last call) keeps a model's newer batches waiting while it is
  changed; a `503 model_switching` leaves that model out of the claim for its `Retry-After`, 10 s at most.
- A line's usage event id is a name-based UUID of (batch, line) and its `started_at` is the batch's creation
  time, so it is **billed once** however often it runs.
- `BatchFinisher` completes, cancels or expires batches and writes the output and error files.
- Closing an organization erases its batch data within a minute (a sweep asks organization-service for status).

---

## The numbers

**Tiers** (per organization and model). The last column is the **model's total in-flight ceiling for that
tier** — a shed threshold, not a reserved allocation: the check is `modelTotalInFlight >= ceiling`, so
`trial = C/2` reads "trial is admitted only while the whole model is below C/2".

| Tier | Requests/min | Input tok/min | Output tok/min | Per-org in flight | Model in-flight ceiling |
|---|---|---|---|---|---|
| trial | 20 | 20,000 | 10,000 | 2 | C/2 |
| standard | 300 | 200,000 | 50,000 | 4 | 0.85·C |
| enterprise | 3,000 | 2,000,000 | 500,000 | 16 | C+q |

These are the defaults of `carmona.inference.tiers` (`inference-service` `application.yaml` 121-124, marked
there as prototype values). A model can replace a tier's limits for itself (`models[].tiers`, line 159).
`C` is the model's slots and `q` its queue (`Admission.java` 331).

Prices and measured capacity are not on this sheet: a price is data in billing's price table, and capacity
depends on the card. Read [Capacity and fairness](../inference/capacity.md) for how a slot count is chosen.

**Money unit**: `bigint` micro-BRL (1 BRL = 1,000,000; `Balance.java` 3). Cost per window is rounded half up,
once (`Price.java` 15).

---

## Rules that bind the whole project

- Secrets come from env or a secret manager — never the repo, never a default.
- **No personal data in logs, usage or the ledger**: ids and counts only. `docker/smoke.sh` greps every log and
  a database dump for a canary string (`smoke.sh` 14).
- Each deliberate shortcut in the code is marked by a `ponytail:` comment that names its ceiling and its upgrade
  path (71 Java files carry one).
- Java 25, Spring Boot 4.1.0, Spring Cloud 2025.1.3 (`pom.xml` of each service). gateway-service and inference-service raise Netty to 4.2.19.Final and the Reactor BOM to 2025.0.8 over the parent's.
- Kafka only when an event gets a **second** consumer; until then idempotent HTTP and pull sweeps.

---

## Deliberate shortcuts, with their ceiling

| Shortcut | Ceiling | Upgrade path |
|---|---|---|
| Append-only ledger enforced by DB triggers | one DB role | separate roles when the DB is shared |
| Batch files in S3-compatible storage for 7 days, uploads capped by the 4 MB `/v1` body limit | 4 MB, not 200 MB | raise the gateway's `max-size` for `/v1/files` |
| Usage relay is a Valkey stream, not Kafka | one consumer | Kafka when an event gets a second consumer |
| A configured model's replicas are a static list read at start | a restart to add one; a down replica still gets requests unless the health gate is on, and a request is not retried on another replica | discovery from the platform when the fleet is elastic (`application.yaml` 138-141) |
| Per-day pricing in the usage summary | a mid-day price change misprices that day | per-window pricing with a cursor |
| No Alertmanager destination | alerts are visible, nobody is paged | choose a destination |
| No maximum API key lifetime | the caller decides | a policy in the console |
| Flex usage recorded as mode `batch` | no separate flex price or report | a `flex` mode of its own |

## Honest gaps

There is no `/v1/score`, `/v1/classify` or `/v2` route in any service. There is no payment rail (credit comes from
a staff grant). The customer console is a website in a private repository of its own. Password reset is throttled per account (3 unspent links an hour), not
per email address. **The flood brake is Valkey-backed** (one Lua token bucket, shared by replicas) and answers an
OpenAI-shaped 429 with `retry-after` and `retry-after-ms`; only its fail-open path keeps an in-memory bucket, for
the case where Valkey itself is unreachable. **Observability exists**: `docker/prometheus/rules.yml` holds the
recording rules and 30 alert rules and `docker/grafana/dashboards/` the three dashboards. What is missing is an
**Alertmanager destination** (`rules.yml` 2 says there is deliberately none), so the rules fire into nothing.
Tracing is not wired: no service has a tracing dependency and no log line carries a trace id. Per-service
p95/p99 needs `management.metrics.distribution.percentiles-histogram.http.server.requests: true` in each
service. The full list is on [Known gaps](../reference/gaps.md) and [What is not built](../reference/not-built.md).

## Which note to trust

When a working note and the repository disagree, the repository wins. [Status: which note to
trust](../reference/status.md) says which note wins.
