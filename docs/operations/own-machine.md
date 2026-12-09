# Run the stack on an own machine

This page is for the person who runs the stack and has a computer with a GPU of their own. It shows how to put the machine agent on that computer, point a stack at it, check that the machine is offered, and free a machine whose hold is stuck. Why the agent and the pipeline are built this way is in [ADR 0011](../decisions/0011-a-machine-is-driven-by-an-agent-that-starts-one-allowed-engine.md) and [ADR 0012](../decisions/0012-a-launch-is-a-row-that-a-pull-job-drives.md). The addresses on this page are from the documentation range `192.0.2.0/24`. Use your own.

## Before you start

- The machine runs Docker with GPU support, and the computer that runs the stack reaches it over a private network that encrypts its own traffic. The agent speaks plain `http`.
- The rule is one backend stack per machine. The audit stops every engine of the platform's shape that its own database does not know, so a second stack on the same machine would stop the first one's engines.
- Your real values go in your own `docker/.env`, which git ignores, and in no file of the repository: not the machine's addresses, not its name, not its place. Every address below is a placeholder.
- A stack with no machine needs none of this. `deployment-service` reads the two secret files and the machine's settings only when a machine is configured.

## Make the keys

On the computer that runs the stack:

```bash
cd docker
bash init-secrets.sh
```

The script makes `secrets/agent_key` and `secrets/engine_key_seed` next to the two older files, and never overwrites a file that exists. Only `agent_key` goes to the machine. Copy it through a channel you trust, to a file that no other user of the machine can read, for example `/etc/carmona/agent_key`. `engine_key_seed` stays where it is: the backend derives the key of each engine from it.

## Install the agent on the machine

The agent is a container. From a checkout of this repository on the machine, build its image:

```bash
docker build -t carmona-machine-agent machine-agent
```

The image runs as a numeric user. Read the user with `docker image inspect --format '{{.Config.User}}' carmona-machine-agent`, and give the key file to that user with mode `0400`.

Then start it, with the machine's address on the private network in place of `192.0.2.10`:

```bash
ENGINE_IMAGE=<the image: line of docker/compose.gpu.yaml, with its @sha256 digest>

docker run -d --name carmona-machine-agent --restart unless-stopped \
  -p 192.0.2.10:7870:7870 \
  -v /var/run/docker.sock:/var/run/docker.sock \
  -v /etc/carmona/agent_key:/run/secrets/agent_key:ro \
  -e AGENT_LISTEN=0.0.0.0:7870 \
  -e AGENT_ENGINE_BIND=192.0.2.10 \
  -e AGENT_ALLOWED_IMAGES="$ENGINE_IMAGE" \
  --group-add "$(getent group docker | cut -d: -f3)" \
  --cap-drop ALL --read-only \
  carmona-machine-agent
```

What each line does:

- `-p 192.0.2.10:7870:7870` is the one address the machine exposes. Never write a bare `-p 7870:7870`, which publishes the port on every interface.
- `AGENT_LISTEN=0.0.0.0:7870` is the address inside the container. The container sits on Docker's bridge network, where the machine's own address is not an interface, so the agent cannot listen on it. An empty host or `::` stops the agent at start.
- `AGENT_ENGINE_BIND` is the host address the engine's port 8000 is published on. It is never `0.0.0.0`. Use the same address as above.
- `AGENT_ALLOWED_IMAGES` is the one engine image the agent will start, written with its digest. It must be the same image as the setting `carmona.deployment.engine.image` of the stack, which defaults to the line of `docker/compose.gpu.yaml`.
- The Docker socket is root on this machine. [ADR 0011](../decisions/0011-a-machine-is-driven-by-an-agent-that-starts-one-allowed-engine.md) says what limits the agent and what whoever holds `agent_key` can still do. Keep `--cap-drop ALL` and `--read-only` where your machine allows them. They have not been tried on every kind of machine.

Check the agent from the computer that runs the stack, so that you test the link too. The first call sends the key through a file on standard input, so that it never appears on a command line:

```bash
curl -s -K - http://192.0.2.10:7870/v1/status <<< "header = \"Authorization: Bearer $(cat agent_key)\""
curl -s -o /dev/null -w '%{http_code}\n' http://192.0.2.10:7870/v1/status
```

Run both from `docker/secrets/` on the computer that runs the stack, where `agent_key` is. The first answers `{"version":"1","images":[...],"engine":null}`: the allowed image and no engine. The second answers `401` with no body.

## Point the stack at the machine

1. Uncomment the block at the end of [`docker/.env.example`](https://github.com/carmonaai/back/blob/main/docker/.env.example) in your own `docker/.env` and put your values in it. Compose stops at the first `OWN_MACHINE_` name that is missing.
2. `OWN_MACHINE_AGENT_URL` is `http://<address>:7870`, the host side of `-p`. `OWN_MACHINE_ENGINE_URL` is `http://<address>:8000`, the address of `AGENT_ENGINE_BIND`. `OWN_MACHINE_MEMORY_FRACTION` is the share of GPU memory the engine may take, from 0.10 to 0.98. `OWN_MACHINE_ID` is the name the SQL statement below uses.
3. Start the stack with the overlay [`compose.machine.yaml`](https://github.com/carmonaai/back/blob/main/docker/compose.machine.yaml):

```bash
cd docker
docker compose -f compose.yaml -f compose.machine.yaml up -d --build --wait
```

The overlay is not in CI's compose files, so CI and a plain `up` need no machine.

The registry of this stack accepts an engine at a private `http` address because `MODEL_ALLOW_HTTP` and `MODEL_ALLOW_INTERNAL_HOSTS` are `true` in `docker/compose.yaml`. Production leaves both `false`. There the registry refuses the engine's address, and a launch on an own machine ends `failed` with the reason `registry_refused` until TLS in front of engines exists.

## Check that the machine is offered

Sign in as a member of an organization, take the access token (see [Console and keys](../api/reference-console.md)), and ask for the offers:

```bash
curl -s "$G/organizations/$ORG/offers" -H "Authorization: Bearer $TOKEN"
```

The machine is in the list with `"available": true`. `false` means the agent did not answer within one second: check the agent's container, the address and the key. The first launch pulls the engine image and downloads the weights, which takes minutes. Later launches of the same model start from the cache volume.

## Watch the cache volume

The weights are kept in a Docker volume on the machine, `carmona-hf-cache` unless you set `AGENT_CACHE_VOLUME`. A stop and a resume reuse it, and a second launch of the same model does not download again. Nothing removes anything from it, so it grows with every model and revision that is launched. Read its size with `docker system df -v`. When no engine runs, `docker volume rm carmona-hf-cache` empties it, and the next launch downloads the weights again.

## Free a hold that is stuck

A launch holds the machine: the machine row of the deployment has `held` true, and only one row can hold a machine at a time. The platform frees the hold itself, once the agent confirms that no engine runs. It asks again every minute and never gives up. While a hold is set, the offer of the machine shows `"available": false`, and `resume` answers `409 release_pending`.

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

- A launch that races a machine going off fails after 2 minutes with the reason `machine_unreachable`.
- A deployment that is `serving` stays `serving` while the engine answers `/health`, even if the agent does not. It becomes `failed` after ten misses in a row, five minutes.
- A stop that cannot be confirmed lands after 12 minutes with the hold still set, and the platform keeps asking every minute. When the machine comes back, the hold is freed within a minute.

## Close the network of the engine

The engine container runs on Docker's default bridge network. From there it can open connections to the machine's local network and, through address translation, to the private network. The model repository is the customer's choice, and a repository cannot run code in the engine, but the network of the engine is not closed.

The agent does not close it. Two mitigations are yours to apply:

- A firewall rule on the machine that drops traffic from the Docker bridge to the private ranges. On Linux, Docker's documented place for such a rule is the `DOCKER-USER` chain.
- A Docker network with no route to private ranges for the engine container.

Neither has been tried on every kind of machine. Test that the engine still reaches Hugging Face and answers on its port after you apply one.
