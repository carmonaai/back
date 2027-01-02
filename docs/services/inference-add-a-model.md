# Add a model

How to serve one more model from inference-service: write its entry, start its engine with the flags the service
relies on, and measure the numbers that cannot be guessed. This is a how-to for an operator. The meaning of every
key is in the [configuration reference](inference-configuration.md). A model registered in model-service while the service runs is not added this way (the registration is in [Model](model.md)); what
inference-service reads from that list is in [Registered models](inference-registered-models.md). An installation that offers no public model writes no entry at all
([No public model](inference-configuration.md#no-public-model)).

A model is an entry of `carmona.inference.models` ([why settings are enough](../decisions/0003-any-model-by-settings.md)): settings alone, no code, and nothing in the backend is named
after or sized for one model. The backend reads no architecture, no weights and no `config.json`; it holds numbers
and names. Which models an engine can load is the engine's question (the engine is vLLM, [ADR 0002](../decisions/0002-gpu-engines-only-simulator-for-dev-and-ci.md)), and the
backend adds no limit of its own to it. The Kimi K3.1-Pro entry, `carmona/kimi-k3.1-pro`, is the first worked
example (entry 4 of `docker/models.example.yaml`), not a special case. Every key is described in the [configuration reference](inference-configuration.md);
this is what to do with them together.

## 1. Write the entry

A model is an entry of `carmona.inference.models`. This is the smallest entry the service starts with, with the
safe settings for a model nobody has measured:

```yaml
carmona:
  inference:
    models:
      - id: example-org/example-model      # equals the engine's --served-model-name
        created: 2026-11-01T00:00:00Z      # an ISO instant, not in the future
        url: http://engine:8000            # or replicas: [...], see below
        api-key: ${ENGINE_API_KEY}         # the key the engine was started with
        context-window: 4096               # at least 1; the engine's --max-model-len must be at least this, and exactly this when max-output equals it
        max-output: 1024                   # 1 to the window; equal to the window sends no max_tokens (see context-window)
        slots: 1                           # requests the engine runs at once, per replica
        queue: 0                           # places that may wait at the engine, per replica
```

`max-output` is the longest answer a request may name. A model of the configuration also gives that number to a request that names none; an
organization's own deployment gives such a request at most 8,192, except near the end of its window ([the allowlist](inference.md#the-allowlist)).

When `max-output` of a model of the configuration equals `context-window`, a request that names no `max_tokens` is sent without one and the engine uses the room that is left. Start that engine with `--max-model-len` exactly equal to `context-window`: a larger value lets it answer with more than `max-output`, which admission did not set aside.

`id`, `created`, one of `url` or `replicas`, `context-window`, `max-output`, `slots` and `queue` are required (an image
model, `task: image`, takes no `context-window` and no `max-output`; a `task: embedding`, `task: rerank` or
`task: transcription` model takes no `max-output`). A model that leaves one out does not start: the service stops, and the message names the model and the rule, never an
address. Everything else is optional and falls back to the global key of the same name.

### Several engine replicas

Give the model a list instead of one `url`. A bare string takes the model's `slots` and `queue`; a map has its own,
for example on a bigger GPU:

```yaml
        replicas:
          - http://engine-0:8000
          - { url: http://engine-1:8000, slots: 8, queue: 4, kv-tokens: 8000 }
```

A registered model has at most 16 replicas (a model of the configuration has no cap in code). A request takes a slot on one of them, the better of two random replicas by the
used fraction of its KV token budget, and a replica that the health gate or an operator has taken out is skipped
([Which replicas may take work](../inference/replicas.md)). The list is read at start: adding a replica is
a restart, or a registration for a registered model.

Two things join the entry to the rest of the service. The slots plus the queue of each replica must be at most
`max-connections` (64): the engine pool is per engine address, so a replica that admission lets hold more requests
than the pool has connections would be answered 503 for requests admission let in, and the service does not start.
And the levels of a reasoning model are words, which YAML can read as something else: write a level such as `"off"`,
`"on"`, `"yes"` or `"no"` in quotes, because unquoted they bind as booleans.

## 2. Put the entry where the service reads it

**Where the entry lives.** In compose, in a file: copy `docker/models.example.yaml` to `docker/models.yaml` (git
ignores it), keep the entries you serve, set what their comments ask for, and start the stack with
`docker compose -f compose.yaml -f compose.minio.yaml -f compose.models.yaml up -d --build --wait`. The overlay
mounts the file read-only into inference-service as an additional configuration location, takes the model keys of the
environment away and starts no simulator. Engine keys stay in `docker/.env`, which the file reads as `${NAME}`
placeholders. The environment form still works (`CARMONA_INFERENCE_MODELS_<n>_ID`, `_URL`, `_SLOTS` and so on, a list as
one comma-separated value), but an environment that defines any element of the list replaces the whole YAML list, so
every model must be restated; the file is the way to serve more than one. The configured list is read once, at start. Adding,
changing or removing a configured model is an edit of the file and a restart of inference-service
(`up -d --force-recreate inference` with the same `-f` flags): only that container is recreated, and it lets the streams
it holds finish, because its `stop_grace_period` is 720 s. A model that is added while the service runs is registered,
not configured ([Registered models](inference-registered-models.md)).

## 3. Start the engine with the flags the service relies on

The backend's contract with a vLLM engine is a launch recipe as much as a set of keys. Each line below was read in
vLLM's documents on 2026-11-12 (the OpenAI-compatible server and serving pages, and the source of its chat serving).
Nothing stops at start when one is left out: the service starts, and the failure shows later, as a 404 from the
engine, as an error on every chat request, as refusals of every tier but enterprise, or as an input bill without the
cached discount. The shipped GPU stack, `docker/compose.gpu.yaml`, passes the first, second and third flag.

| Start the engine with | Because |
|---|---|
| `--served-model-name` equal to the entry's `id` | The service sends the id to the engine as `model`. With another name every request is a 404 from the engine, while the contract check only warns. |
| `--scheduling-policy priority` | The service sends `priority` 0, 10, 20 or 30 by tier. vLLM raises an error for a priority other than 0 when the model is not served with priority scheduling, so without it only enterprise requests pass. A test with an enterprise key proves nothing about the other tiers. |
| `--enable-prompt-tokens-details` | Without it the usage chunks carry no cached token count, which reads as 0: all input is billed at the full input price and none at the cached price. |
| a chat template | Without one the engine cannot process chat and every chat request errors. A model whose repository ships none needs `--chat-template`. |
| `--reasoning-parser`, for a model that thinks | With a parser the engine puts the thinking in the message's `reasoning` field and only the answer in `content`, and it reports `completion_tokens_details.reasoning_tokens` (0 when the model did not think). Without one the thinking stays in `content` as a `<think>` block, there is no `reasoning` field and `reasoningTokens` stays null. The parser must match the model: it starts reading in thinking mode, so a model that never writes a think block gets its whole answer in `reasoning` and a null `content`. A launch through the service sets it by the chat template, see [what a launch runs](catalog.md#what-a-launch-runs). |

The engine's `--max-num-seqs` is the entry's `slots`, and its `--max-num-queued-reqs` is the slots plus the queue (it
counts running and waiting requests), as `docker/compose.gpu.yaml` starts vLLM: 4 and 6 for `slots: 4` and
`queue: 2`. The same file sets `--shutdown-timeout 600` and a `stop_grace_period` of 660 s so that a restart waits for
the streams the engine holds. `contract.fail-fast` stays false for a model nobody has measured: it ends the whole
JVM, for every model, when one engine is still loading after the startup grace.

## 4. Measure what must be measured

**What must be measured before a model serves customers.** Nothing in the backend refuses an unmeasured model, and
nothing here is invented for one. A value that only a run on the model's own hardware gives is left to that run:

- `slots` and `queue` are the saturation concurrency C and the queue q from the bench (see
  [capacity](../inference/capacity.md)), the numbers the engine is started with too. For a test, the safe settings are
  `slots: 1` and `queue: 0`, no `kv-tokens`, no reasoning levels and none of the optional keys; the cost is that a
  second request at the same moment is refused with a 429 `model_busy`.
- `ttft-timeout` and `prefill.ms-per-token` come from the cold curve: the time to the first event of cold prompts of two
  or three sizes. Without them every prompt gets the global 30 s, and a long cold prompt on a large model can be cut
  with a 503 `engine_timeout` and its work thrown away. A placeholder in the models file whose variable is set but
  blank reaches the container empty: the required numbers (`slots`, `queue`, `max-output`) are still refused then, but
  these two are optional and bind as null, so they fall back to the global 30 s and to no allowance, and the service
  starts. Give them a value; do not leave them blank.
- `reasoning.default` is left unset until a run shows which level suits the model.
- `tiers` are sized from C and q. The global ones are prototype values: the trial tier's input bucket is 20,000
  tokens a minute, so one prompt of 1,048,576 tokens takes about 52 minutes of it (1,048,576 ÷ 20,000), and a bucket
  that may go negative then keeps that organization waiting for the refill. Admission does not refuse a request for its size: it asks that each bucket holds at
  least 1, charges the whole input estimate, and corrects it to the engine's own prompt count when the request ends ([admission](../requests/admission.md)). So
  the first request near the window passes for every tier: in a run against the simulator a body of 5 MiB (1,310,720 estimated tokens) was admitted for a
  trial organization, and its `x-ratelimit-remaining-tokens` read 0 of 20,000, a header that never shows below 0.
- A price row in billing, in the future (the price trigger refuses past dates). Without one the usage is metered, billing
  sets the charge aside, and the first price that appears bills the back log at that price, so the usage of a test can be
  billed after the fact: give a test model an id of its own. A model registered for an organization needs no row: its id
  starts with `org-` and it is priced zero by rule ([Money](../data/money.md)).
- Prometheus finds its engine jobs by DNS name, so a remote engine is not scraped there; the service's own
  `carmona_engine_*` gauges still show it.

## 5. Roll in the right order

**The roll order is usage-service before inference-service.** The usage event fields added since the first
version need the columns that usage-service's migrations add (`V2026.11.12.001__reasoning_and_first_output.sql` for the
reasoning and first-output fields, `V2026.11.15.001__request_record.sql` for the request record), and the refusal
records that inference-service posts to `/usage/refusals` need the table of `V2026.11.17.001__refused_request.sql`. A
usage-service that is still the old one ignores fields it does not know, so nothing breaks the other way round, but the
new fields of every event that arrives before it is rolled are lost, and so are the refusal records. A new usage-service takes events without the new fields
and stores them as null. gateway-service has no order to keep: its caps are settings with defaults.

## Testing a large window against the simulator

**Keeping the simulator with a large window.** The engine of the default stack is a simulator (`llm-d-inference-sim`, [ADR 0002](../decisions/0002-gpu-engines-only-simulator-for-dev-and-ci.md)), and it takes request bodies
of up to 4 MB unless told otherwise: `--max-request-body-size-mb`, its own default, in MB of 1,048,576 bytes, which it accepts from 1 to 512 and refuses to
start outside. The service takes `context-window` × 16 bytes of body for a text model (16 MiB at least for one that reads pictures), so any window over 262,144 tokens (262,144 × 16 = 4,194,304), and any model that reads pictures, lets through a body that the
simulator closes the connection on before it answers; the service retries once, and the caller gets 503 `engine_unavailable`. A run against the simulator saw this with a body of 5 MiB on an
entry of 1,048,576 tokens, whether or not the simulator's own window and KV cache were raised to the entry's, and saw the same body answered 200 in 2.07 s with
the cap at 64. `docker/compose.yaml` therefore takes the cap from a variable: set `ENGINE_MAX_REQUEST_BODY_MB`, in `docker/.env` or in the shell, to at least the
largest body you will send (16 for a window of 1,048,576 tokens) and recreate the engine. Unset, it is the simulator's own 4 and the stack does not change. The
variable is in the engine's command in `compose.yaml` and not in the models overlay, which starts no engine and whose override of `command` would replace the
whole list and so restate every flag of the simulator; it works under the overlay all the same, whose `--profile simulator-off` brings the simulator back.
`compose.fleet.yaml` restates the other flags and not this one, and its simulators keep the 4.

The simulator is no model of a real engine's limits, and that run used no other engine. It answers with its prompt (echo mode), so a body within about 230
bytes of the bound gets an answer longer than the service reads from an engine (5,243,110 bytes came back for 5,242,880 sent), which is a 502 `engine_error`: a
body of exactly the bound got one, the cause was not shown, and this is the likely one. In that mode it also refuses a prompt of more than half its
`--max-model-len` in its own tokens (about one per word), and one longer than `max_tokens`, with a 400. To test the plumbing of a large body, send one unbroken run
of a single character, as that run did, and not prose.

**Back to:** [Inference](inference.md).
