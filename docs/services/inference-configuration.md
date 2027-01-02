# Inference configuration reference

Every key of a model's entry of inference-service, with its rule, and what a model entry means. The service-wide settings are in the
[operator's table](../operations/configuration-inference.md). This is a reference page. The steps to add a model are in
[Add a model](inference-add-a-model.md).

Every key is described where it lives, in
[application.yaml](https://github.com/carmonaai/back/blob/main/api/inference-service/src/main/resources/application.yaml).
The operator's table of the service-wide settings, with the environment names the compose stack sets, is in the
[configuration reference](../operations/configuration-inference.md).
An environment sets a key without a file as `CARMONA_INFERENCE_<BLOCK>_<KEY>`, with no hyphens, and a list as one
comma-separated value (for example `CARMONA_INFERENCE_MODELS_0_ID` and `CARMONA_INFERENCE_EXPECTEDREPLICAS`). Every
duration needs its unit and at least 1 s, because Boot reads a bare number as milliseconds and the service refuses to
start on `lease-ttl: 30` (30 ms). `admission-wait` alone may be shorter, or 0.

## No public model

The list may be empty. That removes the public models of the configuration and only those: a model registered with no
owner ([What a registration says](model.md#what-a-registration-says)) is public too, and every organization still lists
and calls it. An empty list takes the registry on (`carmona.inference.registry.url`, with its `max-context-window`): with
no model and no registry the service does not start. The most one request may be, on every path but the transcription
path, is then the registry's ceiling times 16 bytes, and 16 MiB at least, since a registered model may read pictures
([The size limit](inference-request-limits.md#the-size-limit)). The transcription path takes 26 MiB with the registry on
([The bound for sound](inference-request-limits.md#the-bound-for-sound)).

An installation with no public model therefore does two things: it sets the list empty, and it registers no model without
an owner. Only such an installation serves nothing but what organizations register for themselves
([Registered models](inference-registered-models.md)): `GET /v1/models` answers an organization with no model of its own
with an empty `data`, and a call to an id that is not one of the caller's is the 404 of any unknown model.

To empty the list, set `CARMONA_INFERENCE_MODELS` to an empty value. It is read before the numbered
`CARMONA_INFERENCE_MODELS_0_*` names and before the list of the yaml, so neither has to be taken out. In a Compose file
write `CARMONA_INFERENCE_MODELS: ""`, with the quotes: a name written with no value is taken from the shell, and is unset
when the shell has none. `carmona.inference.control-tokens.models` names models of the list, so it has to be empty too.

## A model's entry: the required keys

The first group is required and has no default, because each value depends on the model and on its hardware.

| Key | Rule | What it is |
|---|---|---|
| `id` | required | What clients send, what billing prices and what goes to the engine as `model`: it equals the engine's served model name. It may contain a slash (`carmona/example`). |
| `created` | required, not in the future | When the model became available, an ISO instant; `GET /v1/models` shows it as Unix seconds. |
| `url` or `replicas` | one of the two | The engine's address, or a list of engine replicas, each with its own `slots`, `queue` and `kv-tokens` if it differs, and, for an engine behind a rented machine, its own `pin`. |
| `api-key` | needed in practice | The key the engine was started with (`--api-key`). The service does not check it at start. |
| `context-window` | required, at least 1 (an image model: none) | Tokens per request. The engine's `--max-model-len` must be at least this: the contract check warns when it is below. When the default cap (see `max-output`) equals this value, no `max_tokens` is sent for a request that names none, so the engine's `--max-model-len` must be exactly this value: a larger one lets the engine answer with more than `max-output`, which admission did not set aside. |
| `max-output` | a chat model: required, 1 to the window (any other `task`: none) | The cap on `max_tokens`. It is also the default cap, the most a request that names none is given (at most 8,192 for an organization's own deployment, an id that starts with `org-`): a long prompt gets less, and when the default cap equals the window such a request sends no `max_tokens` and the engine uses the room that is left, as an organization's own deployment does near the end of its window (a named number of at most 256, an eighth of a window under 2,048, is always sent; [the allowlist](inference.md#the-allowlist)). Your choice, not a measurement; a deployment the platform launches registers its context window. |
| `slots` | required, at least 1 | Requests the engine runs at once, per replica: on the model, or on every replica. |
| `queue` | required, 0 or more | Places that may wait at the engine, per replica: on the model, or on every replica. 0 is legal: a request then needs a free slot. |
| `kv-tokens` | optional | The engine's KV cache in tokens, for an engine that exposes none. The engine's own reading, taken at start, wins. |
| `pin` | optional, replica only | The sha256 of the engine certificate, 64 lower-case hex characters. With a pin the service trusts that one certificate for the replica, with no hostname or CA check, and refuses any other. It needs an `https` url (a pin next to `http` stops the start) and is never written to a log or an error. Without a pin, the system trust store decides. |

## A model's entry: the optional keys

Everything else is optional and falls back to the global key of the same name, so a model that sets none of it
behaves exactly as before these keys existed:

| Key | What it sets for this model alone |
|---|---|
| `reasoning.efforts`, `.default`, `.template-kwarg` | The levels a client may ask for, the level sent when it names none, and the chat-template keyword that carries the level ([Reasoning level](inference.md#reasoning-level)). |
| `task` | `chat` (the meaning of an absent one), `image`, `embedding`, `rerank` or `transcription`. An image model takes no `context-window` and no `max-output`; an `embedding`, `rerank` or `transcription` model needs a `context-window` and takes no `max-output`. A chat request to any model but a chat one is 400 `model_not_chat`; [a picture request](inference.md#a-picture-request) to any model but an image one is 400 `model_not_image` |
| `reads-images` | `true` when the engine was started to read pictures: a chat request may then [send them](../api/reference.md#pictures). Unset, the model takes text only |
| `no-cut` | `true` for a rerank model that takes no `truncate_prompt_tokens`: its engine writes instructions around each pair before it cuts. Unset, a request may ask to cut |
| `reasoning.enable-thinking` | `true` when the model has a thinking switch, so a client may turn thinking off with `reasoning_effort` `none` or `chat_template_kwargs.enable_thinking` `false`. It needs no `efforts`; unset, that request is a 400 ([Reasoning level](inference.md#reasoning-level)). |
| `tiers.<tier>` | The limits of one tier (requests per minute, input and output tokens per minute, `max-in-flight`), replacing the global ones for that tier on this model. An entry is a whole set, so it states all four keys; a tier left out keeps the global limits, except on an organization's own deployment (an id that starts with `org-`), where a tier left out has no limits at all: no buckets, no `x-ratelimit-*` headers, no cap on the organization's requests in flight, and the whole fleet for live calls ([admission](../requests/admission.md#an-own-deployment-has-no-tier-limits)). The limits that admit a request are the ones that settle it ([admission](../requests/admission.md)). |
| `ttft-timeout`, `idle-timeout`, `response-timeout` | The model's own timeouts, each at least 1s with its unit (a bare `30` is 30 ms). `response-timeout` is at most the global one, from which the shutdown phase, the container's grace period and the gateway's route wait are sized. |
| `prefill.ms-per-token`, `prefill.ceiling` | The model's own prefill allowance: the first-event wait grows from `ttft-timeout` by `ms-per-token` for each estimated input token (the body's bytes ÷ 4; for a request with pictures, the bytes without their base64 ÷ 4, plus the [pictures' tokens](../api/reference.md#pictures)), up to `ceiling`. A rate of 0 turns the allowance off for this model. The ceiling is 1s to 600s and at least the model's `ttft-timeout` once the rate is above 0, or the service does not start, naming the model. |
| `carmona.inference.control-tokens.models[].roles` | The message roles the model accepts, replacing the global list for it alone, next to that list's per-model patterns. Another model still refuses `developer`. |

## Service-wide settings

The service-wide keys (timeouts, leases, request bodies, tiers, guards, drain, shutdown) are in one table, on the operator's page: [Configuration of inference-service](../operations/configuration-inference.md). It is the only table of them, so a default is changed in one place.

**Back to:** [Inference](inference.md).
