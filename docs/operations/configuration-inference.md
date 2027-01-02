# Configuration of inference-service

This page is part of the [configuration reference](configuration.md); that page explains how a value is chosen and lists the shared settings. The yaml here has the most settings. Read [Inference service](../services/inference.md) for the meaning of the model list and [Admission](../requests/admission.md) for how the limits act. `InferenceProperties` has no code default for the first table: the yaml value is the only default. The service does not start when `ttft-timeout`, `idle-timeout`, `response-timeout`, `usage-claim-after`, `reconcile-every`, `scrape-every` or `lease-ttl` is missing or under one second (these seven are the required keys: write the unit, `30s` and not `30`). `admission-wait` is not checked at all: 0 means refuse at once, and a missing one is not caught at start, when `expected-replicas` is under 1, or when the model list is empty and the model registry is off.

### Limits, timeouts and leases

| Property | Env | Default | What it does |
|---|---|---|---|
| `ttft-timeout` | | `30s` | Longest wait for the first event from the engine. |
| `idle-timeout` | | `30s` | Longest pause between events of a stream, or between pieces of an [answer of vectors](../services/inference.md#a-request-for-vectors), while the next one is asked for, and longest a caller may take nothing while part of an answer waits to be written to it, before its connection is closed: a stream or an answer of vectors then ends `cancelled`, or `ok` where the service had read the engine's answer to its end, and a non-streamed chat, rerank, transcription or picture answer, which the engine had finished, stays `ok`. An answer that fits in the buffers on the way makes no write wait: it ends `ok` and nothing is closed. |
| `response-timeout` | | `600s` | Longest wait for a non-streamed answer. For an answer of vectors it is the longest wait for its first byte, and then the write deadline, counted from that byte: a connection still being written to by then is closed. Below the gateway's 660 s route timeout. |
| `admission-wait` | | `1500ms` | How long a paying tier at its in-flight cap waits for a slot before a 429. Trial, flex and batch requests are refused at once. May be 0. |
| `max-connections` | | `64` | The engine connection pool. A full pool answers 503 after waiting about a second. The slots plus the queue of each replica must not exceed it. |
| `lease-ttl` | | `30s` | A slot lease in Valkey expires this long after its last renewal. The holder renews every third of it, so a holder that dies frees its slots within one ttl. |
| `expected-replicas` | `CARMONA_INFERENCE_EXPECTEDREPLICAS` | `1` | How many inference replicas run. With Valkey down, each admits the slots divided by this. Compose sets it from `INFERENCE_REPLICAS`. |
| `scrape-every` | | `5s` | How often the engine replicas' `/metrics` are read, and the most one read of one replica may take: a page not read in full by then counts as unanswered. The reconcile rides on this scrape. |
| `reconcile-every` | `CARMONA_INFERENCE_RECONCILEEVERY` | `1h` | How often engine token counters are compared with the usage stored. Compose sets it from `RECONCILE_EVERY`. |
| `usage-url` | | `http://usage:8080` | Where usage events go. |
| `usage-claim-after` | `CARMONA_INFERENCE_USAGECLAIMAFTER` | `60s` | A usage event not confirmed by then is sent again, so a dead instance's events are not lost. Compose sets `10s`. |
| `tiers.trial` | | 20 requests, 20,000 input tokens, 10,000 output tokens per minute, 2 in flight | Limits per organization and model. |
| `tiers.standard` | | 300 requests, 200,000 input, 50,000 output per minute, 4 in flight | Same. |
| `tiers.enterprise` | | 3000 requests, 2,000,000 input, 500,000 output per minute, 16 in flight | Same. All three tiers must exist, and `max-in-flight` must be at least 1. |

Every property above is under `carmona.inference.`. The yaml calls the tier values prototype values, not commercial ones.

### Request bodies

Under `carmona.inference.body.` The environment names are `CARMONA_INFERENCE_BODY_BUDGET`, `..._OFFLOADABOVE` and `..._DRAINUPTO`.

| Property | Default | What it does |
|---|---|---|
| `budget` | unset: a tenth of the JVM's maximum heap, and 26 MiB at least where sound can be sent | The bytes of request bodies held at once. One organization holds at most half of it, and never less than one largest request. A request over either is a 503 `server_busy`; so is a body of more than 100,000 JSON values, names and brackets that arrives while another such request is held, one at a time whatever the budget ([the size limit](../services/inference-request-limits.md#the-size-limit)). The service does not start under the largest body it reads (below): with the registry on that is 26 MiB at least, even when no model reads pictures or transcribes. With no budget set and a heap of 1 GB, one organization has room for one or two of the largest sound uploads at a time; the next is a 503 `server_busy`. |
| `offload-above` | `256KB` | A longer body is parsed on a worker, not on the event loop. `0` offloads every body. |
| `drain-up-to` | `64MB` | A request that declares a body longer than the models' bound (the paragraph below the table), on the transcription path longer than [the bound for sound](../services/inference-request-limits.md#the-bound-for-sound) instead, is read to its end and thrown away, then refused with a 413 `request_too_large`. A declared length over this is answered at once and the connection is closed. `0` turns the drain off. |

The most a body may be is not a setting. It is the larger of two numbers, times 16 bytes: the biggest `context-window` of the model list, and `registry.max-context-window` when `registry.url` is set (with no model in the list, the second alone). It is never under 256 KiB, and never under 16 MiB where a request may bring [pictures](../api/reference.md#pictures): a configured model has `reads-images`, or the registry is on (then even when no model reads pictures). The compose stack sets the registry, so there it is 16 MiB while the registry ceiling is under 1,048,576 tokens (131,072 by default). Size `budget` and the engine's `ENGINE_MAX_REQUEST_BODY_MB` from this number, not from the model window alone. The transcription path, `POST /v1/audio/transcriptions`, has a bound of its own: 26 MiB where a configured model has `task: transcription` or the registry is on, and the bound above elsewhere ([the bound for sound](../services/inference-request-limits.md#the-bound-for-sound)). `budget` has to hold that too.

### The model entry

`carmona.inference.models` is a list, and may be [empty](../services/inference-configuration.md#no-public-model) while the registry is on. The shipped yaml has one placeholder model. Compose replaces it through `CARMONA_INFERENCE_MODELS_0_*`. Each field below sits under `models[n].`.

| Property | Default | What it does |
|---|---|---|
| `id` | none | The name clients send and billing prices. It must not start with `org-`: that is the namespace of registered models. |
| `created` | none | When the model became available, shown by `GET /v1/models/{id}` as Unix seconds. Required, not in the future. |
| `url` or `replicas` | none | One engine address, or a list of replicas that supersedes it. A model needs one or the other. A replica may set its own `slots`, `queue`, `kv-tokens` and `pin`. |
| `api-key` | none | The engine's key, for every replica. A secret, set in the environment. |
| `task` | `chat` | `chat`, `image` (a model that creates images), `embedding`, `rerank` or `transcription` (speech to text). Only a `chat` model answers chat requests. |
| `context-window` | none | Tokens per request, at least 1. Required for every `task` but `image`, which takes none. A `transcription` model has one too, which `GET /v1/models` does not show. |
| `max-output` | none | The cap on `max_tokens`, from 1 to the window. Required for a chat model; no other `task` takes one. |
| `slots` | none | Requests one replica runs at once, at least 1. Required, on the model or on each replica. |
| `queue` | none | Places that may wait at one replica. `0` is allowed. Required. |
| `kv-tokens` | none | The replica's KV cache in tokens. The engine's own `vllm:cache_config_info` wins when it exposes one (a basalt engine: its `basalt_kv_cache_capacity_tokens` gauge). A llama.cpp engine has no such gauge and its `/metrics` is not read for the budget. The deployment service registers none for it: every slot owns its window and a waiting request holds none, so `slots` and `queue` are the limit. |
| `pin` | none | Replica only. The sha256 of the replica engine's certificate, 64 lower-case hex characters, for an `https` url only (next to `http` the service does not start). The replica then trusts that one certificate, with no hostname or CA check, and refuses any other. Never written to a log or an error. |
| `reasoning.efforts`, `.default`, `.template-kwarg` | none | The levels a client may ask for with `reasoning_effort`. |
| `reads-images` | unset (false) | `true` when the model's engine was started to read pictures: a chat request may then [send them](../api/reference.md#pictures). |
| `no-cut` | unset (false) | `true` for a rerank model that takes no `truncate_prompt_tokens`. |
| `reasoning.enable-thinking` | unset (false) | `true` when the model has a thinking switch: a client may then turn thinking off. Needs no `efforts`. |
| `tiers` | none | This model's own limits per tier, replacing the global ones for this model. An entry states all four limits. |
| `ttft-timeout`, `idle-timeout`, `response-timeout` | the global ones | The model's own timeouts. `response-timeout` may not exceed the global one. |
| `prefill.ms-per-token`, `prefill.ceiling` | the global ones | The model's own prefill allowance. |

### Guards and engine checks

Under `carmona.inference.`. Each block is written out in the yaml as comments, with the code default.

| Property | Default | What it does |
|---|---|---|
| `pictures.places` | `4` | Picture requests one instance works on at once, at least 1. One organization holds at most one. The environment name is `CARMONA_INFERENCE_PICTURES_PLACES`. |
| `pictures.write-deadline` | `120s` | A picture answer still being written after this long is cut. At least `1s`. `CARMONA_INFERENCE_PICTURES_WRITEDEADLINE`. |
| `contract.enabled` | `true` | The engine contract check: a gauge and a log line, never a refusal. |
| `contract.startup-grace`, `contract.recheck-every` | `120s`, `10m` | How long an engine that does not answer is asked again before one warning; the pause between two full readings. |
| `contract.fail-fast` | `false` | `true` exits the service when the first complete reading fails a check. |
| `contract.capacity-ratio` | `0.8` | The share of the KV cache one full-window request may take before the check warns. |
| `contract.required-families` | the eight vLLM families | The metric families every replica of a vLLM model must expose. Compose sets four for the simulator (`CARMONA_INFERENCE_CONTRACT_REQUIREDFAMILIES`). A basalt model is asked for its own six (requests running and waiting, prompt and generation tokens, prefix cache query and hit tokens) and a llama.cpp model for its own four (requests processing and deferred, prompt and predicted tokens), and the list does not apply to them; the checks that read vLLM's cache config (`kv_tokens`, `capacity`, `prefix_caching`) are not made for it. Every read of an engine's `/metrics` asks for `text/plain`. |
| `control-tokens.enabled` | `true` | The guard against client text that looks like the chat template's role markers and, for a model that reads pictures, the mark of a picture in its prompt. |
| `control-tokens.hard-mode`, `.soft-mode` | `neutralize` | `neutralize` sends a copy upstream with a zero-width space inserted. `reject` answers 400 `control_token_in_content`. A control string under `response_format` is that 400 in both modes. |
| `control-tokens.roles` | `system, user, assistant, tool` | The roles a message may have. Any other is a 400 `invalid_role`. A model may list its own. |
| `health.enabled` | `false` | The replica health gate. Off, every replica is eligible. The fleet compose file turns it on (`CARMONA_INFERENCE_HEALTH_ENABLED`). |
| `health.dead-after` | `3` | Consecutive unanswered scrapes before a replica is out. |
| `health.connect-failures`, `health.window`, `health.recover-after` | `3`, `10s`, `2` | Refused connects within the window also take a replica out. `recover-after` answered scrapes bring it back. |
| `prefill.ms-per-token` | `0` | Milliseconds of prefill per estimated input token. `0` gives every prompt the plain `ttft-timeout`. |
| `prefill.ceiling` | `55s` | The longest first-token wait any prompt is given. From 1 s to 600 s. |

### Registered models, drain and shutdown

| Property | Env | Default | What it does |
|---|---|---|---|
| `registry.url` | `CARMONA_INFERENCE_REGISTRY_URL` | unset: the registry is off | model-service's address. An http or https URL with a host and no user name. |
| `registry.max-context-window` | `CARMONA_INFERENCE_REGISTRY_MAXCONTEXTWINDOW` | none | Required when `url` is set. The largest window a registered model may have. Read at start, so a higher value takes a restart. Must agree with model-service. |
| `registry.refresh-every`, `registry.max-models` | | `5s`, `32` | How often the list is read; the most registered models at once. |
| `drain.default-grace` | | `60s` | How long a draining replica keeps running requests before it is shown overdue. From 1 s to 24 h. |
| `drain.max-off-retry-after` | | `3600s` | The longest retry time told to a client when every replica is out. |
| `shutdown.settle` | | `30s` in the yaml; `1s` in code | The longest wait after the listener closes for usage and leases to be written. `0` turns it off; at most 30 s. |
| `refusal-records.per-minute` | | `60` | The most refusal records one deployment leaves in a clock minute. usage-service holds the same number. |
| `spring.lifecycle.timeout-per-shutdown-phase` | | `660s` | As in the gateway. Compose gives the container 720 s. |

The registry, drain and shutdown properties are under `carmona.inference.`. Drain is used by `POST /actuator/drain` on the management port, which writes: keep port 8081 unpublished.

The `gpu` profile (`application-gpu.yaml`) replaces the model list with one real vLLM model. No compose file in the repository sets `SPRING_PROFILES_ACTIVE=gpu`: `compose.gpu.yaml` changes the model through environment variables instead.
