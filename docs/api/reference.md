# API reference: routes and the inference API

Every route the gateway exposes, and the seven inference routes in full. The other groups have their own pages:
[sessions, accounts, organizations and keys](reference-console.md), [balance, usage and deployments](reference-usage.md)
and [files and batches](reference-batch.md). How credentials, errors and limits work is on the [overview](index.md);
this page does not repeat it.

The examples use two shell variables: `G` for the gateway (`http://localhost:8080` locally), `KEY` for an API key
and `TOKEN` for a console access token.

## All routes

"Key" is an API key. "Token" is a console access token. "Member" means the token's account belongs to the
organization in the path; anyone else gets 404.

| Method and path | Caller | Success | Page |
|---|---|---|---|
| `GET /v1/models` | Key | 200 | this page |
| `GET /v1/models/{id}` | Key | 200 | this page |
| `POST /v1/chat/completions` | Key | 200 | this page |
| `POST /v1/images/generations` | Key | 200 | this page |
| `POST /v1/embeddings` | Key | 200 | this page |
| `POST /v1/rerank` | Key | 200 | this page |
| `POST /v1/audio/transcriptions` | Key | 200 | this page |
| `POST /v1/files` | Key | 200 | [batch](reference-batch.md) |
| `GET /v1/files/{id}` | Key | 200 | [batch](reference-batch.md) |
| `GET /v1/files/{id}/content` | Key | 200 | [batch](reference-batch.md) |
| `DELETE /v1/files/{id}` | Key | 200 | [batch](reference-batch.md) |
| `POST /v1/batches` | Key | 200 | [batch](reference-batch.md) |
| `GET /v1/batches/{id}` | Key | 200 | [batch](reference-batch.md) |
| `POST /v1/batches/{id}/cancel` | Key | 200 | [batch](reference-batch.md) |
| `POST /auth/register` | Nobody | 202 | [console](reference-console.md) |
| `POST /auth/login` | Nobody | 200 | [console](reference-console.md) |
| `POST /auth/refresh` | Refresh cookie | 200 | [console](reference-console.md) |
| `POST /auth/logout` | Refresh cookie | 204 | [console](reference-console.md) |
| `POST /auth/logout-all` | Token | 204 | [console](reference-console.md) |
| `GET /auth/whoami` | Token | 200 | [console](reference-console.md) |
| `POST /auth/personal-tokens` | Token | 201 | [console](reference-console.md) |
| `GET /auth/personal-tokens` | Token | 200 | [console](reference-console.md) |
| `DELETE /auth/personal-tokens/{id}` | Token | 204 | [console](reference-console.md) |
| `POST /accounts/verify-email` | Nobody | 204 | [console](reference-console.md) |
| `POST /accounts/verify-email/resend` | Nobody | 202 | [console](reference-console.md) |
| `POST /accounts/confirm-email` | Nobody | 204 | [console](reference-console.md) |
| `POST /accounts/password-reset` | Nobody | 202 | [console](reference-console.md) |
| `POST /accounts/password-reset/confirm` | Nobody | 204 | [console](reference-console.md) |
| `GET /accounts/{id}` | Token, own account | 200 | [console](reference-console.md) |
| `PUT /accounts/{id}` | Token, own account | 200 | [console](reference-console.md) |
| `POST /accounts/{id}/email-change` | Token, own account | 202 | [console](reference-console.md) |
| `GET /accounts/{id}/export` | Token, own account | 200 | [console](reference-console.md) |
| `DELETE /accounts/{id}` | Token, own account | 204 | [console](reference-console.md) |
| `POST /organizations` | Token | 201 | [console](reference-console.md) |
| `GET /organizations` | Token | 200 | [console](reference-console.md) |
| `GET /organizations/{id}` | Member | 200 | [console](reference-console.md) |
| `PUT /organizations/{id}` | Owner | 200 | [console](reference-console.md) |
| `DELETE /organizations/{id}` | Owner | 204 | [console](reference-console.md) |
| `GET /organizations/{id}/members` | Member | 200 | [console](reference-console.md) |
| `POST /organizations/{id}/members` | Owner or admin | 201 | [console](reference-console.md) |
| `PUT /organizations/{id}/members/{idMember}` | Owner or admin | 200 | [console](reference-console.md) |
| `DELETE /organizations/{id}/members/{idMember}` | Owner or admin, or the member itself | 204 | [console](reference-console.md) |
| `POST /organizations/{org}/api-keys` | Owner or admin | 201 | [console](reference-console.md) |
| `GET /organizations/{org}/api-keys` | Member | 200 | [console](reference-console.md) |
| `POST /organizations/{org}/api-keys/{id}/rotate` | Owner or admin | 201 | [console](reference-console.md) |
| `DELETE /organizations/{org}/api-keys/{id}` | Owner or admin | 204 | [console](reference-console.md) |
| `GET /billing/organizations/{id}/balance` | Member | 200 | [usage](reference-usage.md) |
| `GET /billing/organizations/{id}/ledger` | Member | 200 | [usage](reference-usage.md) |
| `GET /usage/organizations/{id}/summary` | Member | 200 | [usage](reference-usage.md) |
| `GET /catalog/models` | Token | 200 | [catalog](../services/catalog.md) |
| `GET /catalog/models/lookup` | Token | 200 | [catalog](../services/catalog.md) |
| `GET /organizations/{org}/catalog/offers` | Member | 200 | [catalog](../services/catalog.md) |
| `POST /organizations/{org}/catalog/models/check` | Member | 200 | [catalog](../services/catalog.md) |
| `GET /organizations/{org}/catalog/models/smaller` | Member | 200 | [catalog](../services/catalog.md) |
| `GET /organizations/{org}/catalog/presets` | Member | 200 | [catalog](../services/catalog.md#presets) |
| `GET /organizations/{org}/deployments` | Member | 200 | [usage](reference-usage.md) |
| `GET /organizations/{org}/deployments/{name}` | Member | 200 | [usage](reference-usage.md) |
| `GET /organizations/{org}/offers` | Member | 200 | [usage](reference-usage.md) |
| `POST /organizations/{org}/deployments/launch` | Owner or admin | 202 | [usage](reference-usage.md) |
| `GET /organizations/{org}/deployments/{name}/events` | Member | 200 | [usage](reference-usage.md) |
| `GET /organizations/{org}/deployments/{name}/gpu` | Member | 200 | [usage](reference-usage.md) |
| `GET /organizations/{org}/deployments/{name}/fit` | Member | 200 | [usage](reference-usage.md) |
| `GET /organizations/{org}/deployments/{name}/swap-check` | Member | 200 | [usage](reference-usage.md) |
| `POST /organizations/{org}/deployments/{name}/swap` | Owner or admin | 202 | [usage](reference-usage.md) |
| `DELETE /organizations/{org}/deployments/{name}/swap` | Owner or admin | 202 | [usage](reference-usage.md) |
| `POST /organizations/{org}/deployments/{name}/cancel` | Owner or admin | 202 | [usage](reference-usage.md) |
| `POST /organizations/{org}/deployments/{name}/stop` | Owner or admin | 202 | [usage](reference-usage.md) |
| `POST /organizations/{org}/deployments/{name}/resume` | Owner or admin | 202 | [usage](reference-usage.md) |
| `POST /organizations/{org}/deployments/{name}/end` | Owner or admin | 202 | [usage](reference-usage.md) |
| `POST /organizations/{org}/deployments/{name}/extend` | Owner or admin | 202 | [usage](reference-usage.md) |
| `GET /usage/organizations/{org}/deployments/{name}/requests` | Member | 200 | [usage](reference-usage.md) |
| `GET /usage/organizations/{org}/deployments/{name}/requests/{requestId}` | Member | 200 | [usage](reference-usage.md) |
| `GET /usage/organizations/{org}/deployments/{name}/window` | Member | 200 | [usage](reference-usage.md) |
| `GET /usage/organizations/{org}/deployment-requests` | Member | 200 | [usage](reference-usage.md) |

Seventy-four routes. The `/v1/files` and `/v1/batches` routes answer 404 when the deployment does not offer
batch, which is the case in production for now. A role is the one the organization gives the account: `owner`,
`admin` or `member`. An API key reaches no console route, and a token reaches no `/v1` route.

## GET /v1/models

Lists the models the caller's organization may use: the public ones and the ones registered by that
organization. An installation may offer no public model
([No public model](../services/inference-configuration.md#no-public-model)): `data` is then empty for an organization that
has none of its own. After a restart during which the registered models could not be read, the list holds the configured
models alone until the first read succeeds.

```bash
curl -s "$G/v1/models" -H "Authorization: Bearer $KEY"
```

Response 200:

```json
{"object":"list","data":[{"id":"carmona/qwen3-4b","object":"model","created":1790812800,
  "owned_by":"carmona","context_window":4096,"max_output_tokens":1024,"task":"chat"}]}
```

| Field | Meaning |
|---|---|
| `id` | The model id, the value to send as `model`. A model of an organization is `org-<organization id>/<name>`; the local stack's public model is `carmona/qwen3-4b` |
| `object` | `model` |
| `created` | Unix seconds: the model entry's creation time |
| `owned_by` | `carmona` |
| `context_window` | Most tokens a request may hold; of an `embedding` model the most tokens of one text, of a `rerank` model of the query and one document together. No field on an `image` or a `transcription` model |
| `max_output_tokens` | Only on a `chat` model. The cap on `max_tokens`, and the most a request that names none gets (less when the prompt leaves less room in the window). A model of your organization's own (an id that starts with `org-`) gives a request that names none at most 8,192, except near the end of the window, where the engine gives [what is left](#request-fields) |
| `reasoning_efforts` | Only for a model that lists levels of reasoning: the levels `reasoning_effort` accepts, in order |
| `reads_images` | `true`, and only for a model that takes [pictures](#pictures); no other model has the field |
| `task` | On every model: `chat`; `image` for a model that creates images; `embedding` for one that makes embeddings; `rerank` for one that reranks documents; `transcription` for one that writes out speech. Only a `chat` model answers chat requests, an `embedding` model answers [requests for vectors](#post-v1embeddings), a `rerank` model [requests to rerank](#post-v1rerank) and a `transcription` model [transcriptions](#post-v1audiotranscriptions) |

Errors: the credential errors of the [overview](index.md). The ids and numbers above are the local stack's; a
deployment lists its own.

## GET /v1/models/{id}

One model, in the same shape. The id contains a slash, and may be sent raw (`/v1/models/carmona/qwen3-4b`) or
with the slash encoded (`%2F`), which is how the OpenAI SDKs send it.

```bash
curl -s "$G/v1/models/carmona/qwen3-4b" -H "Authorization: Bearer $KEY"
```

Response 200: the object shown above. A model that does not exist, and one that belongs to another
organization, are the same answer: 404 `model_not_found`. With the registry on, until the service has read the list of
registered models once since it started, an id it does not know is a 503 `server_busy` with `Retry-After: 5` instead,
for every caller alike: try again.

## POST /v1/chat/completions

Runs a chat completion on a model. The body is OpenAI's, restricted to what the service honours.

```bash
curl -s "$G/v1/chat/completions" -H "Authorization: Bearer $KEY" \
  -H "Content-Type: application/json" \
  -d '{"model":"carmona/qwen3-4b","messages":[{"role":"user","content":"Say hi."}],"max_tokens":16}'
```

### Request fields

| Field | Type | Rule |
|---|---|---|
| `model` | string | Required in practice: a missing or unknown id is 404 `model_not_found` (with the registry on, an unknown one is a 503 `server_busy` until the registered models have been read). A model whose `task` is not `chat` is 400 `model_not_chat` |
| `messages` | array | Required, not empty (400 `invalid_messages`). Each `content` is a string, null, or an array of parts. A model takes parts of `"type":"text"` only, and a model with `reads_images` takes text and [pictures](#pictures) (400 `unsupported_content` otherwise); audio, video and files are never taken |
| `stream` | boolean | Default `false`. `true` streams (see the [overview](index.md#streaming)) |
| `stream_options.include_usage` | boolean | Default `false`. Streaming only: adds the usage chunk |
| `max_tokens`, `max_completion_tokens` | integer | `max_completion_tokens` wins if both are sent; a JSON `null` counts as not sent. From 1 to the model's `max_output_tokens`, else 400 `invalid_max_tokens`. An upper bound: on a vLLM engine, a number that does not fit beside the prompt cuts the answer at the room left (`finish_reason` `length`); a basalt engine refuses the request. A deployment the platform launches takes its context window as that cap; one that was already running keeps the number it had, at most 8,192, until its next start. On a model of your organization's own, a number above the window less the input estimate (a quarter of the body's bytes; [pictures](#pictures) count apart) does not fit beside the prompt and is shortened: to the room the estimate leaves or, when that room is under 256 tokens (an eighth of a window below 2,048), by the engine itself, which is sent no number and gives what is left of the window (vLLM also keeps a `max_new_tokens` of the model there). An answer that runs to the shorter limit ends with `finish_reason` `length`; a prompt that is over the window is 400 `context_length_exceeded`. Where no number is sent and the estimate counted high, the answer can be longer than the number named. A number of at most 256 (an eighth of a window below 2,048) is the exception to all this: it is always sent as named, whatever the estimate says: when the prompt leaves less than that, a basalt engine refuses it as 400 `context_length_exceeded` and a vLLM engine cuts the answer at the room left. Absent means the model's cap, at most 8,192 on a model of your organization's own, or less when the prompt leaves less room in the window. Near the end of the window a model of your organization's own is left to the engine in the same way; any other can give as little as 1 token, so set a `max_tokens` that fits yourself there. A non-streamed answer has [600 seconds](index.md#streaming), so stream a long one |
| `service_tier` | string | `auto` or `default` (the normal [lane](../reference/glossary-customers-and-capacity.md)) or `flex` (the batch lane: batch prices, lower priority, and only the model's spare capacity, so it is refused at once, 429 `resource_unavailable`, when there is none). Anything else, a non-string included, is 400 `unsupported_service_tier` |
| `reasoning_effort` | string | For a model that lists levels: one of its `reasoning_efforts`, else 400 `invalid_reasoning_effort`. Absent means the model's default level. A model that lists no level ignores the field. The word `none` is the exception: it asks for no thinking, the same as `chat_template_kwargs.enable_thinking` set to `false` (below), unless the model lists `none` as one of its levels |
| `chat_template_kwargs` | object | Only one member is read, `enable_thinking`, a JSON boolean. `false` (or `reasoning_effort` `none`) turns thinking off, and the answer is then expected to hold no thinking and `completion_tokens` to be smaller; `reasoning_tokens` is 0 when the engine reports it (a model served with a reasoning parser), and absent or null otherwise. A model that has no thinking switch (see the [reasoning level](../services/inference.md#reasoning-level)) answers 400 `unsupported_parameter` with `This model has no thinking switch.`; `true` is accepted by every model, and sent to the engine only when the model has the switch. A `chat_template_kwargs` that is not an object is 400 `unsupported_parameter` with `chat_template_kwargs must be an object.`, a value of `enable_thinking` that is not a boolean is 400 `unsupported_parameter` with `chat_template_kwargs.enable_thinking must be true or false.`, and any other member is 400 `unsupported_parameter` with `chat_template_kwargs accepts only enable_thinking.`. `reasoning_effort` `none` together with `enable_thinking` `true` is 400 `unsupported_parameter` too, with `reasoning_effort none and chat_template_kwargs.enable_thinking true disagree.`, except on a model that lists `none` as a level: there `none` stays a level and the pair is accepted. A JSON `null`, or an empty object, counts as not sent |
| `response_format` | object | Absent or `{"type":"text"}` asks for plain text. A model served by vLLM also takes `{"type":"json_object"}` and `{"type":"json_schema","json_schema":{...}}`, where `json_schema` needs a `name` (a string) and a `schema` (an object) and may carry `description` and `strict`; other members are not sent to the engine. The engine judges the schema itself: one it cannot use comes back as [the engine's own 400](index.md#codes-inference-service-writes), for a streamed request too. A chat-template control string anywhere in it (`</think>` is one), in a name, a description, a property name or a value, is 400 `control_token_in_content`, whether the guard neutralizes or rejects. An answer cut by `max_tokens` (`finish_reason` `length`) is incomplete JSON. On a model that does not offer JSON output, anything but `text` is 400 `unsupported_parameter` with `response_format is not supported: this model does not offer JSON output.`. On a model that does, another `type` is 400 `unsupported_parameter` with `response_format.type must be text, json_object or json_schema.`, and a `json_schema` without both members is 400 `unsupported_parameter` with `response_format.json_schema must be an object with a name and a schema object.` |
| `n` | integer | Only 1; a JSON `null` counts as not sent. Anything else is 400 `unsupported_n` |
| `temperature`, `top_p`, `stop`, `presence_penalty`, `frequency_penalty`, `seed` | | Passed to the engine as sent |
| `tools`, `tool_choice`, `parallel_tool_calls` | | Passed to the engine as sent |

Refused with 400 `unsupported_parameter`: `logprobs` other than `false`, `top_logprobs`, `logit_bias`, and the
cases of `response_format` and `chat_template_kwargs` above. A JSON `null` counts as not sent. Other fields, such as `user`,
`metadata`, `top_k` and `min_p`, are ignored without an error, and so are any the engine's own API has that
this service does not list: the engine never sees them. The `model`, `n`, `max_tokens` and `stream` the engine
receives are the service's own, not the client's.

A body that holds more than 1,000,000 values, names and brackets of JSON is 413 `request_too_large`, whatever model it names. An
instance of the service takes one body of more than 100,000 of them at a time, until that request ends: another that arrives
meanwhile is 503 `server_busy`.

The tier sets the request's scheduling priority, and each organization's prompt cache is separate. A client
cannot change either.

### Control strings in text

Text of a request is not to open a turn, a role or a tool call in the model's chat template. In `messages` and `tools`, keys and
values, text parts read together and the decoded arguments of a tool call included, every model has these strings sent to the
engine with a zero-width space after their first character, whatever its family:

- **By shape:** `<|name|>` and `<｜name｜>` (full-width bars, U+FF5C), where a name is 1 to 48 characters with no space, bar or
  angle bracket; `<|name>` and `<name|>`, where it is 1 to 48 lower-case letters and `_`.
- **As written:** `<start_of_turn>`, `<end_of_turn>`, `<sop>`, `<seed:bos>`, `<seed:eos>`, `<SPECIAL_10>` to `<SPECIAL_12>`;
  `<arg_key>`, `<arg_value>`, `<tool_result>`, `<TOOLCALL>`, `<TOOL_RESPONSE>`, `<AVAILABLE_TOOLS>`, `<minimax:tool_call>`,
  `<seed:think>`, `<seed:tool_call>`, `<seed:cot_budget_reflect>` and the closing form of each; `[INST]`, `[/INST]`,
  `[TOOL_CALLS]`, `[TOOL_CONTENT]`, `[CALL_ID]`, `[AVAILABLE_TOOLS]`, `[/AVAILABLE_TOOLS]`, `[TOOL_RESULTS]`, `[/TOOL_RESULTS]`, `[SYSTEM_PROMPT]`,
  `[/SYSTEM_PROMPT]`, `[gMASK]`, `[|system|]`, `[|user|]`, `[|assistant|]`, `[|tool|]`, `[|endofturn|]`, `[e~[`, `]~b]`, `]~!b[`.
- **Thinking and tool tags** (the soft class; the two lists above are the hard class): `<think>`, `<tool_call>`,
  `<tool_response>` and the closing form of each; `[THINK]` and `[/THINK]`.

Left as they are, when neither a shape nor the list takes them: `<s>`, `</s>`, other tags that are ordinary HTML or words, `[ARGS]`, and a
vocabulary's begin, end, unknown, mask, reserved and unused strings such as `<eos>`, `<bos>`, `<unk>` and `<mask>`. Where the guard's `hard-mode` or
`soft-mode` is `reject`, a string of that class is 400 `control_token_in_content` instead, and inside `response_format` any of
them is that 400 in both modes ([the guard](../operations/configuration-inference.md)). A model that reads pictures has the
strings that [mark a picture](#pictures) too.

The `query` and `documents` of a [request to rerank](#post-v1rerank) are treated as `messages` are, since a reranker reads
them inside a template, and so is the `prompt` of a [transcription](#post-v1audiotranscriptions). The `input` of a request for vectors is not changed.

### Pictures

A model whose entry in `GET /v1/models` has `reads_images` takes pictures in the content of a message, as OpenAI writes them:

```json
{"role":"user","content":[
  {"type":"text","text":"What is in this picture?"},
  {"type":"image_url","image_url":{"url":"data:image/png;base64,iVBORw0KGgo...","detail":"auto"}}
]}
```

The picture travels in the request itself. `url` starts with `data:image/png;base64,` or `data:image/jpeg;base64,`; an `http`,
`https` or `file` address is refused, and neither the platform nor the engine fetches anything. `detail`, if sent, is `auto`,
`low` or `high`. A picture part holds no other field, and here a text part holds `type` and `text` only.

| Limit | Value |
|---|---|
| Formats | PNG and JPEG, as the URL declares them |
| Pictures in one request | 4 |
| One picture, decoded | 5 MiB (5,242,880 bytes) |
| All pictures of a request, decoded | 10 MiB |
| Pixels of one picture | 16,777,216 (4096 × 4096) |
| Sides | 8192 pixels at most, the long one at most 200 times the short one |

A picture outside these is 400 `unsupported_content`, and the message names the limit it met. The size is read from the file's
own header and no picture is decoded; a header that cannot be read is refused the same way. The API neither stores nor logs a
picture: it goes to the engine with the request.

The base64 of the pictures does not count against the context window. The rest of the request still has to fit it (16 bytes for
each token), else 413 `context_length_exceeded`. A request to a model that reads pictures may be 16 MiB, or 16 times its window
in bytes when that is more. Above that it is a 413 whose message names both sizes: `request_too_large` when the body is over
what the service reads for any model, `context_length_exceeded` when it is over this model's only.

In the input estimate (see `max_tokens` above) a picture counts one token for each 28 × 28 pixels, at least 256 and at most
4,096 on a llama.cpp engine or 16,384 on any other. What is billed and counted against the limits is what the engine reports. Where the client
leaves before the engine has reported it (a request that is not streamed, a stream cancelled before its first chunk, or any
cancelled stream on a llama.cpp or basalt engine), this estimate is billed as its input instead, pictures included. An error of ours is
[not billed](../requests/ending.md).

A string a prompt marks a picture with (`<image>` and `[IMG]` are two) is for such a model a hard
[control string](#control-strings-in-text), so that no typed string takes a picture's place.

A [batch](reference-batch.md) takes text only.

### Response

200 with `Content-Type: application/json` and an `X-Request-Id` header. The body is the engine's own answer, in
OpenAI's chat completion shape:

| Field | Meaning |
|---|---|
| `id`, `object`, `created`, `model` | As OpenAI; `model` is the id you sent |
| `choices[].message` | `role` and `content`, and `tool_calls` when the model called a tool. A model that thinks also has its reasoning under both `reasoning` and `reasoning_content`. `content` is the engine's own text as it is returned, so it may start with line breaks (`"\n\n"`) |
| `choices[].finish_reason` | `stop`, `length`, `tool_calls` and the engine's other words. A limit reached while the model is still thinking gives `length` with `content` null: raise `max_tokens` (thinking counts against it) or switch thinking off |
| `usage.prompt_tokens`, `usage.completion_tokens`, `usage.total_tokens` | What the request is billed on. `completion_tokens` includes thinking tokens |
| `usage.prompt_tokens_details.cached_tokens` | Input tokens served from the prompt cache, when the engine reports it |
| `usage.completion_tokens_details.reasoning_tokens` | The part of `completion_tokens` that was thinking, when the engine reports it. Thinking tokens are billed as output tokens like any other |

The service removes two kinds of engine-internal members from the body and passes the rest as it came. One is the engine's timing report (`metrics`, or `timings` from an engine of another kind). The other is what the engine says about itself, whatever it holds, null or not: at the top level `system_fingerprint` (the engine's name, version and build), `prompt_token_ids`, `prompt_text`, `prompt_logprobs`, `kv_transfer_params` and `ec_transfer_params`, and in each choice `token_ids`, `routed_experts` and `weight_versions`. A streamed chunk loses the same members. You cannot ask for any of them: the request fields that switch them on are not passed to the engine.

### Streamed response

With `"stream": true` the answer is `text/event-stream`. Each `data:` line is a `chat.completion.chunk` whose
`choices[0].delta` holds the next piece. Every chunk carries `id`, `object`, `created` (Unix seconds) and `model` (the id you sent). A model that thinks sends its thinking in `choices[0].delta` under both `reasoning` and `reasoning_content`, as the whole answer does. The last line is `data: [DONE]`.

```bash
curl -sN "$G/v1/chat/completions" -H "Authorization: Bearer $KEY" \
  -H "Content-Type: application/json" \
  -d '{"model":"carmona/qwen3-4b","messages":[{"role":"user","content":"Count to five."}],"max_tokens":16,"stream":true,"stream_options":{"include_usage":true}}'
```

Without `include_usage` no chunk has a `usage` field. With it, every chunk has `"usage": null` except the last,
which has `"choices": []` and the usage.

### Status codes

| Status | Meaning |
|---|---|
| 200 | Done (or streaming started) |
| 400 | The request is not valid: see the field rules above, `invalid_json` for a body that is not a JSON object, `model_not_chat` for a model whose `task` is not `chat`, and `context_length_exceeded` for a prompt that does not fit the model's context window ([when the answer counts too](index.md#codes-inference-service-writes)) |
| 401, 402, 403, 503 | Credential errors, in the [overview](index.md#what-a-bad-credential-gets) |
| 404 | `model_not_found` |
| 411 | `length_required`: a POST with no `Content-Length` |
| 413 | `request_too_large` or `context_length_exceeded` |
| 429 | A limit: `rate_limit_exceeded`, `model_busy`, `resource_unavailable` or `gateway_busy` |
| 500, 502 | `internal_error`; `engine_error` (the engine failed, sent no answer, or sent one [past what is read of it](../requests/relay.md)) or `bad_gateway` |
| 503 | `engine_unavailable`, `engine_timeout`, `model_switching`, `server_busy`, `inference_unavailable` or `server_draining` |
| 504 | `upstream_timeout` |

The gateway's own 429 and 503 answers carry `Retry-After` and `Retry-After-Ms`; a 503 from inference-service carries `Retry-After: 5`, and `Retry-After-Ms` too when no engine replica may take work; only `model_switching` differs, whose `Retry-After` is half of the seconds left of the change, from 5 to 60. The full lists of codes are in the
[overview](index.md#codes-the-gateway-writes) and [here](index.md#codes-inference-service-writes).

## POST /v1/images/generations

Makes one picture with a model whose `task` is `image`. The body is OpenAI's, restricted to what the service honours,
plus two settings of the engine, and at most 32 KiB.

```bash
curl -s "$G/v1/images/generations" -H "Authorization: Bearer $KEY" \
  -H "Content-Type: application/json" \
  -d '{"model":"org-0000/pictures","prompt":"a red kite over a hill","size":"1024x1024"}'
```

| Field | Type | Rule |
|---|---|---|
| `model` | string | As for chat: a missing or unknown id is 404 `model_not_found`. A model whose `task` is not `image` is 400 `model_not_image` |
| `prompt` | string | Required, 1 to 4,000 characters |
| `n` | integer | Only 1 (400 `unsupported_n`) |
| `size` | string | `1024x1024`, `1024x1536`, `1536x1024`, `768x1024`, `1024x768` or `512x512`. `auto` and no size are `1024x1024` |
| `response_format` | string | Only `b64_json` |
| `output_format` | string | `png` (default) or `jpeg` |
| `seed` | integer | 0 to 4294967295 |
| `num_inference_steps` | integer | 1 to 50. Left out, the engine uses the steps it was started with |
| `guidance_scale` | number | 0 to 20. Left out, the engine uses the guidance it was started with |
| `user` | string | Accepted and dropped |

Any other field, and any other value (`null` included, except for `user`), is 400 `unsupported_parameter`, unless the
row above names another code.

The answer is not streamed:

```json
{"created": 1767225600, "data": [{"b64_json": "iVBORw0KGgo..."}], "output_format": "png", "size": "1024x1024"}
```

The errors are those of a chat completion, with these differences. A request that the engine refuses with a 4xx and an
`error` object keeps the engine's status under `engine_rejected`, with a fixed message: nothing the engine wrote is
passed on, for it may quote the prompt. A 401, a 403 or a 4xx without an `error` object is 502 `engine_error`, as for
chat. An answer that is not one picture of the asked kind is 502 `engine_error`. 429 `model_busy` also means
that no place for a picture is free. The request is never retried ([Inference](../services/inference.md#a-picture-request)). An answer still being sent 120 seconds after it started is cut, however fast it is read (`carmona.inference.pictures.write-deadline`).

## POST /v1/embeddings

Makes one vector for each text with a model whose `task` is `embedding`. The body is OpenAI's, restricted to what the
service honours, plus one setting of the engine. It is at most 4 MB, and at most 10,000 JSON values, names and
brackets.

```bash
curl -s "$G/v1/embeddings" -H "Authorization: Bearer $KEY" \
  -H "Content-Type: application/json" \
  -d '{"model":"org-0000/vectors","input":["a red kite","over a hill"]}'
```

| Field | Type | Rule |
|---|---|---|
| `model` | string | As for chat: a missing or unknown id is 404 `model_not_found`. A model whose `task` is not `embedding` is 400 `model_not_embedding` |
| `input` | string or array | Required. A text, or 1 to 1,024 texts, none empty. Token numbers are refused: the engine would take them and answer with the vectors of other text. In LangChain set `check_embedding_ctx_length=False`, which stops it sending them |
| `encoding_format` | string | `float` or `base64`. Use `base64` for a large batch: the answer is a good deal smaller |
| `dimensions` | integer | 1 or more. Only a model made for shorter vectors takes it |
| `truncate_prompt_tokens` | integer | Cuts each text to this many tokens: -1 (to the model's window) or 1 up to `context_window` |
| `user` | string | Accepted and dropped |

A field that is `null` counts as not sent, and any other field is 400 `invalid_request`. Each text must fit the model's
`context_window` by itself: the engine counts it.

The answer is the engine's, passed on as it is (numbers shortened here):

```json
{"id": "embd-1", "object": "list", "created": 1767225600, "model": "org-0000/vectors",
 "data": [{"index": 0, "object": "embedding", "embedding": [0.012, -0.027]},
          {"index": 1, "object": "embedding", "embedding": [0.031, 0.004]}],
 "usage": {"prompt_tokens": 8, "total_tokens": 8, "completion_tokens": 0}}
```

It is passed on while the engine writes it, so it has no `Content-Length`. A failure after the first byte cannot change
the status, which is already 200: the connection is closed before the body ends. Treat an answer that did not end
properly as failed. That happens when the engine stops, when what it sent is not a vector for each text, or over 96 MiB.
The engine makes the whole answer before its first byte, which may take 600 seconds, and each next piece 30 seconds. A
client that takes nothing for 30 seconds is closed, and so is one still taking the answer 600 seconds after its first
byte. A model may set other times than these.

The errors are those of a chat completion, with these differences. A text longer than the window is 400
`context_length_exceeded`; `dimensions` the model does not take is 400 `invalid_request`; any other request the engine
refuses with a 4xx and an `error` object keeps its status under `engine_rejected`. Nothing the engine wrote is passed
on. The request is never retried. It is billed by the input tokens the engine counted, and has no output tokens; one the
engine refused is not billed, and neither is one cut by a failure. One whose client left, or was closed for taking the
answer too slowly, while the service was still reading it from the engine is billed by an estimate, the texts' bytes
divided by four. Rate limits and `x-ratelimit-*` headers are as for chat.

## POST /v1/rerank

Scores each document against a query with a model whose `task` is `rerank`. The body holds the fields below and no
other, is at most 4 MB, and at most 10,000 JSON values, names and brackets.

```bash
curl -s "$G/v1/rerank" -H "Authorization: Bearer $KEY" \
  -H "Content-Type: application/json" \
  -d '{"model":"org-0000/ranker","query":"a red kite","documents":["over a hill","a bird of prey"]}'
```

| Field | Type | Rule |
|---|---|---|
| `model` | string | As for chat: a missing or unknown id is 404 `model_not_found`. A model whose `task` is not `rerank` is 400 `model_not_rerank` |
| `query` | string | Required, not empty |
| `documents` | array | Required. 1 to 1,024 texts, none empty. Objects are refused |
| `top_n` | integer | 1 or more: the most results to return. Left out, every document has one |
| `truncate_prompt_tokens` | integer | Cuts what the engine reads for a document, the query with it, to this many tokens: -1 (to the model's window) or 1 up to `context_window`. A model that writes instructions of its own around each pair (the original Qwen3 reranker) takes none: 400 `invalid_request`, send a shorter document |
| `return_documents` | boolean | Only `false`: each result has the index of your document, and no document is sent back |

A field that is `null` counts as not sent, and any other field is 400 `invalid_request`.

The answer is not streamed (numbers shortened here):

```json
{"id": "rerank-1", "model": "org-0000/ranker",
 "results": [{"index": 1, "relevance_score": 0.98}, {"index": 0, "relevance_score": 0.02}],
 "usage": {"prompt_tokens": 21, "total_tokens": 21}}
```

`results` are in the engine's order, and `index` is the document's place in `documents`, from 0.

The errors are those of a chat completion, with these differences. A query and a document that together are longer than
the window are 400 `context_length_exceeded`; any other request the engine refuses with a 4xx and an `error` object
keeps its status under `engine_rejected`. Nothing the engine wrote is passed on. An answer without a score for its
results or without the prompt tokens is 502 `engine_error`. As a non-streamed chat completion, it is retried once, on
a connection error or an engine 5xx, and has 600 seconds for the whole answer. It is billed by the input tokens the
engine counted, and has no output tokens; one the engine refused is not billed. One whose client left before the answer
is billed by an estimate: the documents' bytes, and the query's once for each document, divided by four. Rate limits and
`x-ratelimit-*` headers are as for chat.

## POST /v1/audio/transcriptions

Writes out what is said in a sound file, with a model whose `task` is `transcription`. The body is
`multipart/form-data`, as OpenAI's SDKs send it, with the fields below and no other. It needs a `Content-Length`, holds at
most 8 parts and is at most 26,000,000 bytes at the gateway. OpenAI's Node SDK given a read stream sends no length:
[what to pass instead](index.md#rules-for-a-v1-request).

```bash
curl -s "$G/v1/audio/transcriptions" -H "Authorization: Bearer $KEY" \
  -F model=org-0000/voice -F file=@meeting.wav
```

| Field | Rule |
|---|---|
| `file` | Required: one file, sent with a name (one of spaces only is none), of at most 25,000,000 bytes. The engine reads the sound, and takes at most 600 seconds of it |
| `model` | Required: without it 400 `invalid_request`. An unknown id is 404 `model_not_found`, and a model whose `task` is not `transcription` is 400 `model_not_transcription` |
| `language` | Two small letters (ISO 639-1), such as `pt`. Left out, the model finds the language |
| `prompt` | A text of at most 200 characters that the model reads with the sound |
| `temperature` | A number from 0 to 1 |
| `response_format` | `json` (default) or `verbose_json`. Ask `json` for the text and `verbose_json` for the times: `json` keeps every word the model wrote, while the `text` of `verbose_json` is put together from the segments the model closed, so it can miss the last words before a cut (the engine cuts about every 30 seconds) and can be empty. What a model itself can lose is a [known limit](../reference/gaps-ceilings.md) |
| `stream` | Only `false` |

Any other field, and a field given twice, is 400 `invalid_request`. A text field holds at most 1,000 characters.

The answer is written by the service, not passed on:

```json
{"text": "Bom dia, tudo bem?", "usage": {"type": "duration", "seconds": 3}}
```

With `response_format` `verbose_json`:

```json
{"text": "Bom dia, tudo bem?", "language": "pt", "duration": 2.9,
 "segments": [{"id": 0, "start": 0.0, "end": 2.9, "text": "Bom dia, tudo bem?"}]}
```

A segment is the engine's, with whatever other keys it has, except `words`.

Not yet: streaming, translation, the `srt` and `vtt` formats, and word times.

| Status | `code` | When |
|---|---|---|
| 400 | `invalid_request` | A field is broken; the body is no readable multipart form (no boundary or a wrong one, cut short, a part without a name, headers of a part over 4 KB, more than 8 parts); the sound is over 600 seconds; the file cannot be read as sound; the model does not know the `language`; the engine refused the request for any other reason |
| 411 | `length_required` | No `Content-Length` |
| 413 | `request_too_large` | The file is over 25,000,000 bytes, or the body is over its bound |

The other errors are those of a chat completion. Nothing the engine wrote is passed on, and an answer without the fields
above is 502 `engine_error`. The request is never retried and has 600 seconds for the whole answer (a model may set
another time). It counts as one request against the rate limits, which answer with the `x-ratelimit-*` headers as for
chat, and it has no input or output tokens.

The API holds the sound in memory and writes no part of it to disk, and logs neither the sound, the file's name, the
`prompt` nor the text. It goes to the machine the engine runs on, and whoever owns that machine could read its memory.

## Where to look

- [`ChatRequest.java`](https://github.com/carmonaai/back/blob/main/api/inference-service/src/main/java/ai/carmona/inference/ChatRequest.java):
  which request fields are read, passed on or refused.
- [`ChatHandler.java`](https://github.com/carmonaai/back/blob/main/api/inference-service/src/main/java/ai/carmona/inference/ChatHandler.java):
  the seven inference routes and the model object.
- [`ImageRequest.java`](https://github.com/carmonaai/back/blob/main/api/inference-service/src/main/java/ai/carmona/inference/ImageRequest.java):
  which fields a picture request takes.
- [`PoolingRequest.java`](https://github.com/carmonaai/back/blob/main/api/inference-service/src/main/java/ai/carmona/inference/PoolingRequest.java):
  which fields a request for vectors, and one to rerank, take.
- [`TranscriptionRequest.java`](https://github.com/carmonaai/back/blob/main/api/inference-service/src/main/java/ai/carmona/inference/TranscriptionRequest.java):
  the fields of a transcription and what each refusal says.
- [`application.yaml` of the gateway](https://github.com/carmonaai/back/blob/main/api/gateway-service/src/main/resources/application.yaml):
  the route table.
