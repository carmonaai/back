# Scripts, compose files and ports

This is a reference for everything in `docker/`: the scripts, the compose files and their profiles, the names of the
environment variables, the services, the ports and the volumes. It lists facts and does not teach. To start the stack for the first
time, follow [Run it on your machine](../start/run-locally.md). When something fails, go to [Troubleshooting](troubleshooting.md).

## Scripts

Run them from any folder, as `bash docker/<name>.sh` from the repository root or `bash <name>.sh` from `docker/`. "Stack" means the
compose stack is running. "CI" is the step of the [`ci` workflow](ci.md#the-ci-workflow) that runs it. `revenue-check.sh` and `machine-hours-check.sh` read the compose project `carmona`; for a stack started under another project name, set `COMPOSE_PROJECT_NAME` to it, as for `smoke.sh`.

| Script | Needs | What it does | CI |
|---|---|---|---|
| `init-secrets.sh` | bash | Makes `secrets/internal_token`, `secrets/model_key`, `secrets/engine_key_seed` and `secrets/agent_key` when missing, each on its own. Never overwrites a file that exists. Run once before the first `up`. | step 10 |
| `check-init-secrets.sh` | bash | Runs `init-secrets.sh` in a scratch folder and fails if a file is not made on its own, or if a second run changes one. | no |
| `check-copies.sh` | bash, the modules | Fails, naming the file, when the copies of the internal-secret guard or a name that two or more services spell alike have drifted, or when the `FROM` of `engine-images/vllm/Dockerfile` is not the vLLM image of deployment-service. Reads source only. | step 3 |
| `check-copies-guards.sh` | bash, the modules | Breaks one thing at a time in a scratch copy of `api/*/src` and shows that each check of `check-copies.sh` fails. | step 3 |
| `check-mcp.sh [root]` | bash, the modules | Fails when a tool of mcp-service calls a route or method that the gateway does not open to a personal token, or one above the scope of its file, when an entry of the gateway is neither called nor listed, once and with a reason, as unused, or when a route literal is split after its verb, so that it cannot be read. Reads source only. | step 3 |
| `check-mcp-guards.sh` | bash | Breaks one thing at a time in a fixture of its own and shows that each check of `check-mcp.sh` fails. | step 3 |
| `check-docs.sh [root]` | bash, the modules for the full run | Fails, naming the page or the file, when a link into this repository, an alert name, a count, a known value (key prefixes, batch retention, body caps, rate limits, tiers, `Retry-After`) or the nav of the docs no longer matches the code. Reads files only. `API_DIR` points it at another checkout of the modules. Without the modules it prints `modules not checked out: the checks that read module code are skipped` and runs the rest. | step 4, and the `docs` workflow without the modules |
| `check-docs-guards.sh` | bash, the modules | Breaks one thing at a time in a scratch copy of the repository and shows that each check of `check-docs.sh` fails on it and that the untouched copy passes. | step 4 |
| `pick-modules.sh <base> <head>` | bash, git, the modules | Prints, as JSON, the test jobs that the change between two commits needs, and whether the stack and the machine agent's tests are among them. | no; the job `pick` of the [`check` workflow](ci.md#the-check-workflow) |
| `pick-modules.sh ci [<job>]` | bash, git, the modules | Prints, as JSON, the test jobs of `ci`, which hold every module; with the name of a job, only its Maven arguments. | step 7 |
| `pick-modules-test.sh` | bash, git, the modules | Runs `pick-modules.sh` on a throwaway superproject and fails when a rule picks the wrong jobs; then fails when a module of the root `pom.xml` or an integration test class of this checkout is in no job of `ci`, or in two. | step 3 |
| `check-prometheus.sh` | Docker | `promtool` in the pinned Prometheus image: the config, the rules and `rules.test.yml`. Also checks that the jobs `inference`, `gateway`, `engine` and `vllm` are discovered by DNS. | step 5 |
| `check-dashboards.sh` | Docker, `jq`, the modules | Checks the three dashboards: JSON, unique `uid` and panel ids, the Prometheus datasource, every expression parsed by `promtool`, every `carmona_` metric found in the Java source. | step 5 |
| `check-sim-disconnect.sh [image]` | Docker | Starts the simulator image twice on a private network, checks that a hang-up stops the generation, that usage comes on every chunk and that the timing report needs its flag, then removes everything. With upstream's own image as the argument every hang-up assertion fails: that is the patch's negative control. | step 12 |
| `check-fleet-targets.sh` | the stack | For the jobs `inference`, `gateway` and `engine`, checks that Prometheus has as many targets up as there are running replicas. Waits up to 90 seconds. | no |
| `check-valkey-upgrade.sh` | Docker | Builds the old root-owned `valkey-data` volume, starts only Valkey through compose and checks that its key survived. `NO_DEPS=1` skips the volume service and must fail. Uses its own project name and volume. | no |
| `smoke.sh` | the stack, with `compose.minio.yaml` | The end-to-end check through the gateway. Exits 0 when no check failed and 1 otherwise. Prints `smoke passed` at the end of a good run. It has a machine-hours section (the guarded debit, the meter job billing a line made by SQL, then `machine-hours-check.sh` and `revenue-check.sh`), a catalog section (status codes only) and an MCP section (`/mcp` with personal tokens: the tools of each scope, a confirmed action, revoke). | step 14 |
| `revenue-check.sh` | the stack | Calls billing-service's reconciliation on its management port and exits non-zero when any balance differs from the sum of its ledger. | no |
| `machine-hours-check.sh` | the stack | Compares each metered machine-hour line with the ledger. Reads again 5 seconds later only if the first read finds a difference; names the line id and no organization, amount or key. Does not find a ledger row that has no machine-hour line. | no |
| `bench.sh` | the GPU stack | Three tiers at once for 60 seconds. Passes when enterprise goodput is at least 95% (first token within 2 s, 100 ms per output token), trial requests are refused at least once and every trial 429 arrives in under 100 ms, and no request hits the first-token timeout. | no |
| `batch-bench.sh` | the GPU stack | A 10,000-line batch (`LINES` changes it) while interactive load runs, with batch-service killed halfway. Passes when every line is answered, one usage event exists per line, enterprise goodput holds and no first-token timeout occurs. | no |
| `sim/build.sh` | Docker, network, `tar`, `patch`, `sha256sum` | Builds the simulated engine image from a checkout of upstream at tag `v0.11.4`. With `SIM_KEEP`, loads the image kept in that file and builds only when it cannot. | step 11 |

`smoke.sh` takes its settings from the environment, so `GATEWAY=http://localhost:8080` and `MODEL=carmona/qwen3-4b` are
its defaults. The other settings are:

| Setting | Default | Effect |
|---|---|---|
| `ENGINE` | `sim` | `vllm` adds `compose.gpu.yaml` to every compose call and runs the checks that need the real engine. |
| `FLEET` | `0` | `1` adds `compose.fleet.yaml` to every compose call and fails if fewer than two replicas are listed. |
| `SIM_STOCK` | `0` | `1` is for a stack started with upstream's own simulator image. The checks that image cannot pass are printed as `skip-sim`. |
| `COMPOSE_PROJECT_NAME` | `carmona` | Runs it against another compose project. The stack must run under that name. |

`sim/build.sh` reads `SIM_SRC` (the source checkout; the default is a folder outside the repository), `SIM_IMAGE` (the tag, which
must not be `latest`), `SIM_TEST=1` (also runs the simulator's Go tests during the build) and `SIM_KEEP` (a `docker save` file: loaded
when it can be, so that nothing is built; else written after the build, from a clone that the script makes when `SIM_SRC` is unset). Supporting files: `sim/Dockerfile`,
`sim/disconnect.patch` (a client that hangs up stops the generation, usage on every chunk) and `sim/report.patch` (the engine's own
timing report, enabled by `--enable-per-request-metrics`), and `tools/Dockerfile` (the script host).

## Compose files and profiles

`compose.yaml` is the base. The others are overlays: you add them with `-f`, in order, after it.

| File | Adds | Needs in `.env` | Notes |
|---|---|---|---|
| `compose.yaml` | the 21 services it defines: a plain `up` starts 19 and 18 stay running (`valkey-volume` is a one-shot that exits), and the profiled `engine-own` and `engine-lb` start only under their profile | the 7 base keys | the project is named `carmona` |
| `compose.minio.yaml` | `minio-volume`, `minio`, `minio-init`; points batch-service at the bucket | `MINIO_ROOT_USER`, `MINIO_ROOT_PASSWORD`, `STORAGE_BUCKET`, `STORAGE_ACCESS_KEY`, `STORAGE_SECRET_KEY` | `smoke.sh` needs it. The images are `pgsty/minio` and `pgsty/mc`, a community fork, because upstream's community edition was archived in April 2026 and removed from the registries. The console is not exposed. |
| `compose.gpu.yaml` | `vllm`, with the model `carmona/qwen3-4b`; the simulator is switched off | `VLLM_API_KEY` | for a machine with an NVIDIA GPU. See [Running it locally](running.md#the-gpu-overlay). |
| `compose.fleet.yaml` | two named simulators, `engine-a` and `engine-b`, and the health gate on | none | a drill stack with two replicas. Not with `compose.gpu.yaml`. |
| `compose.models.yaml` | reads the model list from `models.yaml` | none | Not with `compose.gpu.yaml` or `compose.fleet.yaml`. See [Running it locally](running.md#the-model-list-from-a-file). |

The profiles:

| Profile | Service | Use |
|---|---|---|
| `own-engine` | `engine-own` | A second simulator that serves the model id of one organization. `smoke.sh` starts it for its section on a registered model and removes it. `docker compose --profile own-engine down` cleans up after a killed run. |
| `fleet` | `engine-lb` | An nginx stand-in between inference-service and many simulators, for a fleet drill. It is not part of the product. |
| `simulator-off` | `engine` | The three overlays above put the default simulator in this profile so that it does not start. Naming the profile brings it back. |

The `fleet` profile and `compose.fleet.yaml` are two different things. The profile puts N identical simulators behind
`engine-lb`, so inference-service sees one replica. The overlay runs two named simulators and lists both as replicas of
the model, because one service name scaled to N cannot be told apart by address. The profile is started with `fleet.env`, which
sets `ENGINE_REPLICAS=8`, `INFERENCE_REPLICAS=3`, `GATEWAY_REPLICAS=3`, `GATEWAY_PORTS=127.0.0.1:8080-8089:8080`,
`ENGINE_URL=http://engine-lb:8000`, `ENGINE_SLOTS=32` and `ENGINE_QUEUE=16`. The second `--env-file` wins, and giving
`--env-file` turns off the automatic `.env`, so both are named:

```bash
docker compose --env-file .env --env-file fleet.env --profile fleet up -d --build --wait
```

Docker chooses the gateways' host ports from the range; `docker compose ps` shows them. The scripts that run in the `tools`
container use `http://gateway:8080`.

## The services of the default stack

"Waits for" is `depends_on` with `condition: service_healthy`, except where it says started. Every Java service reports readiness on
`/actuator/health/readiness` of its management port, read from inside the container with bash's `/dev/tcp`, because the JRE
images have no curl.

| Service | Role | Waits for |
|---|---|---|
| `db` | PostgreSQL 17 | none |
| `valkey` | API-key cache, credit flags, rate buckets, leases, the usage-event stream | `valkey-volume` (completed) |
| `mailpit` | catches the emails of account-service | none |
| `engine` | the simulated model engine | none |
| `tools` | script host with curl and python3, on the network | none |
| `prometheus` | metrics | none |
| `account` | accounts and email | `db`, `mailpit` |
| `organization` | organizations and memberships | `db` |
| `usage` | usage events and windows | `db` |
| `model` | the model registry | `db`, `organization` |
| `deployment` | an organization's deployments | `db`, `organization`, `model` |
| `auth` | sessions, tokens, API keys | `db`, `valkey`, `account`, `organization` |
| `billing` | the ledger and balances | `db`, `valkey`, `usage` |
| `inference` | admission and relay to the engine | `valkey`, `usage`, `engine` (started) |
| `batch` | files and the Batch API | `db`, `organization`, `inference` |
| `gateway` | the only public entry | `valkey`, `auth`, `account`, `organization`, `inference`, `batch` |
| `grafana` | dashboards | `prometheus` |

The gateway waits only for what its row lists. It has routes to `billing`, `usage` and `deployment` but does not wait for them, and it has no route to `model`. Ten of these hold the shared secret
`internal_token`: account, organization, model, deployment, auth, billing, inference, batch, usage and tools. Only `model` holds `model_key`. `compose.machine.yaml` adds `engine_key_seed` and `agent_key` to `deployment` alone.

## Environment variable names

Names only. The values are yours, and `docker/.env` is not in git. Every name in the first table is read as `${NAME:?set in .env}`
and compose refuses to start without it. What a setting changes inside a service is in the
[configuration reference](configuration.md#variables-of-the-compose-stack).

| Name | Read by |
|---|---|
| `DB_NAME`, `DB_USER`, `DB_PASSWORD` | `db`, and the eight services that have a database |
| `VALKEY_PASSWORD` | `valkey`, `auth`, `billing`, `inference`, `gateway` |
| `JWT_PRIVATE_KEY` | `auth`: the body of a PKCS#8 PEM on one line |
| `ENGINE_API_KEY` | `inference` (the engine's key), and `prometheus` (for the engine's metrics) |
| `GRAFANA_ADMIN_PASSWORD` | `grafana`; the user is `admin` |
| `MINIO_ROOT_USER`, `MINIO_ROOT_PASSWORD` | `minio`, `minio-init` (overlay) |
| `STORAGE_BUCKET`, `STORAGE_ACCESS_KEY`, `STORAGE_SECRET_KEY` | `batch`, `minio-init` (overlay) |
| `VLLM_API_KEY` | `vllm`, `inference` (GPU overlay only) |

`RESEND_API_KEY` is also in `.env.example`, but no compose file and no Java source reads it. Leave it empty.

These have defaults and are optional:

| Name | Default | Effect |
|---|---|---|
| `ENGINE_IMAGE` | `carmona/llm-d-inference-sim:v0.11.4-disconnect.2` | the simulator image |
| `ENGINE_REPLICAS` | `1` | simulators behind the default `engine` name |
| `ENGINE_URL` | `http://engine:8000` | the engine address of the one configured model |
| `ENGINE_SLOTS`, `ENGINE_QUEUE` | `4`, `2` | the running and queued places of that model |
| `ENGINE_MAX_REQUEST_BODY_MB` | `4` | the largest request body the simulator takes |
| `INFERENCE_REPLICAS` | `1` | replicas of inference-service |
| `GATEWAY_REPLICAS` | `1` | replicas of the gateway |
| `GATEWAY_PORTS` | `127.0.0.1:8080:8080` | the one published port |
| `RECONCILE_EVERY` | `1h` | how often inference-service reconciles |
| `REGISTRY_MAX_CONTEXT_WINDOW` | `131072` | the largest window a registered model may state; model-service and inference-service must agree |
| `OWN_ENGINE_MODEL` | `org-unset/unset` | the model name `engine-own` serves; `smoke.sh` sets it |
| `STORAGE_REGION` | `us-east-1` | the S3 region of the batch bucket (overlay) |

## Ports

The gateway is the only published port. Everything else is on the internal compose network and has no address on your machine.

| What | Port | Published |
|---|---|---|
| gateway | 8080 | yes, on `127.0.0.1:8080` (`GATEWAY_PORTS`) |
| every service's own API | 8080 | no |
| every service's management port (health, metrics, drain) | 8081 | no, and never routed |
| engine, `vllm`, `engine-lb` | 8000 | no |
| `db` | 5432 | no |
| `valkey` | 6379 | no |
| `mailpit` | 8025 (HTTP and API), 1025 (mail) | no |
| `prometheus` | 9090 | no |
| `grafana` | 3000 | no |
| `minio` | 9000 | no; its console is not exposed |

[Run it on your machine](../start/run-locally.md#8-open-grafana-prometheus-and-mailpit) shows how to open the three tools from a
browser. `CONSOLE_URL` and `CONSOLE_ORIGINS` point at `http://localhost:3000`, where the console would run: it is a website in a
private repository of its own, which this stack does not start, so that port is free.

## Volumes

| Volume | Holds | Where |
|---|---|---|
| `db-data` | the databases | `compose.yaml` |
| `valkey-data` | Valkey's append-only file | `compose.yaml` |
| `access-logs` | the gateway's access log | `compose.yaml` |
| `prometheus-data` | 15 days of metrics | `compose.yaml` |
| `minio-data` | the batch bucket | `compose.minio.yaml` |
| `hf-cache` | the vLLM model download | `compose.gpu.yaml` |

`docker compose down` keeps all of them. `down -v` removes them.

## Where to look

- [compose.yaml](https://github.com/carmonaai/back/blob/main/docker/compose.yaml): the services, and the header comments for the `fleet` profile and the image override.
- [.env.example](https://github.com/carmonaai/back/blob/main/docker/.env.example): the names, with the command that makes each value.
- [smoke.sh](https://github.com/carmonaai/back/blob/main/docker/smoke.sh): the header says what the run needs and how to read it.
- [sim/build.sh](https://github.com/carmonaai/back/blob/main/docker/sim/build.sh): what each patch does and how the source is pinned.
