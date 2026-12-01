# Configuration reference

This page lists the settings an operator can change, service by service. Look a property up, read its default and what it does. To start the stack, read [Running it locally](running.md). Every default was read from the service's `application.yaml` or the Java class that binds it; where the two differ, both are given.

## How a value is chosen

A property has up to four sources. A later one wins.

1. The code default, where the Java class has one (`@DefaultValue`). Most have none: the value comes from the yaml.
2. `application.yaml` inside the jar.
3. `application-prod.yaml`, when `SPRING_PROFILES_ACTIVE=prod` is set. Only the gateway, auth-service and account-service ship one. [The production profile](#the-production-profile) lists what they change.
4. The environment. It wins over both files.

An environment variable is the property name in upper case, with dots as underscores and hyphens dropped: `carmona.gateway.batch-enabled` is `CARMONA_GATEWAY_BATCHENABLED`. A list is one comma-separated value. The "Env" column names a variable only where the yaml or a compose file names it; any other property can still be set by the rule.

Three rules catch most mistakes:

- **A duration needs its unit.** Spring reads a bare `30` as 30 milliseconds. Most timeouts and intervals also have a floor of 1 s, and the service refuses to start when a value is under it, naming the property.
- **A list is replaced, not merged.** Setting one element of `carmona.inference.models` from the environment replaces the whole list of the yaml.
- **A secret is never in a file of this repository.** A secret is marked "secret, set in the environment" below, with no value.

## Shared settings

| Property | Env | Default | What it does |
|---|---|---|---|
| `server.port` | | `8080` | The service's own port, on the internal network only. |
| `management.server.port` | | `8081` | Health probes and Prometheus metrics. Never published, never routed. |
| database URL (every service except the gateway and inference) | `DATABASE_HOST`, `DATABASE_PORT`, `DATABASE_DB`, `DATABASE_USERNAME`, `DATABASE_PASSWORD` | no default | Postgres. The password is a secret, set in the environment. Every URL sets `statement_timeout=5000`, so the database cancels a statement or a lock wait after 5 s. |
| Valkey | `VALKEY_HOST`, `VALKEY_PORT`, `VALKEY_PASSWORD` | no default | Used by the gateway, auth, billing and inference only. The password is a secret, set in the environment. |
| `carmona.internal.token-file` | `INTERNAL_TOKEN_FILE` | `/run/secrets/internal_token` | The file that holds the shared secret of the internal endpoints. account, auth, billing, deployment, model and organization do not start without a valid file. inference reads the same file to ask model-service for the registered models. |
| `spring.cloud.openfeign.client.config.<client>` (every service except the gateway and inference) | | `connect-timeout` 1000 ms, `read-timeout` 3000 ms | The timeouts of each service-to-service call. One exception is below. |
| `resilience4j.circuitbreaker.configs.default` (same services) | | window 20, minimum 10 calls, 50 % failures, 30 s open, 3 probes | One breaker setting for every Feign client. A 4xx answer does not count as a failure. |
| `resilience4j.bulkhead.configs.default` (same services) | | 25 concurrent calls, no wait | One bulkhead setting for every Feign client. |
| `logging.structured.format.console` | | `ecs` | JSON lines on stdout. Ids and counts only, never bodies. |

The one exception is deployment-service's `model` client: connect 1000 ms, read 5000 ms.

## gateway-service

The gateway has no database. It reads Valkey for the API-key cache, credit flags and rate buckets, with a 1 s connect and read timeout. Read [Gateway](../services/gateway.md) for what each part does.

| Property | Env | Default | What it does |
|---|---|---|---|
| `carmona.gateway.key-prefixes` | | `cmn_test_,cmn_live_`; prod `cmn_live_` | The API-key prefixes accepted. Another prefix is a 401 before any lookup. An empty list or a malformed entry stops the start. Must equal auth-service's `carmona.keys.prefix`. |
| `carmona.gateway.registration-open` | `CARMONA_GATEWAY_REGISTRATIONOPEN` | `false`; the local compose file sets `true` | While false, `POST /auth/register` is a 403 `registration_closed`, answered by the gateway itself. |
| `carmona.gateway.batch-enabled` | `CARMONA_GATEWAY_BATCHENABLED` | `true`; prod `false` | While false, every method on `/v1/files` and `/v1/batches` is a 404 before the API key is read. batch-service keeps running. |
| `carmona.gateway.trusted-proxies` | `CARMONA_GATEWAY_TRUSTED_PROXIES` | empty | CIDR networks the edge proxy connects from, comma-separated. Only a request from one of them has its last `X-Forwarded-For` entry believed. Empty means the client address is the TCP peer. A malformed entry stops the start. |
| `carmona.console.origins` | `CONSOLE_ORIGINS` | `http://localhost:3000` | The `Origin` values allowed on login, register, refresh and logout. |
| `carmona.gateway.drain-delay` | | `10s` | At shutdown, readiness goes not-ready at once and the listener keeps answering 503 for this long. |
| `spring.lifecycle.timeout-per-shutdown-phase` | | `660s` | How long the server waits for running requests after the listener closes. The container's grace period must exceed this plus `drain-delay`: compose sets 720 s. |
| `carmona.gateway.request-body.max-size` | `CARMONA_GATEWAY_REQUESTBODY_MAXSIZE` | `4MB` | Largest body of any `/v1` request except a chat POST. A declared length over it is a 413 `request_too_large`. It is also the batch upload cap. |
| `carmona.gateway.request-body.chat-max-size` | `CARMONA_GATEWAY_REQUESTBODY_CHATMAXSIZE` | `32MB` | Largest body of `POST /v1/chat/completions`. Must not be under `max-size`, or the gateway does not start. |
| `carmona.gateway.request-body.read-timeout` | | `10s` | A request body that sends nothing for this long is cut. |
| `carmona.gateway.request-body.timeout` | | `60s` | The most a request body may take in all. |
| `carmona.gateway.rate-limit.key` | `CARMONA_GATEWAY_RATELIMIT_KEY_BURST`, `CARMONA_GATEWAY_RATELIMIT_KEY_PERSECOND` | burst 6000, 100 per second | The flood brake for an API key. A token bucket in Valkey, shared by the replicas. |
| `carmona.gateway.rate-limit.account` | `CARMONA_GATEWAY_RATELIMIT_ACCOUNT_BURST`, `CARMONA_GATEWAY_RATELIMIT_ACCOUNT_PERSECOND` | burst 20, 10 per second | The brake for a console user (JWT). |
| `carmona.gateway.rate-limit.anonymous` | `CARMONA_GATEWAY_RATELIMIT_ANONYMOUS_BURST`, `CARMONA_GATEWAY_RATELIMIT_ANONYMOUS_PERSECOND` | burst 20, 1 per second | The brake for a client address, on login and register. |
| `carmona.gateway.upstream.dns-cache-ttl` | | `5s` | How long a DNS answer for an upstream name is trusted, so a replica that joins or leaves is noticed. |
| `carmona.access-log.dir` | | `/var/log/carmona` | Where the access log is written. One file a day, kept 184 days, then deleted. The retention is fixed in `logback-spring.xml`. |
| `spring.cloud.gateway...httpclient` | | connect 1000 ms, response 15 s, pool disabled | The floor for a route that sets no timeout. The pool is off on purpose, so replicas are balanced per request: do not turn it back on. |

The rate numbers are a backstop against a flood. The per-tier limits of inference-service are the quota.

### Route limits

Each route carries its own timeouts in its `metadata`. All routes connect in 1000 ms.

| Route | Response timeout | Max concurrent | Upload share |
|---|---|---|---|
| `inference` | 660 s | 64 | 8 |
| `batch` | 60 s | 16 | 4 |
| `usage-deployment` | 30 s | none | none |
| `auth`, `account-public`, `account`, `organization`, `api-keys`, `billing-balance`, `usage-summary`, `deployments` | 15 s | none | none |

A call over `max-concurrent` is a 429 `gateway_busy` and never reaches the circuit breaker. `upload-share` is how many of those permits one organization may hold while its request body is still arriving.

### Fixed in code

These are not properties. The circuit breaker of the `inference` and `batch` routes is a window of 20 calls, 50 % failures, 30 s open and 5 probes, and it counts only status 504. Its slow-call threshold is 700 s, above the longest route timeout. The Valkey reconnect delay is capped at 2 s. The settings are in `ResilienceConfiguration`.

## inference-service

The yaml here has the most settings. Read [Inference service](../services/inference.md) for the meaning of the model list and [Admission](../requests/admission.md) for how the limits act. `InferenceProperties` has no code default for the first table: the yaml value is the only default. A missing duration, `expected-replicas` or model list stops the start.

### Limits, timeouts and leases

| Property | Env | Default | What it does |
|---|---|---|---|
| `ttft-timeout` | | `30s` | Longest wait for the first event from the engine. |
| `idle-timeout` | | `30s` | Longest pause between events of a stream. |
| `response-timeout` | | `600s` | Longest wait for a non-streamed answer. Below the gateway's 660 s route timeout. |
| `admission-wait` | | `1500ms` | How long a paying tier at its in-flight cap waits for a slot before a 429. Trial, flex and batch requests are refused at once. May be 0. |
| `max-connections` | | `64` | The engine connection pool. A full pool answers 503 at once. The slots plus the queue of each replica must not exceed it. |
| `lease-ttl` | | `30s` | A slot lease in Valkey expires this long after its last renewal. The holder renews every third of it, so a holder that dies frees its slots within one ttl. |
| `expected-replicas` | `CARMONA_INFERENCE_EXPECTEDREPLICAS` | `1` | How many inference replicas run. With Valkey down, each admits the slots divided by this. Compose sets it from `INFERENCE_REPLICAS`. |
| `scrape-every` | | `5s` | How often the engine replicas' `/metrics` are read. The reconcile rides on this scrape. |
| `reconcile-every` | `CARMONA_INFERENCE_RECONCILEEVERY` | `1h` | How often engine token counters are compared with the usage stored. Compose sets it from `RECONCILE_EVERY`. |
| `usage-url` | | `http://usage:8080` | Where usage events go. |
| `usage-claim-after` | `CARMONA_INFERENCE_USAGECLAIMAFTER` | `60s` | A usage event not confirmed by then is sent again, so a dead instance's events are not lost. Compose sets `10s`. |
| `tiers.trial` | | 20 requests, 20,000 input tokens, 10,000 output tokens per minute, 2 in flight | Limits per organization and model. |
| `tiers.standard` | | 300 requests, 200,000 input, 50,000 output per minute, 4 in flight | Same. |
| `tiers.enterprise` | | 3000 requests, 2,000,000 input, 500,000 output per minute, 16 in flight | Same. All three tiers must exist, and `max-in-flight` must be at least 1. |

Every property above is under `carmona.inference.`. The yaml calls the tier values prototype values, not commercial ones.

### Request bodies

Under `carmona.inference.body.` The environment names are `CARMONA_INFERENCE_BODY_BUDGET`, `..._OFFLOADABOVE` and `..._DRAINUPTO`.

| Property | Default | What it does |
|---|---|---|
| `budget` | unset: a tenth of the JVM's maximum heap | The bytes of request bodies held at once. A request over it is a 503 `server_busy`. The service does not start under the largest body a model takes. |
| `offload-above` | `256KB` | A longer body is parsed on a worker, not on the event loop. `0` offloads every body. |
| `drain-up-to` | `64MB` | A request that declares a body longer than any model takes is read to its end and thrown away, then refused with a 413 `request_too_large`. A declared length over this is answered at once and the connection is closed. `0` turns the drain off. |

The most a body may be is not a setting: it is the largest context window, times 16 bytes.

### The model entry

`carmona.inference.models` is a list. The shipped yaml has one placeholder model. Compose replaces it through `CARMONA_INFERENCE_MODELS_0_*`. Each field below sits under `models[n].`.

| Property | Default | What it does |
|---|---|---|
| `id` | none | The name clients send and billing prices. It must not start with `org-`: that is the namespace of registered models. |
| `created` | none | When the model became available, shown by `GET /v1/models/{id}` as Unix seconds. Required, not in the future. |
| `url` or `replicas` | none | One engine address, or a list of replicas that supersedes it. A model needs one or the other. A replica may set its own `slots`, `queue` and `kv-tokens`. |
| `api-key` | none | The engine's key, for every replica. A secret, set in the environment. |
| `context-window` | none | Tokens per request, at least 1. Required. |
| `max-output` | none | The cap on `max_tokens`, from 1 to the window. Required. |
| `slots` | none | Requests one replica runs at once, at least 1. Required, on the model or on each replica. |
| `queue` | none | Places that may wait at one replica. `0` is allowed. Required. |
| `kv-tokens` | none | The replica's KV cache in tokens. The engine's own `vllm:cache_config_info` wins when it exposes one. |
| `reasoning.efforts`, `.default`, `.template-kwarg` | none | The levels a client may ask for with `reasoning_effort`. |
| `tiers` | none | This model's own limits per tier, replacing the global ones for this model. An entry states all four limits. |
| `ttft-timeout`, `idle-timeout`, `response-timeout` | the global ones | The model's own timeouts. `response-timeout` may not exceed the global one. |
| `prefill.ms-per-token`, `prefill.ceiling` | the global ones | The model's own prefill allowance. |

### Guards and engine checks

Under `carmona.inference.`. Each block is written out in the yaml as comments, with the code default.

| Property | Default | What it does |
|---|---|---|
| `contract.enabled` | `true` | The engine contract check: a gauge and a log line, never a refusal. |
| `contract.startup-grace`, `contract.recheck-every` | `120s`, `10m` | How long an engine that does not answer is asked again before one warning; the pause between two full readings. |
| `contract.fail-fast` | `false` | `true` exits the service when the first complete reading fails a check. |
| `contract.capacity-ratio` | `0.8` | The share of the KV cache one full-window request may take before the check warns. |
| `contract.required-families` | the eight vLLM families | The metric families every replica must expose. Compose sets four for the simulator (`CARMONA_INFERENCE_CONTRACT_REQUIREDFAMILIES`). |
| `control-tokens.enabled` | `true` | The guard against client text that looks like the chat template's role markers. |
| `control-tokens.hard-mode`, `.soft-mode` | `neutralize` | `neutralize` sends a copy upstream with a zero-width space inserted. `reject` answers 400 `control_token_in_content`. |
| `control-tokens.roles` | `system, user, assistant, tool` | The roles a message may have. Any other is a 400 `invalid_role`. A model may list its own. |
| `health.enabled` | `false` | The replica health gate. Off, every replica is eligible. The fleet compose file turns it on (`CARMONA_INFERENCE_HEALTH_ENABLED`). |
| `health.dead-after` | `3` | Consecutive unanswered scrapes before a replica is out. |
| `health.connect-failures`, `health.window`, `health.recover-after` | `3`, `10s`, `2` | Refused connects within the window also take a replica out. `recover-after` answered scrapes bring it back. |
| `prefill.ms-per-token` | `0` | Milliseconds of prefill per estimated input token. `0` gives every prompt the plain `ttft-timeout`. |
| `prefill.ceiling` | `55s` | The longest first-token wait any prompt is given. From 1 s to 600 s. |

### Registered models, drain and shutdown

| Property | Env | Default | What it does |
|---|---|---|---|
| `registry.url` | `CARMONA_INFERENCE_REGISTRY_URL` | unset: the registry is off | model-service's address. An http or https URL with a host and no user name. |
| `registry.max-context-window` | `CARMONA_INFERENCE_REGISTRY_MAXCONTEXTWINDOW` | none | Required when `url` is set. The largest window a registered model may have. Read at start, so a higher value takes a restart. Must agree with model-service. |
| `registry.refresh-every`, `registry.max-models` | | `5s`, `32` | How often the list is read; the most registered models at once. |
| `drain.default-grace` | | `60s` | How long a draining replica keeps running requests before it is shown overdue. From 1 s to 24 h. |
| `drain.max-off-retry-after` | | `3600s` | The longest retry time told to a client when every replica is out. |
| `shutdown.settle` | | `30s` in the yaml; `1s` in code | The longest wait after the listener closes for usage and leases to be written. `0` turns it off; at most 30 s. |
| `refusal-records.per-minute` | | `60` | The most refusal records one deployment leaves in a clock minute. usage-service holds the same number. |
| `spring.lifecycle.timeout-per-shutdown-phase` | | `660s` | As in the gateway. Compose gives the container 720 s. |

The registry, drain and shutdown properties are under `carmona.inference.`. Drain is used by `POST /actuator/drain` on the management port, which writes: keep port 8081 unpublished.

The `gpu` profile (`application-gpu.yaml`) replaces the model list with one real vLLM model. No compose file in the repository sets `SPRING_PROFILES_ACTIVE=gpu`: `compose.gpu.yaml` changes the model through environment variables instead.

## batch-service

Read [Batch](../services/batch.md) for how files and lines move. The gateway hides batch in production.

| Property | Env | Default | What it does |
|---|---|---|---|
| `carmona.batch.inference-url` | | `http://inference:8080` | Where batch lines are sent. |
| `carmona.batch.workers` | | `2` | Lines in flight per instance. inference-service still caps batch per model. |
| `carmona.batch.poll-every` | | `500ms` | How often idle workers look for pending lines. |
| `carmona.batch.finish-every` | | `2s` | How often batches are completed, cancelled or expired. |
| `carmona.batch.erase-every` | `CARMONA_BATCH_ERASE_EVERY` | `1m`; compose `5s` | How often the batch data of closed organizations is erased. |
| `carmona.batch.expire-cron` | | `0 17 * * * *` | Deletes files past their retention: hourly, at minute 17. |
| `carmona.batch.file-retention` | | `7d` | Files, uploaded and output, are deleted this long after they are written. At least 1 minute. |
| `carmona.batch.storage.endpoint` | `STORAGE_ENDPOINT` | empty: AWS S3 | The S3-compatible endpoint. The compose MinIO file sets `http://minio:9000`. |
| `carmona.batch.storage.region` | `STORAGE_REGION` | none; compose `us-east-1` | The region the S3 client insists on. MinIO ignores it. |
| `carmona.batch.storage.bucket` | `STORAGE_BUCKET` | none | The bucket that holds the file content. |
| `carmona.batch.storage.access-key`, `.secret-key` | `STORAGE_ACCESS_KEY`, `STORAGE_SECRET_KEY` | none | Secret, set in the environment. |
| `carmona.batch.storage.max-downloads` | `STORAGE_MAX_DOWNLOADS` | `16` | Downloads streaming to clients at once. A further one is refused as busy. |
| `carmona.batch.storage.download-timeout` | `STORAGE_DOWNLOAD_TIMEOUT` | `15m` | One download in total, however steadily the client reads. |
| `carmona.batch.storage.attempt-timeout` | `STORAGE_ATTEMPT_TIMEOUT` | `30s` | One HTTP attempt of an S3 call. |
| `carmona.batch.storage.call-timeout` | `STORAGE_CALL_TIMEOUT` | `2m` | One S3 call with its retries. |
| `spring.servlet.multipart.max-file-size`, `max-request-size` | | `4MB` | The upload cap. Raise it together with the gateway's `request-body.max-size`, or the refusal only moves. |
| `spring.datasource.hikari.maximum-pool-size` | | `10` | Each worker holds one connection for its whole call: keep it above `workers` plus 4. |

## account-service

Read [Account](../services/account.md).

| Property | Env | Default | What it does |
|---|---|---|---|
| `carmona.account.unverified-retention` | | `7d` | The daily sweep erases accounts never verified after this long. At least 24 h, the life of the verification link. |
| `carmona.account.sweep-batch-size` | | `500` | Rows deleted per statement. From 1 to 1000. |
| `carmona.account.sweep-max-batches` | | `20` | Statements per run for each kind of row. From 1 to 100. |
| `carmona.account.sweep-cron` | | `0 41 3 * * *` | When the sweep runs: every day at 03:41. `-` switches it off. |
| `carmona.mail.from` | `CARMONA_MAIL_FROM` | a local placeholder sender | The sender of verification and reset mail. Production sets it. |
| `carmona.console.url` | `CONSOLE_URL` | `http://localhost:3000` | Where the links in the mails point. |
| `spring.mail.host` | `MAIL_HOST` | none | The SMTP host. Compose points it at Mailpit. |
| `spring.mail.port` | `MAIL_PORT` | `1025` | The SMTP port. |
| `spring.mail.properties.mail.smtp.*timeout` | | connect 2000 ms, read 3000 ms, write 3000 ms | Bounds a mail send. |
| SMTP login and TLS | `SPRING_MAIL_USERNAME`, `SPRING_MAIL_PASSWORD`, `SPRING_MAIL_PROPERTIES_MAIL_SMTP_AUTH`, `SPRING_MAIL_PROPERTIES_MAIL_SMTP_STARTTLS_ENABLE` | unset | The provider's SMTP settings in production. The password is a secret, set in the environment. The prod profile also sets `starttls.required` to `true`. |

## auth-service

Read [Auth](../services/auth.md).

| Property | Env | Default | What it does |
|---|---|---|---|
| `carmona.jwt.private-key` | `JWT_PRIVATE_KEY` | none | The key that signs access tokens. A secret, set in the environment. |
| `carmona.keys.prefix` | | `cmn_test_`; prod `cmn_live_` | What new API keys start with. Must equal the gateway's `key-prefixes` in production. |

## billing-service

Read [Billing](../services/billing.md).

| Property | Env | Default | What it does |
|---|---|---|---|
| `carmona.billing.debit-every` | `CARMONA_BILLING_DEBIT_EVERY` | `60s`; compose `2s` | How often the next sealed usage windows are pulled and billed. |
| `carmona.billing.reconcile-every` | | `10m` | How often every `no_credit` flag is re-synced and the balance is checked against the ledger. |
| `carmona.billing.gauge-every` | | `10s` | The refresh of the debit-lag and no-credit gauges. |

## usage-service

Read [Metering](../services/metering.md).

| Property | Env | Default | What it does |
|---|---|---|---|
| `carmona.usage.window` | `CARMONA_USAGE_WINDOW` | `5m`; compose `10s` | The billing window, by arrival time. |
| `carmona.usage.grace` | `CARMONA_USAGE_GRACE` | `60s`; compose `2s` | A window is sealed this long after it ends. |
| `carmona.usage.seal-every` | `CARMONA_USAGE_SEAL_EVERY` | `60s`; compose `2s` | How often the seal job runs. |
| `carmona.usage.gauge-every` | | `10s` | The refresh of the seal-lag gauge. |
| `carmona.usage.record-reads-at-once` | | `4` | Record reads that run at once in one replica. A fifth is refused at once. |
| `carmona.usage.refusal-records-per-minute` | | `60` | The refusal-record limit for one deployment in one clock minute. Keep it equal to inference-service's. |
| `carmona.usage.numbers.record-limit` | | `1500000` | The most request records a window read may hold. Over it, nothing is computed from part of them. |
| `carmona.usage.numbers.deadline` | | `20s` | After this long, no further statement of a window read is started. |

## organization-service

Read [Organization](../services/organization.md).

| Property | Env | Default | What it does |
|---|---|---|---|
| `carmona.organization.max-organizations-per-account` | `MAX_ORGANIZATIONS_PER_ACCOUNT` | `3` | The most organizations one account may create. The yaml is the only default; below 1 the service does not start. |

## model-service

Read [Model](../services/model.md).

| Property | Env | Default | What it does |
|---|---|---|---|
| `carmona.model.key-file` | `MODEL_KEY_FILE` | `/run/secrets/model_key` | The file with the data key that seals engine keys in the database. Without it the service does not start; if the key is lost, models must be registered again. |
| `carmona.model.allow-http` | `MODEL_ALLOW_HTTP` | `false`; compose `true` | `true` also allows a plain-http replica. Lab networks only. |
| `carmona.model.allow-internal-hosts` | `MODEL_ALLOW_INTERNAL_HOSTS` | `false`; compose `true` | `true` also allows a name without a dot and a private address. Lab networks only. |
| `carmona.model.max-context-window` | `MODEL_MAX_CONTEXT_WINDOW` | none | The largest window a registration may state. Required: the service does not start without it. Must agree with inference-service's registry ceiling. |
| `carmona.model.max-active` | `MODEL_MAX_ACTIVE` | `32` | How many entries may be active at once. At least 1. |
| `carmona.model.sweep-every` | `MODEL_SWEEP_EVERY` | `1m`; compose `5s` | How often models of closed organizations are retired. At least 1 s. |

## deployment-service

Read [Deployment](../services/deployment.md).

| Property | Env | Default | What it does |
|---|---|---|---|
| `carmona.deployment.sweep-every` | `DEPLOYMENT_SWEEP_EVERY` | `1m`; compose `5s` | The wait between two passes that end the deployments of closed organizations. At least 1 s. |

## Variables of the compose stack

These are read by the compose files in `docker/`, not by a service. Secrets are named only.

| Variable | Default | What it does |
|---|---|---|
| `ENGINE_URL` | `http://engine:8000` | The engine address of the single model. The fleet file points it at the load balancer. |
| `ENGINE_SLOTS`, `ENGINE_QUEUE` | `4`, `2` | The model's `slots` and `queue`. A fleet sets the sums over its simulators. |
| `INFERENCE_REPLICAS` | `1` | Inference containers. Also sets `expected-replicas`. |
| `GATEWAY_REPLICAS` | `1` | Gateway containers. |
| `GATEWAY_PORTS` | `127.0.0.1:8080:8080` | The one published port. |
| `ENGINE_REPLICAS` | `1` | Simulator containers. |
| `ENGINE_MAX_REQUEST_BODY_MB` | `4` | The largest body the simulator takes. Raise it to the largest body you send. |
| `REGISTRY_MAX_CONTEXT_WINDOW` | `131072` | One ceiling for model-service and inference-service. |
| `DB_NAME`, `DB_USER` | none | Database name and user, from `docker/.env`. See `docker/.env.example` for every name. |
| `DB_PASSWORD`, `VALKEY_PASSWORD`, `JWT_PRIVATE_KEY`, `ENGINE_API_KEY`, `VLLM_API_KEY`, `GRAFANA_ADMIN_PASSWORD`, `MINIO_ROOT_USER`, `MINIO_ROOT_PASSWORD`, `STORAGE_ACCESS_KEY`, `STORAGE_SECRET_KEY` | none | Secrets, set in the environment. |

The two secret files, `internal_token` and `model_key`, are made by `docker/init-secrets.sh` and mounted from `docker/secrets/`.

## The production profile

`SPRING_PROFILES_ACTIVE=prod` is the profile production sets. These are all its overrides:

| Service | Property | Dev default | Prod |
|---|---|---|---|
| gateway | `carmona.gateway.key-prefixes` | `cmn_test_,cmn_live_` | `cmn_live_` |
| gateway | `carmona.gateway.batch-enabled` | `true` | `false` |
| auth | `carmona.keys.prefix` | `cmn_test_` | `cmn_live_` |
| account | `spring.mail.properties.mail.smtp.starttls.required` | unset | `true` |

Forgetting the profile fails nothing and logs nothing. The gateway then still accepts `cmn_test_` keys and still shows batch. After a deployment, check that an old `cmn_test_` key gets a 401 and that `POST /v1/batches` with a valid key gets a 404. `registration-open` is false in both profiles: only the local compose file turns it on.

## Where to look

- [Gateway `application.yaml`](https://github.com/carmonaai/back/blob/main/api/gateway-service/src/main/resources/application.yaml): routes, limits and the comments on the numbers.
- [Inference `application.yaml`](https://github.com/carmonaai/back/blob/main/api/inference-service/src/main/resources/application.yaml): every inference setting, with the commented blocks.
- [`InferenceProperties.java`](https://github.com/carmonaai/back/blob/main/api/inference-service/src/main/java/ai/carmona/inference/InferenceProperties.java): the rules that stop the start.
- [`compose.yaml`](https://github.com/carmonaai/back/blob/main/docker/compose.yaml): which variable sets which property on the local stack.
- [`compose.minio.yaml`](https://github.com/carmonaai/back/blob/main/docker/compose.minio.yaml): the batch storage variables.
