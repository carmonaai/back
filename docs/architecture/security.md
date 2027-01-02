# Security and privacy

## What it is

One rule carries the whole trust model: **the gateway is the only component that decides who is calling**.
It strips a fixed list of inbound identity headers and sets its own, so downstream services read `id-organization` and
never parse a token. Everything else on this page follows from that — the checks that run before any I/O,
the three gates a `/v1` request passes, and the rules that keep prompts out of every place that is not the
engine's own memory.

## A request refused at three gates

<figure class="cmn-figure">
<div class="cmn-flow" markdown="0">
<svg viewBox="0 0 760 280" role="img" aria-labelledby="sec-title" aria-describedby="sec-desc"
     xmlns="http://www.w3.org/2000/svg">
  <title id="sec-title">A /v1 request passing three gates, and what each one refuses</title>
  <desc id="sec-desc">A client sends a request to the gateway. Before authentication, the framing, URL and
  size checks can refuse it with a 400, 411 or 413. Then the API key is checked by format, hash and cached
  lookup, which answers 401. Then the organization's credit flag answers 402, except on the chat, picture, vector,
  reranking, transcription and model paths, where inference-service answers it for a public model. A request that passes all three
  reaches inference.</desc>

  <defs>
    <marker id="sec-arrow-flow" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="6" markerHeight="6"
            orient="auto-start-reverse"><path class="cmn-arrow" d="M0 0 L10 5 L0 10 z"/></marker>
  </defs>

  <!-- Hop order: arrive, then one hop per gate, then the forward to inference. -->
  <g id="sec-hops">
    <path id="sec-hop1" class="cmn-link cmn-link--flow cmn-dash" d="M104 140 H132" marker-end="url(#sec-arrow-flow)"/>
    <path id="sec-hop2" class="cmn-link cmn-link--flow cmn-dash" d="M248 140 H272" marker-end="url(#sec-arrow-flow)"/>
    <path id="sec-hop3" class="cmn-link cmn-link--flow cmn-dash" d="M396 140 H420" marker-end="url(#sec-arrow-flow)"/>
    <path id="sec-hop4" class="cmn-link cmn-link--flow cmn-dash" d="M544 140 H568" marker-end="url(#sec-arrow-flow)"/>
    <path id="sec-refusal1" class="cmn-link" d="M190 116 V84" marker-end="url(#sec-arrow-flow)"/>
    <path id="sec-refusal2" class="cmn-link" d="M334 116 V84" marker-end="url(#sec-arrow-flow)"/>
    <path id="sec-refusal3" class="cmn-link" d="M482 116 V84" marker-end="url(#sec-arrow-flow)"/>
  </g>

  <g class="cmn-node cmn-node--entry cmn-node--soft" id="sec-client" aria-labelledby="sec-client-label">
    <rect x="16" y="116" width="88" height="48" rx="10"/><text id="sec-client-label" x="60" y="135">Client</text>
    <text class="cmn-sub" x="60" y="150">SDK or app</text>
  </g>
  <g class="cmn-node cmn-node--flow" id="sec-gate1" aria-labelledby="sec-gate1-label">
    <rect x="132" y="116" width="116" height="48" rx="10"/><text id="sec-gate1-label" x="190" y="135">Edge checks</text>
    <text class="cmn-sub" x="190" y="150">no I/O yet</text>
  </g>
  <g class="cmn-node cmn-node--flow" id="sec-gate2" aria-labelledby="sec-gate2-label">
    <rect x="272" y="116" width="124" height="48" rx="10"/><text id="sec-gate2-label" x="334" y="135">API key</text>
    <text class="cmn-sub" x="334" y="150">format, hash, cache</text>
  </g>
  <g class="cmn-node cmn-node--flow" id="sec-gate3" aria-labelledby="sec-gate3-label">
    <rect x="420" y="116" width="124" height="48" rx="10"/><text id="sec-gate3-label" x="482" y="135">Credit flag</text>
    <text class="cmn-sub" x="482" y="150">no_credit:{org}</text>
  </g>
  <g class="cmn-node cmn-node--flow" id="sec-inference" aria-labelledby="sec-inference-label">
    <rect x="568" y="116" width="140" height="48" rx="10"/><text id="sec-inference-label" x="638" y="135">Inference</text>
    <text class="cmn-sub" x="638" y="150">calls the engine</text>
  </g>

  <g class="cmn-node cmn-node--danger" id="sec-refused1" aria-labelledby="sec-refused1-label">
    <rect x="110" y="40" width="160" height="44" rx="10"/><text id="sec-refused1-label" x="190" y="58">400 bad framing</text>
    <text class="cmn-sub" x="190" y="73">or 411 / 413</text>
  </g>
  <g class="cmn-node cmn-node--danger" id="sec-refused2" aria-labelledby="sec-refused2-label">
    <rect x="254" y="40" width="160" height="44" rx="10"/><text id="sec-refused2-label" x="334" y="58">401 bad key</text>
    <text class="cmn-sub" x="334" y="73">invalid_api_key</text>
  </g>
  <g class="cmn-node cmn-node--danger" id="sec-refused3" aria-labelledby="sec-refused3-label">
    <rect x="402" y="40" width="160" height="44" rx="10"/><text id="sec-refused3-label" x="482" y="58">402 no credit</text>
    <text class="cmn-sub" x="482" y="73">insufficient_balance</text>
  </g>

  <circle class="cmn-packet cmn-travel" r="5" style="offset-path: path('M104 140 H132'); --cmn-travel: 0.4s; --cmn-delay: 0s;"/>
  <circle class="cmn-packet cmn-travel" r="5" style="offset-path: path('M248 140 H272'); --cmn-travel: 0.4s; --cmn-delay: 0.3s;"/>
  <circle class="cmn-packet cmn-travel" r="5" style="offset-path: path('M396 140 H420'); --cmn-travel: 0.4s; --cmn-delay: 0.6s;"/>
  <circle class="cmn-packet cmn-packet--accent cmn-travel" r="5" style="offset-path: path('M544 140 H568'); --cmn-travel: 0.4s; --cmn-delay: 0.9s;"/>

  <rect class="cmn-label-plate" x="92" y="100" width="80" height="16" rx="4"/><text class="cmn-label" x="132" y="112">Bearer cmn_…</text>
  <rect class="cmn-label-plate" x="600" y="176" width="140" height="16" rx="4"/><text class="cmn-label" x="670" y="188">identity headers only</text>
</svg>
</div>
<figcaption>Every <code>/v1</code> request passes the same three gates in the same order, and each gate has exactly one
way out: the framing checks (step 1) refuse a body whose length can be read two ways, authentication (step 2)
refuses a key without ever touching the database for a malformed one, and the credit flag (step 3) refuses an
organization whose prepaid balance is spent (on the chat, picture, vector, reranking, transcription and model paths,
inference-service does it, for a public model alone). What reaches inference (step 4) carries identity headers and no
<code>Authorization</code> header at all.</figcaption>
</figure>

<div class="cmn-legend">
  <span><i class="is-flow"></i> the request, and the hop that reaches inference (solid)</span>
  <span><i></i> a gate's refusal, going up to the status it answers (grey)</span>
  <span>each refusal box names its status and its error code in words, never in colour alone</span>
</div>

1. **The client sends `Bearer cmn_…`.** Before any authentication runs, `V1RequestFilter` refuses a
   `Transfer-Encoding` header or HTTP/1.0 (`400 unsupported_framing`), a query string containing `cmn_`,
   `key` or `token` in any letter case (`400 credentials_in_url`), a POST with no `Content-Length` (`411 length_required`) and
   a body over its cap (4 MB, 32 MB for a chat completion, a fixed 26,000,000 bytes for `POST /v1/audio/transcriptions`, a
   fixed 32 KiB for `/v1/images/generations`; `413 request_too_large`).
2. **The key is checked in three steps, cheapest first.** `ApiKeyFormat` wants one of the prefixes in
   `carmona.gateway.key-prefixes` (`cmn_test_` and `cmn_live_` in development, only `cmn_live_` in
   production), then 43 base62 characters, then 6 more that are the CRC32 of those 43 — no I/O. A malformed
   key is a `401 invalid_api_key` that costs nothing but a regex.
3. **A well-formed key is hashed and looked up.** SHA-256 → Valkey `apikey:{hash}`, 60 s TTL; a miss calls
   `GET /api-keys/{hash}` on auth-service and caches the answer, misses included, so garbage cannot hammer
   it. Revoking a key deletes the entry, so revocation is immediate; expired and revoked are the same 401. If
   Valkey or auth-service is down, the answer is a 503, not a pass.
4. **Credit is the last gate.** billing-service sets `no_credit:{org}` when `balance + credit_limit ≤ 0`, and
   the gateway turns the flag into `402 insufficient_balance` before the request is forwarded. The exception is
   `/v1/chat/completions`, `/v1/images/generations`, `/v1/embeddings`, `/v1/rerank`, `/v1/audio/transcriptions` and the `/v1/models` paths: there the request is forwarded with `credit: none`, and
   inference-service refuses a public model and serves the organization's own, which is never charged per token.
5. **What is forwarded carries identity, not credentials.** `IdentityHeadersFilter` strips the client's
   copy of twenty-two named headers: `id-account`, `id-organization`, `id-api-key`, `tier`, `credit`, `batch-line`,
   `cookie`, `forwarded`, `x-forwarded-for`, `-host`, `-proto`, `-port` and `-prefix`, `traceparent`,
   `tracestate`, `baggage`, `x-internal-token`, `gateway-held-ms`, `id-personal-token`, `mcp-scope`, `connection` and
   `client-address` — a fixed list, not a pattern. It then
   sets the identity headers from the principal, and the `/v1` routes' `RemoveRequestHeader=Authorization`
   filter drops the key itself. The session cookie is the one exception: it is kept on `/auth/refresh` and
   `/auth/logout` only.

## Personal tokens

A personal token (`cmn_pat_…`) is the credential of an AI client on `/mcp` and of nothing else. The gateway hashes it,
exchanges the hash at auth-service for a JWT of 2 minutes and never forwards the token itself. Nothing is cached, so a
revoked token is refused at its next call. The JWT carries the token's scope (`read`, `manage` or `spend`), and each
route says which scope each method takes; a route that says nothing is closed to it
([Gateway](../services/gateway.md#personal-tokens-and-mcp)).

## Sessions, cookies and CSRF

The console session is a rotating refresh cookie: `__Host-carmona-rt`, `HttpOnly`, `Secure`,
`SameSite=Strict`, `Path=/`, holding `{id}.{secret}` where only the secret's SHA-256 is stored. Every
refresh rotates it, and a spent cookie presented again more than 10 seconds later ends **every** copy of that
session — that is the reuse detection, and the reason a stolen cookie has a short life. Inside those 10 seconds
the cookie the last refresh spent gets an access token and no cookie, and the session stays; the service cannot
tell a second tab or a reload from a copy. Idle limit 7 days, absolute 30 days, and logout ends the session the
cookie names, whichever of its secrets it shows, and expires the cookie. A sign-in that had begun when a password reset
closed the account's sessions [opens none](../services/auth.md#why-it-is-like-this). Expired sessions are deleted by a nightly job. Public sign-up is closed by
default: `POST /auth/register` answers `403 registration_closed` unless `carmona.gateway.registration-open` is
true (compose sets it, because the smoke test registers through the gateway).

Sign-in is braked twice: by the gateway's bucket per client address, whatever token the call carries, and by
auth-service's count of [wrong passwords](../services/auth.md#wrong-passwords-at-sign-in) per e-mail and client
address. That count keeps the e-mail and the address as SHA-256 only, for 15 minutes.

Because the cookie exists, the five POST endpoints that touch it are guarded twice: `SameSite=Strict` keeps
it off cross-site requests, and `OriginFilter` refuses a POST to `/auth/login`, `/auth/register`,
`/auth/refresh`, `/auth/logout` or `/auth/logout-all` whose `Origin` is not in `carmona.console.origins`
(`CONSOLE_ORIGINS`, `http://localhost:3000` in compose). `/auth/logout-all` clears the cookie but is called with the
access token, never the cookie, so for it the filter is a second lock behind the token. No `Origin` at all means not a browser — which is
why curl and SDKs still work. The same filter refuses a browser's call to `/mcp` from another origin, whatever its
method. There is no CSRF token because there is no form; the two locks above are the
whole defence, and `/v1` has no CORS configuration at all.

## Privacy by design: no content anywhere

The rule is that logs, metrics, events, error bodies and caches carry **ids and counts only**. Concretely:

- `AccessLogFilter` writes one JSON line per request — `request_id`, `method`, `path` (never the query
  string), `status`, `duration_ms`, `client_ip`, `client_closed`, and the ids the gateway resolved. No
  headers, no bodies.
- inference-service's `Metrics` tags its meters with `model` and, where it applies, `tier`, `outcome`, `code`,
  `mode`, `replica`, `kind`, `result`, `reason` or `cache`; an account, API key, request id or prompt never becomes a tag, and per-organization
  numbers live in usage data. The one way an organization id reaches a metric is inside the id of a model that
  organization registered (`org-<organization id>/<name>`).
- `UsageEvent` carries ids (event, request, organization, API key), model, mode, tier, token counts, status,
  the moments of the request and the engine's own timings, the HTTP status, the error code and the finish
  reason. Never a prompt, an answer or an IP.
- the gateway's `OpenAiErrors` builds every message from fixed strings, with nothing from the request echoed
  back and never `e.getMessage()`, and inference-service's `ApiErrorHandler` logs only the exception *class*,
  because a message can quote input.
- Nothing caches content: the only per-request cache is a keyed hash with a 60 s TTL.

The one route that sends a person's name and e-mail to other people is the member list of an organization, and only to members of
that same organization: every member sees the others' (a product decision, with no role rule). The names are read from
account-service when the list is asked and are not stored or cached in organization-service, and the log of a failed read holds the
exception class and the organization id only.

That rule is not left to review. `docker/smoke.sh` sends a random `CANARY-$RANDOM$RANDOM` through a sync
prompt, a streamed prompt, a malformed body, an over-context body and a query string, then greps every
container's logs, a full `pg_dumpall`, the gateway's access log file and Valkey's append-only file for the
canary, `Bearer `, the live API key, an engine key, `api_key=` and the value of a refresh cookie:

```bash
leaks=$( { "${DC[@]}" logs --no-color 2>&1; "${DC[@]}" exec -T db sh -c 'pg_dumpall -U "$POSTGRES_USER"'; access_log; valkey_file; } \
  | grep -acF -e "$canary" -e "Bearer " -e "$key2" -e "$engkey" -e "api_key=" -e "${keep#*=}" || true)
[[ $leaks == 0 ]] && echo "ok   the canary ... are in no log" \
  || { echo "FAIL $leaks lines leak the canary, a bearer header, a key or a query string"; note_fail; }
```

The same run asserts that the request appears in the access log with its `organization_id` and that the
access log did **not** reach stdout.

## The access log, and erasure

Brazil's Marco Civil da Internet (art. 15) requires connection records to be kept for six months, so the
gateway keeps them for 184 days: logback rolls `access.log` daily into `/var/log/carmona`, gzipped, on its
own appender that never writes to stdout. `AccessLogFilter` wraps the security chain, so refused requests
are recorded too — that is the point of a connection log; a client that hangs up first is recorded as 499.
`client_ip` is the TCP peer unless the peer is in `carmona.gateway.trusted-proxies` (empty as shipped), in
which case it is the last `X-Forwarded-For` entry, the one the nearest proxy wrote. Management paths are
numbered but not recorded.

Erasure is a chain of idempotent calls, not a cascade: `DELETE /accounts/{id}` calls organization-service to
remove the account's memberships (which answers **409** and lists every organization that is not closed where the
account is the sole owner), then auth-service to end every session and delete the account's personal tokens (the rows, not a flag), then
deletes the account and its tokens. `GET /accounts/{id}/export` returns the account and every organization it belongs to, paged through
100 at a time, and returns no password hash. Closing an organization is erasure by status: batch-service's
sweep (every minute, 5 s in compose) deletes its files and ends its running batches, and model-service and
deployment-service retire its models and its deployments by sweeps of their own. Its API keys stop at once:
organization-service asks auth-service to evict them from the cache before and after the commit, and answers
`503 cache_eviction_failed` if it cannot; the 60 s TTL only bounds a failed eviction.

The new address of a pending e-mail change is held in the link table (`account_token.new_email`) only while the link lives (24 hours at most, or until it is used or a password reset deletes it); the address, the token and the password are never logged.

Two rules follow from the same law. A sign-up must name the current versions of the terms and the privacy notice; they are kept on
the account row, with the server's moment, until the email is verified (then they become acceptances) or the account is erased.
An account whose email was never verified is erased after seven days
(`carmona.account.unverified-retention`, a daily sweep at 03:41 by default, which also deletes expired links).
And the proof that a holder accepted the terms and the privacy notice — `accounts.terms_acceptance`: document,
version, time and channel (`pilot_contract` for a provisioned account, `self_signup` for one that registered itself) —
is append-only by trigger, has no foreign key to the account on purpose so that
erasure does not reach it, and is part of the export.

## The engine keys of registered models

A model registered while the stack runs brings the key of its engine, a customer's credential for a machine that is open to the
internet. [model-service](../services/model.md) seals it with AES-256-GCM (a fresh random IV for every seal, the model id as
associated data) under a data key kept in a second secret file, `model_key`, which is mounted in that service and nowhere else. The
key is returned only by the list that inference-service reads, which is behind the shared secret and has no gateway route;
`GET /models/{id}` never shows it, and no log line, metric, exception message or `toString()` carries it (the tests look for a
`CANARY-<uuid>` key in the table, the answers and the log, and `smoke.sh` greps every log and a database dump for one). Retiring an
entry, or closing the organization that owns it, erases the addresses and the key.

**What the sealing does not protect:** someone who holds both the database and the `model_key` file, the key in clear in the memory
of model-service and of inference-service, and the key on the wire between the two, which is plain `http` inside the compose network
(TLS between services is a deployment concern, as for every internal call). Losing the file loses every stored key, and the models
must be registered again. The address of an engine can identify a person when the organization is one, which is why it goes with the
key.

## The engines the platform starts

A launch makes the platform start an engine on a machine, so deployment-service holds two more secrets. `docker/init-secrets.sh` makes both and the overlay `compose.machine.yaml` mounts them in that service only. A stack with no machine needs neither.

- **`agent_key`** is the bearer key of the machine agent. The agent compares it in constant time, and any other request is a 401 with an empty body. Only this key goes to the machine. Whoever holds it can start one of the engine images on the agent's two lists, `AGENT_ALLOWED_IMAGES` and `AGENT_MORE_IMAGES` (on a rented machine one for each engine kind the platform offers, the omni one only on a machine rented for an image model, and a second vLLM one while `engine.bitsandbytes-image` is set), with allowed flags and a model repository of their choice, on that machine. They can also have it download a model repository of their choice beside a running engine, for which the agent may remove other models from its cache, never the one the engine serves. They cannot run other code in the agent or mount a path. Treat it like a password.
- **`engine_key_seed`** is what the key of each engine comes from: an HMAC of the deployment and the run, derived again at each use and kept in no row. The key goes into the engine's environment and into no argument list, and the log tail of a failed engine is masked before it is stored. Changing the seed leaves a serving engine alone. One that is still starting no longer matches its key and fails its checks.

What this does not protect, in the order of the [ADR 0011](../decisions/0011-a-machine-is-driven-by-an-agent-that-starts-one-allowed-engine.md):

- **The link to the agent is plain `http`.** The private network between the stack and the machine is assumed to encrypt its own traffic. The engine's key crosses it on the way to the agent. A machine reached across the open internet runs the agent in TLS mode instead, and the backend's clients of it trust one pinned certificate and never fall back to `http`.
- **The engine's control routes ask no key.** The engine is published on loopback, and the network reaches it only through [the agent's door](../operations/own-machine.md#the-engines-port), which passes seven requests. A process on the machine, and another container on its default bridge network, still reach the engine's own port.
- **The Docker socket is root on the machine**, and the agent holds it. The key, a port that only the private network reaches, the digest allow list, the closed flag table and the missing shell are what limit the agent.
- **The network of the engine is open.** The engine container sits on Docker's default bridge network and can open connections to the machine's local network. The network is not closed. The [runbook](../operations/own-machine.md#close-the-network-of-the-engine) names the two mitigations, and neither is applied for you.

## The Hugging Face token of a gated model

A model that is gated is read with the customer's own Hugging Face token. The launch takes it in its body (`huggingFaceToken`, see the
[API reference](../api/reference-usage.md#deployments)) and it goes along one route only: the memory of the page, the request body, the read
of a gated model at Hugging Face, one column of the deployment's row (`hf_token_sealed`), the body of the download request to the machine agent (`hfToken`), and the memory of
the agent.

- **Sealed for that deployment only.** deployment-service seals it with AES-256-GCM (a fresh random IV for every seal, the deployment id as
  associated data), under a key it derives from the `engine_key_seed` with a fixed label. A sealed value copied to another row does not open
  there, and no new secret file exists. The seed is read at the first use, not at the start.
- **Kept until the deployment ends.** The value stays through serving, a stop, a failure and a resume, because a resumed run downloads
  again and needs it (a value that no longer opens is the exception, below). It is cleared when the row lands in `ended`, and a check constraint of the table refuses an `ended` row that still holds one.
- **Opened only to be sent.** Two things open it: the pipeline, for the download request, and a resume with `settings`, which sizes the model
  again and, when the model is gated, sends the token to Hugging Face with that read. Nothing else opens it. It is never an environment value, an
  argument or a mount of the engine, and never part of the idempotency hash, an event, a log line, an error text, an address or an answer.
  A detail that looks like a token is stored as `invalid`, and a line of an engine's log tail that holds one is masked with `***`.
- **When it cannot be opened**, because the seed was changed after the launch, the run fails with the reason `model_access_denied` and the
  customer launches again with the token. A `resume` with `settings` treats such a value as no token: a gated model is refused 422 `model_gated` and
  nothing changes, and a public one is resumed and the value is dropped from the row. A different token always needs a new launch.

**What this does not protect:** someone who holds both the database and the seed file, the token in clear in the memory of
deployment-service and of the agent, and the token on the wire between the two, which is plain `http` over the private network (the first
limit of [the engines the platform starts](#the-engines-the-platform-starts)). The tests look for a canary token in the row, the events,
the answers and the log.

## Why it is like this

- **Identity as a header, set once.** The alternative — every service verifying the JWT itself — needs the
  public key in every service and repeats the check in every service a request fans out to. The cost is that
  the gateway is a single point of trust, which is why the strip list is a constant a reviewer can read.
- **Cheapest check first.** A regex and a CRC32 before a cache read, a cache read before a network call, a
  token count before a database query. Garbage never becomes load.
- **402 rather than OpenAI's 429 `insufficient_quota`**, "because SDKs retry 429s, and retrying can't add
  credit". The status is the only signal some clients look at, so it has to mean what it says.
- **A canary instead of a policy document.** "No personal data in logs" is a claim until something greps
  for a string that was actually sent.

## What would change it

The access log is a file in a volume with no access control of its own; production ships it to a system with
restricted access, and that is unwritten. Password resets and the verification resend have a per-IP throttle (the anonymous bucket) and a
per-account one: at most three unused links of one kind issued within an hour, counted for one account and not for one
mailbox ([the three links](../services/account.md#the-three-links)). There is no DPA gate, no CSAM reporting flow and no
second factor. TLS in transit is a deployment concern that is not configured anywhere in this repository —
the edge proxy terminates it (Caddy is the design), and it is not built. Every one of those is listed in
[known gaps](../reference/gaps.md); the LGPD rules the code follows are engineering working rules, to be confirmed with legal counsel and a data protection officer before a launch.

## Where to look

- [IdentityHeadersFilter.java](https://github.com/carmonaai/back/blob/main/api/gateway-service/src/main/java/ai/carmona/gateway/IdentityHeadersFilter.java)
  — the strip list, the identity headers and the two endpoints that keep the cookie.
- [ApiKeyAuthenticationManager.java](https://github.com/carmonaai/back/blob/main/api/gateway-service/src/main/java/ai/carmona/gateway/ApiKeyAuthenticationManager.java)
  — the format check, the hash, the 60 s cache and the 402.
- [V1RequestFilter.java](https://github.com/carmonaai/back/blob/main/api/gateway-service/src/main/java/ai/carmona/gateway/V1RequestFilter.java)
  — the four refusals that run before authentication.
- [AccessLogFilter.java](https://github.com/carmonaai/back/blob/main/api/gateway-service/src/main/java/ai/carmona/gateway/AccessLogFilter.java)
  and [logback-spring.xml](https://github.com/carmonaai/back/blob/main/api/gateway-service/src/main/resources/logback-spring.xml)
  — the fields, the file and the 184-day retention.
- [docker/smoke.sh](https://github.com/carmonaai/back/blob/main/docker/smoke.sh) — the canary check and the
  fail-closed assertion, at the end of the run.
