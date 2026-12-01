# Inference configuration reference

Every key of a model's entry and every service-wide setting of inference-service, with its rule and its default as
`application.yaml` and the properties records have them. This is a reference page. The steps to add a model are in
[Add a model](inference-add-a-model.md).

Every key is described where it lives, in
[application.yaml](https://github.com/carmonaai/back/blob/main/api/inference-service/src/main/resources/application.yaml).
The operator's table, with the environment names the compose stack sets, is in the
[configuration reference](../operations/configuration-inference.md).
An environment sets a key without a file as `CARMONA_INFERENCE_<BLOCK>_<KEY>`, with no hyphens, and a list as one
comma-separated value (for example `CARMONA_INFERENCE_MODELS_0_ID` and `CARMONA_INFERENCE_EXPECTEDREPLICAS`). Every
duration needs its unit and at least 1 s, because Boot reads a bare number as milliseconds and the service refuses to
start on `lease-ttl: 30` (30 ms). `admission-wait` alone may be shorter, or 0.

## A model's entry: the required keys

The first group is required and has no default, because each value depends on the model and on its hardware.

| Key | Rule | What it is |
|---|---|---|
| `id` | required | What clients send, what billing prices and what goes to the engine as `model`: it equals the engine's served model name. It may contain a slash (`carmona/example`). |
| `created` | required, not in the future | When the model became available, an ISO instant; `GET /v1/models` shows it as Unix seconds. |
| `url` or `replicas` | one of the two | The engine's address, or a list of engine replicas, each with its own `slots`, `queue` and `kv-tokens` if it differs. |
| `api-key` | needed in practice | The key the engine was started with (`--api-key`). The service does not check it at start. |
| `context-window` | required, at least 1 | Tokens per request. The engine's `--max-model-len` must be at least this: the contract check warns when it is below. |
| `max-output` | required, 1 to the window | The cap on `max_tokens`, and what a request that names none is given. Your choice, not a measurement. |
| `slots` | required, at least 1 | Requests the engine runs at once, per replica: on the model, or on every replica. |
| `queue` | required, 0 or more | Places that may wait at the engine, per replica: on the model, or on every replica. 0 is legal: a request then needs a free slot. |
| `kv-tokens` | optional | The engine's KV cache in tokens, for an engine that exposes none. The engine's own reading, taken at start, wins. |

## A model's entry: the optional keys

Everything else is optional and falls back to the global key of the same name, so a model that sets none of it
behaves exactly as before these keys existed:

| Key | What it sets for this model alone |
|---|---|
| `reasoning.efforts`, `.default`, `.template-kwarg` | The levels a client may ask for, the level sent when it names none, and the chat-template keyword that carries the level ([Reasoning level](inference.md#reasoning-level)). |
| `tiers.<tier>` | The limits of one tier (requests per minute, input and output tokens per minute, `max-in-flight`), replacing the global ones for that tier on this model. An entry is a whole set, so it states all four keys; a tier left out keeps the global limits. The limits that admit a request are the ones that settle it ([admission](../requests/admission.md)). |
| `ttft-timeout`, `idle-timeout`, `response-timeout` | The model's own timeouts, each at least 1s with its unit (a bare `30` is 30 ms). `response-timeout` is at most the global one, from which the shutdown phase, the container's grace period and the gateway's route wait are sized. |
| `prefill.ms-per-token`, `prefill.ceiling` | The model's own prefill allowance: the first-event wait grows from `ttft-timeout` by `ms-per-token` for each estimated input token (the body's bytes ÷ 4), up to `ceiling`. A rate of 0 turns the allowance off for this model. The ceiling is 1s to 600s and at least the model's `ttft-timeout` once the rate is above 0, or the service does not start, naming the model. |
| `carmona.inference.control-tokens.models[].roles` | The message roles the model accepts, replacing the global list for it alone, next to that list's per-model patterns. Another model still refuses `developer`. |

## Service-wide settings

All under `carmona.inference` unless the key says otherwise. A key written as a comment in `application.yaml` has the
default in code, so leaving it out changes nothing.

| Key | Default | What it is |
|---|---|---|
| `ttft-timeout` | 30s | the wait for the first event from the engine |
| `idle-timeout` | 30s | the longest silence between two events |
| `response-timeout` | 600s | a non-streamed answer; under the gateway's 660 s route timeout |
| `admission-wait` | 1500ms | how long a paying tier at a cap waits for a slot ([admission](../requests/admission.md)) |
| `max-connections` | 64 | the engine pool, per engine address; a full pool answers 503 after waiting one second for a connection (`Engine.java`, `pendingAcquireTimeout`) |
| `lease-ttl` | 30s | a slot lease expires this long after its last renewal; the holder renews every third of it |
| `expected-replicas` | 1 | inference-service replicas that run; with Valkey down each admits its slots divided by this (compose feeds it from `INFERENCE_REPLICAS`) |
| `scrape-every` | 5s | how often the engine replicas' `/metrics` are read; the reconcile rides on the same scrape |
| `reconcile-every` | 1h | engine token counters against stored usage |
| `usage-url` | `http://usage:8080` | where the usage event relay delivers |
| `usage-claim-after` | 60s | an unconfirmed usage event is sent again after this |
| `shutdown.settle` | 30s (1s in code) | the longest wait after the web server stopped for the tails of requests in flight; 0 turns it off |
| `drain.default-grace` | 60s | how long a draining replica keeps its running requests before it is shown as overdue |
| `drain.max-off-retry-after` | 3600s | the longest retry a client is told when every replica is out |
| `refusal-records.per-minute` | 60 | records one deployment leaves in a clock minute, per replica |
| `body.budget` | a tenth of the max heap | bytes of request bodies held at once ([Request size](inference-request-limits.md)) |
| `body.offload-above` | 256KB | a longer body is parsed on a worker of the service's own |
| `body.drain-up-to` | 64MB | the most of a refused body that is read and thrown away |
| `tiers.<tier>` | see below | per-minute budgets and `max-in-flight` for `trial`, `standard`, `enterprise`; all three are required |
| `contract.enabled`, `.startup-grace`, `.recheck-every`, `.fail-fast`, `.capacity-ratio` | true, 120s, 10m, false, 0.8 | the engine contract check: a gauge and a log line, never a refusal |
| `health.enabled`, `.dead-after`, `.connect-failures`, `.window`, `.recover-after` | false, 3, 3, 10s, 2 | the replica health gate; off by default, on in `docker/compose.fleet.yaml` ([Which replicas may take work](../inference/replicas.md)) |
| `prefill.ms-per-token`, `.ceiling` | 0, 55s | the size-aware first-token wait; a rate of 0 keeps `ttft-timeout` for every prompt |
| `control-tokens.enabled`, `.hard-mode`, `.soft-mode`, `.roles` | true, neutralize, neutralize, system, user, assistant, tool | the control-token guard; `reject` refuses with 400 instead of rewriting |
| `registry.url`, `.refresh-every`, `.max-context-window`, `.max-models` | blank, 5s, none, 32 | [registered models](inference-registered-models.md); off while `url` is blank |

The shipped tiers are prototype values, not commercial ones: per organization and model, `trial` 20 requests, 20,000
input tokens and 10,000 output tokens per minute with `max-in-flight` 2; `standard` 300, 200,000 and 50,000 with 4;
`enterprise` 3,000, 2,000,000 and 500,000 with 16. A tier of a model's own entry replaces all four limits for that
model.

Outside `carmona.inference`: `spring.lifecycle.timeout-per-shutdown-phase` is 660s, which sits above the longest
request the service promises to finish, and the container's `stop_grace_period` (720 s in `docker/compose.yaml`) must
exceed it. The Valkey client has a 1 s connect timeout and a 500 ms command timeout, so a Valkey that does not answer
fails the request path open quickly. The management port is 8081 and exposes `health`, `prometheus`, `reconcile` and
`drain`.

**Back to:** [Inference](inference.md).
