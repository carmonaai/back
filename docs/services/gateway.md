# Gateway

**On this page:** what gateway-service is, the order its filters run in, what each filter refuses, API keys and their cache, personal tokens and `/mcp`, the credit gate, the route table and the error shape, then why it is built this way and what would change it. It is long on purpose: other pages link to its sections.

## What it is

`gateway-service` is the only service with a published port. It authenticates every caller, reads whether
the organization has prepaid credit left, and forwards the request to whichever service owns the path — and
nothing else is reachable from outside the network.

<figure class="cmn-figure">
<div class="cmn-flow" markdown="0">
<svg viewBox="0 0 760 280" role="img" aria-labelledby="gw-title" aria-describedby="gw-desc"
     xmlns="http://www.w3.org/2000/svg">
  <title id="gw-title">The gateway filter chain, and the two ways a request leaves it</title>
  <desc id="gw-desc">A request enters at the access log filter and passes down through the /v1 framing
  checks, authentication, the rate limit and the identity headers, in that order. It either leaves refused —
  a response written by the gateway itself — or continues into a routed upstream service.</desc>
  <defs>
    <marker id="gw-arrow-flow" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="6" markerHeight="6" orient="auto-start-reverse"><path class="cmn-arrow" d="M0 0 L10 5 L0 10 z"/></marker>
    <marker id="gw-arrow-accent" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="6" markerHeight="6" orient="auto-start-reverse"><path class="cmn-arrow" d="M0 0 L10 5 L0 10 z"/></marker>
  </defs>
  <!-- Hops in reading order: the request travels down the chain, then leaves one way or the other. -->
  <g id="gw-hops">
    <path id="gw-hop1" class="cmn-link cmn-link--flow cmn-dash" d="M354 45 V240"/>
    <path id="gw-hop2" class="cmn-link cmn-link--accent cmn-dash" d="M354 87 H420" marker-end="url(#gw-arrow-accent)"/>
    <path id="gw-hop3" class="cmn-link cmn-link--flow cmn-dash" d="M354 240 H420" marker-end="url(#gw-arrow-flow)"/>
  </g>
  <!-- The chain, top to bottom. The first filter is where a reader starts. -->
  <g class="cmn-node cmn-node--entry cmn-node--flow" id="gw-accesslog" aria-labelledby="gw-accesslog-label"><rect x="24" y="26" width="300" height="38" rx="10"/><text id="gw-accesslog-label" x="174" y="38">AccessLogFilter</text><text class="cmn-sub" x="174" y="54">request id, wraps everything</text></g>
  <g class="cmn-node cmn-node--flow" id="gw-v1" aria-labelledby="gw-v1-label"><rect x="24" y="68" width="300" height="38" rx="10"/><text id="gw-v1-label" x="174" y="80">V1RequestFilter</text><text class="cmn-sub" x="174" y="96">framing, size, credentials in URL</text></g>
  <g class="cmn-node cmn-node--flow" id="gw-auth" aria-labelledby="gw-auth-label"><rect x="24" y="110" width="300" height="38" rx="10"/><text id="gw-auth-label" x="174" y="122">Authentication</text><text class="cmn-sub" x="174" y="138">API key, then the credit flag</text></g>
  <g class="cmn-node cmn-node--flow" id="gw-ratelimit" aria-labelledby="gw-ratelimit-label"><rect x="24" y="152" width="300" height="38" rx="10"/><text id="gw-ratelimit-label" x="174" y="164">RateLimitFilter</text><text class="cmn-sub" x="174" y="180">per caller, fails open</text></g>
  <g class="cmn-node cmn-node--flow" id="gw-identity" aria-labelledby="gw-identity-label"><rect x="24" y="194" width="300" height="38" rx="10"/><text id="gw-identity-label" x="174" y="206">IdentityHeadersFilter</text><text class="cmn-sub" x="174" y="222">strip every inbound copy, then set</text></g>
  <g class="cmn-node cmn-node--flow" id="gw-route" aria-labelledby="gw-route-label"><rect x="24" y="236" width="300" height="38" rx="10"/><text id="gw-route-label" x="174" y="248">Route</text><text class="cmn-sub" x="174" y="264">bulkhead, breaker, deadline</text></g>
  <g class="cmn-node cmn-node--danger" id="gw-refused" aria-labelledby="gw-refused-label"><rect x="420" y="59" width="316" height="56" rx="10"/><text id="gw-refused-label" x="578" y="79">Refused here</text><text class="cmn-sub" x="578" y="97">400 to 429, 503, 504: see gateway errors</text></g>
  <g class="cmn-node cmn-node--flow" id="gw-upstream" aria-labelledby="gw-upstream-label"><rect x="420" y="212" width="316" height="56" rx="10"/><text id="gw-upstream-label" x="578" y="232">Routed upstream</text><text class="cmn-sub" x="578" y="250">inference, auth, account, billing…</text></g>
  <circle class="cmn-packet cmn-travel" r="5" style="offset-path: path('M354 45 V240'); --cmn-travel: 1.8s; --cmn-delay: 0s;"></circle>
  <circle class="cmn-packet cmn-packet--accent cmn-travel" r="4.5" style="offset-path: path('M354 87 H420'); --cmn-travel: 1s; --cmn-delay: 0.6s;"></circle>
  <circle class="cmn-packet cmn-travel" r="4.5" style="offset-path: path('M354 240 H420'); --cmn-travel: 1s; --cmn-delay: 1.2s;"></circle>
  <rect class="cmn-label-plate" x="104" y="4" width="140" height="16" rx="4"/><text class="cmn-label" x="174" y="16">the request enters here</text>
</svg>
</div>
<figcaption>The request enters at the top and travels down the chain in order: the access log assigns the
request id and writes its line when the exchange ends, the <code>/v1</code> checks run before Spring Security, then the
key is resolved, the bucket charged, the identity headers replaced, and the route chosen. Only two things
can happen next: the gateway writes a refusal itself, or the request reaches an upstream.</figcaption>
</figure>

<div class="cmn-legend">
  <span><i class="is-flow"></i> the request travelling (solid)</span>
  <span><i class="is-accent"></i> a response written by the gateway, refusals included (dashed)</span>
</div>

1. **`AccessLogFilter` opens the request.** It assigns a fresh `X-Request-Id` — a client's own value is
   replaced — stamps it on the response at commit time, and registers the line it writes when the exchange
   ends, however it ends.
2. **Five `WebFilter`s run before Spring Security.** `ShutdownDrain` refuses new work while the replica restarts,
   `OriginFilter` guards the cookie endpoints and `/mcp`, `V1RequestFilter` checks framing and body size on `/v1/` and caps the body of every other route,
   `RegistrationFilter` closes sign-up and `BatchHiddenFilter` hides the batch paths when batch is not offered.
   The [path of a request](../requests/edge.md) follows the first checks one by one.
3. **Authentication runs by path.** On `/v1/**` the API key is resolved by `ApiKeyAuthenticationManager` and
   the credit flag checked. On `/mcp` a [personal token](#personal-tokens-and-mcp) is exchanged for a JWT. Everywhere else a JWT is verified locally against the cached JWKS, except for the
   few `POST`s that need no login.
4. **`RateLimitFilter` charges a token bucket** keyed by the API key, the personal token, the account, or, for a
   call that needs no token, the client address: one Lua script in Valkey, so replicas share the rate.
5. **Two permit filters guard the route.** `UploadShareFilter` limits how many uploads of one organization may
   be arriving, and `RouteBulkheadFilter` limits the calls the route holds and how many of them are one
   organization's. Both refuse at once and never queue.
6. **The route's breaker, then `IdentityHeadersFilter`**, which removes every inbound identity header and sets
   its own: `id-account`, or `id-organization` + `id-api-key` + `tier` (and [`credit: none`](#the-credit-gate-and-the-brake-that-does-not-gate) where it applies); for a personal token `id-account`, `id-personal-token`, `mcp-scope` and `Authorization` with the minted JWT. It also sets `gateway-held-ms`, the whole
   milliseconds since `AccessLogFilter` accepted the request, and on `POST /auth/login` alone `client-address`, the
   address it read for the caller (an IPv6 one as its /64), which auth-service
   [counts wrong passwords by](auth.md#wrong-passwords-at-sign-in).
7. **The call is placed**, with the route's `response-timeout`.

## The chain, in the order it runs

| Order | Component | Kind | What it decides |
|---|---|---|---|
| first | `AccessLogFilter` | `WebFilter` | the request id, the moment the request was accepted (the start of the request's clock), and the access line written on the way out |
| +1 | `ShutdownDrain`, `OriginFilter`, `V1RequestFilter` | `WebFilter` | a replica that is restarting answers 503 `server_draining`; a browser `POST` to the five session endpoints must come from a console origin, and so must a browser's call to `/mcp`, whatever its method; framing, body size and credentials in the URL, for `/v1/`; the 1 MB cap of every other route |
| +2 | `RegistrationFilter` | `WebFilter` | `POST /auth/register` is 403 `registration_closed` unless `carmona.gateway.registration-open` is true |
| +3 | `BatchHiddenFilter` | `WebFilter` | with `carmona.gateway.batch-enabled` false (the production profile), every method on `/v1/files/**` and `/v1/batches/**` is a 404 `not_found`, before the key is looked at |
| next | Security chains | Spring Security | `apiKeys` on `/v1/**`, `mcp` on `/mcp` and `/mcp/`, the JWT chain everywhere else |
| first | `RateLimitFilter` | `GlobalFilter` | the flood brake, per caller |
| +1 | `UploadShareFilter` | `GlobalFilter` | how many request bodies of one organization may be arriving on a route |
| +2 | `RouteBulkheadFilter` | `GlobalFilter` | at most `max-concurrent` calls to this upstream, `organization-share` of them for one organization, refused rather than queued |
| +3 | `McpScopeFilter` | `GlobalFilter` | what the JWT of a [personal token](#personal-tokens-and-mcp) may do on the route |
| route | `RemoveRequestHeader`, `CircuitBreaker` | route filters | the `/v1` routes and `mcp` drop `Authorization`; the route's breaker, which with no fallback route lets `UpstreamFailureHandler` write the 503 |
| none declared | `IdentityHeadersFilter` | `GlobalFilter` | the headers the upstream is allowed to trust, and `gateway-held-ms` |
| last | `NettyRoutingFilter` | `GlobalFilter` | the call itself, with the route's `response-timeout` |

The orders are the `@Order` and `getOrder` values in the Java files, counted up from `Ordered.HIGHEST_PRECEDENCE`.
Filters at the same order keep no order among themselves that this page promises. The `WebFilter`s sit outside the
gateway's routing machinery and the `GlobalFilter`s inside it. That is why the `/v1` checks can refuse a request
before Spring Security sees it, and why the identity headers are set as late as possible. Because the security
chain runs before routing, a request for an unknown URL with no token is a 401, not a 404.

Two error handlers sit outside the chain. `UpstreamFailureHandler` writes the 413, 408, 503 and 504 that come from
the body read and the upstream call. `GatewayErrorHandler` writes the generic answer for every other status the
gateway did not choose. Both use `OpenAiErrors`.

## What `V1RequestFilter` refuses

`V1RequestFilter` exists because a body must not be readable two ways along the chain nginx → gateway →
inference-service. It refuses, in this order: a `Transfer-Encoding` header or an HTTP/1.0 request (400
`unsupported_framing`); a query string that matches `(?i)cmn_|key|token` anywhere in it (400
`credentials_in_url`), because query strings end up in logs and browser history; a `POST` with no
`Content-Length` (411 `length_required`); and a body over its cap (413 `request_too_large`). The body is also
counted as it is read, so a client that declares less than it sends is cut too.

The cap is a setting under `carmona.gateway.request-body`, and there are two settings. `max-size` is 4MB (4,194,304 bytes)
for every `/v1` request: files, batches, the model list, and every method but `POST` on the chat path and on the sound path. Two paths have a cap fixed in the
code, and no setting. The picture path, `/v1/images/generations`, has 32 KiB (32,768 bytes), whatever the method. The
sound path, `POST /v1/audio/transcriptions`, has 26,000,000 bytes, room for a sound file of 25,000,000 bytes and the
fields of the form; the gateway sends it to inference-service with the other inference paths.
`chat-max-size` is 32MB (33,554,432 bytes) for `POST /v1/chat/completions` only, the one request whose size
follows a model. The filter runs before the router, so it knows no route and no model, and the gateway cannot read
the model list: `chat-max-size` is one number set by hand for the deployment. 32MB equals the bound
inference-service holds a model with a window of 2,097,152 tokens to (2,097,152 × 16 bytes). It is a flood guard,
not a model limit; each model's own bound is [inference-service's](inference-request-limits.md). A
`chat-max-size` below `max-size` stops the gateway at start.

Every route outside `/v1/` has one cap, `/mcp` included: 1 MB (1,048,576 bytes), a constant and no setting. Their
bodies are small JSON. A declared length over it is 413 `request_too_large` at once and nothing is sent upstream; a
chunked body, which these routes accept, is counted as it is read and gets the same 413 once it passes the cap.

Two timeouts bound how long a body may take to arrive: `request-body.read-timeout` (10 s between reads) and
`request-body.timeout` (60 s in all). Past either, the connection is cut, with a 408 `request_timeout` when an
answer can still be sent. The 60 s did not grow with the chat cap: a 32MB body needs about 4.5 Mbit/s to arrive in
time (268,435,456 bits ÷ 60 s), and a slower sender is cut and sends it again. Nor did it grow for the sound path: the
full 26,000,000 bytes need about 3.5 Mbit/s.

A third bounds a connection that is not asking for anything: `server.netty.idle-timeout` (75 s). It closes a
connection that never sends a request, one whose request head is not complete 75 s after the connection opened or
after the last answer, and a kept connection with no next request. The timer runs only there, so it cuts no upload
and no answer: not a model that thinks for minutes before its first byte, and not a stream with a long pause. 75 s is
above the 30 s after which mcp-service's client drops an idle connection of its own. A proxy put in front of the
gateway must drop its idle connections sooner than 75 s: Caddy's default is 2 minutes, and a request it sends on a
connection the gateway has just closed can fail.

## API keys: the format check, the cache, and the 60-second TTL

`ApiKeyFormat` mirrors auth-service's `ApiKeys`: a prefix, then 43 base62 characters and a 6-character base62
CRC32 of those 43. The accepted prefixes are the setting `carmona.gateway.key-prefixes`. The shipped default is
`cmn_test_,cmn_live_`; the production profile accepts `cmn_live_` only, and it must equal auth-service's
`carmona.keys.prefix`. Each prefix must match `cmn_[a-z]+_` or the gateway does not start. A typo, garbage or a
prefix the deployment does not issue therefore costs no I/O at all and is a 401.

Only then does `ApiKeyAuthenticationManager` hash the key with SHA-256 and look up `apikey:{hash}` in Valkey. A
miss falls through to auth-service's `GET /api-keys/{hash}`, and **the answer is cached either way** for 60 s —
the literal string `none` for an unknown key, so garbage keys cannot hammer auth-service. The cached value is
five space-separated fields: `id organizationId status tier expiresAt`. The lookups to auth-service go through a
pool of at most 32 connections that live 5 s each, and a lookup that finds the pool busy for 2 s fails with a 503,
so a flood of unknown keys cannot take the sockets that login and refresh share. The one lookup a minute is also what stamps the key's last use in auth-service, so the `lastUsedAt` of the key list can be up to about a minute behind.

Three consequences follow from that cache:

- **Revocation and expiry do not wait for the TTL.** Revoking a key deletes the cache entry, so it stops
  working at once; the exceptions are a delete that fails and a lookup that read the key before the
  revocation committed and caches it again after the delete, and then the entry lives out its 60 s TTL.
  The expiry is a field of the cached value and is compared with the clock on every request, so a key
  that expires inside the 60 s TTL is refused as soon as it expires.
- **`status` is checked from the cache too.** A key of an organization that is not `active` is refused with
  `DisabledException`, which becomes 403 `organization_not_active`.
- **Expired and revoked answer the same 401.** Both are `invalid_api_key`, on purpose: the caller learns
  nothing about which.

If Valkey or auth-service is unreachable, authentication fails **closed** with a 503 `service_unavailable` and
`Retry-After: 5`.

## Personal tokens and `/mcp`

`/mcp` is the door for an AI client. It accepts a personal token and nothing else: `cmn_pat_`, 43 base62 characters and
their 6-character checksum, sent as `Authorization: Bearer`. A personal token is a 401 everywhere else, because it is
not a JWT and it is not a `/v1` API key.

`McpAuthenticationManager` checks the shape without I/O, hashes the token with SHA-256 and sends the hash to
auth-service (`POST /personal-tokens/exchange`), which answers with the token's id, account and scope and a JWT of 2
minutes. **Nothing is cached**, so a revoked or expired token is refused at its next call. The lookups have a pool of
their own, at most 8 connections, so a flood of made-up tokens cannot take the sockets of the API-key lookups or of the
JWKS fetch. An unknown token is a 401 `invalid_token`; anything else that is not a whole answer is a 503
`service_unavailable` with `Retry-After: 5`.

The call then goes to mcp-service with `id-account`, `id-personal-token`, `mcp-scope` and the minted JWT as
`Authorization`. The client's token never leaves the gateway. `/mcp` has the body cap of every route outside `/v1/`
([1 MB](#what-v1requestfilter-refuses), 413 `request_too_large`), refuses a foreign `Origin` (403 `forbidden_origin`) and
has a [flood bucket](#the-credit-gate-and-the-brake-that-does-not-gate) per token.

A call through the gateway with that JWT, one that carries the claim `mcp`, may do only what the route says for the
method, in the route's metadata (`mcp: "GET=read,POST=manage"`). The scopes are `read`, `manage` and `spend`, each
including the ones before it. No entry, no entry for the method, or a scope below the entry's is a 403
`not_for_personal_tokens`, so a new route is closed until somebody decides. A console token has no such claim and is not
looked at.

| Scope needed | Routes and methods |
|---|---|
| `read` | `GET` on `auth` (whoami), `personal-tokens`, `account`, `organization`, `organization-members`, `api-keys`, `billing-balance`, `billing-ledger`, `usage-summary`, `deployments`, `deployment-reads`, `deployment-fit`, `deployment-swap-check`, `usage-deployment`, `usage-deployment-requests`, `catalog`, `catalog-offers`, `catalog-smaller`, `catalog-presets` |
| `manage` | `POST` on `auth-logout-all`, `organization`, `organization-members`, `api-keys`; `PUT` on `account-rename`, `organization-rename`, `organization-member`; `DELETE` on `personal-token`, `organization`, `organization-member`, `api-keys`; `GET` on `account-export` |
| `spend` | `POST` on `deployment-launch` and `deployment-actions` (cancel, stop, resume, end, extend); `POST` and `DELETE` on `deployment-swap` |

A tool may ask for more than its route: [`member_set_role`](mcp.md#the-tools) needs `spend` for a role other than `member`.

Everything else is closed to a personal token whatever its scope: closing an account, signing in, registering and the
mailed links, changing an e-mail address, creating a personal token, the model check that takes a Hugging Face token, and all of `/v1`.

## The credit gate, and the brake that does not gate

After the key resolves, the manager reads `no_credit:{organization}`, the flag billing-service writes when
`balance + credit_limit ≤ 0`. Credit is asked only where reais are spent, so what the flag does depends on the path:

- On `/v1/chat/completions`, `/v1/images/generations`, `/v1/embeddings`, `/v1/rerank`, `/v1/audio/transcriptions`, `/v1/models` and `/v1/models/**`, the paths of the inference route, the gateway lets the
  request through and adds the internal header `credit: none`. Only inference-service knows the model: it refuses a
  public model with 402 and serves a model the organization registered for itself, which is never charged per token
  ([Admission](../requests/admission.md)). Listing and reading models is free.
- On every other `/v1` path, files and batches among them, the gateway itself answers **402** with OpenAI's
  `insufficient_quota` type and the code `insufficient_balance`. The paths it lets through are an allow list, so a
  new path is refused too. Under the `prod` profile files and batches are a 404 before that (`BatchHiddenFilter`).

The status is 402 rather than OpenAI's 429 because SDKs retry 429s and retrying cannot add credit. The check fails
closed: a Valkey outage here is a 503 on every `/v1` path, never a free request. [Billing](billing.md) owns the flag.

`RateLimitFilter` does the opposite and fails **open**. It is flood protection, and turning a Valkey blip into a
total outage would be a worse bug than the flood it prevents. It is also not the quota: the quota is the tier's
buckets in inference-service ([Admission](../requests/admission.md)).

| Bucket | Keyed by | Burst | Refill per second | Valkey key |
|---|---|---|---|---|
| `key` | the API key's id, on `/v1` | 6,000 | 100 | `rl:gw:key:{id}` |
| `account` | the console account, on a JWT, except on the calls that need no token | 20 | 10 | `rl:gw:account:{id}` |
| `token` | the personal token's id, on `/mcp` | 30 | 5 | `rl:gw:token:{id}` |
| `anonymous` | the client address, for every call that needs no token, also when it carries one: login, register, refresh, logout, verify-email, its resend, the confirm of a new e-mail and the two password-reset calls | 20 | 1 | `rl:gw:anonymous:{address}` |

A call that needs no token takes from the address's bucket whatever it carries, so that a signed-in caller tries a
password or a mailed link no faster than anyone else. The security chain and the brake read one list of those calls
and match it on the decoded path, so an encoded letter changes nothing.

The `token` bucket is for the calls on `/mcp` only: what a tool then calls runs on the minted JWT and spends the
`account` bucket, with the website's calls.

These are the values under `carmona.gateway.rate-limit` in `application.yaml`. The `key` bucket is sized from the
biggest tier of inference-service, twice its 3,000 requests per minute, so the brake never refuses a key before the
tier's own limit does. An IPv6 caller gets one `anonymous` bucket for its whole `/64`. The client address is the
last `X-Forwarded-For` entry, and only for a request that came from a `trusted-proxies` network (empty by default,
so the address is the TCP peer). Each bucket is one hash in Valkey: the script reads Valkey's own clock, refills,
takes one token and returns how long to wait. The hash expires once it would be full again, and never sooner than
120 s.

With Valkey down the filter logs a warning and falls back to buckets in the replica's memory, so each replica
counts alone and N replicas admit N times the rate until Valkey answers. Those buckets forget a caller idle for
120 s, and past 100,000 callers the filter clears every bucket rather than evicting carefully. A refusal is a 429
`rate_limit_exceeded` with the real refill wait, and the counter `carmona.gateway.rate_limit.refused` counts it by
route, never by caller.

## The route table

Routes live in `src/main/resources/application.yaml`; there is no `lb://` anywhere. Every route sets
`connect-timeout: 1000` (ms), and the global `httpclient.response-timeout` of 15 s is the floor for a route that
forgot to declare one.

| Route id | Methods | Paths | Target | `response-timeout` | Guards |
|---|---|---|---|---|---|
| `auth` | any | `/auth/login`, `/auth/register`, `/auth/whoami`, `/auth/refresh`, `/auth/logout` | `auth:8080` | 15 s | — |
| `auth-logout-all` | any | `/auth/logout-all` | `auth:8080` | 15 s | — |
| `personal-tokens` | `GET`, `POST` | `/auth/personal-tokens` | `auth:8080` | 15 s | — |
| `personal-token` | `DELETE` | `/auth/personal-tokens/{id}` | `auth:8080` | 15 s | — |
| `account-public` | `POST` | `/accounts/verify-email`, `/accounts/password-reset`, `/accounts/password-reset/confirm`, `/accounts/verify-email/resend`, `/accounts/confirm-email` | `account:8080` | 15 s | no login |
| `account` | `GET`, `DELETE` | `/accounts/{id}` | `account:8080` | 15 s | — |
| `account-export` | `GET` | `/accounts/{id}/export` | `account:8080` | 15 s | — |
| `account-rename` | `PUT` | `/accounts/{id}` | `account:8080` | 15 s | — |
| `account-email-change` | `POST` | `/accounts/{id}/email-change` | `account:8080` | 15 s | — |
| `organization` | `GET`, `POST`, `DELETE` | `/organizations`, `/organizations/{id}` | `organization:8080` | 15 s | — |
| `organization-members` | `GET`, `POST` | `/organizations/{id}/members` | `organization:8080` | 15 s | — |
| `organization-member` | `PUT`, `DELETE` | `/organizations/{id}/members/{idMember}` | `organization:8080` | 15 s | — |
| `organization-rename` | `PUT` | `/organizations/{id}` | `organization:8080` | 15 s | — |
| `api-keys` | `GET`, `POST`, `DELETE` | `/organizations/{organization}/api-keys`, `.../api-keys/{id}`, `.../api-keys/{id}/rotate` | `auth:8080` | 15 s | — |
| `billing-balance` | `GET` | `/billing/organizations/{id}/balance` | `billing:8080` | 15 s | — |
| `billing-ledger` | `GET` | `/billing/organizations/{id}/ledger` | `billing:8080` | 15 s | — |
| `usage-summary` | `GET` | `/usage/organizations/{id}/summary` | `usage:8080` | 15 s | — |
| `deployments` | `GET` | `/organizations/{organization}/deployments`, `.../deployments/{name}` | `deployment:8080` | 15 s | — |
| `deployment-reads` | `GET` | `/organizations/{organization}/deployments/{name}/events`, `/organizations/{organization}/offers`, `/organizations/{organization}/deployments/{name}/gpu` | `deployment:8080` | 15 s | — |
| `deployment-fit` | `GET` | `/organizations/{organization}/deployments/{name}/fit` | `deployment:8080` | 20 s | — |
| `deployment-swap-check` | `GET` | `/organizations/{organization}/deployments/{name}/swap-check` | `deployment:8080` | 20 s | — |
| `deployment-launch` | `POST` | `/organizations/{organization}/deployments/launch` | `deployment:8080` | 25 s | — |
| `deployment-actions` | `POST` | `/organizations/{organization}/deployments/{name}/{action}`, where `action` is `cancel`, `stop`, `resume`, `end` or `extend` | `deployment:8080` | 25 s | — |
| `deployment-swap` | `POST`, `DELETE` | `/organizations/{organization}/deployments/{name}/swap` | `deployment:8080` | 25 s | — |
| `usage-deployment` | `GET` | `/usage/organizations/{organization}/deployments/{name}/requests`, `.../requests/{requestId}`, `.../window` | `usage:8080` | 30 s | — |
| `catalog` | `GET` | `/catalog/models`, `/catalog/models/lookup` | `deployment:8080` | 20 s | — |
| `catalog-offers` | `GET` | `/organizations/{organization}/catalog/offers` | `deployment:8080` | 20 s | — |
| `catalog-check` | `POST` | `/organizations/{organization}/catalog/models/check` | `deployment:8080` | 20 s | — |
| `catalog-smaller` | `GET` | `/organizations/{organization}/catalog/models/smaller` | `deployment:8080` | 20 s | — |
| `catalog-presets` | `GET` | `/organizations/{organization}/catalog/presets` | `deployment:8080` | 20 s | — |
| `usage-deployment-requests` | `GET` | `/usage/organizations/{organization}/deployment-requests` | `usage:8080` | 30 s | — |
| `inference` | any | `/v1/chat/completions`, `/v1/images/generations`, `/v1/embeddings`, `/v1/rerank`, `/v1/audio/transcriptions`, `/v1/models`, `/v1/models/**` | `inference:8080` | 660 s | `max-concurrent` 96, `organization-share` 64, `upload-share` 8, breaker `inference` |
| `batch` | `GET`, `POST`, `DELETE` | `/v1/files`, `/v1/files/{id}`, `/v1/files/{id}/content`, `/v1/batches`, `/v1/batches/{id}`, `/v1/batches/{id}/cancel` | `batch:8080` | 60 s | `max-concurrent` 16, `upload-share` 4, breaker `batch` |
| `mcp` | any | `/mcp` | `mcp:8080` | 60 s | a personal token, `max-concurrent` 64 |

Only the paths and methods in this table have a route. The operator's calls on deployment-service (create,
connect or replace the engine, and the two DELETEs that stop the engine and end a deployment), the listing and
creation of accounts, the credential check, the lookup of a key by its hash and the exchange of a personal token's hash have none, and so no way in from
outside. The two `/v1` routes also carry
`RemoveRequestHeader=Authorization`: the API key never travels further than the gateway, which sends the identity
headers instead. A client reads the same routes in the [API reference](../api/reference.md#all-routes); the
settings behind this page are in the [configuration reference](../operations/configuration.md#gateway-service).

The six `deployment-` routes carry what a member does with a deployment: the offers, the events and what the cards show,
the fit of other settings, the check of another model and the change to it, the launch and the five verbs. Like `deployments`, they take an account's token and no API key. `deployment-launch`,
`deployment-actions` and `deployment-swap` wait 25 s because deployment-service reads the model's facts from Hugging Face before it writes anything. At a launch of a chat model and at a resume with `settings` that is up to three calls of
6 s each, five for a model that may draft. A launch of an [image model by name](catalog.md#image-models-by-name) reads the repository's files instead: no file is asked later than 14 s after the read began, and a request already in flight may take up to 6 s per exchange more. A [GGUF repository](catalog.md#gguf-repositories) costs by its headers: the API, then a request and its redirect for each header read (from the smallest file up to the model, then the file that would start, and the projector), with no further header after 12 seconds of one such step. A change of model reads twice, the catalog's lookup (unless it is kept) and then a launch's read: up to six calls, eight when the model may draft, more for a GGUF repository (the headers of a public one are kept 6 hours, so the second read asks for few), and one more lookup-sized read for a gated model with a token. The gateway passes the `Idempotency-Key` header of a launch on untouched, and its flood brake counts these
calls in the account's bucket as it counts any other. A `POST` to a word after the name that is none of the five verbs or `swap` has no
route and gets the gateway's own 404.

The five `catalog` routes carry what deployment-service reads for the console: a page of models and the lookup of one model (`catalog`, any account), the offers of one organization (`catalog-offers`, a member), the check of a gated model with the customer's own Hugging Face token (`catalog-check`, a member, the one `POST`) the smaller versions of a model (`catalog-smaller`, a member) and the presets (`catalog-presets`, a member). Like `deployments`, they take an account's token and no API key. They are whole paths, with the one method each, and they wait 20 s for two reasons: a lookup of a safetensors model is up to three Hugging Face requests, while one of a [GGUF repository](catalog.md#gguf-repositories) costs by its headers (the API, then a request and its redirect for each header read from the smallest file up to the model, and for the projector), and a list page or a smaller-versions read refills from the hub, one request after another ([limits](catalog.md#freshness-and-limits)). The gateway reads no body on them and has no filter on them: the token of a check passes from the customer's body to deployment-service, and the gateway's log keeps ids only. A path beside them (`/catalog/gpus`, `/catalog/models/x`) has no route and gets the gateway's own 404. [Catalog](catalog.md) describes what they answer.

The numbers on `inference` are chosen against the service behind it. 660 s covers inference's own 600 s
non-streamed ceiling plus a margin for the response to start, and does not cut a streaming answer off.
The permit of `max-concurrent` is taken before a byte of the body is read and held until the answer has been
written, so for a stream it counts streams per replica. `organization-share: 64` is how many of the 96 one
organization holds at most, each until its call ends, however long the stream or slow the reader, so 32 places are
always left for the others. 64 matches inference's engine pool (`max-connections`), so one organization can still
fill one engine; that pool is kept per engine address and refuses after a second when full, so the places above 64
build no queue behind it. `upload-share` is how many permits one organization may hold while its request body is
still arriving, so that idle connections of one organization keep few of them.

`ResilienceConfiguration` declares one breaker per `/v1` route, `inference` and `batch`: a sliding window of 20
calls (and 20 as the minimum), a 50% failure threshold, 30 s open, 5 half-open probes and a slow-call threshold of
700 s, above every route timeout, so no call counts as slow. The numbers are constants in Java rather than
properties. The route's `statusCodes: 504` makes an upstream 504 count as a failure; 500, 502 and 503 from the
service pass through untouched, body and `Retry-After` included, and never count, because the breaker is shared by
every tenant on the replica. `disable-time-limiter` is `true`, because the route's `response-timeout` is the
deadline. A bulkhead refusal never reaches the breaker, and a client's own body fault (too big, too slow, dropped)
is ignored by it.

The gateway keeps **no connection pool** to the upstreams: `httpclient.pool.type` is `DISABLED`, so every call opens
a connection, and `ReplicaSpread` resolves the upstream name per request (an answer of the DNS is trusted for
`dns-cache-ttl`, 5 s) and so balances across the replicas behind it.

## Errors and the access log

The gateway writes every error body itself, in the OpenAI shape, and keeps one access-log line per request. The codes, statuses and `Retry-After` values are in [Gateway errors and the access log](gateway-errors.md).

## Why it is like this

**No auth call on the request path.** The JWT is verified locally against auth-service's JWKS — cached by
Nimbus and fetched through a pool of its own, 2 connections, with a 1 s connect and a 2 s response timeout — and
an API key is resolved from a 60 s Valkey cache.

**Strip, then set.** `IdentityHeadersFilter` removes `id-account`, `id-organization`, `id-api-key`, `tier`,
`credit`, `batch-line`, `x-internal-token`, `gateway-held-ms`, `cookie`, every `x-forwarded-*`, `forwarded`, `traceparent`,
`tracestate`, `baggage`, `id-personal-token`, `mcp-scope`, `connection` and `client-address` from the inbound request before adding its
own (`Connection` because the gateway drops every header a client names in it, after the filter has set its own). Services trust these headers and
nothing else, so an inbound copy would be a complete authentication bypass. `Cookie` is removed too, except on the
two paths that need `__Host-carmona-rt`, `/auth/refresh` and `/auth/logout`. `/auth/logout-all` gets none: the account
comes from the token.

**No WebSocket proxy.** The gateway does not proxy WebSocket upgrades: they are handled as plain HTTP requests. No
service behind it speaks WebSocket.

## What would change it

- **A deployment that forgets the production profile keeps the test prefix.** `key-prefixes` defaults to
  `cmn_test_,cmn_live_`, and only `application-prod.yaml` narrows it to `cmn_live_`; nothing fails or logs without
  the profile. The same is true of `batch-enabled`, which defaults to true.
- **The cached status and tier can be up to a minute old.** auth-service deletes the cached entries of an
  organization when it is closed or the operator changes its tier or status, and a key's entry when the key
  is revoked; if that delete fails, the old entry lives out its 60 s TTL. Shortening the TTL is the fix if it
  ever matters.
- **`RateLimitFilter` has no shared memory of a Valkey outage.** Its fallback buckets are per-replica and
  reset wholesale past 100,000 keys, so they bound one instance's flood, not a fleet's.
- **The `/v1` body cap is 4 MB** for everything but a chat completion, a picture request (a fixed 32 KiB) and a sound
  request (a fixed 26,000,000 bytes), so it is also what caps a Batch file upload
  (batch-service's own multipart limit is 4MB too, and the two are raised together); OpenAI allows 200 MB. A chat
  completion has its own cap, 32 MB, one number for the whole deployment because the gateway cannot read the model list.
- **No cap on open connections.** The idle timeout bounds how long a silent connection lasts, not how many a caller
  holds ([row 100](../reference/gaps-ceilings.md)).
- **Alerts are visible but nobody is paged.** There is no Alertmanager destination configured; the rules are in [Alerts](../operations/alerts.md).

## Where to look

- [application.yaml](https://github.com/carmonaai/back/blob/main/api/gateway-service/src/main/resources/application.yaml) — the route table and every timeout.
- [GatewayApplication.java](https://github.com/carmonaai/back/blob/main/api/gateway-service/src/main/java/ai/carmona/gateway/GatewayApplication.java) — the three security chains and the JWKS decoder.
- [ApiKeyAuthenticationManager.java](https://github.com/carmonaai/back/blob/main/api/gateway-service/src/main/java/ai/carmona/gateway/ApiKeyAuthenticationManager.java) — the key cache, the TTL and the credit gate.
- [McpAuthenticationManager.java](https://github.com/carmonaai/back/blob/main/api/gateway-service/src/main/java/ai/carmona/gateway/McpAuthenticationManager.java) — the exchange of a personal token.
- [McpScopeFilter.java](https://github.com/carmonaai/back/blob/main/api/gateway-service/src/main/java/ai/carmona/gateway/McpScopeFilter.java) — the scope rule.
- [RateLimitFilter.java](https://github.com/carmonaai/back/blob/main/api/gateway-service/src/main/java/ai/carmona/gateway/RateLimitFilter.java) — the flood brake and its Lua script.
- [IdentityHeadersFilter.java](https://github.com/carmonaai/back/blob/main/api/gateway-service/src/main/java/ai/carmona/gateway/IdentityHeadersFilter.java) — the strip list and the headers it sets.
- [OpenAiErrors.java](https://github.com/carmonaai/back/blob/main/api/gateway-service/src/main/java/ai/carmona/gateway/OpenAiErrors.java) — every error body the gateway can write.
