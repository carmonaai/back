---
status: accepted
date: 2026-12-08
---

# A machine is driven by an agent that starts one allowed engine and nothing else

## Context and problem statement

A launch ends with an engine, a vLLM container, running on a computer with a GPU. The first computer is one the operator owns, reached over a private network. Something on that computer has to pull the engine image, start the container with the right flags, say how it is doing and stop it. The backend cannot do that from outside without a way in. The question was what the way in is, and how much it can do.

## Considered options

- **The backend talks to the machine's Docker daemon over the network.** Docker's own API can answer on a TCP port. Not chosen: whoever reaches the port can start any container with any mount, so the machine is handed over whole, and TLS for the daemon is a task of its own on every machine.
- **The backend opens a shell on the machine** and runs `docker` commands. Not chosen: a shell is the widest way in there is, the backend would have to quote every command line, and the engine's key would sit in an argument list that other users of the machine can read.
- **A small agent on the machine** that answers a short HTTP API and starts one container from an allow list. Chosen.
- **A machine rented from a marketplace by API.** Not built here. The backend reaches machines through one provider interface with one adapter, so a rented machine is one more adapter later. The agent stays what an own machine needs.

## Decision outcome

Chosen: an agent, the folder `machine-agent/`, written in Go with the standard library only and run as one container on the machine. It speaks to Docker through its unix socket with `net/http`. The JDK's HTTP client cannot use a unix socket, so a Java agent would need the `docker` program inside its image; the Go agent has no such program and no shell. The engine's key goes in the environment of the container's create call and in no argument.

What the agent accepts:

- **A bearer key.** Every request carries `Authorization: Bearer <key>`, compared in constant time with the key in the file `agent_key`. Any other request is a 401 with an empty body.
- **One engine at a time.** The agent has one slot. A second `PUT` with another id is a 409 `machine_busy`.
- **An image by digest, and the kind of the image.** The image must equal one entry of `AGENT_ALLOWED_IMAGES`, and each entry ends in `@sha256:` and 64 hex characters. An entry may start with the engine it is for, `vllm=`, `basalt=` or `llamacpp=`; a bare entry is vLLM, and a reference may appear once. The kind comes from the image, never from the request, which has no member that names an engine, and the customer supplies neither an engine nor an image.
- **A closed flag table, one per kind.** The first argument is the model repository. Then come flags from a fixed list, each at most once, each with a value of the shape its row allows: `--revision` is a 40-character commit, `--host` is exactly `0.0.0.0`, `--port` is exactly `8000`, `--language-model-only` is a switch that takes no value (a model that reads images is served as a text chat), and `--reasoning-parser` takes only `qwen3` (a model that thinks answers in `reasoning`, not in `content`). The only environment name is the engine key of the kind: `VLLM_API_KEY` for vLLM and basalt, `LLAMA_API_KEY` for llamacpp. Each kind has its own table, found by the image: the rows above are the vLLM table, and `--language-model-only` and `--reasoning-parser` are rows of that table only. The basalt table has `--revision`, `--model-file` (a relative file name ending in `.basalt`, checked like a download file name), `--alias`, `--context`, `--slots`, `--kv`, `--ple-io` and the switch `--mock`, and `--mock` and `--model-file` exclude each other. For basalt the agent does not pass the request on as it is: it drops the repository, `--revision` and `--model-file` and gives the container `--model` and the path of the file inside the cache (`/root/.cache/huggingface/hub/...`), which the agent builds from them, then the other settings. The llamacpp table has `--revision`, `--gguf-file` (a relative file name ending in `.gguf`, a folder allowed), `--alias`, `--host` and `--port` (exactly `0.0.0.0` and `8000`), `-np`, `-c`, `--kv-unified`, `--kv-unified-per-slot`, `-ngl` (only `all`), `--fit` (only `off`), `-fa` (only `on`), `-ctk` and `-ctv` (`f16` or `q8_0`), `--jinja`, `--metrics` and `--no-webui`. A model that does not fit must fail at load and never spill to the CPU, so `-ngl all` and `--fit off` are required, and so is `--metrics`, which the launch check reads; `-fa`, `-ctk` and `-ctv` are optional. It never accepts `-hf` (it has no revision: the model is downloaded first), `--model`, `-m` or `--timeout`. For llamacpp the agent drops the repository, `--revision` and `--gguf-file` and gives the container `-m` and the path of the file inside the cache, built the same way as for basalt, then the other flags in the order sent. A path is never taken from the request. No kind gets a token: the engine container never holds one. The agent never accepts `--trust-remote-code`, a chat template, a path, a volume, a device, a network, `--privileged` or `--api-key`.
- **Settings that are the agent's.** GPU access, shared memory, the cache volume for downloaded weights, the engine's port published on one host address only, `no-new-privileges` and no restart policy. A request cannot change them.

The allow list and the backend's engine recipe are two pure functions that read one fixture, `agent-contract.json`. The Go tests feed every recipe of the fixture to the allow list and expect it to be accepted. The Java tests build every recipe and compare the arguments one by one. A flag that the backend emits and the agent refuses fails in both languages. `docker/check-copies.sh` keeps the two copies of the fixture equal.

The agent speaks plain `http`. The link between the backend and the machine is a private network that encrypts its own traffic, and the agent's port is published on the machine's private address only. TLS on the agent waits for the day a machine is reached across the open internet.

The agent also fetches the model's files itself, as a resource of its own beside the engine: `PUT`, `GET` and `DELETE /v1/download/{id}`. A download and an engine share the one slot, so a machine does one of them at a time. The Hugging Face token of a gated model travels in the body of the `PUT`, inside the private link, and the agent keeps it in the memory of the transfer only: never in an environment value, an argument, the engine's container, a log line, an answer or an error text. The engine's request keeps refusing every member it does not know, so no token can be added to it. When the cache holds a complete model, the agent starts the engine offline by setting `HF_HUB_OFFLINE=1` itself; a request can never carry that name. A cancel keeps the part files, and the same `PUT` again continues from them. The routes are in the [runbook](../operations/own-machine.md#the-download-routes).

The agent has no timer that stops the engine when the backend goes quiet. Such a timer would turn an outage of the backend into an outage for every customer that machine serves. The backend's audit already stops an engine that no active deployment owns, whenever the backend is up ([ADR 0012](0012-a-launch-is-a-row-that-a-pull-job-drives.md)).

### Consequences

- **The Docker socket is root on that machine.** The agent holds it. What limits the agent is the key, a port that only the private network reaches, the digest allow list, the closed flag table and the missing shell.
- **The residual risk.** Whoever holds the agent key can start the allowed image, with allowed flags, on that machine, with a model repository of their choice. They cannot run other code in the agent and they cannot mount a path. A model repository cannot run its own code in the engine either: the agent never allows `--trust-remote-code`, and the backend refuses a model that needs its own code. Treat the key like a password.
- **The network of the engine is open.** The engine container runs on Docker's default bridge network. From there it can open connections to the machine's local network and, through address translation, to the private network, and the model repository is the customer's choice. The agent does not close that network. The mitigation is a firewall rule on the machine, or a Docker network that has no route to private ranges. The [runbook](../operations/own-machine.md#close-the-network-of-the-engine) names both. Neither is applied for you, and neither has been tried on every kind of machine.
- The agent is a second program in a second language. It lives in the repository and outside the Maven build, and its tests run in a Docker build stage.

## More information

- [Run the stack on an own machine](../operations/own-machine.md) is the runbook: the command, the key, the stuck hold and the network.
- Related: [ADR 0012](0012-a-launch-is-a-row-that-a-pull-job-drives.md), the pipeline that calls the agent, and [ADR 0002](0002-gpu-engines-only-simulator-for-dev-and-ci.md), which fixed that engines are GPU-only.
- The agent's image is published by the workflow [`agent-image`](https://github.com/carmonaai/back/blob/main/.github/workflows/agent-image.yaml), tested and attested there, and a machine pulls it by digest ([CI](../operations/ci.md#the-agent-image-workflow)); no machine holds a copy of the repository.
- Code: [compose.machine.yaml](https://github.com/carmonaai/back/blob/main/docker/compose.machine.yaml) is the overlay that points a stack at a machine.
