# Run the stack on an own machine

This page is for the person who runs the stack and has a computer with a GPU of their own. It shows how to put the machine agent on that computer, point a stack at it, check that the machine is offered, and free a machine whose hold is stuck. Why the agent and the pipeline are built this way is in [ADR 0011](../decisions/0011-a-machine-is-driven-by-an-agent-that-starts-one-allowed-engine.md) and [ADR 0012](../decisions/0012-a-launch-is-a-row-that-a-pull-job-drives.md). The addresses on this page are from the documentation range `192.0.2.0/24`. Use your own.

## Before you start

- The machine runs Docker with GPU support, and the computer that runs the stack reaches it over a private network that encrypts its own traffic. The agent speaks plain `http`, so that network is all that stands between the open internet and the agent's key. A machine that is reached over the open internet runs the agent in [TLS mode](#tls-mode-for-a-machine-reached-over-the-open-internet) instead. The Hugging Face token of a gated model, when a launch has one, travels in the body of the download request inside that private link and nowhere else.
- The machine is a Linux machine with Docker Engine 28.0.0 or newer. The agent runs on the machine's own network and the engine's port is published on loopback, which an older release does not close to hosts on the same local network ([Docker's warning](https://docs.docker.com/engine/network/port-publishing/)).
- The rule is one backend stack per machine. The audit stops every engine of the platform's shape that its own database does not know, so a second stack on the same machine would stop the first one's engines.
- Your real values go in your own `docker/.env`, which git ignores, and in no file of the repository: not the machine's addresses, not its name, not its place. Every address below is a placeholder.
- A stack with no machine needs none of this. `deployment-service` reads the two secret files and the machine's settings only when a machine is configured.

## Make the keys

On the computer that runs the stack:

```bash
cd docker
bash init-secrets.sh
```

The script makes `secrets/agent_key` and `secrets/engine_key_seed` next to the two older files, and never overwrites a file that exists. Only `agent_key` goes to the machine. Copy it through a channel you trust; the next section says where it goes and who owns it. `engine_key_seed` stays where it is: the backend derives the key of each engine from it.

## The driver the engine needs

The machine's NVIDIA driver has to run the pinned engine image, `vllm/vllm-openai:v0.35.0`, which is built on CUDA 13.2. The [image with the bitsandbytes add-on](#install-the-agent-on-the-machine) is built on it and asks the same driver. A GeForce or Titan card needs a driver that reports CUDA 13.2: 595.45.04 or newer ([NVIDIA's release notes](https://docs.nvidia.com/cuda/archive/13.2.0/cuda-toolkit-release-notes/index.html)). The image's own start check also lets data-center and workstation cards through on the 535, 570, 580 and 590 driver branches; none of those is proven with this engine.

## Install the agent on the machine

The machine needs Docker and nothing of this repository: no checkout, no clone and no copy of the code goes there. The agent is one small public image that the workflow [`agent-image`](ci.md#the-agent-image-workflow) tests, builds and attests, and that GitHub's container registry (`ghcr.io`) holds. The machine pulls it by its digest.

**1. Take the reference.** It is in the summary of the latest run of `agent-image` on `main` (the Actions tab of `back`), and on the package `machine-agent` of the organization. Always write it with its digest, `ghcr.io/carmonaai/machine-agent@sha256:<digest>`. The registry also shows the tags `main` and the commit, which are for reading: a tag can move, so never run one on a machine.

**2. Verify it**, from any computer that has `gh` and is signed in to GitHub (`gh auth login`). The machine does not need `gh`:

```bash
gh attestation verify oci://ghcr.io/carmonaai/machine-agent@sha256:<digest> \
  --repo carmonaai/back \
  --signer-workflow carmonaai/back/.github/workflows/agent-image.yaml
```

The command exits 0 only when GitHub's signed record says that this digest was built from this repository by this workflow. Any other result means: do not run it.

**3. Pull it on the machine**, by the same digest. The package is public, so the pull needs no login and no token on the machine:

```bash
AGENT_IMAGE=ghcr.io/carmonaai/machine-agent@sha256:<digest>
docker pull "$AGENT_IMAGE"
```

A pull that answers `denied` means the package is private after all; [the workflow](ci.md#the-agent-image-workflow) says when that happens and who can change it.

**4. Put the key on the machine.** The container runs as root with one capability added back, `DAC_READ_SEARCH` (step 5), so it can read the key file whoever owns it. The file keeps mode `0400` and may belong to you or to `65532`. There are two ways to place it, and you need one.

*You are root on the machine*. The file belongs to `65532`, mode `0400`:

```bash
sudo install -d -m 0755 /etc/carmona
sudo install -m 0400 -o 65532 -g 65532 agent_key /etc/carmona/agent_key
KEY_FILE=/etc/carmona/agent_key
```

*You are not root.* The file belongs to you, mode `0400`, in a folder that only you can enter. Nothing is chowned and no `sudo` is needed.

```bash
install -d -m 0700 "$HOME/.carmona"
install -m 0400 agent_key "$HOME/.carmona/agent_key"
KEY_FILE=$HOME/.carmona/agent_key
```

**5. Start it**, with the machine's address on the private network in place of `192.0.2.10`. `ENGINE_IMAGE` is the `image:` line of `docker/compose.gpu.yaml` with its `@sha256` digest: read it on the computer that runs the stack and paste it here, because the machine never has the file.

```bash
ENGINE_IMAGE=<the image: line of docker/compose.gpu.yaml, with its @sha256 digest>
BASALT_IMAGE=<the basalt image with its @sha256 digest, see "An engine image of basalt" below>

docker run -d --name carmona-machine-agent --restart unless-stopped \
  --network host \
  -v /var/run/docker.sock:/var/run/docker.sock \
  -v "$KEY_FILE":/run/secrets/agent_key:ro \
  -v carmona-hf-cache:/cache \
  -e AGENT_LISTEN=192.0.2.10:7870 \
  -e AGENT_ENGINE_BIND=192.0.2.10 \
  -e AGENT_ALLOWED_IMAGES="$ENGINE_IMAGE,basalt=$BASALT_IMAGE" \
  --group-add "$(getent group docker | cut -d: -f3)" \
  --cap-drop ALL --cap-add DAC_READ_SEARCH --user 0:0 --read-only --security-opt no-new-privileges \
  "$AGENT_IMAGE"
```

What each line does:

- `--network host` puts the agent on the machine's own network. It serves the engine's port itself, and the engine behind it is published on loopback, which a container on Docker's bridge network cannot reach. A listener on the host's network is filtered by the machine's own firewall, unlike a port that Docker publishes: 7870 and 8000 may have to be allowed from the private network.
- `AGENT_LISTEN=192.0.2.10:7870` is the address of the agent's API, and with `--network host` nothing else limits who reaches it. The agent speaks plain `http` and a download carries the Hugging Face token in its body, so it must be the address of the private network. An empty host or `::` stops the agent at start, and so does `0.0.0.0` unless `AGENT_ENGINE_BIND` is a loopback address.
- `AGENT_ENGINE_BIND` is the address the engine's port 8000 is served on, never `0.0.0.0`. Use the same address as above. The engine itself is published on `127.0.0.1` only, and the agent serves port 8000 of this address with [its door](#the-engines-port) in front, so the engine's control routes, which ask no key (`/pause`, `/abort_requests` and others), cannot be reached from the network. An address that is not the machine's own stops the agent at start. With a loopback address there is no door: the engine is published on it as it is, and the network does not reach it.
- `-v carmona-hf-cache:/cache` is the cache that the agent downloads models into and that the engines read from. The name must equal `AGENT_CACHE_VOLUME` if you change that setting.
- `AGENT_CACHE_DIR` is where the agent sees that volume inside its own container. It is `/cache` unless you set it, and must be an absolute path, so the run line does not set it.
- `--user 0:0` with `--cap-add DAC_READ_SEARCH`: the volume belongs to root, and root without that capability cannot read a key file of mode `0400` that belongs to another user. No chown and no `sudo`. `--cap-drop ALL` stays, so this is the one capability the agent holds.
- `AGENT_ALLOWED_IMAGES` is the list of engine images the agent will start, separated by commas, each written with its digest and each at most once. An entry is `kind=reference`, where the kind is `vllm`, `basalt`, `llamacpp` or `omni`; a bare entry is vLLM. The agent reads the kind from the image, never from a request: it picks the flags the agent accepts for that engine and the command it gives the container. A machine that serves only vLLM leaves the other entries out. The key the engine gets has the name of its kind: `VLLM_API_KEY` for vLLM, basalt and omni, `LLAMA_API_KEY` for llamacpp, and the agent refuses the other name on that kind's image. The image of a kind must be the same image as the stack's setting for it: for vLLM `carmona.deployment.engine.image`, which defaults to the line of `docker/compose.gpu.yaml`, and, on a machine that is to serve [bitsandbytes copies](../services/catalog.md#bitsandbytes-copies), a second `vllm` entry that equals `carmona.deployment.engine.bitsandbytes-image`; for basalt `carmona.deployment.engine.images.basalt`, which the shipped configuration pins to one digest, so the machine's list must carry the same entry (the reference is in `application.yaml` of deployment-service) or a launch of the basalt preset fails at the machine. The entry `llamacpp=reference` is the llama.cpp server image, a digest of an image index, and it must equal `carmona.deployment.engine.images.llamacpp`; the shipped configuration pins the llama.cpp `server-cuda12` image of tag `b13326` there, so the machine's list must carry the same entry (the reference is in `application.yaml` of deployment-service) or a launch of a GGUF model fails at the machine. An operator who sets the setting empty turns GGUF off. The entry `omni=reference` is a vLLM-Omni image, which makes pictures: it must equal `carmona.deployment.engine.images.omni`, which is empty as shipped, so the platform sends no machine such an engine until it is set. Its arguments are `--revision`, `--served-model-name`, `--host`, `--port`, `--max-generated-image-size` and `--default-sampling-params` (the steps, 1 to 50, and the guidance, 0.0 to 20.0, in one fixed text), all required: the engine's own defaults, pictures of 8K and 50 steps, are wrong for the models offered. Two more are optional and take one value each: `--dtype float16` (files stored in float16 run as they are stored) and `--diffusion-load-format diffusers` (the engine's generic loader, for a model class it has no code of its own for, and for [F16 files of SDXL](../services/catalog.md#image-models-by-name) whose picture decoder runs in 32 bits). An entry with another kind, a reference twice, or no digest stops the agent at start, and the message names the variable and never its value. **Update the agent before the backend**: an agent built before the kinds does not know the prefix.
- `AGENT_MORE_IMAGES` is a second list of engine images, optional, with the form and the checks of `AGENT_ALLOWED_IMAGES`; a reference appears once in the two lists together. The two make up the agent's allow list: it starts the images of both and names both in its status, those of `AGENT_ALLOWED_IMAGES` first. An image of this second list is pulled only when an engine or a download asks for it, and it does not count for [the pull at start](#the-image-pull), so a machine that pulls at start can still run an engine of another kind later. An empty value is the same as none. An agent built before the variable ignores it.
- The Docker socket is root on this machine. [ADR 0011](../decisions/0011-a-machine-is-driven-by-an-agent-that-starts-one-allowed-engine.md) says what limits the agent and what whoever holds `agent_key` can still do. Keep `--cap-drop ALL`, `--read-only` and `--security-opt no-new-privileges` where your machine allows them. They have not been tried on every kind of machine.

**An engine image of basalt.** Besides vLLM's official image, the platform builds two public images of its own: the basalt engine's and [vLLM with the bitsandbytes add-on](#install-the-agent-on-the-machine). The basalt one is `ghcr.io/carmonaai/engine-basalt`, with the workflow [`engine-image-basalt`](ci.md#the-engine-image-basalt-workflow). It is named by its digest, never by a tag: the one that [`engine.images.basalt`](configuration.md#deployment-service) holds, which a newer run of the workflow does not change. An entry that names it takes the form `basalt=<reference>`; write the prefix every time, because a bare entry is vLLM. Verify it the same way, from any computer with `gh`, before it is allowed on a machine:

```bash
gh attestation verify oci://ghcr.io/carmonaai/engine-basalt@sha256:<digest> \
  --repo carmonaai/back \
  --signer-workflow carmonaai/back/.github/workflows/engine-image-basalt.yaml
```

The package is public [from its first push](ci.md#the-engine-image-basalt-workflow), and a pull that answers `denied` means it is private after all. The image holds no model and no secret. The agent downloads the model files with the download routes below, then starts the image with a command it builds itself: the path of the model file inside the cache is made from the repository, the revision and a file name of the request, never a path from the request, and the container gets the engine key and no Hugging Face token. The setting `carmona.deployment.engine.basalt-mock` makes the engine answer without a model, for tests and walks only; the service does not start with it on outside the profile `test` or `walk` ([Configuration](configuration.md)).

**vLLM with the bitsandbytes add-on.** A [bitsandbytes copy](../services/catalog.md#bitsandbytes-copies) runs on a second vLLM image, `ghcr.io/carmonaai/engine-vllm`: the official image with the add-on, built by the workflow [`engine-image-vllm`](ci.md#the-engine-image-vllm-workflow). Only a machine that is to serve such copies needs it. Add the reference of [`engine.bitsandbytes-image`](configuration.md#deployment-service) to `AGENT_ALLOWED_IMAGES` as a further `vllm=` entry, or to `AGENT_MORE_IMAGES` on a machine with `AGENT_PULL_AT_START=1`, which takes one entry. Without it a launch of such a copy fails with `image_not_allowed`, and a change of model to one is `machine_too_old`. A machine that has the official image fetches only about 50 MB more, since the other layers are the same. Verify it before it is allowed, from any computer with `gh`:

```bash
gh attestation verify oci://ghcr.io/carmonaai/engine-vllm@sha256:<digest> \
  --repo carmonaai/back \
  --signer-workflow carmonaai/back/.github/workflows/engine-image-vllm.yaml
```

**6. Check it** from the computer that runs the stack, so that you test the link too. The first call sends the key through a file on standard input, so that it never appears on a command line:

```bash
curl -s -K - http://192.0.2.10:7870/v1/status <<< "header = \"Authorization: Bearer $(cat agent_key)\""
curl -s -o /dev/null -w '%{http_code}\n' http://192.0.2.10:7870/v1/status
curl -s -o /dev/null -w '%{http_code}\n' http://192.0.2.10:8000/version
```

Run them from `docker/secrets/` on the computer that runs the stack, where `agent_key` is. The first answers `{"version":"3","images":[...],"engine":null,"download":true,"diskFreeBytes":...,"machine":{...},"flags":{...},"cached":[...]}`: the allowed image, no engine, the member `download`, which an agent from before the download routes does not have, the free bytes of the cache volume, [what the machine is](#the-download-routes), the [flags the agent accepts](#the-speed-settings) and the [models in the cache](#the-download-routes). The second answers `401` with no body. The third answers `404`: [the agent's door](#the-engines-port) on the engine's port passes no such path, with or without an engine. The exception is an engine that an older agent started and that still runs: it holds the port and answers by itself (**Update**, below).

**Update.** When a new digest is published, verify it as in step 2 and pull it on the machine. Then replace the container: `docker rm -f carmona-machine-agent`, and run step 5 again with the new `AGENT_IMAGE`. An engine that is running keeps running, because it is a container of its own that the new agent finds by its label. Its port is served by the agent, though: the requests in flight are cut, and port 8000 answers nothing until the new agent listens (an engine of an older agent is the exception, below). An image pull or a download that is still running is lost; the next `PUT` of the same download continues from the files on disk.

**A new engine image.** When the stack's engine image changes, run step 5 again with the new reference in `ENGINE_IMAGE`: until then a new launch on the machine fails, because the agent does not allow the image. A deployment keeps the image it was launched with, so for one launched before the change the list must also hold the old reference, until the deployment is ended. `AGENT_PULL_AT_START=1` takes one entry only.

An agent that was started with `-p` (from before the door on the engine's port) does not start with that command any more: run step 5 as it is written now. An engine that such an agent started is published on `AGENT_ENGINE_BIND` itself and keeps serving there, every route open, until it is started again (stop the deployment and resume it). Until then the agent logs that the port is taken, and it opens its door as soon as the port is free.

**Remove.** `docker rm -f carmona-machine-agent`, then delete the key file, and `docker image rm "$AGENT_IMAGE"` if the image is not wanted. An engine and the two volumes are removed as [the stuck hold](#free-a-hold-that-is-stuck) and [the cache volume](#watch-the-cache-volume) say.

**Change the agent.** To try a change to the code of the agent, build it on your own computer with `docker build machine-agent`, and run its tests with `docker build --target test machine-agent`. Never build on a machine. A change reaches machines only through a merge to `main`, which publishes a new digest.

## Point the stack at the machine

1. Uncomment the block at the end of [`docker/.env.example`](https://github.com/carmonaai/back/blob/main/docker/.env.example) in your own `docker/.env` and put your values in it. Compose stops at the first `OWN_MACHINE_` name that is missing.
2. `OWN_MACHINE_AGENT_URL` is `http://<address>:7870`, the address of `AGENT_LISTEN`. `OWN_MACHINE_ENGINE_URL` is `http://<address>:8000`, the address of `AGENT_ENGINE_BIND`. `OWN_MACHINE_MEMORY_FRACTION` is the share of GPU memory the engine may take, from 0.10 to 0.98. `OWN_MACHINE_ID` is the name the SQL statement below uses. `OWN_MACHINE_PRICE_PER_HOUR_MICRO_BRL` is the price of an hour in millionths of a real, 0 to 1,000,000,000. A machine priced 0 can be launched at any balance and writes no ledger row ([Money](../data/money.md#a-machine-hour-is-a-second-chain)). No reais are needed to call the model that runs on it either: an organization's own model is served at zero credit ([the credit gate](../services/gateway.md#the-credit-gate-and-the-brake-that-does-not-gate)).
3. Start the stack with the overlay [`compose.machine.yaml`](https://github.com/carmonaai/back/blob/main/docker/compose.machine.yaml):

```bash
cd docker
docker compose -f compose.yaml -f compose.machine.yaml up -d --build --wait
```

The overlay is not in CI's compose files, so CI and a plain `up` need no machine. `compose.yaml` itself sets the meter's slice to 10 seconds and its pass to 2 seconds for every start of this stack; they are not `.env` keys. The service defaults are 5 minutes and 30 seconds.

The registry of this stack accepts an engine at a private `http` address because `MODEL_ALLOW_HTTP` and `MODEL_ALLOW_INTERNAL_HOSTS` are `true` in `docker/compose.yaml`. Production leaves both `false`. There the registry refuses the engine's address, and a launch on an own machine ends `failed` with the reason `registry_refused` until TLS in front of engines exists.

## Check that the machine is offered

Sign in as a member of an organization, take the access token (see [Console and keys](../api/reference-console.md)), and ask for the offers:

```bash
curl -s "$G/organizations/$ORG/offers" -H "Authorization: Bearer $TOKEN"
```

The machine is in the list with `"available": true`. `false` means a deployment holds it, or deployment-service has had no good answer from the agent in the last 60 seconds: check the agent's container, the address and the key. The service [asks every 10 seconds by itself](../services/deployment.md#is-a-machine-there), so a mended machine shows again within moments. The first launch pulls the engine image and downloads the weights, which takes minutes. Later launches of the same model start from the cache volume.

## Watch the cache volume

The weights are kept in a Docker volume on the machine, `carmona-hf-cache` unless you set `AGENT_CACHE_VOLUME`. A stop and a resume reuse it, and a second launch of the same model does not download again. The agent deletes a whole model from it only when the disk is short, the one unused for the longest first, and never the one the engine serves or one of the download that runs ([Disk and memory](#the-download-routes)); otherwise it grows with every model and revision that is launched. Read its size with `docker system df -v`. Every organization that uses the machine shares the volume, so a gated model that one launch downloaded can be read by the next launch there ([known gaps](../reference/gaps-ceilings.md)). When no engine runs, `docker volume rm carmona-hf-cache` empties it, and the next launch downloads the weights again.

**What vLLM compiled.** vLLM compiles when it starts and writes the result to `/root/.cache/vllm`. In the engine container of a `vllm` image, and of no other kind, the agent mounts a second volume there, named as the cache volume with `-vllm` after it: `carmona-hf-cache-vllm` unless `AGENT_CACHE_VOLUME` says otherwise. Docker makes it at the first start, and it has no setting of its own. A later start on the same machine of the same model, settings and engine image loads what is there instead of compiling it again: a restart, a resume on your own machine, the way back after a model change. It does not travel to another machine, so a new rental starts without it. One measurement, Qwen3-32B-FP8 on two 24 GB cards with vLLM 0.30.0: ready in 92 seconds with the volume kept and in 170 without; the step that compiles took 1.2 seconds against 63.6.

vLLM reads some of those files without checking them, so one that a kill cut short could stop every later start. A vLLM engine that ended by itself with an exit code other than 0 therefore loses the volume: the agent removes it after the container, at the `DELETE` of that engine, which comes before any new one. The agent does not know whether the engine was ever ready, so the same happens to an engine that crashed long after it started, or that a shutdown of the machine ended with such a code, and the next start compiles again. An engine that a `DELETE` stops while it runs keeps the volume. A removal that fails is one line of the agent's log, and the stop and the next start go ahead.

Nothing removes old entries, so the volume grows with every model, setting and engine version. `docker system df -v` shows its size, and when no engine runs `docker volume rm carmona-hf-cache-vllm` empties it. It holds code that an engine loads again: only the engine images of the agent's allow list write there, and no request can name the volume or its path. As with the model cache, every organization that uses the machine shares it.

## Free a hold that is stuck

A launch holds the machine: the machine row of the deployment has `held` true, and only one row can hold a machine at a time. The platform frees the hold itself, once the agent confirms that no engine runs and, where the run had a [change of model](../services/deployment.md#the-change-of-model), that the download of the newest one is gone. It asks again every minute and never gives up. While a hold is set, the offer of the machine shows `"available": false`, and `resume` answers `409 release_pending`.

A machine that was wiped, switched off for good or removed from the configuration never answers, so its hold stays. Free it by hand, and only then:

1. On the machine, check that no engine of ours runs: `docker ps --filter label=carmona.engine`. If one does, `docker rm -f carmona-engine-<id>` removes it.
2. On the computer that runs the stack, from `docker/`, run the one statement. `provider_machine_id` is your `OWN_MACHINE_ID`:

```bash
docker compose -f compose.yaml -f compose.machine.yaml exec -T db sh -c 'psql -U "$POSTGRES_USER" -d "$POSTGRES_DB"' <<'SQL'
UPDATE deployments.machine
SET held = false
WHERE held
  AND provider = 'own'
  AND provider_machine_id = 'machine-1'
  AND deployment_id IN (SELECT id FROM deployments.deployment WHERE state IN ('stopped', 'failed', 'ended'));
SQL
```

It frees the hold of a deployment that has already landed in `stopped`, `failed` or `ended`, and of no other. A deployment that is still `stopping` lands by itself when its timeout ends, 12 minutes by default, and then the statement applies. The statement stops no engine. It leaves the state and the reason of every deployment as they are, and the pipeline stops looking at the row at its next pass.

## If the machine goes off

- The offer of the machine stays `"available": true` for up to 60 seconds after the last good answer.
- A launch that races a machine going off fails after 2 minutes with the reason `machine_unreachable`.
- A deployment that is `serving` is asked for its `/health` through [the agent's door](#the-engines-port), so an agent that is down counts as misses, like an engine that is down. The deployment becomes `failed` after ten misses in a row, five minutes. An engine that [an older agent started](#install-the-agent-on-the-machine) is the exception: it is reached without the agent.
- A stop that cannot be confirmed lands after 12 minutes with the hold still set, and the platform keeps asking every minute. When the machine comes back, the hold is freed within a minute.
- The 10 second stop of a deployment that never reached the registry (see [deployment](../services/deployment.md)) is skipped by an agent image built before the short stop: it ignores the grace and takes the full 660 seconds; [update the agent](#install-the-agent-on-the-machine).

## The agent's routes

The agent listens on `AGENT_LISTEN` (port 7870 in the commands above). Every route needs the header `Authorization: Bearer <agent key>`; without it, or with another key, the answer is 401 with no body. An engine id is the whole rest of the path and is 1 to 63 characters of `a-z`, `0-9` and `-`; any other path under `/v1/engine/` is 400 `invalid_request`. A Docker error is 503 `docker_unavailable`, with the daemon's own text in the agent's log (keys replaced) and never in the answer. One answer does carry that text: when the pull, the create or the start of an engine fails, the engine is `FAILED` and `GET /v1/engine/{id}` gives what was said in `log`, one line for each part between `: ` or line breaks, with the keys and anything shaped like a Hugging Face token replaced by `***`. Of a long text the agent keeps the end, 1000 bytes, where the cause is. The backend reads at most 256 KiB of an answer of an agent, of your own machine or a rented one, and at most 2 MiB of `GET /v1/engine/{id}`, which carries the log: a larger answer is read as an agent that is unreachable. The status holds one entry for each model of the cache, so a cache of some thousand models passes the 256 KiB.

| Route | Answers |
|---|---|
| `GET /v1/status` | 200 with `version` (`"3"`), the allowed images, the engine, if any, with its phase, `download` (`true`), the [`flags` it accepts](#the-speed-settings), and the [free disk, the machine's cores and memory and the cached models](#the-download-routes) |
| `PUT /v1/engine/{id}` | 202 for a new engine, 200 for the same request again; 409 `machine_busy` or `engine_conflict`; 400 or 422 for a body that is not on the allow list; 422 too for a [cache in RAM](#the-speed-settings) the machine has no room for |
| `GET /v1/engine/{id}` | 200 with the phase, the exit code, the error code, the last 200 log lines (of an engine that could not be pulled, created or started: what was said) and [`pull`](#the-image-pull); 404 `unknown_engine` |
| `DELETE /v1/engine/{id}` | 202 while it stops, 200 when there is nothing to stop; with no engine it also cancels a download of the same id |
| `PUT /v1/download/{id}` | 202 for a new download, 200 for the same request again; 409 `machine_busy` or `download_conflict`; 400 or 422 for a body that is not allowed |
| `GET /v1/download/{id}` | 200 with the phase and the counters; 404 `unknown_download` |
| `DELETE /v1/download/{id}` | 200 or 202 when it is cancelled, 200 `{}` for an id it does not know |
| `GET /v1/engine/{id}/gpu` | 200 with the cards; 404 `unknown_engine`; 409 `engine_not_running`; 503 `gpu_unavailable` |

### The speed settings

A `PUT /v1/engine/{id}` may carry these settings for speed beside the engine's other flags. The platform sends two of them: `--speculative-config`, only for a model and a machine where [drafting](../services/catalog.md#what-a-launch-runs) is on, and `--kv-offloading-size`, only on a [rented machine](rented-machines.md) with one card whose listing says its RAM, for [half of that RAM less 8 GiB](../services/catalog.md#what-a-launch-runs), at most [`launch.kv-offload-gib`](configuration.md#deployment-service) and none under 16. A machine of your own never gets it, since the platform does not know its RAM. The other two it does not send yet. The agent checks them like the rest of the arguments: each at most once, and any other value is 422 `argument_not_allowed` with the flag's name and never the value.

| Kind of the image | Flag | Value |
|---|---|---|
| `vllm` | `--max-num-batched-tokens` | A whole number, 2048 to 65536: the most tokens the engine works on in one step, so its room for reading prompts |
| `vllm` | `--kv-offloading-size` | A whole number of GiB, 1 to 1024: a cache of conversations in the machine's RAM |
| `vllm` | `--speculative-config` | Exactly `{"method":"mtp","num_speculative_tokens":N}`, `N` from 1 to 4, with no space and no other member: drafting with the draft head inside the model. A `model` member would make the engine load a second repository that nobody checked |
| `llamacpp` | `-t` | A whole number, 1 to 256: the CPU threads |

vLLM keeps the cache of `--kv-offloading-size N` in a file under `/dev/shm` and does not start when it does not fit, so that engine's container gets `N` GiB of shared memory on top of the 2 GiB every engine gets. Shared memory is RAM: `N` plus 16 GiB, left for the engine, Docker and the system (our judgment, not measured), must not be more than the machine's [`memoryBytes`](#the-download-routes), or the answer is 422 `argument_not_allowed` with the flag `--kv-offloading-size`. It is the same answer when the memory is not known. The check is against `memoryBytes` (the machine's memory, or the memory limit of the agent's container when that is smaller), not against the free memory. A rented machine with much less memory than its listing said refuses the size the platform asks for, and the platform starts the engine once more without it.

A `vllm` engine is also started with `TMPDIR=/dev/shm`: its temporary files are held in memory, in that shared memory, and go with the container. The agent sets it, and a request cannot.

One more `vllm` flag is about memory, not speed: `--no-enable-extensible-kv-cache`, a switch that takes no value. vLLM 0.35.0 sizes its conversation cache from what is free on the card after warmup, which can leave less room than the estimate that older versions work with, so that a model that fits tightly does not start; the switch brings the estimate back. One run on two RTX 3090 (24 GB), with `Llama-3.3-70B-Instruct-AWQ`, a memory share of 0.90, a context of 16384 and 4 slots: without the switch vLLM 0.35.0 did not start (1.25 GiB of cache needed, 1.09 GiB available); with it the engine started with a cache of 29,248 tokens and answered 4 of 4 requests at once, each with 16,000 prompt tokens, with no out-of-memory line in its log.

The platform sends the switch with every new vLLM engine of a chat model on its own two images (`engine.image` and `engine.bitsandbytes-image`): at a launch, at a resume with new settings, and at a change of model that runs one of them. A change of model that runs another vLLM build the machine lists sends none, as that build may not know it. A resume without settings sends what the deployment was made with, so a deployment made on vLLM 0.30.0, which does not know the switch and would not start with it, is not given it. The agent never adds it by itself. An agent built before the switch refuses it by name; the platform then starts the engine once more without it, so a model that fits tightly still does not start. An agent also refuses a [parser word](../services/catalog.md#what-a-launch-runs) it does not know, or `--speculative-config` or `--kv-offloading-size`, by the name of its flag, and the platform leaves out each refused flag alone: without the reasoning parser a model that thinks puts its thinking into `content`, and without the tool parser the engine refuses every request that sends `tools` with its own 400, unless `tool_choice` is `none` (read in the engine's code, not run). Update such an agent; on a pod rented from Lium it is the one in [`rental.agent-image`](rented-machines.md#the-agent-of-a-rented-machine), on a rented virtual machine the one in [`rental.vm.agent-image`](rented-machines.md#what-can-be-offered).

One more `vllm` flag says what the engine is: `--runner`, which takes only `pooling`, an engine that makes embeddings or reranks and answers no chat. Beside it `--max-model-len` may be as low as 16, since a sentence model's own window can be 128; without it the lowest is 256. The platform sends it for an [embedding or rerank model](../services/deployment.md#a-launch), and starts nothing in its place when an agent refuses it.

Two more go with it for the repositories that need them: `--hf-overrides`, which takes only the two texts the platform sends (the original Qwen3 reranker read as a classifier of its two answers, and a GTE repository read as its author's class), and `--chat-template`, which takes only that reranker's own template, beside the first text and never without it. An agent older than these two refuses them and the run fails, so update the agent.

`--dtype` takes only `float16`, for a repository whose files are stored in float16 while its configuration names another width or none. The platform sends it to a `vllm` engine for a [speech to text model](../services/deployment.md#a-launch) of such files, and starts nothing in its place when an agent refuses it.

`flags` in `GET /v1/status` lists, for each of the kinds `vllm`, `basalt`, `llamacpp` and `omni`, the name of every flag the agent accepts, sorted, made from the tables it checks a request against. A caller sends an optional setting only when its name is there. An agent built before `flags` answers none, and accepts none of the settings above. The platform does not look there for the cache-size switch, `--kv-offloading-size` or `--speculative-config`: it sends them and starts again without the one the agent refuses.

### The engine's port

The backend does not call the engine directly: the agent has a door in front of it that passes eight requests and nothing else, `GET /health`, `GET /metrics`, `GET /v1/models`, `POST /v1/chat/completions`, `POST /v1/images/generations`, `POST /v1/embeddings`, `POST /v1/rerank` and `POST /v1/audio/transcriptions` (`/v1/embeddings` and `/v1/rerank` are the calls of a [pooling engine](#the-speed-settings)). Any other path or method is a `404` with no body and never reaches the engine. The `Authorization` header goes through untouched, because the engine checks its own key; no client address is added; the body of a request is passed on as it arrives, so a large file is not held at the door; a streamed answer is passed on at once; a client that hangs up closes the request to the engine; an engine that does not answer is a `502` with no text. Without TLS mode the door is plain `http` on port 8000 of `AGENT_ENGINE_BIND`, when that is not a loopback address; in [TLS mode](#tls-mode-for-a-machine-reached-over-the-open-internet) it is on `AGENT_ENGINE_TLS_LISTEN`. The door closes the way in from the network, not from the machine: a process on the machine, and another container on Docker's default bridge network, still reach the engine's own port.

### The download routes

A launch that needs a model's files asks the agent to fetch them before the engine starts, and the same routes fetch the files of another model while an engine keeps running. The agent holds one engine and one download: a download is accepted with no engine or beside one whose container runs, and no engine starts while a download runs (409 `machine_busy`). A download id is checked like an engine id.

- `PUT /v1/download/{id}` takes `repo`, `revision` (a 40-character commit), `files` (1 to 512 names of `A-Za-z0-9._/-`, no `..` segment, no leading `/`, no duplicate, none ending in `.py`) and, optionally, `hfToken` (`hf_` and 20 to 200 letters or digits), `memoryBytes` (0 to 2^50: the memory in bytes the model needs, 0 or absent for no memory check) and `also`: 1 to 4 further repositories that the same download fetches, each an object of `repo`, `revision` and `files` under the same rules. No two may be the same repository at the same commit, the pair of `repo` and `revision` included; that repository may stand there at another commit. A member the agent does not know, a body that is not one JSON object, or a body over 64 KiB is 400 `invalid_request`. A wrong value is 422 `argument_not_allowed` with the member's name in `flag` and never the value, or 422 `file_not_allowed` for `files`. A wrong entry of `also` has the `flag` `also`, and its `files` are refused as `file_not_allowed` too. 202 starts the download. 200 answers the same request again, while it runs and when it is `DONE`, whatever the engine does: the token, the order of the files and the order of the entries of `also` do not count. 409 `download_conflict` is the same id with other files, another `image` or another `also`. The same request after a failure, a cancel or a restart of the agent starts again and goes on from the part files. A download that would start is 409 `machine_busy` while the engine is not a running container (being pulled, started or stopped, failed or exited) or while the download of another id runs, and so is the same id while its cancel is still under way.
- `GET /v1/download/{id}` answers 200 with `phase` (`CHECKING`, `DOWNLOADING`, `DONE`, `FAILED` or `CANCELLED`), `totalBytes`, `doneBytes`, `bytesPerSecond` (the average of the last 10 seconds, 0 outside `DOWNLOADING`), `filesDone`, `filesTotal`, `needBytes`, `freeBytes` (both 0 unless `error` is `disk_short` or `memory_short`), `error`, a code or null, and [`timing`](#the-download-routes). The phase is `CHECKING` while the agent reads the hub's list of files and while it re-hashes the start of a part file. `error` is `hf_unauthorized`, `hf_not_found`, `hf_rate_limited`, `network`, `checksum_mismatch`, `disk_short`, `memory_short`, `image_pull_failed` or `io_error`. An id the agent does not know is 404 `unknown_download`, which after a restart of the agent is every id. With `also`, the bytes and the files are sums over all the repositories. The agent reads the list of files of every repository that the cache does not already hold complete before the first byte of a file, so one of these whose list the hub does not give ends the download before anything is fetched. It then fetches the repositories one after the other, `repo` first, and `DONE` comes after the last file of the last one.
- A `PUT` may also name `image`, a reference of the agent's allow list; another reference is 422 `image_not_allowed`. The download then brings that engine image too, so that an engine of another kind waits for no pull. The agent asks Docker first: an image that is on the machine changes nothing. A missing one is [pulled](#the-image-pull) after the files, and the download is `DONE` only when it is there. Until then the phase is `DOWNLOADING` while a layer of the image is still to download, and `CHECKING` before the pull's first figure and while Docker unpacks. `doneBytes` and `totalBytes` count the image's downloaded bytes beside the files'; `totalBytes` is 0, for not known, until the pull has said the size of every layer still to download. `bytesPerSecond` is then the pull's. A pull that has failed [after its tries](#the-image-pull), or a Docker that cannot say whether the image is there, ends the download as `FAILED` with `image_pull_failed`; Docker's words are on a `pull:` line of the agent's log. `DELETE` cancels the pull too.
- `DELETE /v1/download/{id}` cancels the transfer, waits at most 5 seconds for it to end, and answers 200 with `CANCELLED`, or 202 with the phase when it still runs. The part files stay; `?purge=1` removes the part files in the folder of every repository of the download. A finished model is never removed by this route, and the engine is never touched.
- While a download runs and there is no engine, `GET /v1/status` shows it as the engine `{"id":"<id>","phase":"PULLING"}` (`STOPPING` while it is cancelled), so a caller that reads only the status sees a busy machine. A finished, failed or cancelled download is not an engine, and an engine `PUT` after it goes ahead.
- With an engine, the status and `GET /v1/engine/{id}` answer the engine, and the id of the download is 404 `unknown_engine` there. `DELETE /v1/engine/{id}` of the engine leaves the download running; once the engine is gone the download shows as the engine until it ends or its own `DELETE`. While the agent holds a record of the engine (one that it is pulling, starting or stopping, or one that failed), it answers about the engine from memory. With no record it asks Docker, so the status, the engine routes and `PUT /v1/download/{id}` then answer 503 `docker_unavailable` when Docker does not, also during a download. `GET` and `DELETE /v1/download/{id}` never ask it.
- `GET /v1/status` also answers `diskFreeBytes`, the free bytes of the cache volume (null when the agent cannot read them), and `cached`, the models in the cache, the one unused for the longest first: `repo`, `bytes` (part files included) and `inUse`, true for the model the engine serves and for every repository of a download that has not ended, and for every model when what the engine serves is not known. It answers `machine` too, what the machine is: `cores`, the CPUs the agent may use, and `memoryBytes`, the machine's memory in bytes, or the memory limit of the agent's container when that is smaller (read once when the agent starts, on cgroup v2 only for the limit; null when the memory cannot be read). `cores` is the smaller of two numbers. One is the count of the Go runtime, taken at the start: the CPU affinity and the CPU quota of the agent's container, rounded up, and at least 2 on a machine that has 2. The other is the quota in `cpu.max` at the root of the container's cgroup, divided by its period, rounded down and at least 1 (cgroup v2 only). A rented machine can hold its provider's limit only at that root, with the agent in a child cgroup that has none.
- `timing` in the answer of `GET /v1/download/{id}` says where the time of the files went. It is null while no byte of a file has been fetched, and so for a model that was all in the cache. `elapsedMs` is the time in milliseconds from the first request for a file to the end of the last one, still rising while files are fetched; the pull of an image is not in it. `networkMs`, `writeMs`, `hashMs` and `syncMs` are the milliseconds spent waiting for the hub's bytes, writing them, hashing them and flushing them to the disk, each summed over the files that are fetched at once, so together they can be more than `elapsedMs`; the re-hash of a part file is in none of the four. A slow line shows in `networkMs`, a slow disk in `writeMs` and `syncMs`. `protocol` is `HTTP/1.1` or `HTTP/2.0`, as the last file's response came, and null for any other. When the files are no longer being fetched, and a byte was, the agent logs one line with the bytes fetched, these five times in seconds, how many files ran at once and the protocol.

The Hugging Face token lives in the memory of the transfer for as long as it runs. It is sent to the hub for `repo` only: the repositories of `also` are read without it. The service sends it to the agent only in this `PUT`, opened from the sealed column of the deployment's row ([how it is kept](../architecture/security.md#the-hugging-face-token-of-a-gated-model)); a resume sends it again. A resume with `settings` also opens it, before any `PUT`, to read a gated model at Hugging Face again. It is never an environment value, an argument or a mount of the engine, a log line, an answer, an error text or an address; a log line of a download holds the id, a count, a time, a status number, the protocol or a code, and never a repository, a revision, a file name, a hub address or an address.

An engine whose model is complete in the cache starts offline. When `hub/models--<org>--<name>/.carmona-complete-<revision>` exists in the cache for the repository and the `--revision` of the request, the agent adds `HF_HUB_OFFLINE=1` to the engine's environment itself, so the engine reads the cache and calls no hub. A request can never carry that name: it is refused like any other environment name, 422 `argument_not_allowed` with the flag `HF_HUB_OFFLINE`.

**Disk and memory.** Before the first byte the agent compares what is still to fetch (the files it was asked for, of all the repositories together, less the bytes already on disk), plus 40 GiB when the `PUT` names an image that has to be pulled (85 GiB for vLLM-Omni's, told by the name of its repository; also when every file is in the cache), plus a margin of 1 GiB, kept for the engine's own files and its compile cache, with the free space of the cache volume. The 40 GiB are one figure for every other engine image, and the agent reads the free space of the cache volume only, also when Docker keeps its images on another disk. When the disk is short it deletes whole models from the cache, the one unused for the longest first, until the space is enough. A model counts as used when a download that names it reached `DONE` or an engine was created for it: the agent writes the empty file `.carmona-used` in the model's folder, and a folder without one counts by its own time. No repository of the download that runs is deleted, and neither is the model the engine serves, and to make room nothing but model folders (`hub/models--<org>--<name>`) is ever removed, so [what vLLM compiled](#watch-the-cache-volume) stays. The engine's container carries its repository as the label `carmona.repo`. An engine that an older agent started has no such label: while it is there, or when Docker does not answer, the agent deletes no model. If all the old models together would still not make room, nothing is deleted and the download ends as `FAILED` with `error` `disk_short`: `needBytes` is then what must be free (what is still to fetch, the 40 or 85 GiB of an image to pull and the margin) and `freeBytes` what is free, in bytes. With `memoryBytes` in the `PUT` and less memory available on the machine than that, it ends the same way with `error` `memory_short`, `needBytes` being `memoryBytes` and `freeBytes` the memory available; with no number, or when the agent cannot read the memory, there is no memory check. The platform shows these two as the reasons `machine_disk_full` and `machine_memory_short`. The agent's log says how many models it removed, never which.

### The image pull

An engine image that is not on the machine is pulled before the container is created, or earlier by a [download](#the-download-routes) that names it, one pull at a time. `GET /v1/engine/{id}` says how far it is in `pull`, the last member of the answer:

```json
"pull": {"doneBytes": 1000, "totalBytes": 4000, "bytesPerSecond": 0, "idleSeconds": 0}
```

`pull` is null unless the phase is `PULLING` and an image pull is under way. `doneBytes` and `totalBytes` are downloaded bytes, summed over the image's layers; a layer that is already on the machine counts in neither. Docker says a layer's size only when the layer starts to download, so `totalBytes` is 0 until every layer still to be downloaded has one. `bytesPerSecond` is the average of the last 10 seconds, as for a download. `idleSeconds` is the whole seconds since a layer of the image last changed, in its status or in the figures of its progress, the unpacking included. A message that only repeats what Docker last said about that layer does not count: with its containerd image store Docker sends such repeats every 100 ms while nothing moves.

**A broken pull is tried again.** A pull that ends in an error is tried at most 5 times in all, with waits of 2, 4, 8 and 16 seconds between the tries, 30 seconds of waiting together, and whoever waits for that pull goes on waiting. Everything is tried again, a reset connection, a timeout, a stream that stops in the middle and a 5xx of Docker included, except what a new try cannot help: an answer of Docker with a 4xx status other than 408 and 429, and an error that says `manifest unknown`, `not found`, `denied`, `unauthorized`, `no matching manifest` or `no space left on device`. A `DELETE` of the engine or download whose pull it is ends a wait at once, and no further pull is sent. Each broken try that another one follows is one line of the log, `pull: try 1 of 5 broke, again in 2 s:` and Docker's words with the secrets taken out. After the last try the pull has failed, and the engine or the download whose pull it is ends with `image_pull_failed`. For an engine `GET /v1/engine/{id}` answers `PULLING` all along. The figures of `pull` are those of the try that runs, so they may fall when a new try starts (a layer that is complete by then counts in neither), and `idleSeconds` counts through a wait.

At a launch or a resume, a machine with no room for the image ends the deployment `failed` with `machine_disk_full`. At a change of model the old model goes on serving and the change fails: with `machine_disk_full` when the cache disk is short of the 40 GiB asked for the image, with `download_failed` when only the disk Docker keeps its images on is full. The agent looks at no free room before a pull, except for a download that names the image: keep 40 GiB free where Docker keeps its images (85 GiB for vLLM-Omni's).

With `AGENT_PULL_AT_START=1` the agent pulls its engine image in the background as soon as it starts, so that the pull runs at the same time as the model download. `AGENT_ALLOWED_IMAGES` must then hold exactly one entry, or the agent does not start (the entries of `AGENT_MORE_IMAGES` do not count, and none of them is pulled at start); a value other than `1` or empty stops it too. An engine `PUT`, or a download that names the image, that arrives while that pull runs waits for it and starts none beside it, and a `DELETE` of that engine or download ends the wait and leaves the pull. A pull at start that has failed after its tries is one line, `pull at start:`, in the log. Whoever waited for it does not fail with it: that engine or download then pulls by itself, with tries of its own, and ends with `image_pull_failed` only when that pull fails too. An engine `PUT` that comes later pulls by itself in the same way.

The backend reads `pull`: `starting_engine` waits while the pull moves and the deployment's answer shows the figures ([the engine image](../services/deployment.md#a-launch)). An agent that has no `pull` works as before.

When a pull ends well, the agent logs one line with the number of layers, the downloaded bytes, and the seconds until the last layer was downloaded and until all was unpacked. After a broken try the layers and the bytes are those of the last try that pulled, and the seconds still count from the first.

### The GPU read

`GET /v1/engine/{id}/gpu` is the one route that looks inside the engine's container. The agent runs this command there through Docker's exec API and nothing else:

```text
nvidia-smi --query-gpu=index,memory.used,memory.total,utilization.gpu,temperature.gpu,power.draw,driver_version,power.limit,power.max_limit,pcie.link.gen.max,pcie.link.width.current --format=csv,noheader,nounits
```

The agent reads standard output only, for 5 seconds at most and 64 KiB at most, and answers `{"gpus":[...]}` with one object per card: `index`, `memoryUsedMib`, `memoryTotalMib`, `utilizationPercent`, `temperatureC`, `powerWatts`, `driver` (the version of the NVIDIA driver), `powerLimitWatts` (the power limit set on the card, in watts), `powerMaxWatts` (the highest that limit can be set to, in watts), `pcieGen` (the highest PCIe generation the card can reach in this machine) and `pcieWidth` (the PCIe lanes in use at the moment of the read, which can be fewer while the card is idle). The customer's answer holds none of the last five (the [usage reference](../api/reference-usage.md#get-organizationsorgdeploymentsnamegpu) has its shape). `nvidia-smi` is found inside the engine's container, put there by the NVIDIA runtime; the agent's own image has none.

- A line has exactly eleven fields, in the order of the command. Each of the first six is read by a strict pattern: whole numbers of up to 9 digits (for memory used, memory total, utilization and temperature also a decimal with at most 3 digits after the dot, rounded to the nearest whole number, because a real card prints a temperature such as 49.47; the `index` stays whole), the power with at most 3 decimals, and `[N/A]`, `[Not Supported]` or an empty field as `null`. An `index` must be from 0 to 255 and rise from line to line. More than 16 lines, a number of fields other than eleven, a text that is not a number in one of the first six, a non-zero exit code or no line at all is no reading: 503 `gpu_unavailable`.
- A new field never costs the reading. `driver` is digits and dots only, at most 20 characters; `powerLimitWatts` and `powerMaxWatts` are read as the power is, `pcieGen` and `pcieWidth` as whole numbers of up to 9 digits. Any other text in one of these five, `[N/A]` included, is `null` and the card is still answered. A field name is another matter: `nvidia-smi` refuses the whole command for a name it does not know, and then there is no reading.
- No engine, or another id: 404. A pull or a failed start, an exited container, or Docker saying the container is not running (a paused one, for example): 409 `engine_not_running`.
- One read at a time. A second request while one runs answers 503 `gpu_unavailable` at once. Docker has no call that ends an exec, so after a timeout a stuck `nvidia-smi` stays in the container; the agent keeps its exec id and answers 503 `gpu_unavailable`, with no new exec, until Docker says that exec is no longer running. The read holds no lock of the agent, so it never delays a status read or a stop.
- A failed read writes one log line with the route and Docker's status code, and never a value or Docker's text. The service writes a warning of its own when the agent of one of your machines gives no reading: the machine's id and the kind of failure, at most once per machine in 10 minutes.
- The values are the whole card's, not the engine's share.

**Security.** The agent already holds the Docker socket, so exec adds no power. The command is a constant of the agent, the container is found by the agent's own name (`carmona-engine-` and the id, after the id is checked), Docker's exec body is constant, and the answer holds parsed numbers and the driver's version, which passes only as digits and dots, never other output. Because the command is found by `PATH` inside a container that runs a customer's chosen model code, its output is untrusted, which is why every field is matched against a pattern of its own. An agent image built before this route answers 400 for it, and the backend reads that as no reading; [update the agent](#install-the-agent-on-the-machine) to get numbers.

## TLS mode, for a machine reached over the open internet

With `AGENT_TLS=1` the agent ends TLS itself, for its own API and for the engine, and proves who it is. Without `AGENT_TLS` nothing on this page changes: plain `http`, the bearer key, the private network. The settings:

| Variable | Value |
| --- | --- |
| `AGENT_TLS` | `1`, or empty (plain). Any other value stops the agent at start. |
| `AGENT_LISTEN` | The API door, as above, for example `0.0.0.0:7870`. |
| `AGENT_ENGINE_TLS_LISTEN` | The engine door, `host:port` by the same rule and on another port than `AGENT_LISTEN`, for example `0.0.0.0:7871`. Required with `AGENT_TLS=1` and refused without it: a half-set TLS is a mistake, not a mode. |
| `AGENT_ENGINE_BIND` | With `AGENT_TLS=1` it must be `127.0.0.1` or `::1`. The engine's own port 8000 then stays on loopback, and its only way out is the engine door. |
| `AGENT_KEY` | The agent key itself, used when `AGENT_KEY_FILE` is unset (a Lium pod has no secrets file; the key comes in the environment of its template; a [rented virtual machine](vm-machines.md#the-first-boot) has the file). The same shape as the file's content, 32 visible characters or more. A set `AGENT_KEY_FILE` always wins. The agent removes the variable from its environment once it has read it. |

- **The certificate.** At start the agent makes one ECDSA P-256 key and a self-signed certificate in memory: no name, no address, valid from one hour before the start to seven days after it, never written to disk, new at every start. Both doors serve TLS 1.3 only and HTTP/1.1 only; a client that offers TLS 1.2 gets a failed handshake, and plain `http` on a door is never served.
- **The proof.** `GET /v1/identity?nonce=<64 lowercase hex>` needs no `Authorization` header, because the key must never cross a link that is not yet trusted. It answers `{"fingerprint":"<sha256 of the certificate, 64 hex>","proof":"<64 hex>"}`, where the proof is HMAC-SHA256 under the bytes of the agent key of the text `carmona-agent-identity-v1`, a newline, the nonce, a newline and the fingerprint. A client that holds the key checks the proof, then trusts that one fingerprint for the machine's two doors and no other certificate. A bad nonce is a `400` `invalid_request`. Without TLS mode the path is a `404` like any unknown one, and still needs the bearer. Every other route needs the bearer as before. The test vector is `machine-agent/testdata/agent-identity.json`, made with `openssl`.
- **The engine door** is [the same as without TLS](#the-engines-port), over TLS.
- **The log** holds the listening addresses, `identity ready fingerprint=` and the first 12 characters of the fingerprint, and what the agent logs today. Never a key, a nonce, a proof, a header or a Go network error.

The image `agent-rental` is built for this mode ([the workflow](ci.md#the-agent-rental-image-workflow)): Ubuntu 24.04 by digest, the docker engine, the NVIDIA container toolkit and the agent. Its entry script `rental-start.sh` starts an ssh server, then `dockerd`, waits up to 60 seconds for it to answer, creates the cache volume, sets [`AGENT_PULL_AT_START=1`](#the-image-pull) and then becomes `docker-init`, the init that comes with the Docker engine, with the agent as its child. The agent starts the engine container exactly as on the desktop. The init is there because the agent, as process 1, would not collect the ended processes that lost their parent (the helpers of containerd lose theirs by design), which then stay as zombies, more with every model change; it passes `SIGTERM` on to the agent and ends with the agent's exit code. The NVIDIA toolkit in the image is set to `no-cgroups = true`: a Lium pod is itself a container with a user namespace, where the kernel refuses the device rules that the toolkit writes with BPF, and no container with a GPU starts. With the setting the toolkit mounts the GPU and writes no rule, and the engine container, which runs inside the machine's container, reaches no device that the provider did not give that one. The image has no secret and no model. The ssh server is there because Lium calls a pod running only after an SSH check: `root` logs in by public key only, with the key Lium writes into `/root/.ssh/authorized_keys`, with no password and no forwarding, the host keys are made when the container starts, and the server is started without `AGENT_KEY`. Carmona itself never logs in, and in production the private half of that key is thrown away. What TLS mode does not do: the owner of the machine reads everything inside it, the key included (on a Lium pod it is in the environment of the container); and the engine's own `/health` and `/metrics` answer without a key on the engine door, which is the engine's own behaviour and is not changed.

## Close the network of the engine

The engine container runs on Docker's default bridge network. From there it can open connections to the machine's local network and, through address translation, to the private network. The model repository is the customer's choice, and the network of the engine is not closed.

The agent does not close it. Two mitigations are yours to apply:

- A firewall rule on the machine that drops traffic from the Docker bridge to the private ranges. On Linux, Docker's documented place for such a rule is the `DOCKER-USER` chain.
- A Docker network with no route to private ranges for the engine container.

Neither has been tried on every kind of machine. Test that the engine still reaches Hugging Face and answers on its port after you apply one.
