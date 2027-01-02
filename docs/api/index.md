# The Carmona API

What you need to know before you call it: the three surfaces, how a caller proves who it is, the shape of an
error, the limits that refuse a request, and how a stream ends. The routes themselves, one by one, are in the
[reference](reference.md). To make a first call from nothing, follow [Your first call](../start/first-call.md).

## The three surfaces

Every call goes to the gateway, the only service with a published port (8080 in the local stack). It exposes
three surfaces.

| Surface | Paths | Who calls it | Credential |
|---|---|---|---|
| Inference API | `/v1/models`, `/v1/chat/completions`, `/v1/images/generations`, `/v1/embeddings`, `/v1/rerank`, `/v1/audio/transcriptions`, and the Files and Batch API under `/v1/files` and `/v1/batches` | your application, with an OpenAI SDK or plain HTTP | an API key |
| Console API | `/auth/*`, `/accounts/*`, `/organizations/*`, `/billing/*`, `/usage/*` | the console, or a script that manages an organization | an access token (JWT) |
| MCP | `/mcp` | an AI client | a personal token |

The inference API follows OpenAI's. Point an OpenAI SDK at the gateway's address, give it an API key, and
`chat.completions.create` and `models.list` work. The console API is Carmona's own.

The services have more endpoints than the gateway shows. The ones for operators (grants of credit, tier
changes, engine registration) have no route: the gateway answers 404 `not_found` for them, and they are not
part of this reference. Without a token a path that no route serves answers 401 first.

## Who is calling: three credentials { #who-is-calling-two-credentials }

### API key, for `/v1`

Send the key as a bearer token:

```http
Authorization: Bearer cmn_live_<43 characters><6 characters>
```

A key is a prefix, 43 random base62 characters and a 6-character CRC32 checksum of those 43. The gateway
checks the shape and the checksum before any lookup, so a typo is a 401 that costs nothing. The prefix names the
deployment: a development stack issues and accepts `cmn_test_` (and also accepts `cmn_live_`); production issues
and accepts `cmn_live_` only, so a `cmn_test_` key is a 401 there.

- A key belongs to an organization, not to the person who made it. It carries the organization's tier.
- The full key is in the response that creates it, once. Only its SHA-256 is stored; the list shows `hint`,
  the key's last four characters.
- An organization has at most 50 live keys. A key may carry an expiry (`expiresAt`); an expired key is refused
  like an unknown one.
- Revoking a key takes effect at once. A change of the organization's status or tier is seen within 60 seconds
  at most, and usually at once.
- The key never goes in the URL. A query string that contains `cmn_`, `key` or `token` (any case) is a 400
  `credentials_in_url`.

A JWT on `/v1` is an invalid key (401), and an API key on a console route is an invalid token (401).

### Access token and session, for the console

`POST /auth/login` with an email and a password returns `{"token": "..."}`. Send it as
`Authorization: Bearer <token>` on every console call. The token lives 15 minutes. The same response sets a
refresh cookie, `__Host-carmona-rt` (HttpOnly, Secure, SameSite=Strict), and `POST /auth/refresh` with that
cookie returns a new token and rotates the cookie. A session idles out after 7 days and ends after 30 days.
A spent cookie used again more than 10 seconds later ends its session, because it was copied; the cookie the
last refresh spent, used inside those 10 seconds, gets a token and no new cookie.

The five session routes (`login`, `register`, `refresh`, `logout`, `logout-all`) refuse a browser `Origin` that is not in the
console's list (403 `forbidden_origin`). A request with no `Origin` header, such as curl or a script, passes.

### Personal token, for `/mcp`

Send `Authorization: Bearer cmn_pat_<43 characters><6 characters>`. A token is created, listed and revoked under
`/auth/personal-tokens`, and it has one scope: `read`, `manage` or `spend`, each including the ones before it. It works
on `/mcp` and nowhere else. A tool of the server above the token's scope answers [`scope_too_small`](../services/mcp.md#errors); behind it
the gateway refuses a call the scope does not allow with 403 `not_for_personal_tokens`, and some things no scope
allows, such as closing the account ([which scope does what](../services/gateway.md#personal-tokens-and-mcp)). A body
over 1 MB is 413 `request_too_large`, and a browser `Origin` that is not a console origin is 403 `forbidden_origin`.
[Connect an AI client](mcp.md) has the steps.

### What a bad credential gets

| Situation | Status | `code` |
|---|---|---|
| `/v1`: no key, malformed key, unknown, revoked or expired key | 401 | `invalid_api_key` |
| `/v1`: the organization's prepaid balance is used up (not for its own model, nor the model list) | 402 | `insufficient_balance` |
| `/v1`: the organization is suspended or closed | 403 | `organization_not_active` |
| `/v1`: key lookup unavailable (the cache or auth-service is down), `Retry-After: 5` | 503 | `service_unavailable` |
| Console: no token, or one that does not verify, with `WWW-Authenticate: Bearer` | 401 | `invalid_token` |
| Console: the token's key set cannot be fetched, `Retry-After: 5` | 503 | `service_unavailable` |
| `/mcp`: no personal token, or one that is wrong, revoked or expired, with `WWW-Authenticate: Bearer` | 401 | `invalid_token` |
| `/mcp`: the token cannot be checked, `Retry-After: 5` | 503 | `service_unavailable` |
| `/mcp`: a tool above the scope of the personal token, in the tool's result | 403 | `scope_too_small` |
| A call the scope of a personal token does not allow, at the gateway | 403 | `not_for_personal_tokens` |

Credit is asked only where reais are spent. A model the organization registered for itself (`org-`) is never charged
per token, so it is served at zero credit (a chat completion, [a picture](reference.md#post-v1imagesgenerations),
[vectors](reference.md#post-v1embeddings), a [rerank](reference.md#post-v1rerank) or a [transcription](reference.md#post-v1audiotranscriptions)), and listing and reading models is free. A public model, files and batches
need credit; under the `prod` profile files and batches are a 404 `not_found` before that. The balance check fails closed: if the gateway cannot read it, the answer is 503, not a free request. A 402 is
not a 429 on purpose: SDKs retry a 429, and retrying cannot add credit. deployment-service writes the same word in the console's problem shape: 402 `insufficient_balance` for a launch or a resume at zero credit, and 503 `billing_unavailable` when it cannot read the balance ([the errors of the deployment calls](reference-usage.md#errors-of-the-deployment-calls)).

## Rules for a `/v1` request

These are checked before the key is looked at, so they apply to every caller.

- **Send a Content-Length.** A POST without one is 411 `length_required`. `Transfer-Encoding` (chunked) and
  HTTP/1.0 are 400 `unsupported_framing`. OpenAI SDKs and curl send a length for a JSON body. With a file, curl and
  OpenAI's Python SDK send one too. OpenAI's Node SDK given `fs.createReadStream(...)` sends a chunked body, which is
  refused: pass `await toFile(createReadStream("audio.mp3"), "audio.mp3")` (`toFile` comes from `openai`) or a `File`.
- **Size.** A body over 4 MB is 413 `request_too_large`, except `POST /v1/chat/completions`, which may carry
  32 MB at the gateway, and `POST /v1/audio/transcriptions`, which may carry 26,000,000 bytes, while
  `/v1/images/generations` is held to 32 KiB. Each chat model then has its own bound, 16 bytes per token of its context window, and a
  larger request is 413 `context_length_exceeded`. For a model that reads [pictures](reference.md#pictures) the
  bound is 16 MiB at least, and what is not picture still has to fit the window. A request over what
  inference-service reads for any model is 413 `request_too_large`, and so is a chat body of more than 1,000,000 values,
  names and brackets of JSON. A request for [vectors](reference.md#post-v1embeddings) or to [rerank](reference.md#post-v1rerank) is held to 4 MB and to 10,000
  of them.
- **Time.** A body that stops arriving for 10 seconds, or is not complete in 60 seconds, is cut: 408
  `request_timeout`, or a closed connection when the 60 seconds run out. A sound file has the same 60 seconds, so the
  full 26,000,000 bytes need about 3.5 Mbit/s.
- **Methods.** GET, HEAD, POST, PUT, PATCH, DELETE and OPTIONS reach the gateway; any other is 405
  `method_not_allowed` with an `Allow` header. A route that does not list the method is 404 `not_found`.
- The caller's own `id-*`, `tier`, `cookie`, `x-forwarded-*` and `x-internal-token` headers are dropped. A
  client cannot choose its organization or tier.

Every response carries an `X-Request-Id`. Quote it when you ask for support: it is the id in the access log
and the id of the request's usage record. The gateway replaces a value sent by the client.

## Errors

There are two shapes, by who answers.

**The inference API and everything the gateway writes itself** use OpenAI's shape, so an SDK shows the
message:

```json
{"error":{"message":"Missing or invalid API key.","type":"invalid_request_error","param":null,"code":"invalid_api_key"}}
```

`message` is a fixed text that Carmona writes. The one exception is a 4xx from the model engine, which comes back with the engine's own error object, unless the prompt is over the context (see the codes below). `code` is the stable word to program against. `param` is
always `null` from the gateway and absent from inference-service and batch-service. The gateway's own 429 and 503
carry `Retry-After` and `Retry-After-Ms` (seconds, and milliseconds), 5 seconds when nobody chose a value. A 503
from inference-service has `Retry-After: 5`, and `Retry-After-Ms` too when no engine replica may take work; only `model_switching`
has its own, half of the seconds left of the change (5 to 60).

**The console services** (account, auth, organization, billing, usage, deployment) answer
`application/problem+json`:

```json
{"title":"Forbidden","status":403,"detail":"only owners and admins manage API keys","code":"manager_required"}
```

`title` and `status` are always there; `detail` and `code` are there where the route sets them (the reference lists the codes). A few failures
have no body at all: a 503 when a service behind the one you called did not answer, and a bare 401 or 404 in the
cases the reference marks. A 404 for an organization you are not a member of is the same 404 as for one that does
not exist, on purpose.

### Codes the gateway writes

| Status | `code` | When |
|---|---|---|
| 400 | `invalid_request` | The request is not valid, and no better word exists (also the fallback for an unlisted 4xx) |
| 400 | `unsupported_framing` | `/v1` request with `Transfer-Encoding` or HTTP/1.0 |
| 400 | `credentials_in_url` | `/v1` query string with `cmn_`, `key` or `token` |
| 401 | `invalid_api_key`, `invalid_token`, `unauthorized` | See the credential table; `unauthorized` is the generic 401 |
| 402 | `insufficient_balance` | Type `insufficient_quota`; deployment-service writes it too |
| 403 | `organization_not_active` | Type `permission_error` |
| 403 | `forbidden_origin` | A browser `Origin` that is not a console origin on a session route or on `/mcp` |
| 403 | `registration_closed` | `POST /auth/register` while public sign-up is closed (the default) |
| 403 | `not_for_personal_tokens` | A call the scope of a personal token does not allow; type `permission_error` |
| 403 | `forbidden` | Any other 403 |
| 404 | `not_found` | No route for the path or the method; also `/v1/files` and `/v1/batches` when batch is not offered |
| 405 | `method_not_allowed` | A method outside the seven the gateway accepts |
| 406, 415 | `not_acceptable`, `unsupported_media_type` | Content negotiation |
| 408 | `request_timeout` | The body did not arrive in time; the connection is closed |
| 411 | `length_required` | POST on `/v1` with no Content-Length |
| 413 | `request_too_large` | Body over the cap (on `/v1` 4 MB, 32 MB for a chat completion, 26,000,000 bytes for `/v1/audio/transcriptions`, 32 KiB for a picture request; 1 MB on every other route) |
| 414, 431 | `uri_too_long`, `request_header_fields_too_large` | Oversized URL or headers |
| 429 | `rate_limit_exceeded` | The flood brake (below), type `rate_limit_exceeded` |
| 429 | `gateway_busy` | The route is full for this gateway replica, or your organization holds its share of it (64 of the inference route's 96 calls, or its uploads in flight); `Retry-After: 1` |
| 502 | `bad_gateway` | The upstream answered badly |
| 503 | `service_unavailable` | Key or token verification unavailable, or an upstream that cannot be reached |
| 503 | `inference_unavailable`, `batch_unavailable` | The breaker of that route is open, or the call failed; `Retry-After: 30` |
| 503 | `server_draining` | This gateway replica is restarting; `Retry-After: 1`, `Connection: close`; retry at once |
| 504 | `upstream_timeout` | The upstream did not answer within the route's timeout |
| 500 | `internal_error` | Anything else; nothing from the request or the failure is in the answer |

### Codes inference-service writes

These come back through the gateway untouched, in the same shape, except the engine's own 4xx (below the table). The first block is a refusal before the
engine is called; nothing was generated.

| Status | `code` | When |
|---|---|---|
| 400 | `invalid_json` | The body is not a JSON object |
| 400 | `model_not_chat` | The model does not answer chat requests (its `task` in [the model list](reference.md#get-v1models) is `image`, `embedding`, `rerank` or `transcription`); the message says what it does |
| 400 | `model_not_image` | `POST /v1/images/generations` for a model that does not create images (its `task` in [the model list](reference.md#get-v1models) is not `image`); the message says what it does |
| 400 | `model_not_embedding` | `POST /v1/embeddings` for a model that does not make embeddings (its `task` in [the model list](reference.md#get-v1models) is not `embedding`); the message says what it does |
| 400 | `model_not_rerank` | `POST /v1/rerank` for a model that does not rerank documents (its `task` in [the model list](reference.md#get-v1models) is not `rerank`); the message says what it does |
| 400 | `model_not_transcription` | `POST /v1/audio/transcriptions` for a model that does not transcribe audio (its `task` in [the model list](reference.md#get-v1models) is not `transcription`); the message says what it does |
| 400 | `invalid_request` | `POST /v1/embeddings`, `POST /v1/rerank` and `POST /v1/audio/transcriptions` only: a field that is not taken or a bad value of one, or, for the first two, more than 10,000 JSON values, names and brackets. For [vectors](reference.md#post-v1embeddings) also token numbers instead of texts, no text, an empty one or more than 1,024, and `dimensions` the model does not take; to [rerank](reference.md#post-v1rerank) also no `query`, and `documents` that are not 1 to 1,024 texts, none empty. A [transcription](reference.md#post-v1audiotranscriptions) also gets it for a body that is no readable multipart form and for whatever the engine refuses |
| 400 | `invalid_messages` | `messages` is missing, not an array, or empty |
| 400 | `unsupported_content` | A message part the model does not take: anything but text, or, for a model that reads pictures, a part that is neither text nor a picture, or a picture outside [its limits](reference.md#pictures) |
| 400 | `unsupported_n` | `n` is present, not `null` and not 1 |
| 400 | `unsupported_parameter` | A bad `response_format`, or JSON output on a model that does not offer it; `logprobs`, `top_logprobs`, `logit_bias`, or a bad `chat_template_kwargs` or thinking switch (see [the request fields](reference.md#request-fields)) |
| 400 | `unsupported_service_tier` | `service_tier` is not `auto`, `default` or `flex` |
| 400 | `invalid_reasoning_effort` | A level the model does not list (the word `none` is never one: it is the thinking switch) |
| 400 | `invalid_max_tokens` | Not an integer from 1 to the model's output cap. On a model of your organization's own the cap may be the whole context window: a number above the window less the [input estimate](reference.md#request-fields) is shortened to fit, near the end of the window by the engine itself; a number of at most 256 (an eighth of a window under 2,048) is always sent as named. The engine can still answer 400 `context_length_exceeded`: to a prompt that is over the window and, on a basalt engine, to a number that does not fit beside the prompt, for example one just below the window less the input estimate. vLLM cuts such an answer at the room left instead |
| 400 | `control_token_in_content`, `invalid_role`, `nesting_too_deep` | The request guard refused the content, a message role, or the nesting |
| 404 | `model_not_found` | The model does not exist, or belongs to another organization (the same answer) |
| 413 | `context_length_exceeded` | The body is larger than the model's context window allows ([pictures](reference.md#pictures) apart) |
| 413 | `request_too_large` | The body is over what the service reads (4 MB for a request for vectors or to rerank; 25,000,000 bytes for the sound file of a transcription; where pictures can be sent the message names the sizes), or, for chat, holds more than 1,000,000 values, names and brackets of JSON |
| 429 | `rate_limit_exceeded`, `model_busy`, `resource_unavailable` | See the limits below |
| 400 | `context_length_exceeded` | The engine counted the prompt, and it does not fit the context window (a basalt engine counts the answer asked for with it). The message names the window and the input tokens, each when the engine told it. A vLLM engine takes `max_tokens` only as an upper bound: a prompt that leaves room for at least one token is answered, and the answer is cut at the room left, with `finish_reason` `length`. A prompt that leaves no room for one token gets this code. A text of a [request for vectors](reference.md#post-v1embeddings) that is longer than the window gets it too, and the message names `truncate_prompt_tokens`. So does a query and a document of a [request to rerank](reference.md#post-v1rerank) that are together longer than the window (for a model that takes no cut, the message says to send a shorter document) |
| 502 | `engine_error` | The engine failed, sent no answer, or sent one [past what is read of it](../requests/relay.md). An engine that died while the agent in front of it is up is this too, on a machine of your own and on a rented one: the agent's door answers 502 for it |
| 503 | `engine_unavailable` | No engine replica may take work, or the engine is unreachable |
| 503 | `engine_timeout` | The engine did not answer in time |
| 503 | `model_switching` | The model of this deployment is being changed. The message names the model that is changed from, the one changed to (the old one, where a change goes back) and about how many minutes are left, and `Retry-After` is half of the seconds left, held from 5 to 60. Requests accepted before, also the queued ones, finish. Nothing is billed |
| 503 | `server_busy` | The service is holding too many request bodies, from all callers or from your organization alone (whose share is half of the room and never smaller than one request of the largest size; a request still gets this code while others hold all of the room), or your body holds more than 100,000 JSON values, names and brackets and the instance [already holds one such body](../services/inference-request-limits.md#the-size-limit), or, with the registry on, it has not read the list of registered models since it started, so it cannot say that a model it does not know does not exist; `Retry-After: 5` |
| 500 | `internal_error` | A failure in the service itself |

When the engine itself refuses a chat request with a 4xx and an `error` object, you get the engine's own body and its own status, with no Carmona `code`. The text may quote your request back to you. The one exception is a prompt over the context: that is the `400 context_length_exceeded` above, in Carmona's words. A request the engine refused with a 4xx counts no input tokens and is not billed. A 401 or 403 from the engine, or a 4xx without an `error` object, is a 502 `engine_error` instead. All of this holds too for a streamed request that the engine refuses only after it has answered its stream with 200, in an `error` event before any of the answer (vLLM can refuse a schema this way): you get the HTTP error, not a stream. Such an event with a code that is no 4xx, or with no code, is a 502 `engine_error`. For a chat request, `engine_rejected` appears only in the usage record's `errorCode`, never in an answer. A [picture request](reference.md#post-v1imagesgenerations) differs: nothing the engine wrote is passed on, so a 4xx with an `error` object keeps its status and is answered with the code `engine_rejected` and a fixed message. A 401 or 403, or a 4xx without an `error` object, is a 502 `engine_error` there too. A [request for vectors](reference.md#post-v1embeddings) is handled as a picture request is, except that a text over the window is `context_length_exceeded` and `dimensions` the model does not take is `invalid_request`. A [request to rerank](reference.md#post-v1rerank) is handled the same way: a query and a document that are together over the window are `context_length_exceeded`. A [transcription](reference.md#post-v1audiotranscriptions) never carries the engine's words or status: what the engine refuses is `invalid_request` in Carmona's words, or 413 for a file over its limit. The routes of the console services and
the Files and Batch API list their own codes in the reference.

## Rate limits

A request meets three limits, in this order. Each is a different code, so you can tell them apart.

**1. The gateway's flood brake.** One token bucket per caller, shared by every gateway replica through
Valkey. It is a backstop against a flood, not a quota. The numbers are settings ([Configuration](../operations/configuration.md#gateway-service)).

| Caller | Burst | Refill per second |
|---|---|---|
| An API key | 6000 | 100 |
| A console account (JWT) | 20 | 10 |
| A personal token, on `/mcp` | 30 | 5 |
| A call that needs no token, by client IP (an IPv6 caller counts as its /64) | 20 | 1 |

The anonymous bucket covers login, register, refresh, logout and the email-link routes, also when such a call carries a token. Over the limit:
429 `rate_limit_exceeded` with `Retry-After` (whole seconds, at least 1) and `Retry-After-Ms` set to the real time until a
token is back. If Valkey is down the brake fails open, and each gateway replica counts alone until it is back.

**2. The tier's limits.** One bucket per organization and model, in inference-service. A new organization is
`trial`. These are the shipped values; the file says they are for the prototype. An operator can change them: see [Configuration of inference-service](../operations/configuration-inference.md#limits-timeouts-and-leases).

| Tier | Requests per minute | Input tokens per minute | Output tokens per minute | Requests in flight |
|---|---|---|---|---|
| `trial` | 20 | 20,000 | 10,000 | 2 |
| `standard` | 300 | 200,000 | 50,000 | 4 |
| `enterprise` | 3000 | 2,000,000 | 500,000 | 16 |

An operator can give one model its own limits for a tier. Input tokens are estimated as the body's bytes divided
by four (for [vectors](reference.md#post-v1embeddings), the texts' bytes; to [rerank](reference.md#post-v1rerank), the documents' bytes and the query's once for each document); a [picture](reference.md#pictures) counts by its pixels, not by its bytes. A [picture request](reference.md#post-v1imagesgenerations) and a [transcription](reference.md#post-v1audiotranscriptions) count as one request and no tokens. Each running request sets aside its `max_tokens` against the output allowance, so a low `max_tokens`
leaves room for more requests. Over a limit: 429 `rate_limit_exceeded`, with the message saying whether
requests, input tokens or output tokens ran out, and `Retry-After`, `Retry-After-Ms`. Every answer from
`/v1/chat/completions`, `/v1/embeddings`, `/v1/rerank` and `/v1/audio/transcriptions` that got this far carries `x-ratelimit-limit-requests`, `x-ratelimit-remaining-requests`,
`x-ratelimit-limit-tokens` and `x-ratelimit-remaining-tokens` (the token pair is the input allowance). A model you
registered for your own organization (an id that starts with `org-`) has none of these limits, and so no `x-ratelimit-*`
headers, unless its registration names limits for your tier. It is still bound by the flood brake above, your organization's
64 calls at once on the inference route (per gateway replica, 429 `gateway_busy`; item 3) and the machine's capacity
([Admission](../requests/admission.md#an-own-deployment-has-no-tier-limits)).

**3. Capacity.** The tier's share of the model's slots, the organization's requests in flight, and its
[calls on the inference route](../services/gateway.md#the-route-table): at most 64 at once per gateway replica, whatever
the key or the model, counted at the gateway before the buckets of item 2. On a model you registered for yourself with no
limits for your tier: every slot and no cap on requests in flight, and your organization's 64 calls at once on the
inference route (per gateway replica, 429 `gateway_busy`) still apply. A standard
or enterprise request that finds no slot waits up to 1.5 seconds before it is refused; a trial request is refused at once.
429 `model_busy` means the model is at capacity, or, for [a picture](reference.md#post-v1imagesgenerations), that no place for its answer is free; 429 `rate_limit_exceeded` with the message "Too many requests
in flight for this organization" means the organization's own cap; 429 `resource_unavailable` is the same for a
`service_tier: flex` request; 429 `gateway_busy` means the organization holds its 64 calls, the route is full or too many of
the organization's request bodies are still arriving. All four carry `Retry-After: 1` and `Retry-After-Ms: 1000`.

[Admission](../requests/admission.md) explains how the buckets, the slots and the wait fit together.

## Streaming

Set `"stream": true` on a chat completion. The answer is `text/event-stream`: one `data:` line per chunk and
a last `data: [DONE]`. A refusal before the first chunk is an ordinary HTTP error with a status. A failure
after the first chunk cannot change the status, which is already 200: the stream sends one `data:` line with an
error object, in the shape above, then `data: [DONE]`.

Usage is in the stream only when you ask: `"stream_options": {"include_usage": true}` adds a last chunk with
`choices: []` and the `usage` object, and `usage: null` on the others. A non-streamed chat answer has `usage` when the engine reports it.

The engine must send its first event within 30 seconds and a next event within 30 seconds of the last, counted only
while your client is taking the stream; a non-streamed chat answer has 600 seconds. A client that hangs up on a chat
request stops the generation, and the request is recorded as cancelled and billed the tokens generated and counted by
then, which can be more than your client received. The same holds for a client that takes nothing for 30 seconds while part of its stream
waits to be sent: its connection is closed, with no error event and no `[DONE]`. Where the service had read the
engine's stream to its end, the request is recorded `ok`. The time runs only then: an answer
that fits in the network buffers on the way, as most ordinary answers do, is sent in full, ends normally and nothing is
closed. A non-streamed chat answer your client does not take is closed the same way, but the request ends normally and is
billed in full, because the engine had answered it. Read an answer as it arrives; a model may set another time than 30
seconds.

An answer of [vectors](reference.md#post-v1embeddings) is not a stream of events but one JSON body, passed on as the engine
writes it: a failure after its first byte closes the connection before the body ends. A client that does not take it is
disconnected too, and while the service is still reading it from the engine the request is recorded as cancelled and
billed the estimated input.

A [picture request](reference.md#post-v1imagesgenerations) is not stopped by a client that hangs up: the engine goes
on, the request keeps its slot and your organization's place for a picture until the engine has answered or the time
limit has ended, and no tokens are billed. It is recorded as `cancelled`, or as `error` if the engine failed. A picture answer is also cut when it is still being sent 120 seconds after it started, however fast it is read.

## Where to look

- [reference.md](reference.md) for the inference routes, with the route table of the whole API.
- [reference-console.md](reference-console.md) for sessions, accounts, organizations and API keys.
- [reference-usage.md](reference-usage.md) for balance, usage and deployments.
- [reference-batch.md](reference-batch.md) for files and batches.
- [The path of a request](../requests/index.md) for what happens between the socket and the bill.
- [`application.yaml` of the gateway](https://github.com/carmonaai/back/blob/main/api/gateway-service/src/main/resources/application.yaml)
  for the routes and the limits.
