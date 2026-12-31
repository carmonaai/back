# CI and shipping

Seven GitHub Actions workflows live in `back`. `ci` proves the code, in ten jobs: the cheap checks, the build and tests of every module in seven jobs side by side, the whole
stack with its smoke test, and the machine agent's tests. `check` tests a change before it reaches `main`. `docs` builds this site and publishes it. `agent-image` publishes the machine agent's image, `agent-rental-image` the one for pods rented from Lium. `engine-image-basalt` publishes the image of the basalt engine, `engine-image-vllm` the vLLM image with the bitsandbytes add-on. This page says what each one does, step by step, what the
credentials and repository settings are, and the order in which repositories have to be merged. It describes the files as
they are today; the files win if they disagree.

| Workflow | File | Runs on | Does |
|---|---|---|---|
| `ci` | `.github/workflows/ci.yaml` | every pull request, and every push to `main`, except changes that touch only `docs/**`, `mkdocs.yml` or `requirements.txt` | runs the checks, builds and tests every module, starts the stack, runs `smoke.sh` and tests the machine agent |
| `check` | `.github/workflows/check.yaml` | a push to a branch `check/**` | runs what the change against `main` can affect ([below](#the-check-workflow)) |
| `docs` | `.github/workflows/docs.yaml` | a push to `main` or a pull request that changes the docs, and a manual run | builds the site with `--strict` and checks it against the code; a push or a manual run deploys it to GitHub Pages, a pull request does not |
| `agent-image` | `.github/workflows/agent-image.yaml` | a push to `main` that changes `machine-agent/**` or the workflow file, and a manual run on `main`; never a pull request | tests the machine agent, builds its image, pushes it to `ghcr.io` and attests it; [the runbook](own-machine.md#install-the-agent-on-the-machine) pulls it by digest |
| `agent-rental-image` | `.github/workflows/agent-rental-image.yaml` | a manual run on `main` only | tests the machine agent, builds its image for pods rented from Lium, tests that image, pushes it to `ghcr.io` and attests it ([below](#the-agent-rental-image-workflow)) |
| `engine-image-basalt` | `.github/workflows/engine-image-basalt.yaml` | a push to `main` that changes `engine-images/basalt/**` or the workflow file, and a manual run on `main`; never a pull request | tests the entry point, builds the basalt engine image, runs it on the CPU in its test mode, and only then pushes it to `ghcr.io` and attests it; [the runbook](own-machine.md) verifies it |
| `engine-image-vllm` | `.github/workflows/engine-image-vllm.yaml` | a push to `main` that changes `engine-images/vllm/**` or the workflow file, and a manual run on `main`; never a pull request | builds the official vLLM image plus the bitsandbytes add-on, checks that the add-on registers, only then pushes it to `ghcr.io`, checks that the official layers are unchanged and attests it ([below](#the-engine-image-vllm-workflow)) |

## The `ci` workflow

Ten jobs, each on `ubuntu-latest` (Docker is preinstalled and Testcontainers needs a Linux runner), start together and none
waits for another. The run is green only when all ten are, and a red job says nothing about the others. The run lasts as long as its slowest job, about 7 minutes. The workflow has
`permissions: contents: read`: it only ever reads. The comment at the top of the file says what each job is for.
`push` and `pull_request` both ignore changes that touch only `docs/**`, `mkdocs.yml` or `requirements.txt`, so a prose-only
change does not spend the minutes of Testcontainers to prove that no Java changed.

| Job | Limit | What it proves |
|---|---|---|
| `checks` | 10 minutes | the pages, the copies, the alert rules and the dashboards agree with the code (steps 3 to 5); about 2 minutes |
| `test (inference-service unit)` | 15 minutes | `inference-service` passes its unit tests (steps 6 and 7); about 4 minutes |
| `test (inference-service it 1)`, `test (inference-service it 2)` | 15 minutes each | `inference-service` passes its integration tests, dealt out to the two (steps 6 and 7); about 4 minutes |
| `test (deployment-service)`, `test (gateway-service)` | 15 minutes each | the service builds and passes its tests, with the libraries it needs (steps 6 and 7); about 5 minutes each |
| `test (rest 1)`, `test (rest 2)` | 15 minutes each | every other module builds and passes its tests, dealt out to the two (steps 6 and 7); about 4 minutes each |
| `stack` | 20 minutes | the jars are packaged, and the stack starts and passes `smoke.sh`: a broken migration, a Resource/Feign mismatch or a security regression in the smoke test fails it (steps 6 and 8 to 16); about 7 minutes, or about 9 when the engine has to be compiled |
| `agent` | 15 minutes | the machine agent is formatted with `gofmt` and passes `go vet` and its Go tests (step 17); about 1 minute |

The seven test jobs are one matrix that splits `mvn -B verify` by module, because no service needs another service. Each job asks
`docker/pick-modules.sh ci <job>` for its Maven arguments, and the script reads them from the files: the modules from the root
`pom.xml`, the integration test classes from `src/test/java`. `inference-service` is too slow for one job: one runs its unit tests
(`mvn -B test`) and two run its integration test classes, dealt out by `-Dit.test`. `deployment-service` and `gateway-service` have a
job each. Every other module is dealt out to `rest 1` and `rest 2`, the services first, so a new module lands in one of them by
itself, and a new integration test class of `inference-service` in one of its two. `pick-modules-test.sh` (step 3) fails when a
module of the root `pom.xml` or an integration test class is in no job of the matrix, or in two. A library that `-am` builds again
costs seconds. A job that fails by chance is run again alone with `gh run rerun --failed`.

The checks have a job of their own so that a drift is reported in about two minutes and not at the end of the Maven run. The job `stack`
sets `COMPOSE_FILE: compose.yaml:compose.minio.yaml`, so every compose command in it uses both files.

Every action of another repository, in all seven workflows, is named by its full commit with the version in a comment, because whoever takes over that repository can move a tag; `docker/check-copies.sh` fails on a `uses:` without one. The check reads the files of this repository only, not what an action calls inside itself: `actions/upload-pages-artifact` v3, which `docs` runs, calls `actions/upload-artifact@v4` by its tag.

The table has 17 steps. Some more have no number. In `stack`, the kept image of [the simulated engine](#the-simulated-engine) is restored before step 11
and, when the restore found none, saved after step 12. Only when the Maven cache has no exact match, the test jobs and `stack` restore
a second time and `test (rest 2)` ends with `mvn -B package -DskipTests` ([the cache](#the-check-workflow)). The first column is the number this page and
[Scripts](scripts.md#scripts) call a step by, and the second is the job it is in; the
checkout, the fetch of the modules, Java and the Maven build are in more than one job. The fetch is a local action, `.github/actions/fetch-modules`, so the
jobs that need the modules all run the same code. Steps 8 to 16 are another local action, `.github/actions/stack`, which the [`check` workflow](#the-check-workflow)
runs too; in the Actions log they are inside its one step. The step column is the step's name in the workflow or in its action.

| # | Job | Step | What it runs | If it fails |
|---|---|---|---|---|
| 1 | every job | checkout | `actions/checkout` v7, with `persist-credentials: false`, clones `back` with the default token | |
| 2 | checks, test, stack | Fetch the modules | `git submodule update --init --recursive`; only when that fails, asks the GitHub API which repository the token cannot read | [the token](#the-token-for-the-modules) cannot read a repository |
| 3 | checks | Check the copies agree | `bash docker/check-copies.sh`, `check-copies-guards.sh`, `check-mcp.sh`, `check-mcp-guards.sh`, `pick-modules-test.sh` | a copy of the internal-secret guard or a shared spelling drifted, the two pins of the vLLM image differ, a `uses:` names no full commit, the tools of mcp-service and the gateway's routes disagree, a rule that picks the jobs of `check` broke, or a module or an integration test class is in no job of `ci`, or in two |
| 4 | checks | Check the docs agree with the code | `bash docker/check-docs.sh`, then `bash docker/check-docs-guards.sh` | a number, a name or a link on a page no longer matches the code: [the docs check](#the-docs-check) |
| 5 | checks | Check the rules, their tests and the dashboards | `bash docker/check-prometheus.sh`, then `bash docker/check-dashboards.sh` | an alert rule, its test or a dashboard is wrong |
| 6 | test, stack | setup-java | `actions/setup-java` v6, Temurin 25, `cache: maven` | |
| 7 | test | Build and test | `mvn -B` with the arguments of the job (see above) | a compile error or a failed test |
| 8 | stack | Package the jars | `mvn -B package -DskipTests`: the jars that the Dockerfiles copy, with no tests (the test jobs run them) | a compile error |
| 9 | stack | Generate docker/.env | writes 12 keys with fresh random values | |
| 10 | stack | Create the internal secret | `bash init-secrets.sh` in `docker/` | |
| 11 | stack | Load or build the simulated engine | `docker/sim/build.sh` with `SIM_KEEP`: loads the kept image; without a good one clones `llm-d-inference-sim` at tag `v0.11.4`, builds it and keeps it | the source is not exactly that tag |
| 12 | stack | Check the simulated engine | `bash docker/check-sim-disconnect.sh` | the patched simulator does not stop for a client that hung up |
| 13 | stack | Start the stack | `docker compose up -d --build --wait` in `docker/` | a container did not become healthy |
| 14 | stack | Smoke test | `bash smoke.sh` in `docker/` | a check failed: read the first `FAIL` |
| 15 | stack | Service logs | `docker compose logs --no-color`, only if a step failed after the stack was started | |
| 16 | stack | Stop the stack | `docker compose down -v`, always, if the stack was started | |
| 17 | agent | Test the machine agent | `docker build --target test machine-agent`: `gofmt`, `go vet` and the Go tests of the agent with the race detector | a file of the agent is not formatted (the output says `not formatted (gofmt)` and names it), or a test of the agent failed: read the first `FAIL` of the build output |

[Troubleshooting](troubleshooting.md) has a symptom, a cause and a fix for each failure above.
[Run it on your machine](../start/run-locally.md) is steps 2 to 14 for a laptop.

### The token for the modules

`back` holds 19 git submodules: the 18 Maven modules under `api/`, and `bench/`, the benchmark kit. They are private
repositories, and `GITHUB_TOKEN`, the token Actions issues, is scoped to the repository the workflow runs in, so it cannot
read a sibling. `CARMONAI_TOKEN` is a fine-grained token with `Contents: read-only` on the module repositories and on
`bench`, and not on `back`. CI does not build or run `bench`, but `git submodule update` visits it like the others.

Step 2 clones first, and a clone asks the GitHub API nothing. That matters because the token belongs to one account, and
the hourly API limit of that account is shared by every job of every run and by everything else the account does. The clone
rewrites the URL globally,
`git config --global url."https://x-access-token:${TOKEN}@github.com/carmonaai/".insteadOf "https://github.com/carmonaai/"`,
and runs `git submodule update --init --recursive`. A global setting is used because `git -c` settings may not reach the
submodule child processes. An `EXIT` trap removes the rewrite with `git config --global --remove-section` on the same key,
also after a failed clone, which keeps the token out of any later `git config --list`.

Only when the clone fails does the step walk every `url` in `.gitmodules`, ask the API for each repository, print the status
code, and stop with `CARMONAI_TOKEN cannot read <repository> (HTTP <code>)` for the first one that does not answer 200. A 403
or 429 whose answer names a rate limit is reported so: the clone failed and the API limit of the account is used up, so the
token's access could not be checked: run the job again later. When every repository answers 200 the step says
`the clone of the modules failed, yet the API answered 200 for every repository in .gitmodules`, and git's message above it names the cause. A 200 shows that the token sees the repository, not that it may read its contents.

A module added to `back` but not to the token's list fails here, at the clone, instead of minutes later inside a Maven
error that says nothing about permissions. Adding a repository to the token's list is done in the token's settings on GitHub,
not in this repository ([Add a service](add-a-service.md#1-the-two-repositories) says when a new module needs this).

### The copies check

A library holds a contract and no behaviour, so the guard of the internal endpoints (`InternalToken`) is copied into eight
services, and a few names are spelled in two or more services: the secret header, the API-key alphabet and prefix, the Valkey
keys, the identity headers and the model id shape. One image is pinned twice and the check holds the two alike: the `FROM` of
`engine-images/vllm/Dockerfile` and the default of `carmona.deployment.engine.image`. `check-copies.sh` reads source files only, with no JDK and no Docker, and
fails naming the file when a copy differs or a spelling moved, so drift shows in seconds and not as a 401 in the smoke test.
`check-copies-guards.sh` breaks one thing at a time in a scratch copy and shows that each check fails on it.

The same step runs `check-mcp.sh`, which compares the calls of the tools of mcp-service with the `mcp` metadata of the
gateway's routes, and `check-mcp-guards.sh`, which shows that each of its checks fails ([MCP](../services/mcp.md#the-tools)).

### The docs check

The pages state numbers and names that the code owns: how many modules, services and alert rules there are, the API-key prefixes, the
body caps, the rate limits, the `Retry-After` of a refusal, the names of the alerts. `check-docs.sh` reads each of them from the
code (a yaml file, a Java constant, `.gitmodules`, the compose file, the rules file) and looks for it on the page that states it,
never the other way round, so a change in the code that leaves a page behind fails here and not in a review. It checks six things:

1. every link of the form `.../blob/main/<path>` or `.../tree/main/<path>` that points into this repository finds its path in the checkout;
2. every alert of `docker/prometheus/rules.yml` is a row and a heading of [Alerts](alerts.md), and every row names a rule;
3. the counts (modules, services, libraries, compose services, alerts, groups, recording rules) are the ones the code has, on the pages that state them, in digits or in words;
4. a short list of values that were wrong once, each read from the code and required on the row that states it: the key prefixes, the batch file retention, the two body caps of the gateway, its rate limits, the requests per minute and the calls in flight of each tier, and the `Retry-After` of its refusals;
5. every page of `docs/` except `docs/internals/` is in the `nav` of `mkdocs.yml`;
6. the image name that `agent-image.yaml` pushes, and its repository and workflow, are the ones [the runbook](own-machine.md#install-the-agent-on-the-machine) pulls and verifies.

The modules are private. In the job `checks` of the `ci` workflow they are checked out and everything runs. In the `docs` workflow they are not, so the script prints
`modules not checked out: the checks that read module code are skipped` and runs the rest: the links outside `api/`, the alerts, the counts and the
nav. That is the only run a docs-only change gets, because `ci` ignores those changes. `API_DIR` points the script at another checkout of the modules.
`check-docs-guards.sh` copies the repository and the modules to a scratch folder, makes one break at a time (a dead link, an alert missing from the page,
a wrong count, a wrong prefix, a page missing from the nav, among others) and shows that the check fails on each one and passes on the untouched copy.

### The rules and the dashboards

`check-prometheus.sh` runs `promtool` in the pinned Prometheus image on the config, the rules and `rules.test.yml`, and checks
that the replicated jobs are discovered by DNS. `check-dashboards.sh` checks the three dashboard files: valid JSON, unique ids,
every expression parsed by `promtool`, and every `carmona_` metric they name found in the Java source, which is why the modules
must be fetched first. Neither needs the stack or a `.env`. [Observability](observability.md#what-checks-the-rules-and-the-dashboards)
says what they prove.

### The generated environment file

Step 9 writes `docker/.env` with 12 keys, each fresh on every run and stored nowhere: `DB_NAME`, `DB_USER`, `DB_PASSWORD`,
`VALKEY_PASSWORD`, `ENGINE_API_KEY`, `JWT_PRIVATE_KEY`, `GRAFANA_ADMIN_PASSWORD`, `MINIO_ROOT_USER`, `MINIO_ROOT_PASSWORD`,
`STORAGE_BUCKET`, `STORAGE_ACCESS_KEY` and `STORAGE_SECRET_KEY`. The last five are for the MinIO overlay that the batch section
of `smoke.sh` needs. `VLLM_API_KEY` is not written, because only `compose.gpu.yaml` reads it and CI does not use that overlay.

This list has been wrong before, and the failure is the one to remember. `compose.yaml` read `GRAFANA_ADMIN_PASSWORD` for a
while before the workflow wrote it, and `docker compose up` stopped at variable interpolation, with the message
`set in .env`, before a single container started. Every variable of the compose files is read as `${NAME:?set in .env}`, so
**a new variable in a compose file that the workflow does not write breaks the stack step for everyone.** The message is
readable; the cure is one line in step 9.

### The simulated engine

The default engine is not a model. It is upstream's `llm-d-inference-sim` v0.11.4 plus two patches in `docker/sim/`, built into
a local image that compose never pulls (`pull_policy: never`). Its image is kept from run to run, as a `docker save` file in the
Actions cache, under a key that is a hash of all of `docker/sim/`: a changed patch, `Dockerfile` or tag (`build.sh` holds it) is
another key, and no near match is ever loaded. Step 11 loads that file. When there is none, or it cannot be loaded, `build.sh`
clones the tag with `--depth 1`, builds the image and writes the file; it hashes the Go sources and refuses any tree that is not
exactly `v0.11.4`. The file is saved to the cache only after step 12. A run of a branch can read what a run of `main` saved and
cannot write into `main`'s cache (a rule of GitHub's cache), so a branch cannot put an engine into `main`. Step 12 runs on a
loaded image as on a built one and is the patches' own live check: a hang-up stops the generation, usage arrives on every chunk, and the
timing report appears with its flag and not without it. The simulator's Go tests (`SIM_TEST=1`) are too long for CI and are not run there.

### Starting the stack and the smoke test

Steps 13 and 14 run in `docker/`. `--wait` is what makes the smoke test meaningful: `smoke.sh` sends real requests through
`localhost:8080` at once. GitHub's runners have no GPU, so the smoke test uses its defaults, `MODEL=carmona/qwen3-4b` and
`ENGINE=sim`. Step 15 runs only when something failed after the stack started, and step 16 runs
`docker compose down -v` even then, so the volumes go with the containers and no run inherits another's state.

## The `check` workflow

`check.yaml` tests a change before it reaches `main`. A push to a branch named `check/<name>` runs only what the change against `main` can
affect, and `ci` still runs everything after every push to `main`. Its permissions are `contents: read`, and a newer push to a branch cancels the run before it.

| Job | Limit | Runs | What it does |
|---|---|---|---|
| `pick` | 5 minutes | always | fetches the modules and asks `docker/pick-modules.sh` what the change can affect |
| one per picked module | 20 minutes | when a module is picked | `mvn -B verify` on the module with its libraries; `inference-service` and `deployment-service` are one job for the unit tests and up to three for the integration test classes |
| `checks` | 10 minutes | always | steps 3 to 5 above |
| `stack` | 20 minutes | when the change can touch a call between two services | steps 6 and 8 to 16 above |
| `agent` | 15 minutes | when `machine-agent/**` changed | step 17 above |

What `pick-modules.sh` picks:

| The change | Modules | `stack` |
|---|---|---|
| a module pointer | that module, the modules whose `pom.xml` names it and those whose tests open a file of it, and so on | if it is a library, or a `pom.xml` or a `src/main/resources` file of it changed |
| `docs/**`, `mkdocs.yml`, `requirements.txt` | those whose tests name the changed file | no |
| `machine-agent/**` | none | no |
| `docker/check-*.sh` | none | yes |
| anything else: the root `pom.xml`, `.github/**`, the rest of `docker/`, a path no rule names | every module | yes |

The Maven jobs of `ci` and `check` start from one cache, which only the job `test (rest 2)` of `ci` saves and every other job only reads: it ran tests, so it
holds what surefire downloads to run them, and before it saves a new cache it resolves the dependencies of the other jobs too. `setup-java` restores
it when the `pom.xml` files and `ci.yaml` are the ones `main` has built. When they are not, a second step restores the newest one, so that the jobs of
a run do not all download everything at once, which the package registry answers with `429`.

## The `docs` workflow

`docs.yaml` publishes this site with GitHub's Pages artifact flow: configure, upload, deploy. It does not use
`mkdocs gh-deploy`. The reason is in the file: commits pushed by a workflow with the default token do not trigger a Pages
build, so pushing to a `gh-pages` branch from the workflow would publish nothing. The artifact flow deploys the site directly,
with no second branch and no push.

- **Triggers.** A push to `main` or a pull request that touches `docs/**`, `mkdocs.yml`, `requirements.txt` or the workflow file, and
  `workflow_dispatch`, so the site can be rebuilt from the Actions tab without an empty commit. A pull request builds and checks and
  publishes nothing: the Pages steps and the `deploy` job skip on that event, so a broken link in a pull request fails before the merge.
- **Permissions.** `contents: read`, `pages: write` and `id-token: write`. The last is the token that `deploy-pages` trades for a
  deployment. Anything not listed is `none`, which is why `contents: read` is written out.
- **Concurrency.** Group `pages`, `cancel-in-progress: false`: one deployment at a time, and one in flight is never cancelled,
  because a half-deployed site is a broken site. A pull request has a group of its own, so its run never replaces a deployment that is waiting.
- **Job `build`.** `actions/checkout` v4 with `fetch-depth: 0`, `actions/setup-python` v5 on Python 3.12 with the pip cache,
  `pip install -r requirements.txt`, `bash docker/check-docs.sh` ([the docs check](#the-docs-check), without the modules),
  `actions/configure-pages` v5, `mkdocs build --strict`, then `actions/upload-pages-artifact` v3 with the folder `site`. `fetch-depth: 0` is not optional: the
  `git-revision-date-localized` plugin dates every page from its last commit, and a shallow clone has no history to read.
  `--strict` turns a broken internal link, an unknown anchor or a page missing from the navigation into a failure.
- **Job `deploy`.** Needs `build`, skips on a pull request, runs in the environment `github-pages` and calls `actions/deploy-pages` v4.
- **One repository setting.** *Settings, Pages, Build and deployment, Source* must be **GitHub Actions**. Nothing in the file can
  set it. The other choice, *Deploy from a branch*, is what `gh-deploy` is for, and the two are mutually exclusive.

`requirements.txt` pins `mkdocs`, `mkdocs-material`, `mkdocs-minify-plugin` and
`mkdocs-git-revision-date-localized-plugin` to exact versions, so the site builds the same on a laptop and in CI. To check a
change before you push it, install them and run the command CI runs, `mkdocs build --strict`, with the full git history present.

## The `agent-image` workflow

`agent-image.yaml` publishes the image of the machine agent (`machine-agent/`) on GitHub's container registry, so that a machine never needs this repository. [The runbook](own-machine.md#install-the-agent-on-the-machine) pulls it by digest and verifies it.

- **Triggers.** A push to `main` that changes `machine-agent/**` or the workflow file, and `workflow_dispatch`, which the job refuses off `main`. Never a pull request: a fork must not publish.
- **Permissions.** `contents: read`, `packages: write`, `id-token: write` and `attestations: write`. One run publishes at a time and none is cancelled.
- **One job, `publish`,** with a 15-minute limit. In order: checkout without submodules; `docker build --target test machine-agent`, so no image comes from code that is not formatted or fails `go vet` or the race-detector tests; login to `ghcr.io` with the workflow's own `GITHUB_TOKEN` on standard input; the runtime image for `linux/amd64` with the labels `source`, `revision`, `title` and `description` (no `licenses`: the repository has no licence file); a push as `<owner>/machine-agent:<commit>` and `:main`, and never `latest`; the digest the registry holds (the job fails if there is none); build provenance for that digest, pushed to the registry; the reference and the verify command in the run's summary.
- **No third-party code.** Plain `docker` and two actions of GitHub's own, `actions/checkout` and `actions/attest-build-provenance`, each pinned by full commit SHA with its version in a comment, because the workflow can write packages.
- **Visibility.** A package that a workflow creates with its own `GITHUB_TOKEN` [takes the visibility of the repository](https://docs.github.com/en/packages/managing-github-packages-using-github-actions-workflows/publishing-and-installing-a-package-with-github-actions), and `back` is public, so `machine-agent` is public from its first push, a machine pulls it with no login, and it cannot be made private again. That needs an organization that allows public packages. Where it does not, the package is born private and a pull answers `denied` until an owner of the organization allows public packages and makes this one public on its settings page.

## The `agent-rental-image` workflow

`agent-rental-image.yaml` publishes the image of the agent for a pod rented from Lium, which is reached over the open internet (`machine-agent/Dockerfile.rental`): Ubuntu 24.04 by digest, the docker engine, the NVIDIA container toolkit, the agent and an ssh server, with the entry script `rental-start.sh`. [TLS mode](own-machine.md#tls-mode-for-a-machine-reached-over-the-open-internet) says what the agent does inside it.

- **Trigger.** `workflow_dispatch` only, which the job refuses off `main`. It has no push trigger on purpose: publishing this image is a decision, not a side effect of a change in `machine-agent/`. `docker/check-copies.sh` fails when a push trigger stands in the file.
- **Pins.** The Dockerfile names the base by digest, writes every package of its install line as `name=exact-version` and checks the two repository keys by sha256. A step of the workflow, and the same two greps in `docker/check-copies.sh`, fail a package without `=`. A version that leaves its repository makes the build fail loudly; the fix is to bump the line from the repository's own index.
- **The GPU setting.** The build sets the NVIDIA toolkit to [`no-cgroups = true`](own-machine.md#tls-mode-for-a-machine-reached-over-the-open-internet) and fails when its configuration file does not hold that line afterwards. `docker/check-copies.sh` fails when either step is gone from the Dockerfile.
- **The job** is the one of `agent-image`: tests first (`docker build --target test machine-agent`), then the check of the pins above, login with the workflow's token, the build of `machine-agent/Dockerfile.rental` for `linux/amd64`, `machine-agent/rental-ssh-test.sh` on that image before anything is pushed (the ssh server, no host key in any layer, `docker-init` as process 1, `docker stop`), a push as `<owner>/agent-rental:<commit>` and `:main` and never `latest`, the digest the registry holds, build provenance for it, and the reference and the verify command in the summary. The limit is 30 minutes.
- **Visibility.** The package `agent-rental` is public from its first push, on the same condition as [`machine-agent`](#the-agent-image-workflow).

## The `engine-image-basalt` workflow

`engine-image-basalt.yaml` publishes the image of the basalt engine (`engine-images/basalt/`), the second engine besides vLLM, on GitHub's container registry. The image holds no model and no secret: the machine agent downloads the model into a volume and passes the key in the environment, and the image's entry point turns both into a basalt command line. The workflow is a copy of `agent-image`, with the differences below.

- **Triggers, permissions, concurrency.** The same as `agent-image`, for the paths `engine-images/basalt/**` and the workflow file: a push to `main`, a manual run that the job refuses off `main`, never a pull request, and one run at a time in the group `engine-image-basalt`.
- **One job, `publish`,** with a 40-minute limit. In order: checkout; the entry point's unit tests on Linux (`python3 -m unittest discover -s engine-images/basalt`); login to `ghcr.io`; the image for `linux/amd64` with the labels `source`, `revision`, `title` and `description`, built on the CUDA 13.0.2 runtime image pinned by digest, from the basalt 0.8.0 release archive pinned by its sha256 (the build fails on a mismatch and on a missing licence file), with the Python packages that the archive's lock file pins; **the smoke test**; the push as `<owner>/engine-basalt:<commit>` and `:main`, and never `latest`; the digest the registry holds; build provenance; the reference and the verify command in the run's summary.
- **The smoke test** runs before anything is pushed, so a red step leaves the registry as it was. It starts the image on the CPU with `--mock` (basalt's scripted engine, no model file), a key made for the run and masked in the log, and two slots. Then it asserts what the platform's probe and the gateway read: `/health` answers 200 within 60 seconds; `/v1/models` without the key answers 401, and with it lists exactly one model, `smoke/model`, with a numeric `context_length`; a chat completion answers with and without a stream, and the stream ends with a usage chunk and `[DONE]`; `/metrics` asked as `text/plain` carries `basalt_requests_running`, `basalt_requests_waiting`, `basalt_prompt_tokens_total`, `basalt_generation_tokens_total`, `basalt_prefix_cache_query_tokens_total` and `basalt_prefix_cache_hit_tokens_total`; the container's log does not hold the key. The container is removed whatever the result.
- **What it does not prove.** The runner has no GPU, so `bin/basalt`, the real engine, is never run there: nothing about loading a model, speed, memory or a GPU fault. A mock is ready at once, so "503 while loading" is not asserted, and it reports its own context length, not the configured one.
- **Visibility.** The package `engine-basalt` is public from its first push, on the same condition as [`machine-agent`](#the-agent-image-workflow).

## The `engine-image-vllm` workflow

`engine-image-vllm.yaml` publishes the image of `engine-images/vllm/` on GitHub's container registry: the official vLLM image, named by its digest, plus the two wheels that `requirements.txt` pins by sha256, `vllm-bnb-plugin` and `bitsandbytes`. The official image cannot load a pre-quantised bitsandbytes copy; the add-on can. The image holds no model and no secret.

- **Triggers, permissions, concurrency.** The same as `agent-image`, for the paths `engine-images/vllm/**` and the workflow file: a push to `main`, a manual run that the job refuses off `main`, never a pull request, and one run at a time in the group `engine-image-vllm`.
- **One job, `publish`,** with a 60-minute limit. In order: checkout; room for the base image (SDKs of the runner that the run has no use for are removed, and containerd moves to `/mnt` when that disk has more room) and Docker's containerd image store; login to `ghcr.io`; the image for `linux/amd64` with the labels `source`, `revision`, `title` and `description`, as one manifest with no BuildKit provenance; **the smoke test**; the push as `<owner>/engine-vllm:<commit>` and `:main`, and never `latest`; the digest the registry holds; **the layer check**; build provenance; the reference in the log, and with the verify command in the run's summary.
- **The smoke test** runs before anything is pushed, so a red step leaves the registry as it was. In the image it imports `vllm_bnb_plugin` and `bitsandbytes` and calls the add-on's `register()`. vLLM calls that function in every engine start, so one that raises would break every launch on this image.
- **The layer check** reads both manifests from their registries: the pushed image has to start with the layers of the official `linux/amd64` image, under the same digests, so that a machine that holds the official image fetches only what is added. That is why the run uses the containerd image store, which pushes a pulled layer as it was pulled. A difference fails the run before the attestation; the image is then in the registry under its tags, with no provenance.
- **What it does not prove.** The runner has no GPU: nothing about loading a bitsandbytes copy, its memory or its speed.
- **Visibility.** The package `engine-vllm` is public from its first push, on the same condition as [`machine-agent`](#the-agent-image-workflow).

## The merge order

Ordering across repositories is the one thing a green workflow cannot prove: each repository can pass on its own branch while
the combination is still broken.

1. **The library repository** (`api/account`, `api/auth`, `api/organization`, `api/model`, `api/deployment`, `api/usage`,
   `api/billing`) comes first. It is the contract the service and its callers compile against.
2. **The service repository** (`api/account-service`, and so on) comes second. It depends on the library at `${project.version}`.
   `inference-service`, `batch-service`, `gateway-service` and `mcp-service` have no library.
3. **The pointer commit in `back`** comes last. It moves the submodule pointers, and nothing else in `back` has to change when a
   module does.

The reason is mechanical. The fetch step checks out the exact commit a pointer names, and Maven resolves the libraries from the reactor
of the same run: there is no `mvn install` and no package registry. A pointer that names a service commit whose library commit
is not merged yet gives a fresh clone that cannot build, even though every repository is green on its own, and the failure
appears in CI of `back`, not in the pull request that caused it.

## Why it is like this

**One workflow, not one per module.** 18 modules with 18 workflows would be 18 places to keep a Java version in step. The
integration test that matters needs all the modules at once, and only `back` sees them all.

**Ten jobs that wait for nobody.** The checks read files and answer in about two minutes, so a page or a copy that drifted is told at once, and a red
check does not hide whether the build would have passed. The machine agent's tests need neither the modules nor Maven. The Maven build is cut in seven jobs, because the modules do not depend on each other and
one JVM per module run one after another was the longest part of the run. Ten is what is left well under the twenty jobs that the account runs at once. The stack needs the jars and not the test results, so it packages them itself and does not wait for the tests.
No job `needs` another and there is no summary job: a run is green only when every job is. The simulated engine is loaded or built in `stack` and not in a job of its own,
because the stack steps run the image that step makes, and jobs do not share Docker images. Keeping that image between runs saves the time of compiling it. There is no `-T` and no parallel fork: the runner has four vCPUs, shared with the test containers, and the tests that depend on timing fail more often when it is loaded.

**The full stack on every pull request.** Starting the stack and running `smoke.sh` takes minutes. It is the only check that
catches a broken migration, a route predicate that no longer matches its path, or a filter that stopped stripping a header.

**Fresh secrets, and `persist-credentials: false`.** No run depends on a stored secret that has to be rotated, no run inherits another
run's state, and the one long-lived secret is a read-only token.

## What would change it

- **A variable check.** The generated `.env` and the compose files agree by hand. A check that compares the variables compose
  interpolates with the ones step 9 writes would catch the failure above at the source.
- **A published library.** Libraries resolve from the reactor, which is why the merge order is strict. A package registry would
  make a pointer commit buildable on its own, at the cost of a publishing step.
- **GPU coverage.** The runners have no GPU, so `bench.sh` and `batch-bench.sh` do not run in CI.
- **A token that does not belong to one account.** `CARMONAI_TOKEN` is a fine-grained token, so it belongs to the account that made it
  and stops working with it. A GitHub App installation token would not.

## Where to look

- [ci.yaml](https://github.com/carmonaai/back/blob/main/.github/workflows/ci.yaml): the whole `ci` workflow.
- [check.yaml](https://github.com/carmonaai/back/blob/main/.github/workflows/check.yaml) and [pick-modules.sh](https://github.com/carmonaai/back/blob/main/docker/pick-modules.sh): the check of a branch and the rules that pick its jobs.
- [docs.yaml](https://github.com/carmonaai/back/blob/main/.github/workflows/docs.yaml): the site build and its one setting.
- [agent-image.yaml](https://github.com/carmonaai/back/blob/main/.github/workflows/agent-image.yaml): the agent's image, its attestation and its visibility.
- [engine-image-basalt.yaml](https://github.com/carmonaai/back/blob/main/.github/workflows/engine-image-basalt.yaml): the basalt engine image, its smoke test and its attestation.
- [engine-image-vllm.yaml](https://github.com/carmonaai/back/blob/main/.github/workflows/engine-image-vllm.yaml): the vLLM image with the bitsandbytes add-on, its two checks and its attestation.
- [pom.xml](https://github.com/carmonaai/back/blob/main/pom.xml): the 18 modules in dependency order, the order the reactor builds them in.
- [.gitmodules](https://github.com/carmonaai/back/blob/main/.gitmodules): the 19 repositories the token must read.
- [check-docs.sh](https://github.com/carmonaai/back/blob/main/docker/check-docs.sh) and [check-docs-guards.sh](https://github.com/carmonaai/back/blob/main/docker/check-docs-guards.sh): the docs check and the proof that it can fail.
- [smoke.sh](https://github.com/carmonaai/back/blob/main/docker/smoke.sh): what step 14 asserts.
