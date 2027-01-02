# Inference

## What it is

`inference-service` is the OpenAI-compatible surface: a customer's request reaches a model through it. It is not the
only service that talks to a model: deployment-service [asks an engine itself](deployment.md#a-launch) when it
launches it, watches it, measures its speed and changes its model. `inference-service` owns no
database: it receives a request the gateway has already authenticated, reduces it to a shape the engine can be
trusted with, relays the answer, and reports what was consumed.

<figure class="cmn-figure">
<div class="cmn-flow" markdown="0">
<svg viewBox="0 0 760 280" role="img" aria-labelledby="inf-title" aria-describedby="inf-desc"
     xmlns="http://www.w3.org/2000/svg">
  <title id="inf-title">A chat request narrowed to an allowlist, sent to the engine, and metered</title>
  <desc id="inf-desc">A client posts an OpenAI-shaped body; only ten fields survive the allowlist, and the
  service sets the fields that decide cost and engine behaviour itself. The engine returns tokens as they
  are generated, and when the request ends a usage event carrying counts but no text is written.</desc>
  <defs>
    <marker id="inf-arrow-flow" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="6" markerHeight="6" orient="auto-start-reverse"><path class="cmn-arrow" d="M0 0 L10 5 L0 10 z"/></marker>
    <marker id="inf-arrow-accent" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="6" markerHeight="6" orient="auto-start-reverse"><path class="cmn-arrow" d="M0 0 L10 5 L0 10 z"/></marker>
    <marker id="inf-arrow-quiet" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="6" markerHeight="6" orient="auto-start-reverse"><path class="cmn-arrow" d="M0 0 L10 5 L0 10 z"/></marker>
  </defs>
  <!-- Hops in reading order: the body in, the allowlist, the call, the tokens back, then the event. -->
  <g id="inf-hops">
    <path id="inf-hop1" class="cmn-link cmn-link--flow cmn-dash" d="M130 130 H180" marker-end="url(#inf-arrow-flow)"/>
    <path id="inf-hop2" class="cmn-link cmn-link--flow cmn-dash" d="M320 130 H370" marker-end="url(#inf-arrow-flow)"/>
    <path id="inf-hop3" class="cmn-link cmn-link--flow cmn-dash" d="M520 130 H570" marker-end="url(#inf-arrow-flow)"/>
    <path id="inf-hop4" class="cmn-link cmn-link--accent cmn-dash" d="M640 102 V74 H75 V102" marker-end="url(#inf-arrow-accent)"/>
    <path id="inf-hop5" class="cmn-link cmn-link--quiet" d="M445 158 V200" marker-end="url(#inf-arrow-quiet)"/>
  </g>
  <g class="cmn-node cmn-node--entry cmn-node--soft" id="inf-client" aria-labelledby="inf-client-label"><rect x="20" y="102" width="110" height="56" rx="10"/><text id="inf-client-label" x="75" y="122">Client</text><text class="cmn-sub" x="75" y="140">OpenAI SDK</text></g>
  <g class="cmn-node cmn-node--flow" id="inf-allowlist" aria-labelledby="inf-allowlist-label"><rect x="180" y="102" width="140" height="56" rx="10"/><text id="inf-allowlist-label" x="250" y="122">Allowlist</text><text class="cmn-sub" x="250" y="140">ten fields survive</text></g>
  <g class="cmn-node cmn-node--flow" id="inf-service" aria-labelledby="inf-service-label"><rect x="370" y="102" width="150" height="56" rx="10"/><text id="inf-service-label" x="445" y="122">Inference</text><text class="cmn-sub" x="445" y="140">sets cost and priority</text></g>
  <g class="cmn-node cmn-node--accent" id="inf-engine" aria-labelledby="inf-engine-label"><rect x="570" y="102" width="140" height="56" rx="10"/><text id="inf-engine-label" x="640" y="122">Engine</text><text class="cmn-sub" x="640" y="140">replicas of one model</text></g>
  <g class="cmn-node cmn-node--soft" id="inf-usage" aria-labelledby="inf-usage-label"><rect x="370" y="200" width="150" height="52" rx="10"/><text id="inf-usage-label" x="445" y="219">Usage event</text><text class="cmn-sub" x="445" y="237">counts, never text</text></g>
  <circle class="cmn-packet cmn-travel" r="5" style="offset-path: path('M130 130 H180'); --cmn-travel: 0.9s; --cmn-delay: 0s;"></circle>
  <circle class="cmn-packet cmn-travel" r="5" style="offset-path: path('M320 130 H370'); --cmn-travel: 0.9s; --cmn-delay: 0.2s;"></circle>
  <circle class="cmn-packet cmn-travel" r="5" style="offset-path: path('M520 130 H570'); --cmn-travel: 0.9s; --cmn-delay: 0.4s;"></circle>
  <circle class="cmn-packet cmn-packet--accent cmn-travel" r="4.5" style="offset-path: path('M640 102 V74 H75 V102'); --cmn-travel: 1.4s; --cmn-delay: 0.7s;"></circle>
  <circle class="cmn-packet cmn-travel" r="4.5" style="offset-path: path('M445 158 V200'); --cmn-travel: 0.9s; --cmn-delay: 1.6s;"></circle>
  <rect class="cmn-label-plate" x="133" y="110" width="44" height="16" rx="4"/><text class="cmn-label" x="155" y="122">body</text>
  <rect class="cmn-label-plate" x="324" y="110" width="42" height="16" rx="4"/><text class="cmn-label" x="345" y="122">only</text>
  <rect class="cmn-label-plate" x="524" y="110" width="42" height="16" rx="4"/><text class="cmn-label" x="545" y="122">call</text>
  <rect class="cmn-label-plate" x="280" y="52" width="140" height="16" rx="4"/><text class="cmn-label" x="350" y="64">tokens, as generated</text>
  <rect class="cmn-label-plate" x="451" y="172" width="82" height="16" rx="4"/><text class="cmn-label" x="492" y="184">when it ends</text>
</svg>
</div>
<figcaption>The client's body is not trusted: step 1 carries it to the allowlist, and step 2 forwards the
ten fields that survived, with the service's own values for everything that decides cost or engine behaviour
(a vLLM model is also sent the client's `response_format`, rebuilt).
Step 3 asks the engine, step 4 streams the tokens back along a path of their own, and step 5 reports counts
once the request has ended.</figcaption>
</figure>

<div class="cmn-legend">
  <span><i class="is-flow"></i> a request travelling (solid)</span>
  <span><i class="is-accent"></i> tokens coming back (dashed)</span>
  <span><i class="is-async"></i> the usage event, after the answer (dotted)</span>
</div>

1. **The client posts an OpenAI-shaped body** to `POST /v1/chat/completions`, with the API key the gateway has
   already resolved.
2. **`ChatRequest.parse` narrows it to an allowlist** of ten client fields that are copied. Besides them only the
   reasoning settings and, for a vLLM model, `response_format` reach the engine, each written by the service
   ([the allowlist](#the-allowlist)).
3. **The service fills in what it decides**: the model, `n = 1`, `max_tokens` (in most cases, see [the allowlist](#the-allowlist)), the stream options, the
   scheduling `priority` and the cache salt (sent to a vLLM engine only; a basalt engine gets neither).
4. **The engine's tokens travel back as they are generated**, on a path of their own, because a streaming
   answer is not a reply that arrives at the end.
5. **When the request ends, an event reports what it cost**, carrying ids and counts and never the prompt or
   the answer.


This page is the overview. The rest of the service has pages of its own:

- [Request size and the body budget](inference-request-limits.md): how big a body may be and how many may be in flight.
- [The usage event, refusal records and the logs](inference-usage-event.md): what a finished or refused request leaves behind.
- [Add a model](inference-add-a-model.md): the how-to. [Registered models](inference-registered-models.md): the reference for what the service reads from model-service while it runs.
- [Configuration reference](inference-configuration.md): every key of a model's entry. The service's own settings, with the compose variables, are in the single table in [Configuration of inference-service](../operations/configuration-inference.md).

## The routes

`InferenceApplication` declares seven routes:

```java
RouterFunctions.route()
    .GET("/v1/models", chat::models)
    .GET("/v1/models/{*id}", chat::model)
    .POST("/v1/chat/completions", chat::chat)
    .POST("/v1/images/generations", chat::image)
    .POST("/v1/embeddings", chat::embeddings)
    .POST("/v1/rerank", chat::rerank)
    .POST("/v1/audio/transcriptions", chat::transcribe)
```

`GET /v1/models` and `GET /v1/models/{id}` are built from `carmona.inference.models` in configuration and from the
models registered while the service runs. The model list is configuration, not code, so adding a model is adding a
YAML entry ([Add a model](inference-add-a-model.md)) or registering one
([Registered models](inference-registered-models.md)); [why settings alone are enough](../decisions/0003-any-model-by-settings.md). A model that belongs to an organization is listed for that
organization's keys only. Each model object has OpenAI's `id`, `object`, `created` and `owned_by`, then
`context_window` and `max_output_tokens`, the model's own sizes, which a client needs to fit its requests to it (an image
model has none, so it shows neither, and a `transcription` model shows neither either; an `embedding` or `rerank` model writes no tokens, so it shows `context_window` only),
`reasoning_efforts`, only for a model that lists levels of reasoning, `reads_images` (`true`), only for a model that reads
pictures, and last `task`, `chat`, `image`, `embedding`, `rerank` or `transcription`, on every model. `POST /v1/chat/completions` is the
one that matters; `POST /v1/images/generations` is [a picture request](#a-picture-request), `POST /v1/embeddings`
[a request for vectors](#a-request-for-vectors), `POST /v1/rerank` [a request to rerank](#a-request-to-rerank) and `POST /v1/audio/transcriptions`
[a request to transcribe](#a-request-to-transcribe).

The service has a second port, 8081, which is never published and never routed. It serves `health`, `prometheus`,
`reconcile` (engine counters against stored usage, on demand) and `drain`, which takes an engine replica out of
rotation and writes state, so the port must stay unpublished ([Which replicas may take work](../inference/replicas.md)).

With the [registry](inference-registered-models.md) on there is one more route on the main port, and the gateway does not route it:
`GET /internal/in-flight?model=<registry id>` (`InFlightRoute`). It takes the
[internal secret](../architecture/hardening.md#7-internal-endpoints-carry-a-shared-secret-override-7) and answers `{"requests": n}`: the requests
of that registered model that hold a slot, over every inference-service replica (its leases in Valkey, summed over its engine replicas),
so one instance answers for all. It answers 401 without the secret, 404 for an id the list does not have, and 503 while no list was read
yet or while Valkey does not answer, never a smaller sum. Only the 200 has a body.

## The allowlist

Exactly these fields are copied through: `messages`, `temperature`, `top_p`, `stop`, `presence_penalty`,
`frequency_penalty`, `seed`, `tools`, `tool_choice`, `parallel_tool_calls`.

A field that is not on the list is dropped, with exceptions that are refused instead with
400 `unsupported_parameter`: a `response_format` the model cannot be given (below), a `logprobs` that is not `false`,
`top_logprobs`, `logit_bias`, and the refused cases of `chat_template_kwargs` (a member other than `enable_thinking`, a value that is not a boolean, or thinking switched off on a model with no switch; see [Reasoning level](#reasoning-level)). `user`, `metadata`, `top_k` and `min_p` are ignored without an error. The service
sets `model`, `n = 1`, `stream`, `stream_options` when streaming, `max_tokens` (left out in two cases, below), and, on every chat request to a vLLM engine, `priority` and
`cache_salt` (an engine of another kind, basalt, gets neither). That list is the point: a client cannot choose its own scheduling priority, cannot ask for multiple
completions, cannot claim a larger output budget than the model allows, and cannot pass a vLLM extension, a
`chat_template_kwargs` of its own or a user id through to the engine. The engine settings a client does steer are the
reasoning level, only among the levels the model's entry lists, the one boolean `enable_thinking`
([Reasoning level](#reasoning-level)) and, on a vLLM model, `response_format`.

`response_format` is rebuilt, not copied. A vLLM model is sent `json_object` alone, or `json_schema` with its `name`, `description`, `schema`
and `strict`; `text` sends nothing. Any other type is refused, and so is a `json_schema` without a `name` string and a `schema` object. Only the shape is
checked here: the schema itself is the engine's to judge, and its 400 goes back to the caller. On a streamed request vLLM can refuse only after it has
answered 200, in an `error` event: while nothing of the answer has gone out, such an event is treated as the HTTP answer of its code (a 4xx is that
refusal, anything else 502 `engine_error`), so the caller gets the error status and nobody is billed (`Tracker.relay`). A model of another engine keeps refusing JSON output,
which has been tried on vLLM only.

The control-token guard reads `response_format` as it reads `messages` and `tools`, keys and values, to the same depth, because some engines'
renderers write the schema into the prompt. It never rewrites it: a changed property name or enum value would change the JSON the caller gets back, so
a hit is 400 `control_token_in_content` in both modes.

Content is text, and, for a model whose entry says it reads images, [pictures](../api/reference.md#pictures) sent as
`data:` URLs. No chat model takes audio or file parts, and no address is fetched on a request's behalf. `PictureParts` checks each
part of such a model (the URL, the base64, the bytes and, from the file's own header, the pixels) without decoding a picture.
A model the platform launches that reads images is served with pictures where it fits, and as text when only the run as
text fits ([catalog](catalog.md#what-a-launch-runs)); a run as text is registered as reading no pictures.

The input estimate used below is the request's bytes divided by four; for a request with pictures their base64 is taken out
first, and each picture adds one token for each 28 × 28 pixels, at least 256 and at most 4,096 on llama.cpp or 16,384 on any
other engine.

`max_completion_tokens`, unless it is `null`, wins over the older `max_tokens`, and a named number may be anything from 1 to the model's `max-output`. A deployment
the platform launches registers its context window as `max-output`, so the longest answer it takes is the window; one that was already running
keeps the number it registered, at most 8,192, until its next start. A non-streamed chat answer has 600 seconds, so stream a long one: a stream has no
total limit. It is ended when its engine is silent for 30 seconds while asked for the next event, or when its caller takes nothing for 30 seconds while
part of it waits to be written. A non-streamed chat, rerank, transcription or picture answer whose caller takes nothing of it for that long is closed too,
and stays `ok` and billed, for the engine had answered. On an organization's own deployment a named number above the window less the input estimate
cannot fit beside the prompt, so it is shortened to the estimated room below. When that room is smaller than its margin, also when the estimate
alone is over the window, no `max_tokens` goes upstream: the engine gives what is left of the window, or refuses a prompt that is over it, which is
400 `context_length_exceeded`. The exception is a named number of at most 256 (an eighth of a window under 2,048): it is always sent as named,
whatever the estimate says. When the prompt leaves less than that, a basalt engine refuses it as 400 `context_length_exceeded` and a vLLM engine
cuts the answer at the room left (`finish_reason` `length`).

With neither, the default cap is the model's `max-output`, and at most 8,192 for an organization's own deployment (an id that starts with `org-`).
The request is given that cap, or the estimated room when that is less: the window, less the input estimate plus 25%, less a margin of 256 tokens
(an eighth of the window when that is smaller). No `max_tokens` goes upstream, and the engine uses the room that is left, when the default cap is
the whole window, or when an organization's own deployment has less estimated room than the margin. A model of the configuration with a smaller
default cap is always sent a number, at least 1. vLLM given no
number also keeps a `max_new_tokens` of the model's own generation configuration. The output allowance of the rate limits sets aside the number
sent; when none is sent, the number named or the default cap, on an organization's own deployment no more than the window less the input estimate
(at least 1).
In a replica's token budget an answer counts 8,192 at most
([admission](../requests/admission.md)).

Two settings are always the platform's, whatever the client asked:

- **Usage is always requested from the engine.** `stream_options` is set to
  `{"include_usage": true, "continuous_usage_stats": true}` on every streaming request to a vLLM engine, and to `{"include_usage": true}` for any
  other engine (`continuous_usage_stats` is vLLM's own). The client's own
  `include_usage` flag decides only whether *the client* sees the usage block; billing's copy is not optional.
- **`cache_salt` is the organization id** (vLLM only). Each tenant gets its own prefix cache, so one organization cannot
  time another's cached prompts — and since the field is not in the allowlist, a client cannot set it either.
  How a customer lays out a prompt to hit its own cache is on [Prompt caching](../inference/prompt-caching.md).

`priority` follows the tier: `enterprise` 0, `standard` 10, `trial` 20, and 30 for a batch line or a flex
request. vLLM runs lower values first and preempts them last, so this is the whole of the tier's scheduling
effect — the rest of it is [admission](../requests/admission.md).

## What the service refuses

Every refusal is an OpenAI-shaped body, `{"error":{"message","type","code"}}`, with a fixed message. The rows are
in the order the checks run, except that a 413 for a body with no declared length can only come as the body is read.

| Status | `code` | When |
|---|---|---|
| 413 | `request_too_large` | on every path but the transcription path, the declared length is over the largest body any model takes there ([16 MiB at least](inference-request-limits.md#the-size-limit) where pictures can be sent, and the message then names the sizes), or a body with no declared length passes it as it is read; on the transcription path the declared length is over [the bound for sound](inference-request-limits.md#the-bound-for-sound) (26 MiB where sound can be sent), and the message names no picture size; or a [request for vectors](#a-request-for-vectors) or [to rerank](#a-request-to-rerank) is over 4 MiB, or the file of a [transcription](#a-request-to-transcribe) is over 25,000,000 bytes |
| 503 | `server_busy` | the bodies the service holds at once would pass the [body budget](inference-request-limits.md), or those of the caller's organization its share of it; answered before the body is read. Also a second body of more than [100,000 values, names and brackets](inference-request-limits.md#the-size-limit) of JSON while one is held, answered after the body is read |
| 401 | `invalid_api_key` | the identity headers are missing, or `tier` is not `trial`, `standard` or `enterprise` |
| 400 | `invalid_batch_line` | a `batch-line` header that is not `{batchId} {line} {batchCreatedAt}` (only batch-service sends one) |
| 411 | `length_required` | the transcription path only: a body with no declared `Content-Length`, answered with the body unread |
| 413 | `request_too_large` | the body holds more than [1,000,000 values, names and brackets](inference-request-limits.md#the-size-limit) of JSON |
| 400 | `invalid_json` | the body is not JSON, or not a JSON object |
| 503 | `server_busy` | the [registry](inference-registered-models.md) is on, its list has not been read since the start, and `model` is not a configured one: it cannot be said not to exist |
| 404 | `model_not_found` | `model` is not one the caller may see: not configured, not registered, or registered for another organization |
| 400 | `model_not_chat` | the model's `task` is not `chat`: the message says what the model does (`image`, `embedding`, `rerank` or `transcription`), and no engine is called |
| 400 | `model_not_image` | a [picture request](#a-picture-request) for a model whose `task` is not `image`; the message says what the model does |
| 400 | `model_not_embedding` | a [request for vectors](#a-request-for-vectors) for a model whose `task` is not `embedding`; the message says what the model does |
| 400 | `model_not_rerank` | a [request to rerank](#a-request-to-rerank) for a model whose `task` is not `rerank`; the message says what the model does |
| 400 | `model_not_transcription` | a [request to transcribe](#a-request-to-transcribe) for a model whose `task` is not `transcription`; the message says what the model does |
| 400 | `invalid_request` | a [request for vectors](#a-request-for-vectors) or [to rerank](#a-request-to-rerank) with a field that is not taken or a bad value of one, token numbers, no text, an empty one or more than 1,024, `dimensions` the engine refused, or over 10,000 values, names and brackets of JSON (which is checked first); a [request to transcribe](#a-request-to-transcribe) whose body or a field of it is not taken, or that the engine refused |
| 413 | `context_length_exceeded` | the body is larger than the model's `context-window × 16` bytes, or, for a model that reads pictures, than that or 16 MiB, whichever is more |
| 400 | `unsupported_n` | `n` is present, not `null` and not 1 |
| 400 | `unsupported_parameter` | a `response_format` that is not `text`, `json_object` or a `json_schema` with a name and a schema, or JSON output on an engine other than vLLM; `logprobs`, `top_logprobs` or `logit_bias`; and, for `chat_template_kwargs`, a `chat_template_kwargs` that is not an object, a member other than `enable_thinking`, a value that is not a boolean, thinking switched off on a model with no switch, or `reasoning_effort` `none` with `enable_thinking` `true` (except on a model that lists `none` as a level; [Reasoning level](#reasoning-level)) |
| 400 | `invalid_messages` | `messages` missing, not an array, or empty |
| 400 | `unsupported_content` | a content part that is not text; for a model that reads pictures, a part that is neither text nor a picture, or a [picture](../api/reference.md#pictures) that is not allowed |
| 413 | `context_length_exceeded` | a model that reads pictures: the request without their base64 is over `context-window × 16` bytes |
| 400 | `invalid_max_tokens` | `max_tokens` (or `max_completion_tokens`) outside 1 to the model's `max-output` |
| 400 | `unsupported_service_tier` | `service_tier` is not `auto`, `default` or `flex` |
| 400 | `invalid_reasoning_effort` | `reasoning_effort` is not one of the levels the model lists, except the word `none` (only a model that lists some) |
| 400 | `invalid_role`, `nesting_too_deep` | a message role outside the allowed set, or a body nested deeper than 128 levels (the control-token guard) |
| 400 | `control_token_in_content` | a [chat-template control string](../api/reference.md#control-strings-in-text), or, for a model that reads pictures, a string that marks a picture, under `response_format`, whatever the guard's modes; under `messages` or `tools`, under the `query` or `documents` of a rerank, or under the `prompt` of a transcription, only when the guard is set to `reject` instead of the default `neutralize` |
| 503 | `model_switching` | [admission](../requests/admission.md), before the credit: the model of this deployment is being changed. The message names both models and about how many minutes are left |
| 402 | `insufficient_balance` | [admission](../requests/admission.md): the organization has no credit and the model is a public one |
| 429 | `rate_limit_exceeded`, `model_busy`, `resource_unavailable` | [admission](../requests/admission.md): a bucket, a cap, or no spare capacity for flex |
| 503 | `engine_unavailable` | no replica may take new work, or the engine could not be reached |
| 503 | `engine_timeout` | the engine did not answer within the first-event, idle or response timeout |
| 502 | `engine_error` | the engine answered 5xx, or a 4xx that is not a JSON error, or 401 or 403, or answered 200 with no usable body, or with one [past what is read of it](../requests/relay.md) |
| 400 | `context_length_exceeded` | the engine refused the prompt, or the prompt with the answer, as over its context window; the message is ours |
| 4xx | `engine_rejected` | the engine refused the request with any other 4xx and a JSON error body (also as the first event of a stream), passed on as it was (for a picture request, a request for vectors and one to rerank, with a fixed message instead of the engine's body; never for a transcription, whose refusals are `invalid_request` or 413) |
| 500 | `internal_error` | anything else |

The **`Retry-After`** values are these. A 429 from admission carries `retry-after` in whole seconds, at least 1, and
`retry-after-ms`. Every 503 of `/v1` but `model_switching` carries `Retry-After: 5`, because the error handler sets it
(`ApiErrorHandler`). That overwrites the value admission set for `engine_unavailable`, so for that code the exact
wait is only in `retry-after-ms`. The `Retry-After` of `model_switching` is half of the seconds left until the new model (the
old one, where a change goes back) is expected to answer, held from 5 to 60. The time is a guess, the
[`switchSeconds`](../api/reference-usage.md#get-organizationsorgdeploymentsnameswap-check) of the model awaited (a fixed figure for `basalt` and `llamacpp`,
one that grows with the weights for `vllm`, and is longer when the engine drafts). It leaves out the answers still running, so a change can end before it or
after it, and a client asks again. `engine_error` and `engine_rejected` carry none.

**A prompt over the context** is recognised in an engine's 400 by vLLM's `error.param` (`input_tokens` or
`input_text`), by llama.cpp's `error.type` (`exceed_context_size_error`) and, for basalt, which has no such mark, by
how its message begins (`request exceeds the context window: `). A prompt that leaves vLLM no room for one token is
recognised by how its message begins too (`max_tokens must be at least 1, got 0.`). Only numbers are taken from the
engine's answer: the window and the input tokens, each when it told it, from llama.cpp's fields `n_ctx` and
`n_prompt_tokens` and from the text of the others (`ApiError.overContext`). vLLM refuses only over the prompt itself (one
over the window, or one that leaves no room for one token; beside a shorter prompt, an answer that does not fit is cut),
so its message says to shorten the messages; for the other two it also says to lower `max_tokens`.

**A request the engine refused with a 4xx** ran nothing. Its usage event is an `error` one with no input tokens, so
nothing is billed, and the settlement gives the input estimate back to the organization's input bucket; the request
itself still counts.

## Reasoning level

`reasoning_effort` is OpenAI's field for how long a model that thinks may think. What becomes of it is decided by
the model's entry, never by the client:

- **A model whose entry lists no `reasoning.efforts` takes no level.** The field is ignored, except the word `none`
  (the switch, below), and no level reaches the engine, exactly as before the levels were configurable: the upstream body of such a model is
  byte-identical to what it was (`GoldenUpstreamBodyTest` pins it).
- **A model that lists levels takes one of them.** A listed string is the level. An unlisted one, except the word `none`, or a value that is
  not a string, is `400 invalid_reasoning_effort` with the text `reasoning_effort must be one of low, high, max.`
  (the levels of the entry; the text is built from configuration and never from what the client sent). A JSON
  `null` is no level.
- **The level reaches the engine as the field `reasoning_effort`**, or, when the entry sets `reasoning.template-kwarg`,
  as `chat_template_kwargs.<that name>`, for a chat template that reads its level from a keyword argument. A client's
  own `chat_template_kwargs` never gets through, either way, except the one boolean described next.
- **A client that names no level gets the entry's `reasoning.default`,** if it has one. None is shipped: the right
  default is found by measuring the model. Without a default nothing is sent and the engine's own default applies.

- **A client can switch thinking off,** in either of two spellings that are one ask: `reasoning_effort: "none"` (OpenAI's
  word) and `chat_template_kwargs: {"enable_thinking": false}` (what a Qwen3 client sends). The engine receives exactly
  `chat_template_kwargs: {"enable_thinking": false}`, merged with the level's keyword when the entry has one, and never
  the field `reasoning_effort` for the word `none`: the boolean is the one spelling every template that has a switch reads,
  whatever the engine's version. A model that lists levels, has no `template-kwarg` and has the switch still gets its
  default level as `reasoning_effort`, beside `enable_thinking` false. A model that lists `none` as a level keeps it as a level. `enable_thinking: true` is accepted and
  sent when the model has the switch, and accepted and not sent when it has none, since it asks for what the model does
  anyway.
- **The entry says whether the model has the switch**, with `reasoning.enable-thinking: true` (it needs no `efforts`).
  Set it for a model whose chat template reads `enable_thinking`, or whose engine runs no reasoning parser. Unset is
  false: asking such a model for no thinking is `400 unsupported_parameter` with `This model has no thinking switch.`,
  because a switch the template ignores would leave the model thinking. Any other
  member of `chat_template_kwargs` is `400 unsupported_parameter` (`chat_template_kwargs accepts only enable_thinking.`),
  as is a value that is not a JSON boolean (`chat_template_kwargs.enable_thinking must be true or false.`) and a `chat_template_kwargs` that is not an object (`chat_template_kwargs must be an object.`): a template
  member changes the prompt, so it is refused and not dropped. `reasoning_effort` `none` together with `enable_thinking` `true` is `400 unsupported_parameter` (`reasoning_effort none and chat_template_kwargs.enable_thinking true disagree.`), except on a model that lists `none` as a level. A JSON `null` or an empty object is not sent. With thinking
  off the model is expected to answer with no reasoning tokens, so `completion_tokens` is smaller; `max_tokens` and admission are
  unchanged.

The levels are words, so each is 1 to 32 characters of `a-z`, `0-9` and `_`, none twice, because they reach an error
text and the engine's body. `GET /v1/models` shows a model's levels as `reasoning_efforts`, in the order its entry
writes them; the default and the keyword stay the operator's. Reasoning tokens are part of the output tokens: they
are inside `completion_tokens`, so they are billed at the output price and nothing prices them separately (see
[the usage event](inference-usage-event.md)).

## A picture request

`POST /v1/images/generations` is read by `ImageRequest`, whose fields are in the
[API reference](../api/reference.md#post-v1imagesgenerations). The body is at most 32 KiB (413 `request_too_large`), a
cap of its own, and a model that is not an image model is 400 `model_not_image`. Admission is the same as for chat, and
the usage event carries no tokens.

- **Places.** After admission the request takes a place, or it is 429 `model_busy` and gives its slot back. One
  organization makes one picture at a time, and one instance holds `carmona.inference.pictures.places` at once
  ([Configuration](../operations/configuration-inference.md)), across all models. A place is held until the engine has
  answered and the answer has left.
- **Steps and guidance.** `num_inference_steps` and `guidance_scale` go to the engine under the same names, each only
  when the call has it. An OpenAI SDK sends them as extra body fields.
- **One call.** It is never retried, and a second client reads at most 16 MiB of answer. Only one
  `data[0].b64_json` that starts as the asked kind does goes out, in an answer the service writes itself; anything else
  is 502 `engine_error`.
- **A caller that leaves** does not cancel the engine's call: slot and place stay taken until the engine answers, and
  the event is `cancelled`.
- **A slow reader** is disconnected once `carmona.inference.pictures.write-deadline` has passed since the answer
  started.
- **Nothing the engine wrote** about a refused request is passed on, logged or kept: it may quote the prompt.

## A request for vectors

`POST /v1/embeddings` is read by `PoolingRequest`, whose fields are in the
[API reference](../api/reference.md#post-v1embeddings). The body is at most 4 MiB (413 `request_too_large`) and 10,000
values, names and brackets of JSON, counted before a tree of it is built; the bound of 16 bytes per token of the window
is chat's and does not apply. What comes out is the request chat uses, with no `max_tokens`, so the refusals,
admission, the queue, the slot and the usage event are the same code. The engine is sent the checked fields alone, with
the organization's cache salt on a vLLM model, and no `priority`.

- **Passed on as it arrives.** Vectors are megabytes, so the answer is never held. `VectorTap` reads each piece as it
  goes by and keeps counts only: the vectors, the prompt tokens of `usage`, and whether the object closed. It reads at
  most 96 MiB of an answer.
- **Judged at the end.** The engine writes `usage` after the vectors, so a missing vector, no `usage` or JSON that
  breaks on the way is found when bytes have gone out. The connection is then closed before the body ends, and the event
  is an `error` one with the status 200. An empty body, or one that is not JSON from its first piece, fails before
  anything is sent: 502 `engine_error`, which is the event's status too.
- **One call.** It is never retried: no byte can go out twice, and a client retries a 5xx itself. The first byte has the
  model's whole-answer time, each next piece its idle time.
- **A slow reader** is disconnected when it takes nothing for the idle time, or is still taking the answer a whole-answer
  time after its first byte. Until then it holds its slot.
- **A caller that leaves** has the connection to the engine closed; the event is `cancelled`, with the input estimate.

## A request to rerank

`POST /v1/rerank` is read by `PoolingRequest` too, with the same cap, count of pieces and order of checks; its fields are
in the [API reference](../api/reference.md#post-v1rerank). The engine is sent the checked fields, `return_documents:
false` always (its own default sends every document back), the cache salt on a vLLM model and no `priority`. The input
estimate counts the query once for each document, since the engine reads it so.

An engine writes `query` and `documents` into a template, so they pass the
[control-token guard](../api/reference.md#control-strings-in-text) as the messages of a chat do. A model registered with
`noCut`, as the original Qwen3 reranker is, takes no `truncate_prompt_tokens`: its engine writes the instructions
around each pair before it cuts, so a cut pair would lose their end and its score would mean nothing. The field is 400
`invalid_request`, which says to send a shorter document, and so does the `context_length_exceeded` of a pair over the
window.

Unlike vectors, the answer is small, so from there it goes the way of a non-streamed chat: held whole, retried once
before it is answered, under the same timeout. `Tracker` writes the answer itself, from the engine's `id` (empty when
the engine sent none), each result's `index` and `relevance_score`, and `usage.prompt_tokens`; an answer without the
last three is 502 `engine_error`. An engine's 4xx goes out in Carmona's words. No query, document or score is logged
or kept.

## A request to transcribe

`POST /v1/audio/transcriptions` is a `multipart/form-data` body with one sound file, read by `TranscriptionRequest`; its
fields are in the [API reference](../api/reference.md#post-v1audiotranscriptions). What comes out is the request chat
uses, with no tokens, so the refusals, admission, the queue, the slot and the usage event are the same code.

- **A declared length first.** The limits of the part reader hold for one part alone, so a body with no
  `Content-Length` is 411 `length_required` before a byte of it is read. The declared length is held to
  [the bound for sound](inference-request-limits.md#the-bound-for-sound) and counted in the body budget.
- **Held in memory.** The parts never go to a file. The service logs none of them and keeps none.
- **A form written here.** The engine gets the checked fields (`model`, `response_format`, and `language`, `prompt` and
  `temperature` where given) and the file as it came. Its name loses quotes, backslashes and control characters, and its
  type is the part's type and subtype, or `application/octet-stream`. There is no cache salt and no `priority`. The
  `prompt` passes the [control-token guard](../api/reference.md#control-strings-in-text).
- **One call.** It is never retried: the file and the work would go again. The whole answer has the model's
  whole-answer time. A caller that leaves has the connection to the engine closed, and the event is `cancelled`.
- **An answer written here.** `Tracker` takes `text`, and with it `usage.type` and `usage.seconds`, or, for
  `verbose_json`, `language`, `duration` and the `segments` without their `words`. Anything else is 502 `engine_error`.
  The usage event has no tokens.
- **The engine's refusals** are worded here: none of its text goes out. A 5xx, a 401 or 403 and a 4xx without an
  `error` object are 502 `engine_error`; the rest is 413 for a file over its limit and else 400 `invalid_request`.

## `flex`

`service_tier: "flex"` is OpenAI's spare-capacity lane, and it is honest about what it buys: batch prices at
batch priority, on the model's spare capacity only. A flex request keeps its organization's rate buckets and
its in-flight cap, but takes the share of the model's slots that batch traffic takes — which means it is
admitted only when there is room, and refused at once rather than waiting, with a 429 saying there is no spare
capacity right now. Nothing is billed for a refused request.

`auto` and `default` mean the standard lane, and any other value is a 400. A batch line is already running in
the batch lane, so `flex` is ignored for it rather than applied twice.

## The identity it reads

`Caller.from(headers)` takes the caller from three headers, `id-organization`, `id-api-key` and `tier`. The
gateway sets them and strips any inbound copy, so a request that arrives without them did not come through the
gateway and is answered 401 `invalid_api_key`. A `tier` outside `trial`, `standard`, `enterprise` fails the
same way.

It reads two more, and neither is required. `credit` says that the organization's prepaid balance is used up: the
gateway sends `none`, the header present with any value counts as no credit, and
[admission](../requests/admission.md) then serves the organization's own model alone. `batch-line`, of the form
`{batchId} {line} {batchCreatedAt}`, marks a request batch-service is running for a batch. The gateway strips that
header too, or a client could buy answers at batch prices.

## Why it is like this

**An allowlist, not a denylist.** A denylist has to enumerate everything a future engine version might accept,
and it is wrong the moment the engine adds a field. Ten names that are known to be safe stay correct.

**Nothing that decides cost comes from the client.** `model`, `max_tokens` and `n` are the three fields that
determine what a request costs, and all three are set here. A client that could set `n` could multiply its own
bill, and a client that could set `priority` would be scheduling itself ahead of other tenants.

**The tokens come back on their own hop.** A streaming answer is not a reply that exists at the end, so the
diagram separates it: the client may be reading the first token while the last one has not been decided. That
is also why the timeouts are what they are — a first token within 30 s, silence between tokens never longer
than 30 s while the caller reads, and a whole non-streamed answer within 600 s (for [vectors](#a-request-for-vectors)
the 600 s are for the first byte, each next piece has 30 s, and the caller has until 600 s after that byte to take it
all; these are the shipped defaults, and each model may set its own). A caller that takes nothing for the same 30 s while part of its answer, streamed or not, waits to be
written is disconnected. The time runs only on a write that cannot be taken: an answer that fits in the buffers on the way ends
`ok` and nothing is closed ([The end, however it ends](../requests/ending.md)).

**The usage event is written after the request ends, deliberately.** Settlement of the rate buckets happens
before it, so a client cannot be billed twice by a retry of the accounting, and the event describes a request
that is over rather than one in flight.

## What would change it

- **Flex usage is recorded in mode `batch`.** That is what the batch lane prices, so it is correct today
  and wrong the moment flex needs a price or a report of its own — a `flex` mode, with the migrations that go
  with it.
- **Engine replicas are a static list.** A model has a list of `replicas`, read at start (or from the registry), and adding
  one is a restart or a registration; which one takes a request is [the replica choice](../inference/replicas.md), and the
  in-flight slots are leases in Valkey ([why](../decisions/0001-slot-leases-in-shared-store.md)). Discovery from the platform comes when the fleet is elastic, and failover of
  a request to another replica would need a second lease ([Routing](../inference/routing.md)).
- **The model list is the configuration plus what is registered**, not a catalogue of every model an engine could
  serve.
- **Tracing is not wired**, so a request id is the only thing joining these logs to the gateway's.

## Where to look

- [InferenceApplication.java](https://github.com/carmonaai/back/blob/main/api/inference-service/src/main/java/ai/carmona/inference/InferenceApplication.java) — the seven routes, in full.
- [ChatRequest.java](https://github.com/carmonaai/back/blob/main/api/inference-service/src/main/java/ai/carmona/inference/ChatRequest.java) — the allowlist, the refusals and the flex lane.
- [PoolingRequest.java](https://github.com/carmonaai/back/blob/main/api/inference-service/src/main/java/ai/carmona/inference/PoolingRequest.java) and [VectorTap.java](https://github.com/carmonaai/back/blob/main/api/inference-service/src/main/java/ai/carmona/inference/VectorTap.java) — a request for vectors, and how its answer is read.
- [TranscriptionRequest.java](https://github.com/carmonaai/back/blob/main/api/inference-service/src/main/java/ai/carmona/inference/TranscriptionRequest.java) — the form of a transcription, its refusals and the engine's.
- [ApiError.java](https://github.com/carmonaai/back/blob/main/api/inference-service/src/main/java/ai/carmona/inference/ApiError.java) and [ApiErrorHandler.java](https://github.com/carmonaai/back/blob/main/api/inference-service/src/main/java/ai/carmona/inference/ApiErrorHandler.java) — every code and status above, and the `Retry-After` of a 503.
- [Caller.java](https://github.com/carmonaai/back/blob/main/api/inference-service/src/main/java/ai/carmona/inference/Caller.java) — the identity headers and the batch line.
- [application.yaml](https://github.com/carmonaai/back/blob/main/api/inference-service/src/main/resources/application.yaml) — the tiers, the timeouts and the model list.
