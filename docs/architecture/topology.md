# The shape of the system

## What it is

Eleven Spring Boot services (the gateway and ten behind it), one Postgres, one Valkey and the model engines
(a simulator by default, vLLM on a GPU), all on a single Docker network. Exactly one container publishes a
port: the gateway. Everything else — including every management port — is
reachable only from inside, so the topology of this system is mostly the story of what the gateway forwards
and what it refuses to.

## The whole system on one page

<figure class="cmn-figure">
<div class="cmn-flow" markdown="0">
<svg viewBox="0 0 760 280" role="img" aria-labelledby="topo-title" aria-describedby="topo-desc"
     xmlns="http://www.w3.org/2000/svg">
  <title id="topo-title">The service graph and the public boundary</title>
  <desc id="topo-desc">A client outside the network reaches the gateway, the only container with a published
  port. Inside the boundary the gateway fans out to six console services and to inference and batch, and
  inference calls an engine replica. Every edge in the picture points away from the gateway.</desc>

  <defs>
    <marker id="topo-arrow-flow" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="6" markerHeight="6"
            orient="auto-start-reverse"><path class="cmn-arrow" d="M0 0 L10 5 L0 10 z"/></marker>
  </defs>

  <!-- The network boundary: decoration, so it is hidden from assistive technology. -->
  <rect class="cmn-link cmn-link--quiet" x="128" y="10" width="620" height="262" rx="12" aria-hidden="true"/>
  <text class="cmn-label" x="330" y="30">internal network — no published port</text>
  <text class="cmn-label" x="64" y="30">outside</text>

  <!-- Hops in reading order: arrive, console fan, /v1 fan, engine calls. -->
  <g id="topo-hops">
    <path id="topo-hop1" class="cmn-link cmn-link--flow cmn-dash" d="M112 110 H144" marker-end="url(#topo-arrow-flow)"/>
    <path id="topo-hop2" class="cmn-link cmn-link--flow cmn-dash" d="M260 110 V58 H308" marker-end="url(#topo-arrow-flow)"/>
    <path id="topo-hop3" class="cmn-link cmn-link--flow cmn-dash" d="M260 110 V58 H416" marker-end="url(#topo-arrow-flow)"/>
    <path id="topo-hop4" class="cmn-link cmn-link--flow cmn-dash" d="M260 110 V58 H532" marker-end="url(#topo-arrow-flow)"/>
    <path id="topo-hop5" class="cmn-link cmn-link--flow cmn-dash" d="M260 110 H308" marker-end="url(#topo-arrow-flow)"/>
    <path id="topo-hop6" class="cmn-link cmn-link--flow cmn-dash" d="M260 110 H440" marker-end="url(#topo-arrow-flow)"/>
    <path id="topo-hop7" class="cmn-link cmn-link--flow cmn-dash" d="M260 110 V182 H308" marker-end="url(#topo-arrow-flow)"/>
    <path id="topo-hop8" class="cmn-link cmn-link--flow cmn-dash" d="M260 110 V182 H460" marker-end="url(#topo-arrow-flow)"/>
    <path id="topo-hop11" class="cmn-link cmn-link--flow cmn-dash" d="M260 110 V146 H648 V134" marker-end="url(#topo-arrow-flow)"/>
    <path id="topo-hop9" class="cmn-link cmn-link--flow cmn-dash" d="M378 204 V224" marker-end="url(#topo-arrow-flow)"/>
    <path id="topo-hop10" class="cmn-link cmn-link--flow cmn-dash" d="M448 182 H545 V224" marker-end="url(#topo-arrow-flow)"/>
  </g>

  <g class="cmn-node cmn-node--entry cmn-node--soft" id="topo-client" aria-labelledby="topo-client-label">
    <rect x="16" y="86" width="96" height="48" rx="10"/><text id="topo-client-label" x="64" y="105">Client</text>
    <text class="cmn-sub" x="64" y="120">SDK or app</text>
  </g>
  <g class="cmn-node cmn-node--flow" id="topo-gateway" aria-labelledby="topo-gateway-label">
    <rect x="144" y="86" width="116" height="48" rx="10"/><text id="topo-gateway-label" x="202" y="105">Gateway</text>
    <text class="cmn-sub" x="202" y="120">publishes 8080</text>
  </g>
  <g class="cmn-node cmn-node--flow" id="topo-auth" aria-labelledby="topo-auth-label">
    <rect x="308" y="36" width="96" height="44" rx="10"/><text id="topo-auth-label" x="356" y="53">Auth</text>
    <text class="cmn-sub" x="356" y="68">schema auth</text>
  </g>
  <g class="cmn-node cmn-node--flow" id="topo-account" aria-labelledby="topo-account-label">
    <rect x="416" y="36" width="104" height="44" rx="10"/><text id="topo-account-label" x="468" y="53">Account</text>
    <text class="cmn-sub" x="468" y="68">accounts</text>
  </g>
  <g class="cmn-node cmn-node--flow" id="topo-organization" aria-labelledby="topo-organization-label">
    <rect x="532" y="36" width="152" height="44" rx="10"/><text id="topo-organization-label" x="608" y="53">Organization</text>
    <text class="cmn-sub" x="608" y="68">organizations</text>
  </g>
  <g class="cmn-node cmn-node--flow" id="topo-usage" aria-labelledby="topo-usage-label">
    <rect x="308" y="88" width="120" height="44" rx="10"/><text id="topo-usage-label" x="368" y="105">Usage</text>
    <text class="cmn-sub" x="368" y="120">schema usage</text>
  </g>
  <g class="cmn-node cmn-node--flow" id="topo-billing" aria-labelledby="topo-billing-label">
    <rect x="440" y="88" width="120" height="44" rx="10"/><text id="topo-billing-label" x="500" y="105">Billing</text>
    <text class="cmn-sub" x="500" y="120">schema billing</text>
  </g>
  <g class="cmn-node cmn-node--flow" id="topo-deployment" aria-labelledby="topo-deployment-label">
    <rect x="572" y="88" width="152" height="44" rx="10"/><text id="topo-deployment-label" x="648" y="105">Deployment</text>
    <text class="cmn-sub" x="648" y="120">schema deployments</text>
  </g>
  <g class="cmn-node cmn-node--flow" id="topo-inference" aria-labelledby="topo-inference-label">
    <rect x="308" y="160" width="140" height="44" rx="10"/><text id="topo-inference-label" x="378" y="177">Inference</text>
    <text class="cmn-sub" x="378" y="192">no database</text>
  </g>
  <g class="cmn-node cmn-node--flow" id="topo-batch" aria-labelledby="topo-batch-label">
    <rect x="460" y="160" width="104" height="44" rx="10"/><text id="topo-batch-label" x="512" y="177">Batch</text>
    <text class="cmn-sub" x="512" y="192">schema batch</text>
  </g>
  <g class="cmn-node cmn-node--accent" id="topo-vllm" aria-labelledby="topo-vllm-label">
    <rect x="308" y="224" width="150" height="40" rx="10"/><text id="topo-vllm-label" x="383" y="239">vLLM</text>
    <text class="cmn-sub" x="383" y="253">GPU overlay</text>
  </g>
  <g class="cmn-node cmn-node--accent" id="topo-llama" aria-labelledby="topo-llama-label">
    <rect x="470" y="224" width="150" height="40" rx="10"/><text id="topo-llama-label" x="545" y="239">Simulator</text>
    <text class="cmn-sub" x="545" y="253">the default</text>
  </g>

  <circle class="cmn-packet cmn-travel" r="5" style="offset-path: path('M112 110 H144'); --cmn-travel: 0.5s; --cmn-delay: 0s;"/>
  <circle class="cmn-packet cmn-travel" r="5" style="offset-path: path('M260 110 V58 H308'); --cmn-travel: 0.9s; --cmn-delay: 0.2s;"/>
  <circle class="cmn-packet cmn-travel" r="5" style="offset-path: path('M260 110 H308'); --cmn-travel: 0.5s; --cmn-delay: 0.4s;"/>
  <circle class="cmn-packet cmn-travel" r="5" style="offset-path: path('M260 110 V182 H308'); --cmn-travel: 0.9s; --cmn-delay: 0.6s;"/>
  <circle class="cmn-packet cmn-packet--accent cmn-travel" r="5" style="offset-path: path('M378 204 V224'); --cmn-travel: 0.4s; --cmn-delay: 1.0s;"/>
  <circle class="cmn-packet cmn-packet--accent cmn-travel" r="5" style="offset-path: path('M448 182 H545 V224'); --cmn-travel: 0.9s; --cmn-delay: 1.2s;"/>

  <rect class="cmn-label-plate" x="92" y="66" width="84" height="16" rx="4"/><text class="cmn-label" x="134" y="78">key or JWT</text>
  <rect class="cmn-label-plate" x="266" y="92" width="36" height="16" rx="4"/><text class="cmn-label" x="284" y="104">JWT</text>
  <rect class="cmn-label-plate" x="264" y="120" width="42" height="16" rx="4"/><text class="cmn-label" x="285" y="132">/v1</text>
  <rect class="cmn-label-plate" x="390" y="204" width="84" height="16" rx="4"/><text class="cmn-label" x="432" y="216">engine call</text>
</svg>
</div>
<figcaption>The gateway is inside the boundary and is the only way in: it fans out to the console
services (steps 2–4), to the metering and money pair (steps 5–6), to deployment-service (see the table
below) and to the <code>/v1</code> lane (steps 7–8); step 9 is the engine call. The picture leaves out model-service, which
has no gateway route, and mcp-service, which the gateway reaches on `/mcp` for an AI client. Where two edges share a segment they are drawn on top of each other, so a line
appears to pass behind a service rather than through it. The edge to deployment-service runs in the gap between the two rows.</figcaption>
</figure>

<div class="cmn-legend">
  <span><i class="is-flow"></i> a request travelling (solid), and an engine call (solid, accent)</span>
</div>

1. **The client reaches the gateway** — the only container with a published port (`${GATEWAY_PORTS:-127.0.0.1:8080:8080}`: loopback only unless the variable says otherwise).
2. **The gateway forwards a console request** to auth-service after verifying the JWT locally against its
   cached JWKS, with `id-account` set and inbound identity headers stripped.
3. **Account and organization** answer from their own schemas; when account-service needs memberships it
   calls organization-service rather than reading its tables.
4. **Organization is the tenant**: status, tier, memberships, and the internal `tenant(id)` lookup.
5. **Usage** stores what was consumed: `POST /usage/events` from inference-service, plus sealed windows.
6. **Billing** prices a sealed window and writes a ledger entry, and posts the machine hours that deployment-service
   debits one slice at a time; its `no_credit:{org}` flag in Valkey turns the next `/v1` call that would cost reais into a 402.
7. **Inference** is the only way a customer's request reaches an engine, and the only writer of usage events. It has no database.
   deployment-service also calls the engines it launched: to check them, to watch them and to [measure their speed](../services/deployment.md#a-launch).
8. **Batch** runs Files and Batch API lines *through* inference-service over HTTP with a `batch-line` header.
9. **One or more engine replicas per model**: the simulator by default, vLLM on a GPU with `compose.gpu.yaml`.
   A model has a list of replicas, and inference picks one per request, taking a slot lease on it ([why](../decisions/0001-slot-leases-in-shared-store.md)); see [resilience](resilience.md).

## What each service owns

| Service | Schema | Holds | Reached by the gateway at |
|---|---|---|---|
| `gateway-service` | — | no data; it is the edge | — |
| `auth-service` | `auth` | `api_key`, `session`, `personal_token` | `/auth/login`, `/auth/register`, `/auth/whoami`, `/auth/refresh`, `/auth/logout`, `/auth/logout-all`, `/auth/personal-tokens`, `/auth/personal-tokens/{id}`, `/organizations/{organization}/api-keys/**` |
| `account-service` | `accounts` | `account`, `account_token`, `terms_acceptance` | `/accounts/{id}` (read, rename, erase), `/accounts/{id}/export`, `/accounts/{id}/email-change`, the public email endpoints |
| `organization-service` | `organizations` | `organization`, `membership` | `/organizations`, `/organizations/{id}`, `/organizations/{id}/members`, `/organizations/{id}/members/{idMember}` |
| `deployment-service` | `deployments` | `deployment`, `machine`, `loaded_model`, `deployment_event`, `rental_run`, `machine_speed`, `model_swap` | `/organizations/{organization}/deployments/**` |
| `model-service` | `models` | `model`, `model_clock` | none: five internal calls, no gateway route |
| `usage-service` | `usage` | `usage_event` and `refused_request` (daily partitions, 90 days), `usage_window`, `usage_seal` | `/usage/organizations/{id}/summary`, and `/usage/organizations/{organization}/deployments/{name}/requests` and `/window`, and `/usage/organizations/{organization}/deployment-requests` |
| `billing-service` | `billing` | `price`, `ledger_entry`, `balance`, `billing_cursor`, `unpriced_charge` | `/billing/organizations/{id}/balance`, `/billing/organizations/{id}/ledger` |
| `batch-service` | `batch` | `file` (the content is in S3), `batch`, `batch_line`, `batch_hold` | `/v1/files/**`, `/v1/batches/**`; one internal path (the batch hold, set and released) that has no gateway route |
| `inference-service` | — | nothing durable; usage goes to a Valkey stream | `/v1/chat/completions`, `/v1/images/generations`, `/v1/embeddings`, `/v1/rerank`, `/v1/audio/transcriptions`, `/v1/models`, `/v1/models/**`; with the registry on, one internal route that has no gateway route |
| `mcp-service` | — | nothing | `/mcp` |

Eight services hold a schema in one Postgres, created by Flyway and versioned by date. Where Hibernate is used
(account, auth, deployment, model, organization) it only validates; usage, billing and batch use plain JDBC.
Three services hold none: the gateway, inference-service and mcp-service. The point of `/v1` is that after a key-cache hit nothing on the token path reads a database (a miss asks auth-service)
([schemas](../data/schemas.md), [tenancy](../data/tenancy.md)).

## Where the state that is not a table lives

Valkey holds things that expire or are rebuilt, on purpose. Every key has one writer:

| Key | Written by | TTL |
|---|---|---|
| `apikey:{sha256}` | gateway (from auth-service's lookup); auth-service deletes it on revoke | 60 s, misses cached too |
| `login:pw:{sha256 of the e-mail}` | auth-service (wrong passwords at sign-in, one field per client address, also a SHA-256) | 15 min from a field's first try; a field is deleted by a right password, and a password reset deletes all of them, best effort |
| `session:closed:{account}` | auth-service (`closeSessions`: a password reset or an erasure), read by the sign-ins | 2 min |
| `pat:pw:{account}` | auth-service (the password attempts for a new personal token) | 1 h from the last attempt that went to the check; deleted by a right password |
| `no_credit:{org}` | billing-service (`CreditFlags`); read by the gateway and by inference for batch lines | none — state, re-synced every `reconcile-every` (10 min) |
| `rl:gw:{key:\|token:\|account:\|anonymous:}<id>` | gateway's flood brake (a hash: `tokens`, `last`) | at least 120 s, longer when a refill takes longer |
| `rl:{org:model}:requests\|input\|output` | inference's rate buckets (a hash: `level`, `at`) | until full again plus 1 s, about a minute at most |
| `lease:{model}:N` and `lease:{model}:org:{org}` | inference's in-flight slot leases (a sorted set per replica N, and one per organization) | each lease lives `lease-ttl` (30 s) and is renewed every third of it; the key outlives its newest member by 1 s |
| `v1:replica:{model}:state` | inference's operator drain state (`ReplicaStates`) | none |
| `usage:events` | inference-service (`UsageReporter`); consumer group `usage-relay` | no TTL — a stream; inference-service's relay deletes and acks an entry once usage-service has answered 202, or has refused that event on its own with 400 (it is then logged and dropped) |

## The container set

`docker/compose.yaml` defines twenty-one services. A plain `up` starts nineteen of them (eighteen stay running:
`valkey-volume` is a one-shot that fixes the ownership of Valkey's data directory). Two more start only under
a profile, and five overlay files change the set. The tutorial's command adds the MinIO overlay (three more containers, two of them one-shots that exit), so it ends with nineteen running: the eighteen and MinIO.

| Container | Image or build | Notes |
|---|---|---|
| `db` | `postgres:17.11-bookworm` (digest-pinned) | one database, eight schemas |
| `valkey-volume`, `valkey` | `valkey/valkey:9.0.6` (digest-pinned) | `--appendonly yes --appendfsync everysec`; the first container runs once and exits |
| `mailpit` | `axllent/mailpit:v1.31.4` | verification and reset mail, locally |
| `account`, `organization`, `model`, `deployment`, `auth`, `usage`, `billing`, `inference`, `batch`, `gateway`, `mcp` | `build: ../api/<name>/Dockerfile` | one jar per service, non-root, port 8080, management 8081 |
| `engine` | the simulator image, built once with `docker/sim/build.sh` (`ENGINE_IMAGE` swaps it) | the default engine; `ENGINE_REPLICAS` scales it |
| `engine-own` (profile `own-engine`), `engine-lb` (profile `fleet`) | the simulator again; `nginx:1.28-alpine` | a stand-in for a rented GPU in the smoke test; a replica picker for the fleet stand-in, not a product component |
| `tools` | built from `docker/tools` | a script host on the network: smoke, benches and the calls to internal endpoints |
| `prometheus` | `prom/prometheus:v3.15.0` | scrapes every `:8081/actuator/prometheus`, 15-day retention |
| `grafana` | `grafana/grafana:13.2.3` | dashboards provisioned from `docker/grafana` — both unpublished |

The overlays are `compose.gpu.yaml` (a `vllm` container, `vllm/vllm-openai:v0.35.0`, and the simulator switched
off), `compose.fleet.yaml` (two simulators, `engine-a` and `engine-b`, with the replica health gate on),
`compose.minio.yaml` (MinIO as the S3 for batch files, and a patch of `batch`), `compose.models.yaml`
(the model list read from a file) and `compose.machine.yaml` (the two secrets and the settings that point deployment-service at an own machine, which CI does not use; see [Run the stack on an own machine](../operations/own-machine.md)). There is one network, `internal`, and the gateway is on it with everything
else.

Compose wires readiness, not just startup: the healthcheck of each of the eleven Java services opens a socket to its own
management port and greps `/actuator/health/readiness` for `UP`, so `service_healthy` means "answering". The other
containers use their own probe (`pg_isready`, `valkey-cli ping`, the engine's `/health` where the engine has a shell, `promtool`). That probe exists in `compose.gpu.yaml` (the `vllm` container) and on `engine-lb` (the fleet profile's nginx); the simulator service `engine` has none, because its image has no shell, so `service_healthy` is not a promise about it and inference-service starts as soon as the engine container has started.

## The direction every dependency points

| Caller | Callee | How | Why |
|---|---|---|---|
| `gateway-service` | `mcp-service` | HTTP route `/mcp` | an AI client's calls, with the JWT that its personal token was exchanged for |
| `mcp-service` | `gateway-service` | HTTP (JDK client) | every tool call, with that JWT |
| `gateway-service` | `auth-service` | WebClient | `GET /api-keys/{hash}` on a cache miss, and `GET /auth/jwks` |
| `account-service` | `organization-service` | Feign `OrganizationController` | memberships for export and erasure |
| `account-service`, `auth-service` | each other | Feign `AuthController` / `AccountController` | `closeSessions` on erasure and password reset (twice for a reset), the personal tokens of an export, credential check and `whoami` |
| `auth-service` | `organization-service` | Feign `OrganizationController` | `tenant(id)` for key authentication, `member(id, idAccount)` |
| `organization-service` | `account-service`, `auth-service`, `billing-service` | Feign, three clients | an account lookup by email to add a member, and by ids to list members; the eviction of an organization's keys from auth's cache; opening the balance of a new organization |
| `usage-service` | `organization-service` | Feign | membership check behind the customer summary |
| `usage-service`, `billing-service` | each other | Feign | sealed windows one way, the price history the other |
| `billing-service`, `batch-service` | `organization-service` | Feign | the balance endpoint's membership check, and the erasure sweep |
| `deployment-service` | `organization-service`, `model-service` | Feign | tenant and membership checks; registering, marking and retiring the model a deployment serves |
| `deployment-service` | `batch-service`, `inference-service` | Feign | holding and releasing the batches and counting the requests of a model that is being changed |
| `deployment-service` | `billing-service` | Feign `BillingController` | the machine-hour debit and the balance read of launch and resume |
| `batch-service` | `inference-service` | HTTP | runs each batch line through `/v1/chat/completions` |
| `model-service` | `organization-service` | Feign `OrganizationController` | `tenant(id)`, to retire the models of a closed organization |
| `inference-service` | `model-service` | WebClient | `GET /models/active` on a timer, with the shared secret; no request makes the call, but a chat for a model name not yet read brings the next one forward |
| `deployment-service` | Hugging Face, the machine agent, an engine, the GPU rental providers, the public price lists and the central bank's rate | HTTP (JDK client) | a model's facts, for a launch and the catalog; what a machine holds, its downloads and starting and stopping the engine; the engine's health and the checks before it goes live; renting and ending a rented machine; the market's prices |
| `inference-service` | engine | WebClient | every customer request to an engine |

Five pairs are mutual: account ↔ auth, usage ↔ billing, and organization ↔ each of account, auth and billing.
So organization-service is not a leaf: the service every other one asks about tenants also calls three of
them. Each cycle is deliberate and has its reason written down — `depends_on` cannot express a cycle, so
usage's dependency on billing is deliberately absent from compose, and a summary taken while billing is down
answers tokens with a `null` cost instead of failing. [Service boundaries](boundaries.md) explains what the
cycle costs.

## Why it is like this

- **One database, many schemas.** A laptop runs one Postgres comfortably; eight would be eight more containers for
  no isolation the prototype needs. Schemas keep the boundary enforceable (a query naming another schema's
  table is visible in review) without paying for separate instances; [boundaries](boundaries.md) names the
  rejected alternative.
- **Compose DNS instead of service discovery.** `http://auth:8080` resolves because they are containers on the
  same network. There is no registry, no sidecar and no mesh, which is why every client URL is a configurable
  property with a compose default — that is also what lets an integration test point a client at a stub.
- **Valkey rather than Postgres for the request-path checks.** Key lookup, credit flag, rate buckets and
  slot leases are reads and writes a request cannot afford to do against a disk, and each one expires or is
  re-synced on its own.
- **The engines are separate processes.** Java never runs a model, never batches tokens and never touches a KV
  cache; it relays a stream and counts. The engine is vLLM on a GPU and a Go simulator by default. See [Inference](../services/inference.md).

## What would change it

An edge proxy in front of gateway replicas (Caddy is the design), a network split in three, and Kubernetes
with a Deployment per service are design only and are not built ([what is not built](../reference/not-built.md)). A second replica of the gateway or of inference-service already works: the flood brake,
the key cache, the credit flag and the in-flight slot leases are in Valkey. What stays in one JVM's memory is,
in the gateway, the route bulkhead permits, the count of those each organization holds, the count of uploads arriving per organization and route, and the local buckets that take over when Valkey is down; and, in inference-service, the virtual in-flight token counters, the leases that JVM holds, its reading of each replica's health, drain state and token budget, the memory budget for request bodies, and the readings the reconciler compares; and, in mcp-service, the confirmations already used. [Known gaps](../reference/gaps.md) has them.

## Where to look

- [docker/compose.yaml](https://github.com/carmonaai/back/blob/main/docker/compose.yaml) — the container set,
  healthchecks, volumes and every dependency edge (the GPU engine lives in `compose.gpu.yaml`, the fleet in `compose.fleet.yaml`).
- [gateway application.yaml](https://github.com/carmonaai/back/blob/main/api/gateway-service/src/main/resources/application.yaml)
  — the route table: id, uri, path, timeout, bulkhead and fallback code per route.
- [UsageApplication.java](https://github.com/carmonaai/back/blob/main/api/usage-service/src/main/java/ai/carmona/usage/UsageApplication.java)
  and [BillingApplication.java](https://github.com/carmonaai/back/blob/main/api/billing-service/src/main/java/ai/carmona/billing/BillingApplication.java)
  — the two `@EnableFeignClients` lines that close the mutual dependency.
