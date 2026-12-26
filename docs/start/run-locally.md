# Run it on your machine

This is a tutorial. You follow it from the top, once, and at the end the whole stack runs on your computer and the
smoke test has passed. It is the steps of the project's CI workflow, written for a laptop: CI runs them on every push,
so each command below is one that has been run, in this order, on a clean machine.

At the end you have 19 running containers: the eleven services, the database, Valkey, Mailpit, the simulated model engine,
MinIO, Prometheus, Grafana and a script host. The only port open on your computer is the gateway, on `127.0.0.1:8080`.

## What you need

| Tool | Why | Note |
|---|---|---|
| Git | the code is a repository with 19 submodules | needs read access to the private module repositories (step 1) |
| Docker with Compose v2 | the stack, the engine build and the Testcontainers tests | the overlays use `!reset` and `!override`; the model overlay was checked on Compose 2.39.2 |
| JDK 25 or newer, Maven | the jars | every `pom.xml` compiles with `--release 25`; CI uses Temurin 25 |
| bash, curl, openssl, tar, patch, sha256sum, awk, sed, grep | the scripts and the commands below | on Windows, use Git Bash |
| A network connection | Maven, Go modules and base images are downloaded | the first run is slow; CI spreads the same build over seven jobs that run side by side |

Docker must be running before step 2: the integration tests start their own PostgreSQL containers.

## 1. Get the code with its submodules

`back` holds only the aggregator `pom.xml`, `docker/`, `docs/` and 19 submodules: the 18 Maven modules under `api/`
and the benchmark kit `bench/`. The module repositories are private. If the git account on your machine can read all
of them, this is enough:

```bash
git clone --recurse-submodules https://github.com/carmonaai/back.git
cd back
```

If git asks for a login for a module and refuses, use a GitHub fine-grained access token with `Contents: read-only`
on the module repositories and on `bench` (not on `back`). CI does exactly this. The rewrite is global so that it
reaches the submodule clones, and it is removed right after:

```bash
git clone https://github.com/carmonaai/back.git && cd back
export TOKEN=...   # your token; do not put it in a file that git tracks
git config --global url."https://x-access-token:${TOKEN}@github.com/carmonaai/".insteadOf "https://github.com/carmonaai/"
git submodule update --init --recursive
git config --global --remove-section url."https://x-access-token:${TOKEN}@github.com/carmonaai/"
```

Check: `git submodule status` lists 19 modules, and none of the lines starts with `-` (that sign means a module was not
fetched). Without the modules nothing builds: the Maven reactor and the copy check read their sources.

## 2. Build the jars

```bash
mvn -B verify
```

Run it from the repository root. It builds the 18 modules in dependency order, runs the unit tests and the
Testcontainers integration tests, and leaves a jar in each service's `target/`. You need it before step 6, because each
service's Dockerfile does `COPY target/*.jar application.jar`: the image packages a jar and never compiles one.

## 3. Write `docker/.env`

Compose refuses to start when a key is missing: every key is read as `${NAME:?set in .env}`. This block is CI's own
step, which writes fresh random values on every run. It needs `openssl`:

```bash
cd docker
{
  echo "DB_NAME=carmona"
  echo "DB_USER=carmona"
  echo "DB_PASSWORD=$(openssl rand -hex 24)"
  echo "VALKEY_PASSWORD=$(openssl rand -hex 24)"
  echo "ENGINE_API_KEY=$(openssl rand -hex 24)"
  echo "JWT_PRIVATE_KEY=$(openssl genpkey -algorithm RSA -pkeyopt rsa_keygen_bits:2048 | grep -v -- ----- | tr -d '\r\n')"
  echo "GRAFANA_ADMIN_PASSWORD=$(openssl rand -base64 18)"
  echo "MINIO_ROOT_USER=$(openssl rand -hex 12)"
  echo "MINIO_ROOT_PASSWORD=$(openssl rand -hex 24)"
  echo "STORAGE_BUCKET=batch-files"
  echo "STORAGE_ACCESS_KEY=$(openssl rand -hex 12)"
  echo "STORAGE_SECRET_KEY=$(openssl rand -hex 24)"
} > .env
```

That is 12 keys. `docker/.env.example` lists the same names with a comment for each, and two more, `VLLM_API_KEY`, which only the
GPU overlay reads, and `RESEND_API_KEY`. The file `.env` is ignored by git. [Scripts, compose files and ports](../operations/scripts.md#environment-variable-names)
says what each name is for. The `JWT_PRIVATE_KEY` must be the body of a PKCS#8 PEM on one line, which is what the
`grep` and `tr` in the command leave.

A stack with an own machine needs ten more keys, the `OWN_MACHINE_*` names. Only `compose.machine.yaml` reads them. The commented block at the end of `docker/.env.example` lists them, and [Point the stack at the machine](../operations/own-machine.md#point-the-stack-at-the-machine) says what they mean.

## 4. Make the secret files

```bash
bash init-secrets.sh
```

It creates `docker/secrets/internal_token` and `docker/secrets/model_key`, and never overwrites a file that exists.
Compose mounts them as secrets and stops, naming the file, if one is missing. The internal token is the shared secret of
the internal endpoints; the model key seals the engine keys that model-service stores. The script also makes `engine_key_seed` and `agent_key`, which
a stack with no machine does not mount: they are for a launch on an [own machine](../operations/own-machine.md).

## 5. Build the simulated engine

There is no GPU in this stack. The model engine is a simulator, `llm-d-inference-sim` at tag `v0.11.4`, with two
patches from `docker/sim/`. It is a local image that compose never pulls, so build it once, from the upstream source at
exactly that tag. From the repository root:

```bash
cd ..
SIM=$(mktemp -d)/sim-src
git clone --quiet --depth 1 --branch v0.11.4 https://github.com/llm-d/llm-d-inference-sim "$SIM"
SIM_SRC="$SIM" bash docker/sim/build.sh
```

`build.sh` copies the source, checks a hash of it against the one it expects (it stops if the tree is not exactly
`v0.11.4`), applies the two patches and builds the image `carmona/llm-d-inference-sim:v0.11.4-disconnect.2`. It ends by
printing that tag and the image id. Without this step, step 6 stops with an error about a missing image, because the
engine service has `pull_policy: never`. Without `SIM_SRC`, the script looks in a folder outside the repository and
stops, naming it (CI sets `SIM_KEEP`, and then the script loads a kept image or clones the tag itself).

Optional, and a step of CI: `bash docker/check-sim-disconnect.sh` starts the image twice on a private network, checks that
a client that hangs up stops the generation, and removes everything. It needs no stack.

## 6. Start the stack

```bash
cd docker
docker compose -f compose.yaml -f compose.minio.yaml up -d --build --wait
```

`compose.minio.yaml` is needed because `smoke.sh` has a batch section, and batch-service keeps its files in S3 storage; this
overlay adds MinIO as that storage. The first run builds the eleven service images and the script host's, and pulls the others. `--wait` returns
only when every container with a health check is healthy, and it fails if one is not.

Check: `docker compose -f compose.yaml -f compose.minio.yaml ps` shows 19 running containers.
`ps -a` also shows three that ran once and exited with 0: `valkey-volume`, `minio-volume` and `minio-init`.

## 7. Run the smoke test

```bash
bash smoke.sh
```

The script drives the stack through the gateway at `http://localhost:8080`. It registers an account, reads the
verification link from Mailpit, logs in, creates organizations and API keys, grants credit, sends chat requests to the
simulated engine, stops and restarts Valkey and kills inference-service to prove that no usage is lost, runs a batch,
and closes everything. Every check prints a line that starts with `ok`. The last lines of a good run are:

```text
smoke finished: 0 failed, 0 skip-sim
smoke passed
```

If it fails, the exit status is 1 and the failed checks are printed as `FAIL`. The script does not stop at the first
failure, so one cause can print many lines: read the first `FAIL` of each chain. [Troubleshooting](../operations/troubleshooting.md)
lists the causes it is known to have. Before you run it a second time, wait about 20 seconds: it empties your address's
login allowance on purpose, and that refills at one request per second.

## 8. Open Grafana, Prometheus and Mailpit

None of them is published. Prometheus, Grafana and Mailpit have no `ports:` in the compose files, on purpose, so they
can only be reached from inside the compose network. You have two ways in.

**From the terminal, with no change.** Prometheus answers a query from its own container:

```bash
docker compose -f compose.yaml -f compose.minio.yaml exec -T prometheus \
  /bin/promtool query instant http://127.0.0.1:9090 'count(up == 1)'
```

**In the browser, with a file of your own.** Create `docker/compose.ports.yaml` (keep it out of your commits) that
publishes the three on loopback:

```yaml
services:
  prometheus: { ports: ["127.0.0.1:9090:9090"] }
  grafana:    { ports: ["127.0.0.1:3001:3000"] }
  mailpit:    { ports: ["127.0.0.1:8025:8025"] }
```

Then start with it added. Compose recreates those three. A service that waits for one of them (account waits for Mailpit) may be recreated too:

```bash
docker compose -f compose.yaml -f compose.minio.yaml -f compose.ports.yaml up -d --wait
```

| Open | Address | Sign in |
|---|---|---|
| Grafana | `http://localhost:3001` | user `admin`, password from `GRAFANA_ADMIN_PASSWORD` in `docker/.env` |
| Prometheus | `http://localhost:9090` | none |
| Mailpit | `http://localhost:8025` | none |

Grafana has three dashboards in the folder `Carmona`: "SLO & golden signals", "service RED (per service)" and "revenue
integrity". They are files in `docker/grafana/dashboards/`, and the browser cannot change them. Prometheus evaluates 30
alert rules; there is no Alertmanager, so none of them sends anything. [Observability](../operations/observability.md)
explains the dashboards. The Mailpit address holds the verification and reset emails that account-service sends; port
3001 is only a choice that leaves port 3000 free.

What nobody has run: the port file above is not part of CI, and the address of Mailpit's web page is Mailpit's own default
(CI only reads its API from inside the network). If a port is taken on your machine, change the left number.

## 9. Stop

```bash
docker compose -f compose.yaml -f compose.minio.yaml down       # containers go, data stays
docker compose -f compose.yaml -f compose.minio.yaml down -v    # also the volumes: a clean start
```

CI runs `down -v`, so a run never starts from the last one. If you add `-f compose.ports.yaml` when you start, add it
here too. A `smoke.sh` that was killed can leave the second simulator it started; `docker compose --profile own-engine down`
removes it.

## Where to go next

- Send your first request with the stack you just started: [Your first call](first-call.md). The routes are in [The Carmona API](../api/index.md).
- The same stack on a GPU, a model list from a file, the registry and the daily GPU window: [Running it locally](../operations/running.md).
- What each setting does and its default: [Configuration reference](../operations/configuration.md).
- What is in `docker/`: [Scripts, compose files and ports](../operations/scripts.md).
- Something failed: [Troubleshooting](../operations/troubleshooting.md).
- How CI runs these steps: [CI and shipping](../operations/ci.md).
