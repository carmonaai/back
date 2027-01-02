# Running it locally

[Run it on your machine](../start/run-locally.md) takes you from a clone to a passing smoke test, with the simulated engine. This
page is what comes after it, for a person who already has that stack: the secret files, the GPU overlay, a model list from a file,
registering a model while the stack runs, the daily GPU window, the memory the stack needs, and stopping. What is in each compose
file, the variable names and the ports are in [Scripts, compose files and ports](scripts.md); every setting and its default is in the
[configuration reference](configuration.md); a failure is in [Troubleshooting](troubleshooting.md).

## The secret files

Four files in `docker/secrets/` are made by `bash init-secrets.sh`, which you run once before the first `up`. It never overwrites a
file that exists and makes each on its own, so an older stack gets only the missing ones. The last two are for an
[own machine](own-machine.md).

| File | Holds | Mounted in |
|---|---|---|
| `internal_token` | one line `X-Internal-Token: <64 hex>`, the shared secret of the internal endpoints, so that `curl -H @/run/secrets/internal_token` sends it without the value on a command line | account, auth, organization, billing, model, deployment, inference, batch, usage and tools |
| `model_key` | one line of 64 hex characters, the data key that seals the engine keys of registered models (AES-256-GCM) | model only |
| `engine_key_seed` | one line of 64 hex characters, the seed the key of each launched engine comes from | deployment only, by the overlay |
| `agent_key` | one line of 64 hex characters, the machine agent's bearer key, copied to the machine | deployment only, by the overlay |

Mode 0444 is for this local and CI harness only (the services run as uid 10001); production sets owner 10001 and mode 0400. To rotate `internal_token`, delete the file, run the script and restart the
holders together. `model_key` has no rotation: deleting it makes every stored engine key unreadable, and the models must be
registered again. `bash check-init-secrets.sh` runs the script in a scratch folder and fails if a file is not made on its own.

## The GPU overlay

The card's driver has to run the engine image: see [the driver the engine needs](own-machine.md#the-driver-the-engine-needs).

```bash
cd docker
docker compose -f compose.yaml -f compose.minio.yaml -f compose.gpu.yaml up -d --build --wait
ENGINE=vllm bash smoke.sh
```

The MinIO overlay stays in the command because `smoke.sh` always uses it for its batch section, and with `ENGINE=vllm` it adds
`compose.gpu.yaml` to every compose call itself. `VLLM_API_KEY` must be in `docker/.env`. `compose.gpu.yaml` adds a `vllm` service serving `cyankiwi/Qwen3-4B-Instruct-2507-AWQ-4bit` (Qwen3-4B-Instruct-2507 in 4-bit AWQ,
revision pinned) as `carmona/qwen3-4b`, and points inference-service at it as the only model (the first entry of its model list).
The file sizes the engine for a small card, and the comment block above the command in the file explains most of the flags (the memory fraction, the cache type, the queue cap, the shutdown timeout, the scheduling policy), not each one:
`--max-model-len 4096 --max-num-seqs 4 --max-num-queued-reqs 6 --shutdown-timeout 600 --kv-cache-dtype fp8
--gpu-memory-utilization 0.78 --scheduling-policy priority --enable-prompt-tokens-details --enable-per-request-metrics
--enable-auto-tool-choice --tool-call-parser hermes`. The queue cap is 6: vLLM counts running plus waiting against it, so it
is the 4 slots plus the 2 queue places inference-service admits (a cap of 8 would let 4 requests wait where admission lets 2).
`--shutdown-timeout 600` with `stop_grace_period: 660s` lets vLLM finish the streams it holds on a restart; by default it
aborts them. The platform's own vLLM launches of a chat model also send `--no-enable-extensible-kv-cache`
([the speed settings](own-machine.md#the-speed-settings)); this file does not, so its engine sizes its conversation cache from
the memory free after warmup.

The number of concurrent requests, `C`, comes from `--max-num-seqs`. The engine's port is not published, and `smoke.sh`
asserts that: it curls `localhost:8000` and fails if anything answers.

## The model list from a file

`docker/compose.models.yaml` keeps the model list in a file instead of the environment: any model an engine can serve is added by
settings alone, with no rebuild and no `CARMONA_INFERENCE_MODELS_n_*` variable per model.

```bash
cd docker
cp models.example.yaml models.yaml    # git ignores models.yaml: keep the entries you serve, set what their comments ask for
docker compose -f compose.yaml -f compose.minio.yaml -f compose.models.yaml up -d --build --wait
```

`models.yaml` must exist before the first `up`. The overlay mounts it read-only into inference-service, takes the model keys of
`compose.yaml` out of the environment (an environment beats a file, and replaces a list whole), and starts no simulator: the engine
is whatever the entry's `url` reaches, a remote machine, vLLM on the host or in a container of your own, or the simulator, started
with `--profile simulator-off`. The engines' keys and addresses stay in `docker/.env`; the file reads them as `${NAME}` placeholders,
one line for each name in the overlay. The overlay is not combined with `compose.gpu.yaml` or `compose.fleet.yaml`.

To add, change or remove a model, edit `models.yaml` and recreate only inference-service (`up -d --force-recreate inference` with the
same `-f` flags): it lets the streams it holds finish, its `stop_grace_period` being 720 s. The file is read once, at start, and a
mistake in it stops the service, naming the model and the rule. [Adding a model](../services/inference-add-a-model.md) says what each
key means and what to measure first, and [the inference settings](configuration-inference.md) list the defaults. Prometheus finds its engine jobs by DNS name, so a remote engine is not scraped there; the
service's own `carmona_engine_*` gauges still show it. The simulator takes request bodies of up to 4 MB, while the service takes the
window x 16 bytes of a text model, and 16 MiB at least of one that reads pictures: for a simulator entry with a window above 262,144
tokens, or one that reads pictures, set `ENGINE_MAX_REQUEST_BODY_MB` to the largest body in MB (16 for 1,048,576 tokens) and recreate
the engine.

`smoke.sh` checks the behaviour on the default stack: the listing shows each model's `context_window` and `max_output_tokens`, a chat
request with a `reasoning_effort` that the model does not list is answered 200 (the level is ignored), and every row of the usage
summary carries the key `reasoningTokens`, a number or null.

## Registering a model while the stack runs

The stack starts `model` (model-service) and inference-service reads its list every 5 s, so a model that an operator or a deploy tool
registers is served within a few seconds, with no restart. The calls are internal: they carry the shared secret, so they run from
the `tools` container, which has it, and the port of `model` is not published. (How the list is read and refreshed is on
[Models registered while the service runs](../services/inference-registered-models.md).) To move a model that was registered by hand,
retire it and register it again, with the new address in the body; only a deployment
[changes its model in place](../services/deployment.md#the-change-of-model).

model-service, inference-service, gateway-service and deployment-service are upgraded together, in that order: an older deployment-service cannot read an
entry that carries `switching`, an older model-service refuses the `noCut` of a Qwen3 reranker, and an older inference-service ignores it
and would cut the pair; an older gateway-service does not forward `POST /v1/audio/transcriptions`. The agent of a machine of one's own is [updated](own-machine.md#install-the-agent-on-the-machine) before the backend. model-service
is not rolled back while a change of model runs. Before a rollback of deployment-service, delete the embedding, rerank and speech to text
deployments (an older one takes their stored spec for another kind of model's) and turn [image models by name](../services/catalog.md#image-models-by-name) off,
ending what was launched with it.

```bash
cd docker
reg() { MSYS_NO_PATHCONV=1 docker compose exec -T tools curl -s -H @/run/secrets/internal_token -H 'Content-Type: application/json' "$@"; }
ORG=7d0c4a52-9a3b-4f0e-8c56-1e2d3f4a5b6c   # the organization that owns the model: its id, a UUID in lower case

# 1. Register. 201 and the entry, which never shows the key; the same body again is 200, other content for the same id is 422.
reg -X POST http://model:8080/models -d '{
  "modelId": "org-'"$ORG"'/example",
  "ownerOrganizationId": "'"$ORG"'",
  "apiKey": "an-engine-key-of-16-or-more",
  "spec": { "contextWindow": 4096, "maxOutput": 1024, "replicas": [ { "url": "http://engine-own:8000" } ] }
}'

# 2. Read it by the id in the answer (the entry's UUID, not the model id). It never shows the key.
ID=0b9f6c1e-5a1d-4a57-9d3e-2f6f0c7a9e11   # the "id" field of the answer of step 1
reg http://model:8080/models/$ID

# 3. Retire it. 204, also the second time. Within one read the owner's key gets the 404 of a model that is not there.
reg -X DELETE http://model:8080/models/$ID

# 4. The same body as step 1 registers it again: 201, the same entry, `created` kept.
```

Leave `ownerOrganizationId` out, and the model id as `namespace/name` with a namespace that does not start with `org-`, for a public
model. A replica that names no `slots` or `queue` runs with 1 and 0, the placeholders of an unmeasured model; the answer shows them.
The address is plain `http` at a service name here because compose sets `MODEL_ALLOW_HTTP` and `MODEL_ALLOW_INTERNAL_HOSTS` to true for
this harness: a registered replica is otherwise `https` at a public name or address. The engine must serve a model named exactly like
the `modelId` (`--served-model-name`): the simulator answers 404 to a name it does not serve, which is why `smoke.sh` starts a second
simulator, `engine-own` (profile `own-engine`), with `OWN_ENGINE_MODEL=org-<the organization's id>/smoke-echo` for its section "A model
registered while the stack runs". `REGISTRY_MAX_CONTEXT_WINDOW` (131072 in this harness, in `docker/.env` or the shell) is the largest
window a registration may state, and one variable feeds both services' ceilings; a change takes a restart of `model` and `inference`.
[Model](../services/model.md) says what each field and each refusal means.

## The daily GPU window

An engine can run for a daily window and be destroyed after it. Four steps, in
this order, each with the signal that says it is done. The commands that reach the management port (8081, never
published) run from the `tools` container, which has curl and is on the compose network:
`docker compose exec -T tools curl -s http://inference:8081/actuator/drain`.

**1. Start the engine and wait for the contract.** Start vLLM with the flags of `compose.gpu.yaml`. `carmona_engine_contract_ok` appears once inference-service has asked the engine
(it retries from 1 s to 30 s and says nothing for the first 120 s), and every check of every replica must read 1:
`models`, `models_len`, `metrics`, `kv_tokens`, `capacity`, `prefix_caching` (an `embedding`, `rerank` or `transcription` model has the first three alone). [EngineContractMismatch](alerts.md#enginecontractmismatch) firing, or a
0 you can read with `min by (model, replica, check) (carmona_engine_contract_ok)`, names the check; the WARN in the
inference-service log has the numbers. Fix the engine's flags and wait for the next recheck (10 m), or restart
inference-service to look at once. With the health gate on, [ReplicaUnhealthy](alerts.md#replicaunhealthy) must also be quiet: an engine that is
still loading is out of rotation, and comes back by itself after two answered scrapes. One thing to expect on a real
engine and not yet seen: vLLM may create its token and prefix-cache counters only with the first request,
and then `metrics` reads 0 on a fresh engine until a request exists and the next recheck has run (up to 10 m), which
makes `EngineContractMismatch` fire after 5 m for a reason that is not a deployment error. If `metrics` is the only 0
and the families it names in the WARN are those counters, go on to step 2 and look again after the warm-up.

**2. Warm the shared prefix, once, before opening traffic.** The first request of the day pays the full cold prefill of the
customer's long prefix (about 30 s is the most the default first-token timeout allows). Send one request
with the customer's own shared prefix and `max_tokens: 1`, through the gateway, with **a key of the customer's organization**:
inference-service sets `cache_salt` to the organization id on a vLLM engine, so the prefix cache is per organization, and a warm-up from another
organization warms nothing the customer can hit. It is a real request: it is billed and counted like any other. Until
`prefill.ms-per-token` is set from a cold-prefill curve you measured, the first-token timeout is the plain 30 s (`ttft-timeout`), and a longer
prefill is cut and answers 503 `engine_timeout`: do not retry it, set the allowance first. Both are settings of a model's own entry
as well (`ttft-timeout` and `prefill`), each falling back to the global key. Repeat the step after any engine restart; the cache does
not survive one. Watch `carmona_inference_first_output_seconds{cache}`: the warm-up is one `cache="none"` sample and the customer's
requests after it should be `full`. A customer whose requests stay `none` is not hitting the cache.

**3. During the window.** `ReplicaUnhealthy` and `ReplicaWentUnhealthy` say the engine dropped; `EngineQueueSustained` and
`QueueWaitHigh` say it is full. A 503 `engine_unavailable` has two sources with two messages and the same code: the gates answer
"No engine replica is available; retry shortly." with a `retry-after` (a replica is unhealthy or drained; nothing was charged, the
request never reached the engine), and a refused or timed-out connection to the engine answers "The model engine is unavailable; try
again shortly." (the engine did not answer). [PromptCacheHitRatioLow](alerts.md#promptcachehitratiolow) (a signal, not a page) says the prefix cache is not carrying
the load: under 30 % of the measured prompt tokens served from it over 30 minutes, for 15, on at least 300000 tokens. A cold start
does not fire it as long as hits follow within the 15 minutes, and it is quiet while no prompt tokens are coming in and while the
engine contract reports prefix caching off. The 0.30 line and the floor are placeholders until you have measured your own traffic.

**4. Before destroying the instance, drain it.**

```bash
docker compose exec -T tools curl -s -X POST -H 'Content-Type: application/json' \
  -d '{"model":"carmona/qwen3-4b","replica":0,"state":"DRAINING","grace":"10m"}' http://inference:8081/actuator/drain
docker compose exec -T tools curl -s http://inference:8081/actuator/drain      # repeat until the replica shows "drained":true
```

The replica takes no new request (the others keep serving; with a single replica every request is a 503
`engine_unavailable`) and the requests running on it finish. `drained` is true when no request holds a lease on it.
Destroy the card only then. `ReplicaDrainOverdue` fires if the grace passes with requests still running: Carmona
never cuts them, so wait for the streams, or destroy the card and accept that the rest end with an error event and
are not billed: each is recorded as failed. Put the replica back with `{"state":"READY"}` when the replacement answers (`"OFF"` with an
`"until"` keeps it out for longer). Two things to know when you read `drained`:

- After a Valkey outage or restart, read `drained` **twice, at least 15 seconds apart**, before you destroy anything.
  The leases that count the running requests live in Valkey; right after it comes back `drained` can be true for up to
  one lease renewal (10 s, a third of the 30 s ttl) while the running requests have not renewed theirs yet.
- `carmona_replica_drain_inflight` and `…_overdue` are the same fleet-wide numbers on every inference-service
  replica: query them with `max by (model, replica)`, never `sum`.

A restart of inference-service itself (`docker compose stop inference`) waits for the longest running stream, and
returns after it ends or after 720 s, never sooner than the stream. Drain first when you can.

A drill with two replicas and no GPU: `docker compose -f compose.yaml -f compose.minio.yaml -f compose.fleet.yaml up -d --build --wait` runs two
named simulators (`engine-a`, `engine-b`) with the health gate on. Drain one and watch the other serve;
`docker compose stop engine-a` under load moves the traffic to `engine-b` within about 15 seconds (the gate needs three
unanswered scrapes of 5 s). Prometheus evaluates the rules once a minute, so `ReplicaWentUnhealthy` shows within about a
minute and `ReplicaUnhealthy` (a `for` of 1 m, two evaluations) in two to three. `smoke.sh` runs on this stack too, with `FLEET=1 bash docker/smoke.sh` (it keeps `compose.fleet.yaml` on every
compose call, fails if fewer than two replicas are listed, and expects the organization cap on 8 slots); its
check that the engine goes idle after a client hangs up asks the name `engine`, which here answers with either
simulator, so on the drill stack that one check can read the idle one and pass without having looked at the busy one.

## Memory on one host

The whole stack, eleven JVMs included, runs in one Docker VM, and the GPU overlay asks the most of the host. The arithmetic is in
`compose.gpu.yaml`: `--gpu-memory-utilization 0.78` of the card's memory is split by the file's own comment into weights,
CUDA overhead and KV cache, with `shm_size: 2gb` on top.

Two rules follow. **Do not run a second Python or torch process beside vLLM** on a small host: it can exhaust the VM, which is
why `bench.sh` drives load with `curl` workers inside the `tools` container. And **leave the GPU stack down when the host is
short on memory**: a Docker VM that is out of memory stops answering the API, and restarting Docker Desktop brings it back with
its volumes. `prometheus` and `grafana` are capped at 512m/0.5 cpu and 384m/0.5 cpu (compose.yaml) for the same reason: the VM
also runs eleven JVMs, one for each service.

## Stopping and starting over

`docker compose down` stops and removes the containers and keeps the volumes; `docker compose down -v` also
drops `db-data`, `valkey-data`, `access-logs` and `prometheus-data`, and `minio-data` and `hf-cache` when those overlays are in the
command. CI runs `down -v` so a run never inherits state. Locally, `down` is usually what you want: `hf-cache` in the GPU overlay
holds the model weights (about 3 GB on the first start), and it is slow to get again. Use the same `-f` files for `down` as for `up`.

## Why it is like this

**`--wait` instead of a sleep.** Every Java service already reports readiness on its management port for
Kubernetes' benefit later; compose reads the same probe. That removes the guesswork from a script that has to
be correct on a laptop and in CI with no change.

**No curl in the JRE images.** The readiness check is `bash`'s `/dev/tcp` against `127.0.0.1:8081`, while the
vLLM check uses `python3`, which that image has. The simulator image has no shell at all, so it has no check.
Adding curl to a runtime image just to satisfy a health check is a package you then have to patch.

**Fresh secrets in CI, a file locally.** CI writes a `.env` with `openssl rand` on every run, so no secret is
stored anywhere. Locally, `.env` is a file you create once, which is also why every variable has `:?` on it:
forgetting one is a startup error with a readable message rather than a service running with an empty password.

## What would change it

- **Hosting.** Ports, volumes and the compose network all assume one machine; Kubernetes replaces the
  deployment mechanism, and the health checks are already shaped for it.
- **A machine without an NVIDIA GPU.** The default engine is the simulator, not a model, and it is the one the smoke test
  covers, which makes it the configuration CI always exercises.
- **More memory.** The container limits, `--gpu-memory-utilization` and the decision to run the engine beside
  the services are sized for one small host; on a larger one they should be re-derived rather than copied.
- **A real mail provider.** Mailpit stands in for SMTP; the credentials wait for hosting, and
  `spring.mail.host` already comes from the environment.

## Where to look

- [compose.yaml](https://github.com/carmonaai/back/blob/main/docker/compose.yaml) — the 21 services (19 start by default, 18 stay
  running), the shared `x-readiness` health check, and every `depends_on` condition.
- [.env.example](https://github.com/carmonaai/back/blob/main/docker/.env.example) — every variable name, with the
  `openssl` command for each secret and the `OWN_MACHINE_` block for a machine.
- [compose.gpu.yaml](https://github.com/carmonaai/back/blob/main/docker/compose.gpu.yaml) — the vLLM service
  and the reasoning behind every flag in its command line.
- [Scripts, compose files and ports](scripts.md) — the files, profiles, variable names and ports in tables.
- [account/pom.xml](https://github.com/carmonaai/back/blob/main/api/account/pom.xml) — the Java 25 target, the
  `<release>` flag and the pinned Lombok version.
