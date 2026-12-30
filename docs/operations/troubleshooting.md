# Troubleshooting

This is a how-to page for a failed run. Each entry is a symptom you see, the cause the scripts and workflows already know
about, and the fix. They are in the order you meet them: getting the code, building, starting the stack, the smoke test, rented
machines, the docs site. The causes come from the comments and the error messages in `docker/` and in the workflows; where the page says it
is not sure, nobody has seen it fail.

For a red CI run, find the failing step in [the table of steps](ci.md#the-ci-workflow), then the entry here that matches its message.

## Getting the code

### `CARMONAI_TOKEN cannot read <repository> (HTTP <code>)`

The clone of the modules failed, so the fetch step asked the GitHub API about every repository in `.gitmodules`, and one did not answer 200. The token is not
allowed to read that repository. This happens when a module was added after the token was made. The code printed is the one GitHub answered. Add the repository to the
token's list in the token's settings on GitHub, with `Contents: read-only`. The token must not be given `back` itself. See
[the token for the modules](ci.md#the-token-for-the-modules).

If the step says instead that the clone failed and the API limit of the token's account is used up, the token's access could
not be checked: run the job again later. If it says `the clone of the modules failed, yet the API answered 200 for every
repository in .gitmodules`, read git's message above that line: the check only shows that the token sees each repository,
not that it has `Contents: read-only`.

### `check-copies.sh`: "found N file, expected at least two (are the submodules checked out?)"

The modules are not in `api/`. Run `git submodule update --init --recursive` (see [step 1](../start/run-locally.md#1-get-the-code-with-its-submodules)).

### `check-dashboards.sh`: "jq is not installed"

The script needs `jq`. It prints how to get it: `winget install jqlang.jq`, or `apt install jq`.

## Building

### `docker compose up --build` stops at a `COPY target/*.jar` line

The service has no jar. Each service's Dockerfile packages a jar and never compiles one. Run `mvn -B verify` from the repository root first.

### The integration tests fail to start a container

The integration tests use Testcontainers, so Docker must be running while Maven runs. They pull a pinned PostgreSQL image.

### The build fails on a new JDK with Lombok

The Spring Boot version the modules use manages Lombok 1.18.46, which fails when the build JDK is 27. The `pom.xml` of every module that uses
Lombok pins 1.18.48, which builds on 25 and 27 (gateway-service, inference-service and mcp-service do not use it). If you
changed the version, put the pin back.

### `build.sh`: "no simulator source at ..." or "is not llm-d-inference-sim v0.11.4"

Without `SIM_SRC`, the script looks for a folder outside the repository. Clone the upstream tag and point to it:
`git clone --depth 1 --branch v0.11.4 https://github.com/llm-d/llm-d-inference-sim <dir>`, then
`SIM_SRC=<dir> bash docker/sim/build.sh`. The second message means that the tree you gave is not exactly that tag: the script
hashes every Go source file and `go.mod`, and refuses a different hash. Check out the tag again. A third refusal, "SIM_IMAGE must
carry an explicit tag that is not latest", is deliberate; give `SIM_IMAGE` a tag.

## Starting the stack

### `set in .env`, before any container starts

A key is missing from `docker/.env`. Every key is read as `${NAME:?set in .env}`, and compose reads the whole file at start, even for
services that will not run, so one missing key stops everything. Add the key. [The list](scripts.md#environment-variable-names)
has the names, and [the compose variables](configuration.md#variables-of-the-compose-stack) say what each one does. If a CI run shows this, the compose files gained a variable that the workflow's step "Generate docker/.env" does not write.

### Compose stops on a missing secret file

A file of `docker/secrets/` does not exist: `internal_token` and `model_key`, or, with `compose.machine.yaml`, `engine_key_seed` and `agent_key`. Run `bash init-secrets.sh` in `docker/`. It makes only
the missing file, and it does not overwrite a file that exists.

### The engine image is not found

The `engine` service has `pull_policy: never`: the image is a local build, and compose never pulls it. Build it once with
[`docker/sim/build.sh`](../start/run-locally.md#5-build-the-simulated-engine).

### The engine container exits at once with upstream's own simulator

You started with `ENGINE_IMAGE` set to the upstream image. That image does not know the flag `--enable-per-request-metrics`, which `engine` and
`engine-own` pass. Take the flag out of those two commands in `compose.yaml`, start the stack, and run `SIM_STOCK=1 bash smoke.sh`. The checks
that image cannot pass are then printed as `skip-sim` and counted. Without `SIM_STOCK=1` they fail, which is how the script shows
that the patch matters.

### Valkey exits with status 1, and inference, the gateway and usage go down with it

The volume `valkey-data` comes from an older checkout. Valkey used to run as root, so the volume is owned by root, and the user 999
cannot write its append-only file. The service `valkey-volume` fixes that with one `chown`, and `valkey` waits for it, so the cause is a
start that skipped it, such as `up --no-deps valkey`. Start with `docker compose up -d --wait valkey` and the events waiting in the file survive.
`check-valkey-upgrade.sh` proves it, and its `NO_DEPS=1` form must fail.

### `up --wait` reports a service as unhealthy

A Java service is unhealthy after 30 failed readiness checks, 5 seconds apart, following a 20-second start period. See which one with
`docker compose ps`, and read its log with `docker compose logs <service>`. The services wait for each other, so the first one in the
[table of what waits for what](scripts.md#the-services-of-the-default-stack) that is not healthy is the cause; the ones after it only wait.

### The gateway is not on port 8080

With a range in `GATEWAY_PORTS`, as `fleet.env` sets, Docker picks any free port of the range, not the lowest, and a script that
talks to 8080 then reaches whatever else listens there. Run `docker compose ps` to see the port, or leave `GATEWAY_PORTS` unset.

### A call answers 503 `server_busy`: "The model list is not available yet"

inference-service has not read the list of registered models since it started, so it cannot say whether a name it does not know exists.
It ends with the first read that succeeds. While reads fail their pause doubles up to a minute, so it can last about that long after
model-service is back. If it stays, run `docker compose ps model` and look in the log of `inference` for `model list unavailable`, or
for `model list refused` (the internal token is not the one model-service has). The alert is [`ModelListStale`](alerts.md#modelliststale).

### The models overlay starts and inference-service stops on a missing url

`models.yaml` did not exist when you started, and Docker Desktop made an empty folder of that name. Remove the folder, copy
`models.example.yaml` to `models.yaml`, and start again.

### A container path in my own command turns into a Windows path

In Git Bash, `docker compose exec` with `/tmp/...` or `@/run/secrets/...` has the path rewritten. Put `MSYS_NO_PATHCONV=1` in front of
that command. The scripts set it themselves.

## The smoke test

### Many `FAIL` lines, and the first one looks unrelated

The script does not stop at the first failure. A failed step breaks the checks that depend on it, so one cause prints many lines. Read
the first `FAIL` of each chain. The line says what it wanted and what it got, as in `FAIL want 200 got 429`.

### `FAIL the console login route still answers 503 after 60 s`

The script waits up to 60 seconds, at the start, until the gateway's login route answers something other than 503. Now and then the
gateway answers 503 there right after `up --wait`, which is why the wait exists. The cause of that early 503 is not known; the wait is the
workaround. If it still answers 503 after 60 seconds, the gateway is not ready: look at `docker compose logs gateway` and `docker compose ps`.

### The second run fails on logins

`smoke.sh` ends by emptying your address's login allowance, which refills at one request per second. Wait about 20 seconds
before running it again.

### The batch section fails

The stack was started without `compose.minio.yaml`. The batch service keeps its files in S3 storage, and the smoke test always
uses both files. Start with `-f compose.yaml -f compose.minio.yaml`. If a batch path answers `404` on a stack you started with the
production profile, that is the gateway hiding batch: see [the production profile](configuration.md#the-production-profile) and
[Operate the Batch API](batch-api.md#check-whether-it-is-on).

### The run was killed and `engine-own` is still there

`smoke.sh` starts a second simulator for its section on a registered model and removes it at the end of the section. After a kill,
`docker compose --profile own-engine down` removes it.

### `FAIL FLEET=1 but GET /actuator/drain lists 1 replica(s)`

You set `FLEET=1` on a stack that was not started with `compose.fleet.yaml`. Start it with that overlay, or run without `FLEET=1`.

### An alert fires while you work

[Alerts](alerts.md) says, for each of the 30 rules, what it means, what to look at first and what to do. [Running it locally](running.md#the-daily-gpu-window) puts the engine ones in the order of a GPU window. If the Docker VM stops answering, see [the memory section](running.md#memory-on-one-host).

## Rented machines

### The alert `RentalSweepFailing` fires

A rented machine can be costing money with nobody to stop it: the [sweep](rented-machines.md#the-sweep) has failed for 10 minutes. Open the provider's own page and end there by hand every machine that no deployment should have. Then read the lines of the `deployment` container that start with `rental sweep:`. With no readable key, put the key back in its file: for Lium the one that `carmona.deployment.rental.api-key-file` names, then restart deployment-service, because that key is read at the start; for a provider of virtual machines the one that `rental.providers.<id>.api-key-file` names, which is read at each call. A list that cannot be read or a delete that is refused is the provider's or the database's to mend; the sweep tries again every minute. [The alert](alerts.md#rentalsweepfailing) has the causes by result.

## The docs site

### `check-docs.sh`: a line that starts with `FAIL:`

The step "Check the docs agree with the code" of [the CI workflow](ci.md#the-docs-check) prints one line for each page and code that disagree, and exits 1. The line names the page and what was wanted, for example `FAIL: docs/operations/ci.md does not say "18 Maven modules" (the code has 18)`, `FAIL: docs/operations/configuration.md: the line of carmona.gateway.key-prefixes does not hold ...`, `FAIL: ... is in docker/prometheus/rules.yml and not in the table of docs/operations/alerts.md`, `FAIL: <page>:<line> links to <path>, which is not in the checkout` or `FAIL: <page> is not in the nav of mkdocs.yml`.

A page and the code disagree, and the code is the one that is right. Open the page at that line and correct the number, the name or the link. If the code moved and the page is right (a constant renamed, a value now written another way), the line is `FAIL: cannot read <name>: the line it is read from has moved`: correct the line of `docker/check-docs.sh` that reads it. To see the same lines before you push, run `bash docker/check-docs.sh` from the root of `back`; set `API_DIR` to the folder of the modules to check the values read from module code too, or the script skips them and says so.

### The `docs` workflow fails at "Build"

It runs `mkdocs build --strict`. Strict mode fails on a broken internal link, an unknown anchor, or a page missing from the
navigation. The log names the page. Run the same command locally to see it before you push.

### The workflow is green and the site did not change

The repository setting *Settings, Pages, Source* is not **GitHub Actions**. With *Deploy from a branch* the artifact the workflow
uploads is never published. Set it once; no file can do it.

### Page dates are missing or wrong in a build

The `git-revision-date-localized` plugin dates a page from its last commit, so the checkout needs the whole history. The workflow
uses `fetch-depth: 0`; a shallow clone gives wrong dates.
