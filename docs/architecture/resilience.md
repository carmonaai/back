# Resilience

## What it is

Every dependency in this system is allowed to fail, and each one fails in a way that was chosen rather than
discovered: a timeout on every outbound call, a circuit breaker and a bulkhead around the two routes that can
absorb a flood and around every Feign call, a single retry that is only legal before the first byte, and a rule about which failures close
the door (a key lookup, a credit check) and which one deliberately leaves it open (the flood brake).

## A dependency failing at three different points

<figure class="cmn-figure">
<div class="cmn-flow" markdown="0">
<svg viewBox="0 0 760 280" role="img" aria-labelledby="resil-title" aria-describedby="resil-desc"
     xmlns="http://www.w3.org/2000/svg">
  <title id="resil-title">The engine failing before the first byte, while silent, and mid-stream</title>
  <desc id="resil-desc">Three rows, one per failure: an engine that cannot be reached after one retry, an engine that goes silent for thirty seconds, and an engine that closes the stream after the first byte. Each row ends with what the client sees.</desc>

  <defs>
    <marker id="resil-arrow-flow" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="6" markerHeight="6" orient="auto-start-reverse"><path class="cmn-arrow" d="M0 0 L10 5 L0 10 z"/></marker>
  </defs>

  <!-- Row 1: unreachable. Row 2: silent. Row 3: closed after the first byte. -->
  <g id="resil-hops">
    <path id="resil-hop1" class="cmn-link cmn-link--flow cmn-dash" d="M104 58 H160" marker-end="url(#resil-arrow-flow)"/>
    <path id="resil-hop2" class="cmn-link cmn-link--flow cmn-dash" d="M270 58 H330" marker-end="url(#resil-arrow-flow)"/>
    <path id="resil-hop3" class="cmn-link cmn-link--flow cmn-dash" d="M104 138 H160" marker-end="url(#resil-arrow-flow)"/>
    <path id="resil-hop4" class="cmn-link cmn-link--flow cmn-dash" d="M270 138 H330" marker-end="url(#resil-arrow-flow)"/>
    <path id="resil-hop5" class="cmn-link cmn-link--flow cmn-dash" d="M104 218 H160" marker-end="url(#resil-arrow-flow)"/>
    <path id="resil-hop6" class="cmn-link cmn-link--flow cmn-dash" d="M270 218 H330" marker-end="url(#resil-arrow-flow)"/>
  </g>

  <g class="cmn-node cmn-node--entry cmn-node--soft" id="resil-client1" aria-labelledby="resil-client1-label">
    <rect x="20" y="36" width="84" height="44" rx="10"/><text id="resil-client1-label" x="62" y="54">Client</text>
    <text class="cmn-sub" x="62" y="69">the caller</text>
  </g>
  <g class="cmn-node cmn-node--flow" id="resil-inference1" aria-labelledby="resil-inference1-label">
    <rect x="160" y="36" width="110" height="44" rx="10"/><text id="resil-inference1-label" x="215" y="54">Inference</text>
    <text class="cmn-sub" x="215" y="69">relays the stream</text>
  </g>
  <g class="cmn-node cmn-node--danger" id="resil-engine1" aria-labelledby="resil-engine1-label">
    <rect x="330" y="36" width="116" height="44" rx="10"/><text id="resil-engine1-label" x="388" y="54">Engine</text>
    <text class="cmn-sub" x="388" y="69">unreachable</text>
  </g>
  <g class="cmn-node cmn-node--soft" id="resil-out1" aria-labelledby="resil-out1-label">
    <rect x="500" y="36" width="244" height="44" rx="10"/><text id="resil-out1-label" x="622" y="54">503 engine_unavailable</text>
    <text class="cmn-sub" x="622" y="69">after one retry, at connect</text>
  </g>

  <g class="cmn-node cmn-node--entry cmn-node--soft" id="resil-client2" aria-labelledby="resil-client2-label">
    <rect x="20" y="116" width="84" height="44" rx="10"/><text id="resil-client2-label" x="62" y="134">Client</text>
    <text class="cmn-sub" x="62" y="149">still waiting</text>
  </g>
  <g class="cmn-node cmn-node--flow" id="resil-inference2" aria-labelledby="resil-inference2-label">
    <rect x="160" y="116" width="110" height="44" rx="10"/><text id="resil-inference2-label" x="215" y="134">Inference</text>
    <text class="cmn-sub" x="215" y="149">relays the stream</text>
  </g>
  <g class="cmn-node cmn-node--danger" id="resil-engine2" aria-labelledby="resil-engine2-label">
    <rect x="330" y="116" width="116" height="44" rx="10"/><text id="resil-engine2-label" x="388" y="134">Engine</text>
    <text class="cmn-sub" x="388" y="149">silent 30 s</text>
  </g>
  <g class="cmn-node cmn-node--soft" id="resil-out2" aria-labelledby="resil-out2-label">
    <rect x="500" y="116" width="244" height="44" rx="10"/><text id="resil-out2-label" x="622" y="134">503 engine_timeout</text>
    <text class="cmn-sub" x="622" y="149">no retry: silence is overload</text>
  </g>

  <g class="cmn-node cmn-node--entry cmn-node--soft" id="resil-client3" aria-labelledby="resil-client3-label">
    <rect x="20" y="196" width="84" height="44" rx="10"/><text id="resil-client3-label" x="62" y="214">Client</text>
    <text class="cmn-sub" x="62" y="229">has tokens</text>
  </g>
  <g class="cmn-node cmn-node--flow" id="resil-inference3" aria-labelledby="resil-inference3-label">
    <rect x="160" y="196" width="110" height="44" rx="10"/><text id="resil-inference3-label" x="215" y="214">Inference</text>
    <text class="cmn-sub" x="215" y="229">relays the stream</text>
  </g>
  <g class="cmn-node cmn-node--danger" id="resil-engine3" aria-labelledby="resil-engine3-label">
    <rect x="330" y="196" width="116" height="44" rx="10"/><text id="resil-engine3-label" x="388" y="214">Engine</text>
    <text class="cmn-sub" x="388" y="229">closed mid-stream</text>
  </g>
  <g class="cmn-node cmn-node--soft" id="resil-out3" aria-labelledby="resil-out3-label">
    <rect x="500" y="196" width="244" height="44" rx="10"/><text id="resil-out3-label" x="622" y="214">error event, then [DONE]</text>
    <text class="cmn-sub" x="622" y="229">usage: error, not billed</text>
  </g>

  <circle class="cmn-packet cmn-travel" r="5" style="offset-path: path('M104 58 H160'); --cmn-travel: 0.5s; --cmn-delay: 0s;"/>
  <circle class="cmn-packet cmn-travel" r="5" style="offset-path: path('M104 138 H160'); --cmn-travel: 0.5s; --cmn-delay: 0.4s;"/>
  <circle class="cmn-packet cmn-travel" r="5" style="offset-path: path('M104 218 H160'); --cmn-travel: 0.5s; --cmn-delay: 0.8s;"/>

  <rect class="cmn-label-plate" x="210" y="92" width="180" height="16" rx="4"/><text class="cmn-label" x="300" y="104">connect fails: one retry only</text>
  <rect class="cmn-label-plate" x="208" y="172" width="184" height="16" rx="4"/><text class="cmn-label" x="300" y="184">silence is never retried</text>
  <rect class="cmn-label-plate" x="200" y="252" width="200" height="16" rx="4"/><text class="cmn-label" x="300" y="264">the error travels inside the stream</text>
</svg>
</div>
<figcaption>Three ways the same engine can fail, and three different things the client gets. In row 1 the
connection never opens, so one retry is legal and the second failure is a 503. In row 2 nothing arrives for
30 s: a timeout means overload, and retrying would only add load. In row 3 the answer had already started, so
a retry would replay tokens the client has — the stream carries the error and ends.</figcaption>
</figure>

<div class="cmn-legend">
  <span><i class="is-flow"></i> the request reaching inference (solid); the engine node repeats in every row</span>
</div>

1. **The client sends a request** and inference-service admits it — a rate bucket in Valkey and a share of
   the engine's slots (a lease in Valkey on one replica). Everything after this point is the engine's problem,
   not the caller's.
2. **The engine cannot be reached.** `Engine.stream` retries exactly once, and only while nothing has been
   written back to the client; the predicate is `WebClientRequestException`, which is what a refused
   connection raises, or an engine 5xx answer. Both attempts spent, `ApiError.from` maps a refused connection to
   `503 engine_unavailable` and an engine 5xx to `502 engine_error`.
3. **The engine goes silent.** The first event must arrive within `ttft-timeout` (30 s) and each next one
   within `idle-timeout` (30 s); these are the global values, and a model's entry may set its own of each, and of
   `response-timeout`, with the global one as the fallback. The time between events is counted only while the next one
   is asked for: while the caller takes nothing, the engine is not read, and after `idle-timeout` with a write that
   cannot be taken the caller's connection is closed and the request ends `cancelled` (`ok` where the engine's stream had
   been read to its end and all of it handed on to the connection), not as an error
   ([Ending](../requests/ending.md)). The time runs only on such a write: an answer that fits in the buffers on the way
   is written in full, ends `ok` and nothing is closed. A non-streamed chat, rerank, transcription or picture answer its caller does not take is
   closed the same way and stays `ok`, for the engine had answered; an answer of vectors still being read from the engine
   ends `cancelled`, as a stream does. A `TimeoutException` is not retried: an engine that is
   not answering is busy, so it maps to `503 engine_timeout`.
4. **The engine dies after the first token.** The response is committed, so no status code can be rewritten.
   `ChatHandler` ends the stream with an OpenAI-shaped error event followed by `data: [DONE]`, and the usage
   event records the outcome as `error`: recorded, and not billed, because the failure is ours.
5. **The usage is settled either way**: `Admission.settle` runs before the usage event, and the event reaches
   the Valkey stream whatever happened, so a cancelled stream is billed for what the engine said (vLLM sends usage with each chunk), and for the chunks relayed when it sent none ([Ending](../requests/ending.md)).
6. **Each row ends in a different number**, and the difference is the point: two 503s that name a time to
   come back, and a stream that ends with an error the caller must not retry.

## What each hop is allowed to cost

| Hop | Connect | Read | Set in |
|---|---|---|---|
| gateway → any route | 1000 ms | 15 s default; `/v1/chat/completions`, `/v1/images/generations`, `/v1/embeddings`, `/v1/rerank`, `/v1/audio/transcriptions` and `/v1/models` 660 s, files and batches 60 s, `/mcp` 60 s, a deployment launch, the verbs on a deployment and the change of its model 25 s, the catalog reads, the fit of a deployment and the swap check 20 s, the deployment request log 30 s | `application.yaml`, per-route `metadata` |
| Feign clients (account, auth, usage, billing, batch, model, organization, deployment services) | 1000 ms | 3 s; 5 s for deployment → model, deployment → billing and deployment → batch | `spring.cloud.openfeign.client.config.<name>` |
| gateway → auth (key lookup, JWKS) | 1000 ms | 2 s | `GatewayApplication` |
| mcp-service → gateway (a tool's calls) | 2000 ms | 30 s; no redirect, no retry; an answer cut at 8 MiB | `Gateway` |
| inference → model-service (registered models) | 1000 ms | 5 s a page, 30 s a whole read, 2 s for the first read | `ModelRosterSync` |
| inference → engine, first event | 1000 ms | 30 s (`ttft-timeout`, global; per model if the entry sets one; an optional prefill allowance can raise it for a long prompt) | `Engine`, `InferenceProperties` |
| inference → engine, whole non-streamed answer | — | 600 s (`response-timeout`, global; a model's own is at most this). An answer of vectors is passed on as it arrives: the 600 s are the time to its first byte, each next piece has 30 s (`idle-timeout`), and the write to the caller is cut 600 s after that byte | same |
| inference → usage-service (usage relay) | 1000 ms | 5 s | `UsageReporter` |
| deployment → Hugging Face (a model's facts) | 3 s | 6 s for the whole exchange of each request; no retry; a [file of the repository](../services/catalog.md#reading-a-file-of-a-repository) is read behind at most one redirect, the API's answer behind none; four checks at once, the fifth is `503 model_facts_unavailable`; an [image model](../services/catalog.md#image-models-by-name) takes one of the four and is also read one at a time (a second one, or one beside a catalog lookup of an image model, is the same `503`), and no file of it is asked later than 14 s after it began (a request in flight may take its own 6 s per exchange more); bodies cut at 2 MiB and 4 MiB (`config.json`), and a body over a cap is `model_not_servable`, never a 503 (the tensor index a launch may read for [drafting](../services/catalog.md#what-a-launch-runs) is cut at 4 MiB too, and whatever goes wrong with it only means no drafting); of an [image repository](../services/catalog.md#image-models-by-name) a `README.md` over 256 KiB refuses nothing (the class's steps and guidance are used) and a safetensors header over 32 MiB is `model_facts_incomplete`; a [GGUF header](../services/catalog.md#gguf-repositories) is read in windows of at most 16 MiB, and an answer longer than its window is `model_facts_unavailable`, a 503 | `ModelFacts` |
| deployment → Hugging Face (the catalog's list and lookup) | 3 s | 6 s for the whole exchange of each request; no retry, no redirect followed but the one of a [file's read](../services/catalog.md#reading-a-file-of-a-repository); two at a time (a third waits up to 5 s for a place, at most eight wait, then a bare `503`), the operations 1 s apart; an API answer cut at 2 MiB and `config.json` at 4 MiB; a lookup body over a cap is `model_not_servable`, never a 503 (of an image repository a `README.md` over 256 KiB refuses nothing, and a safetensors header over 32 MiB is `model_facts_incomplete`), and a list page over its cap keeps its whole rows; an [image model](../services/catalog.md#image-models-by-name) is read one at a time, and no file of it is asked later than 14 s after the request began (a request in flight may take its own 6 s per exchange more) | `HuggingFaceReads`, `ModelFacts` |
| deployment → the two public price lists and the central bank's rate | 3 s | 15 s for the whole exchange; no redirect followed; bodies cut at 8 MiB; no retry within a read, a failed source waits 5 minutes and keeps its last good records; the catalog's own threads, never in a customer's request | `CatalogSources` |
| deployment → machine agent | 3 s | 3 s for the whole exchange; 8 s for the cancel of a download, which the agent holds for up to 5 s before it answers; 5 s for the [look](../services/deployment.md#is-a-machine-there) at each machine of your own every 10 s, one open at a time for each and none from a request; no retry, no redirect, HTTP/1.1, the agent key as the only credential; an answer cut at 256 KiB, the read of an engine, which carries its log, at 2 MiB, and one over it is an agent that does not answer. The same limits hold for the agent of a rented machine, over TLS pinned to its certificate | `AgentWire`; the look: `OwnMachineProvider` |
| deployment → the rental providers' APIs | 5 s | 20 s for the whole exchange, 6 s for each call that reads the list behind an offer (Lium's is one call, UpCloud's three, Verda's two after a sign-in when its token has run out, Hyperstack's three, DigitalOcean's and Runcrate's one a page) and for each of the two calls of a Lium extend and the three of a Runcrate one, which a customer may be waiting for; 10 s for one read of a list, all its calls together, whoever asks; no redirect followed and no retry, HTTP/1.1; an answer cut at 8 MiB, and one over it is no answer; after a 429 Verda and DigitalOcean are sent nothing until its `retry-after` has passed, a minute at most | `LiumClient`, `VmHttp`, `UpcloudRentals`, `VerdaRentals`, `HyperstackRentals`, `DigitalOceanRentals`, `RuncrateVmRentals`, `RentedProvider` |
| deployment → engine (watch and checks) | 3 s | health 3 s; the three reads of the check 5 s each; the first completion 60 s (for an embedding or rerank model the vectors or scores instead, read up to 2 MiB; for a speech to text model the text of a short sound instead; for an image preset one picture instead, 120 s; for an image model picked by name two pictures, 120 s each); each for the whole exchange, no retry; the [measure of the speed](../services/deployment.md#a-launch) of a serving engine has 25 s for everything it asks, on a client of its own, and its stream is cut at 2 MiB, of whose lines at most 4,096 with data are kept; bodies cut at 64 KiB, the picture's answer at 16 MiB, the metrics at 2 MiB; the completion or the picture goes out on a connection of its own, because an engine may close its socket after each answer and a POST is never repeated; a missed check is one log line (deployment, run, code, try) | `EngineProbe` |
| gateway/inference → Valkey | 1 s | 1 s in the gateway, 500 ms in inference | `spring.data.redis` |

The engine pool is its own `ConnectionProvider` with `maxConnections: 64` and a 1 s `pendingAcquireTimeout`.
An idle connection to an `http` engine is closed after 4 s — under the engines' 5 s keep-alive, so a closed
socket is never reused. One to a rented machine (`https`, pinned) may stay idle for 90 s: its far end is the
agent's TLS proxy, which closes no idle connection, so a chat after a quiet minute pays no new handshake. An
open connection carries no further request once its address has another pin, or none. A full pool refuses at
once instead of queueing for reactor-netty's 45 s default. The readers of an engine's `/metrics` and
`/v1/models` use a second pool with a 4 s `maxIdleTime` for every address.

## Circuit breakers and bulkheads, per route

At the gateway, the two routes that can absorb a flood have both, and the route `mcp` has a bulkhead alone:

| Route | Breaker | Bulkhead (`metadata.max-concurrent`) | Fallback code |
|---|---|---|---|
| `inference` (`/v1/chat/completions`, `/v1/images/generations`, `/v1/embeddings`, `/v1/rerank`, `/v1/audio/transcriptions`, `/v1/models`, `/v1/models/**`) | `inference` | 96, at most 64 for one organization | `inference_unavailable` |
| `batch` (`/v1/files**`, `/v1/batches**`) | `batch` | 16 | `batch_unavailable` |
| `mcp` (`/mcp`) | none | 64 | — |
| console routes | none | none | — |

The route `mcp` has no breaker: with mcp-service down or slow, the client gets a plain 503 or 504.

Both breakers come from one `ResilienceConfiguration`: a sliding window of 20 calls, a minimum of 20 calls,
a 50% failure rate, 30 s open and 5 half-open probes. A call counts as slow only past 700 s, above the longest
route timeout, so duration never opens a breaker: failure does, and a client that hangs up mid-body is not one.
`RouteBulkheadFilter` holds a `Semaphore` per route id and answers `429 gateway_busy` over the limit rather
than letting the call queue: "a flood on one route must
not eat the gateway's capacity for the others". Console routes get no breaker on purpose — they are
interactive, the flood brake already covers them, and a breaker there turns a slow login into a 503.

On `inference` the same filter also counts the places of each organization (`metadata.organization-share`, 64),
from the start of a call to its end. A stream has no total cap, so without it the long streams of one organization
could hold every place; over the share the answer is the same `429 gateway_busy`, and no place of the route is
taken.

Inside a service, every Feign call runs through a Resilience4j breaker (20-call window, 10-call minimum, 50%,
30 s open, 3 half-open probes) and a semaphore bulkhead of 25 concurrent calls with no wait at all. A 4xx is
excluded from the count, because a service that answers "no such organization" is working.

## What the client sees, and which of it is worth retrying

| Status | Code | Raised by | The reason for the number |
|---|---|---|---|
| `401` | `invalid_api_key` | gateway | unknown, revoked and expired keys are deliberately indistinguishable |
| `403` | `organization_not_active` | gateway | the key is real; the tenant is not |
| `402` | `insufficient_balance` | gateway (`no_credit:{org}`, on `/v1` paths other than chat, pictures, vectors, reranking, transcription and models) or inference (a public model: chat, pictures, vectors, reranking, transcription and batch lines) | **not** OpenAI's `429 insufficient_quota`, "because SDKs retry 429s, and retrying can't add credit" |
| `429` | `rate_limit_exceeded`, `model_busy`, `resource_unavailable`, `gateway_busy` | inference admission (the rate buckets, the organization's cap, the tier's share of slots, flex), gateway flood brake, gateway bulkhead, auth-service's count of [wrong sign-in passwords](../services/auth.md#wrong-passwords-at-sign-in), account-service's [turns](../services/account.md#passwords) for password checks | the caller's own limit: `retry-after` says when to come back, with `retry-after-ms` beside it from the gateway and inference-service; `gateway_busy` is a route's capacity or an organization's share of it, not a fault. A password check that got no turn is not the caller's own limit and has no `retry-after`: repeat the call |
| `503` | `engine_unavailable`, `engine_timeout`, `service_unavailable`, `inference_unavailable`, `batch_unavailable`, `credit_check_unavailable`, `server_draining`, `model_switching` | inference, `UpstreamFailureHandler` and the key lookup (the gateway) | a dependency or a restart, not the caller: `Retry-After` is 1 s while draining, 5 s for a failed lookup or an engine 503, 30 s for an open breaker, half of the seconds left (5 to 60) for `model_switching` |
| `502` | `engine_error` | inference | the engine failed or sent something that is not an answer: a 5xx, a 4xx without an OpenAI-shaped body (one with such a body is the 4xx `engine_rejected`, with the engine's own status; a 400 that says the request is over the model's window is `context_length_exceeded`, a `dimensions` that a vector model does not take is `invalid_request`, and for [a transcription](../services/inference.md#a-request-to-transcribe) it is 400 `invalid_request` or 413 `request_too_large` instead, whatever status the engine sent), a refusal of our own key (401 or 403), or a 200 with no answer in it (non-streamed chat: empty, not JSON, no `choices` array; a picture: anything but exactly one `data[0].b64_json` that starts like the asked kind; streamed: no event at all, or `[DONE]` alone), or an answer [past what is read of one](../requests/relay.md) |

Only the 429 and the 503 name a time to come back; the 402 and the 403 do not — which is why the credit gate is a 402.
inference-service answers a 402 itself for a public model only: on a chat, picture, vector, rerank or transcription call the gateway marked
`credit: none` (an organization's own model is served), and
on a batch line, which reaches it without the gateway. For a batch line it reads the same `no_credit` flag, and a
failed read is a `503 credit_check_unavailable`.

## Fail closed, and one deliberate fail open

`ApiKeyAuthenticationManager` refuses to guess: if Valkey or auth-service is unavailable, the key lookup
raises `AuthenticationServiceException` and the caller gets `503 service_unavailable` with `Retry-After: 5`.
The credit check fails the same way. `docker/smoke.sh` stops the Valkey container and asserts exactly that —
`expect 503 -H "Authorization: Bearer $key2" "$G/v1/models"` — because a 401 would tell a customer their key
had been revoked.

`RateLimitFilter` is the exception, and the comment says why:

> Fail OPEN on a Valkey failure (WARN, never a 429 because of Valkey): this is flood protection. The checks that
> must fail CLOSED are the API-key lookup and the no_credit check in ApiKeyAuthenticationManager, where a
> Valkey blip is a 503; turning that blip into a total outage here would be a worse bug than the flood.

Open means each replica counts alone: its in-memory fallback buckets answer while Valkey is gone, capped at
100 000 keys (cleared when exceeded — a crude ceiling the code marks as such), so N replicas admit N times the
rate until Valkey answers again. inference-service makes the same choice for its rate buckets: a Valkey failure
logs `rate buckets unavailable, admitting on in-flight caps only`. The in-flight caps are leases in Valkey too,
so when the lease store is down each replica admits on its own share of the slots and logs
`lease store unavailable, admitting on each replica's share of the slots`.

## Why it is like this

- **No database on the hot path.** inference-service has no datasource at all, and usage is written to a
  Valkey stream and relayed afterwards. `docker/smoke.sh` stops usage-service, runs three chats to a 200,
  SIGKILLs inference-service and restarts it: all three usage events still arrive, once each. Billing before
  answering was rejected — it puts a database write in the latency of every request.
- **Retry only where it is invisible.** A picture request, a request for vectors and a transcription are never retried. For chat and reranking, one retry before the first byte, for a connection error or an engine
  5xx. After that the tokens are already with the client, so a retry would duplicate them and the error
  travels inside the stream instead.
- **The time limiter is disabled at the gateway**, because the route's own `response-timeout` is the deadline
  and a second one with a different value would race it.
- **`UpstreamFailureHandler` exists because the two `/v1` routes have a breaker and no fallback route.** A
  fallback route would make the gateway cache the whole request body in memory, so an open breaker, a failed
  connect and a timeout reach the handler as errors, and it writes them as the OpenAI-shaped 503 with a
  `Retry-After` (a timeout as the 504 `upstream_timeout`). A failed connect counts as a breaker failure on
  those routes. On the routes with no breaker the handler writes the same 503 for an unreachable upstream:
  left alone, a connect that hangs would reach an SDK as Spring's own error page. The handler runs outside
  the filter chain.

## What would change it

The gateway's bulkhead permits, each organization's share of them and the flood brake's fallback buckets are
per-JVM memory, so a second gateway replica doubles these limits. The in-flight caps are not: they are leases in Valkey ([why](../decisions/0001-slot-leases-in-shared-store.md)), shared by every
inference replica. What stays in each inference JVM is the virtual token counters (they only order the requests
that wait) and the replica health gate, a state for each model and replica that each inference JVM forms from its own scrapes; the gate
is off by default (`health.enabled`, on only in the fleet overlay) and it fails open. The reconciler's mismatch is a metric and a log line, not a page: there is no Alertmanager
destination, and nothing is traced. Latency numbers on this page come from
[docker/bench.sh](https://github.com/carmonaai/back/blob/main/docker/bench.sh) and
[docker/smoke.sh](https://github.com/carmonaai/back/blob/main/docker/smoke.sh); the full list of ceilings is
in [known gaps](../reference/gaps.md).

## Where to look

- [Engine.java](https://github.com/carmonaai/back/blob/main/api/inference-service/src/main/java/ai/carmona/inference/Engine.java)
  — the pool, the timeouts and the one retry.
- [ApiError.java](https://github.com/carmonaai/back/blob/main/api/inference-service/src/main/java/ai/carmona/inference/ApiError.java)
  — every failure mapped to a status and an OpenAI-shaped code.
- [RateLimitFilter.java](https://github.com/carmonaai/back/blob/main/api/gateway-service/src/main/java/ai/carmona/gateway/RateLimitFilter.java)
  — the Lua token bucket, and the comment that explains failing open.
- [ResilienceConfiguration.java](https://github.com/carmonaai/back/blob/main/api/gateway-service/src/main/java/ai/carmona/gateway/ResilienceConfiguration.java)
  — the breaker numbers and why they are constants.
