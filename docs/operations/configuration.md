# Configuration reference

This page lists the settings an operator can change, service by service. Look a property up, read its default and what it does. To start the stack for the first time, read [Run it on your machine](../start/run-locally.md); for the GPU overlay and models, [Running it locally](running.md); when a start fails, [Troubleshooting](troubleshooting.md). Every default was read from the service's `application.yaml` or the Java class that binds it; where the two differ, both are given.

## How a value is chosen

A property has up to four sources. A later one wins.

1. The code default, where the Java class has one (`@DefaultValue`). Most have none: the value comes from the yaml.
2. `application.yaml` inside the jar.
3. `application-prod.yaml`, when `SPRING_PROFILES_ACTIVE=prod` is set. Only the gateway, auth-service and account-service ship one. [The production profile](#the-production-profile) lists what they change.
4. The environment. It wins over both files.

An environment variable is the property name in upper case, with dots as underscores and hyphens dropped: `carmona.gateway.batch-enabled` is `CARMONA_GATEWAY_BATCHENABLED`. A hyphen may also be written as an underscore, as in `CARMONA_BATCH_ERASE_EVERY`. A list is one comma-separated value. The "Env" column names a variable only where the yaml or a compose file names it; any other property can still be set by the rule.

Three rules catch most mistakes:

- **A duration needs its unit.** Spring reads a bare `30` as 30 milliseconds. Most timeouts and intervals also have a floor of 1 s, and the service refuses to start when a value is under it, naming the property.
- **A list is replaced, not merged.** Setting one element of `carmona.inference.models` from the environment replaces the whole list of the yaml.
- **A secret is never in a file of this repository.** A secret is marked "secret, set in the environment" below, with no value.

## Shared settings

| Property | Env | Default | What it does |
|---|---|---|---|
| `server.port` | | `8080` | The service's own port, on the internal network only. |
| `management.server.port` | | `8081` | Health probes and Prometheus metrics. Never published, never routed. |
| database URL (every service except the gateway, inference and mcp-service) | `DATABASE_HOST`, `DATABASE_PORT`, `DATABASE_DB`, `DATABASE_USERNAME`, `DATABASE_PASSWORD` | no default | Postgres. The password is a secret, set in the environment. Every URL sets `statement_timeout=5000`, so the database cancels a statement or a lock wait after 5 s. |
| Valkey | `VALKEY_HOST`, `VALKEY_PORT`, `VALKEY_PASSWORD` | no default | Used by the gateway, auth, billing and inference only. The password is a secret, set in the environment. |
| `carmona.internal.token-file` | `INTERNAL_TOKEN_FILE` | `/run/secrets/internal_token` | The file that holds the shared secret of the internal endpoints. account, auth, batch, billing, deployment, model, organization, usage and inference do not start without a valid file. inference sends the secret to usage-service and, when `carmona.inference.registry.url` is set, to model-service, and checks the callers of its own route `GET /internal/in-flight`. |
| `spring.cloud.openfeign.client.config.<client>` (every service except the gateway, inference and mcp-service) | | `connect-timeout` 1000 ms, `read-timeout` 3000 ms | The timeouts of each service-to-service call. Three exceptions are below. |
| `resilience4j.circuitbreaker.configs.default` (same services) | | window 20, minimum 10 calls, 50 % failures, 30 s open, 3 probes | One breaker setting for every Feign client. A 4xx answer does not count as a failure. |
| `resilience4j.bulkhead.configs.default` (same services) | | 25 concurrent calls, no wait | One bulkhead setting for every Feign client. |
| `logging.structured.format.console` | | `ecs` | JSON lines on stdout. Ids and counts only, never bodies. |

The three exceptions are deployment-service's `model`, `billing` and `batch` clients: connect 1000 ms, read 5000 ms.

mcp-service has no database, Feign, breaker or bulkhead setting. Its one setting is [`carmona.mcp.gateway-url`](../services/mcp.md#settings).

## gateway-service

The gateway has no database. It reads Valkey for the API-key cache, credit flags and rate buckets, with a 1 s connect and read timeout. Read [Gateway](../services/gateway.md) for what each part does.

| Property | Env | Default | What it does |
|---|---|---|---|
| `carmona.gateway.key-prefixes` | | `cmn_test_,cmn_live_`; prod `cmn_live_` | The API-key prefixes accepted. Another prefix is a 401 before any lookup. An empty list or a malformed entry stops the start. Must equal auth-service's `carmona.keys.prefix`. |
| `carmona.gateway.registration-open` | `CARMONA_GATEWAY_REGISTRATIONOPEN` | `false`; the local compose file sets `true` | While false, `POST /auth/register` is a 403 `registration_closed`, answered by the gateway itself. |
| `carmona.gateway.batch-enabled` | `CARMONA_GATEWAY_BATCHENABLED` | `true`; prod `false` | While false, every method on `/v1/files` and `/v1/batches` is a 404 before the API key is read. batch-service keeps running. |
| `carmona.gateway.trusted-proxies` | `CARMONA_GATEWAY_TRUSTED_PROXIES` | empty | CIDR networks the edge proxy connects from, comma-separated. Only a request from one of them has its last `X-Forwarded-For` entry believed. Empty means the client address is the TCP peer. A malformed entry stops the start. |
| `carmona.console.origins` | `CONSOLE_ORIGINS` | `http://localhost:3000` | The `Origin` values allowed on login, register, refresh, logout and logout-all, and on `/mcp`. |
| `carmona.gateway.drain-delay` | | `10s` | At shutdown, readiness goes not-ready at once and the listener keeps answering 503 for this long. |
| `spring.lifecycle.timeout-per-shutdown-phase` | | `660s` | How long the server waits for running requests after the listener closes. The container's grace period must exceed this plus `drain-delay`: compose sets 720 s. |
| `carmona.gateway.request-body.max-size` | `CARMONA_GATEWAY_REQUESTBODY_MAXSIZE` | `4MB` | Largest body of any `/v1` request except a chat POST, a POST with a sound file (`/v1/audio/transcriptions`, 26,000,000 bytes, fixed) and the picture path (`/v1/images/generations`, 32 KiB, fixed). A declared length over it is a 413 `request_too_large`. It is also the batch upload cap. |
| `carmona.gateway.request-body.chat-max-size` | `CARMONA_GATEWAY_REQUESTBODY_CHATMAXSIZE` | `32MB` | Largest body of `POST /v1/chat/completions`. Must not be under `max-size`, or the gateway does not start. |
| `carmona.gateway.request-body.read-timeout` | | `10s` | A request body that sends nothing for this long is cut. |
| `carmona.gateway.request-body.timeout` | | `60s` | The most a request body may take in all. |
| `server.netty.idle-timeout` | | `75s` | A connection with no request running is closed after this: before the first request, while a request head is arriving, and between two. It cuts no running request ([Gateway](../services/gateway.md#what-v1requestfilter-refuses)). |
| `carmona.gateway.rate-limit.key` | `CARMONA_GATEWAY_RATELIMIT_KEY_BURST`, `CARMONA_GATEWAY_RATELIMIT_KEY_PERSECOND` | burst 6000, 100 per second | The flood brake for an API key. A token bucket in Valkey, shared by the replicas. |
| `carmona.gateway.rate-limit.account` | `CARMONA_GATEWAY_RATELIMIT_ACCOUNT_BURST`, `CARMONA_GATEWAY_RATELIMIT_ACCOUNT_PERSECOND` | burst 20, 10 per second | The brake for a console user (JWT). |
| `carmona.gateway.rate-limit.anonymous` | `CARMONA_GATEWAY_RATELIMIT_ANONYMOUS_BURST`, `CARMONA_GATEWAY_RATELIMIT_ANONYMOUS_PERSECOND` | burst 20, 1 per second | The brake for a client address, on the calls that need no token (login and register among them), also when one carries a token. |
| `carmona.gateway.rate-limit.token` | `CARMONA_GATEWAY_RATELIMIT_TOKEN_BURST`, `CARMONA_GATEWAY_RATELIMIT_TOKEN_PERSECOND` | burst 30, 5 per second | The brake for one personal token on `/mcp`. |
| `carmona.gateway.upstream.dns-cache-ttl` | | `5s` | How long a DNS answer for an upstream name is trusted, so a replica that joins or leaves is noticed. |
| `carmona.access-log.dir` | | `/var/log/carmona` | Where the access log is written. One file a day, kept 184 days, then deleted. The retention is fixed in `logback-spring.xml`. |
| `spring.cloud.gateway...httpclient` | | connect 1000 ms, response 15 s, pool disabled | The floor for a route that sets no timeout. The pool is off on purpose, so replicas are balanced per request: do not turn it back on. |

Not listed: the upstream address of each route, `carmona.auth.url` (default `http://auth:8080`), `carmona.jwt.jwks-uri` (default `http://auth:8080/auth/jwks`) and `carmona.gateway.upstream.dns-server` (unset; only the integration test sets it). The defaults fit the compose network.

The rate numbers are a backstop against a flood. The per-tier limits of inference-service are the quota.

### Route limits

Each route carries its own timeouts in its `metadata`. All routes connect in 1000 ms.

| Route | Response timeout | Max concurrent | Organization share | Upload share |
|---|---|---|---|---|
| `inference` | 660 s | 96 | 64 | 8 |
| `mcp` | 60 s | 64 | none | none |
| `batch` | 60 s | 16 | none | 4 |
| `deployment-launch`, `deployment-actions`, `deployment-swap` | 25 s | none | none | none |
| `catalog`, `catalog-offers`, `catalog-check`, `catalog-smaller`, `catalog-presets`, `deployment-fit`, `deployment-swap-check` | 20 s | none | none | none |
| `usage-deployment`, `usage-deployment-requests` | 30 s | none | none | none |
| `auth`, `auth-logout-all`, `personal-tokens`, `personal-token`, `account-export`, `account-public`, `account`, `organization`, `organization-members`, `organization-member`, `organization-rename`, `account-rename`, `account-email-change`, `api-keys`, `billing-balance`, `billing-ledger`, `usage-summary`, `deployments`, `deployment-reads` | 15 s | none | none | none |

A call over `max-concurrent` is a 429 `gateway_busy` and never reaches the circuit breaker. `organization-share` is how many of those permits one organization may hold at once, each until its call ends; a call over it is the same 429. `upload-share` is how many of those permits one organization may hold while its request body is still arriving.

### Fixed in code

These are not properties. The circuit breaker of the `inference` and `batch` routes is a window of 20 calls, 50 % failures, 30 s open and 5 probes. It does not judge before 20 calls have been made. Of the upstream's answers only status 504 counts; 500, 502 and 503 pass through and are not counted. Connect failures (refused or timed out) and the route timeout count too, so a stopped upstream can open it. Body faults of the client are ignored. Its slow-call threshold is 700 s, above the longest route timeout. The Valkey reconnect delay is capped at 2 s. The settings are in `ResilienceConfiguration`.

## inference-service

The inference-service has the most settings, so they are on their own page: [Configuration of inference-service](configuration-inference.md). It covers the limits, timeouts and leases, the request bodies, the model entry, the guards and engine checks, and the registered models, drain and shutdown.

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
| `carmona.account.terms-version` | | `placeholder-1` | The version of the terms of use that a sign-up must name. Letters, digits, dot, underscore, hyphen, 1 to 64 characters; the service does not start otherwise. |
| `carmona.account.privacy-version` | | `placeholder-1` | The same for the privacy notice. |
| `carmona.mail.from` | `CARMONA_MAIL_FROM` | a local placeholder sender | The sender of verification and reset mail. In production its host must not be `localhost`, end in `.local` or be a loopback address, or the service does not start. |
| `carmona.console.url` | `CONSOLE_URL` | `http://localhost:3000` | Where the links in the mails point. The same rule as `carmona.mail.from` holds in production. |
| `spring.mail.host` | `MAIL_HOST` | none; the yaml has no default, so the service does not start without it | The SMTP host. Compose points it at Mailpit. |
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
| `carmona.deployment.pipeline.tick-every` | `CARMONA_DEPLOYMENT_PIPELINE_TICK_EVERY` | `5s` | How often the pipeline looks for a deployment that is due. At least 1 s. |
| `carmona.deployment.pipeline.lease` | `CARMONA_DEPLOYMENT_PIPELINE_LEASE` | `3m` | How long a deployment that one worker has taken stays that worker's, so a crashed instance is replaced after this long. The check of an image model picked by name holds its deployment 3 minutes longer. At least 2 m. |
| `carmona.deployment.pipeline.watch-every` | `CARMONA_DEPLOYMENT_PIPELINE_WATCH_EVERY` | `30s` | The wait between two health reads of a serving deployment (5 s, fixed, while its model is being changed). At least 5 s. |
| `carmona.deployment.pipeline.audit-every` | `CARMONA_DEPLOYMENT_PIPELINE_AUDIT_EVERY` | `5m` | How often every machine is asked what it runs, to stop an engine no deployment owns. At least 1 m. |
| `carmona.deployment.pipeline.timeouts.requested` | `CARMONA_DEPLOYMENT_PIPELINE_TIMEOUTS_REQUESTED` | `2m` | How long a deployment may stay in `requested` before it fails. Judged by when a step was due, not by when it was taken ([a launch](../services/deployment.md#a-launch)). At least 10 s. |
| `carmona.deployment.pipeline.timeouts.renting` | `CARMONA_DEPLOYMENT_PIPELINE_TIMEOUTS_RENTING` | `5m` | The same for `renting`. At least 10 s. |
| `carmona.deployment.pipeline.timeouts.starting-engine` | `CARMONA_DEPLOYMENT_PIPELINE_TIMEOUTS_STARTING_ENGINE` | `10m` | The same for `starting_engine`, counted from the last time the pull of the engine image was seen moving, or from the start of the state when the agent does not say how far it is ([the engine image](../services/deployment.md#a-launch)). At least 10 s. |
| `carmona.deployment.pipeline.timeouts.starting-engine-max` | `CARMONA_DEPLOYMENT_PIPELINE_TIMEOUTS_STARTING_ENGINE_MAX` | `40m` | The longest a deployment may stay in `starting_engine`, however the image pull moves; judged by when a step was due, like `requested`. At least `starting-engine`: an installation that raised `starting-engine` above 40 minutes must raise this too, or the service does not start. |
| `carmona.deployment.pipeline.timeouts.loading-model` | `CARMONA_DEPLOYMENT_PIPELINE_TIMEOUTS_LOADING_MODEL` | `15m` | The same for `loading_model`; the engine starts from the files the download step has put on the machine. At least 10 s. |
| `carmona.deployment.pipeline.timeouts.checking` | `CARMONA_DEPLOYMENT_PIPELINE_TIMEOUTS_CHECKING` | `3m` | The same for `checking`; the check of an image model picked by name has five times it ([its check](../services/deployment.md#a-launch)). At least 10 s. |
| `carmona.deployment.pipeline.timeouts.stopping` | `CARMONA_DEPLOYMENT_PIPELINE_TIMEOUTS_STOPPING` | `12m` | How long a stop may take before the deployment lands with its release still pending; judged by when a step was due, like `requested`. At least 10 s. |
| `carmona.deployment.pipeline.timeouts.downloading-base` | `CARMONA_DEPLOYMENT_PIPELINE_TIMEOUTS_DOWNLOADING_BASE` | `10m` | The fixed part of how long the download of the model may take before the deployment fails. The limit is this plus the weights of the model at `downloading-floor-bytes-per-second`, at most `downloading-max`: a model of 4 GiB gets 16 min 49 s. The answer shows the limit as `stateLimitSeconds`; like `requested`, it is judged by when a step was due (the stall below is judged by the clock). At least 10 s. |
| `carmona.deployment.pipeline.timeouts.downloading-max` | `CARMONA_DEPLOYMENT_PIPELINE_TIMEOUTS_DOWNLOADING_MAX` | `4h` | The longest limit of a download, however large the model. At least `downloading-base`. |
| `carmona.deployment.pipeline.timeouts.downloading-stall` | `CARMONA_DEPLOYMENT_PIPELINE_TIMEOUTS_DOWNLOADING_STALL` | `5m` | How long a download may go without a new byte before it fails with `download_timeout`. A machine that is checking its files counts as a move. At least 10 s. |
| `carmona.deployment.pipeline.timeouts.downloading-floor-bytes-per-second` | `CARMONA_DEPLOYMENT_PIPELINE_TIMEOUTS_DOWNLOADING_FLOOR_BYTES_PER_SECOND` | `10485760` (10 MiB/s) | The speed that the size part of the limit assumes: whole seconds of weights divided by this. A guess taken from one cold start, to be replaced by a measured speed. At least 1. |
| `carmona.deployment.launch.max-context` | `CARMONA_DEPLOYMENT_LAUNCH_MAX_CONTEXT` | `131072` | The largest context window, in tokens, a launch may ask for. At least 256; keep it at or under the registry's ceiling. |
| `carmona.deployment.launch.draft-tokens` | `CARMONA_DEPLOYMENT_LAUNCH_DRAFT_TOKENS` | `2` | The tokens a launch drafts at a time with a model's own head, [where it drafts](../services/catalog.md#what-a-launch-runs): 0 to 4, the most the machine's agent takes. 0 is no drafting for a launch, a resume with new settings or a change of model; a resume without settings runs what the deployment was made with. Anything else stops the start of the service. |
| `carmona.deployment.launch.kv-offload-gib` | `CARMONA_DEPLOYMENT_LAUNCH_KV_OFFLOAD_GIB` | `40` | The most GiB of a rented machine's RAM a launch keeps the KV cache in too (`--kv-offloading-size`), [where it does](../services/catalog.md#what-a-launch-runs): 16 to 40. 0 is none for a launch, a resume with new settings or a change of model; a resume without settings runs what the deployment was made with. Anything else stops the start of the service. |
| `carmona.deployment.meter.slice` | `CARMONA_DEPLOYMENT_METER_SLICE` | `5m`; compose `10s` | The length of one machine-time debit, 10 s to 1 h. A line of machine time keeps the length it opened with; a [change of model](../services/deployment.md#the-change-of-model) that ends `done` or `rolled_back` opens a new line, which copies the setting again. A shorter slice writes more ledger rows (12 an hour at 5 m). |
| `carmona.deployment.meter.pass-every` | `CARMONA_DEPLOYMENT_METER_PASS_EVERY` | `30s`; compose `2s` | How often the meter looks for due slices. At least 1 s. |
| `carmona.deployment.engine.image` | `CARMONA_DEPLOYMENT_ENGINE_IMAGE` | the pinned vLLM image of `docker/compose.gpu.yaml` | The engine image a vLLM launch runs, with its digest (a [bitsandbytes copy](../services/catalog.md#bitsandbytes-copies) runs `engine.bitsandbytes-image` instead). Must end in `@sha256:` and 64 lower-case hex digits. It must be a vLLM that knows `--no-enable-extensible-kv-cache`, which every new vLLM launch and every resume with new settings sends whatever this names (a change of model sends it only where the new engine runs this very image or `engine.bitsandbytes-image`): the pinned v0.35.0 knows it and v0.30.0 does not, so on v0.30.0 those fail when the engine starts. |
| `carmona.deployment.engine.seed-file` | `CARMONA_DEPLOYMENT_ENGINE_SEED_FILE` | `/run/secrets/engine_key_seed` | The secret file that engine keys are derived from. Not empty. |
| `carmona.deployment.engine.bitsandbytes-image` | `CARMONA_DEPLOYMENT_ENGINE_BITSANDBYTES_IMAGE` | `ghcr.io/carmonaai/engine-vllm` with its digest (the shipped configuration holds the full reference) | A second vLLM image: `engine.image` with the add-on that loads bitsandbytes weights ([how it is built](ci.md#the-engine-image-vllm-workflow)), chosen for [bitsandbytes copies](../services/catalog.md#bitsandbytes-copies) only. A [change of model](../services/deployment.md#the-change-of-model) from such a copy to another vLLM model keeps the image that runs, so the new model runs on this one; a later resume with new settings goes back to `engine.image`. A value must end in `@sha256:` and 64 lower-case hex digits, or the service does not start. An empty value refuses such copies. The agent of a machine that serves one must allow this reference: a rented machine is given it at the rent, a machine of your own is set up for it ([own machine](own-machine.md)). |
| `carmona.deployment.engine.images.<kind>` | `CARMONA_DEPLOYMENT_ENGINE_IMAGES_BASALT`, `CARMONA_DEPLOYMENT_ENGINE_IMAGES_LLAMACPP`, `CARMONA_DEPLOYMENT_ENGINE_IMAGES_OMNI` | for `basalt` the platform's image `ghcr.io/carmonaai/engine-basalt` with its digest; for `llamacpp` the llama.cpp server image `ghcr.io/ggml-org/llama.cpp:server-cuda12-b13326` with its index digest (the shipped configuration holds both full references); none for `omni` | The engine image of a kind other than vLLM (`basalt`, `llamacpp`, `omni`), with its digest, the same reference as the machine agent's `kind=` entry: the agent of every machine that serves a GGUF, or runs the basalt preset, must allow this same image. A [rented machine](rented-machines.md#what-a-rental-does) is given these at the rent: its template (at Lium) or its [boot script](vm-machines.md#the-first-boot) (a virtual machine) allows the one image of the launch in `AGENT_ALLOWED_IMAGES` and names the images of the other kinds, `engine.image` for vLLM among them, and the other one of the two vLLM images in `AGENT_MORE_IMAGES`, which an agent from before that variable ignores. A value must end in `@sha256:` and 64 lower-case hex digits; the service does not start otherwise, and the message names the kind. An empty value is a kind with no image: set `CARMONA_DEPLOYMENT_ENGINE_IMAGES_LLAMACPP` empty and GGUF repositories are no longer listed or served; set `CARMONA_DEPLOYMENT_ENGINE_IMAGES_BASALT` empty and the basalt [preset](../services/catalog.md#presets) is answered as not startable, its launch 422 `preset_not_startable`. A launch that needs a kind with no image is refused before any machine is rented. `omni` is the engine of the [image presets](../services/catalog.md#image-presets): empty, there are none. Its image is never named among the images of other kinds (an agent that does not know a kind does not start): a machine is given it only when it is the image of the launch. |
| `carmona.deployment.engine.omni-image-room-gib` | `CARMONA_DEPLOYMENT_ENGINE_OMNI_IMAGE_ROOM_GIB` | `85` | The disk, in GiB, that a rented machine has to have for the image of the `omni` engine beside the files of the model, where the other engines ask 40. At least 40, or the service does not start. The image takes 71 GB unpacked and 72 GB at the peak of the pull. The machine agent asks 85 GiB of free disk for that image, whatever this says, only before a download that names the image, which no launch or resume does. |
| `carmona.deployment.engine.image-models-by-name` | `CARMONA_DEPLOYMENT_ENGINE_IMAGE_MODELS_BY_NAME` | `false` | Image models are listed, looked up, offered and launched by their repository ([image models by name](../services/catalog.md#image-models-by-name)), while `engine.images.omni` is set. |
| `carmona.deployment.engine.pooling-models` | `CARMONA_DEPLOYMENT_ENGINE_POOLING_MODELS` | `false` | Embedding and rerank models are listed, looked up, fitted and launched by their repository ([embedding and rerank models](../services/catalog.md#embedding-and-rerank-models)). |
| `carmona.deployment.engine.transcription-models` | `CARMONA_DEPLOYMENT_ENGINE_TRANSCRIPTION_MODELS` | `false` | Speech to text (Whisper) models are listed, looked up and fitted by their repository, with no launch of one yet ([speech to text models](../services/catalog.md#speech-to-text-models)). |
| `carmona.deployment.engine.basalt-mock` | `CARMONA_DEPLOYMENT_ENGINE_BASALT_MOCK` | `false` | The basalt engine answers without a model and no file is fetched. For tests and walks: the service does not start with it `true` unless the profile `test` or `walk` is active. Keep it off in production. |
| `carmona.deployment.machines[n].id` | `CARMONA_DEPLOYMENT_MACHINES_0_ID` |  | The machine's name; its offer id is `own:<id>`. 1 to 32 characters of `a-z`, `0-9` and `-`, unique. No machines are configured by default, and at most 8. |
| `carmona.deployment.machines[n].agent-url` | `CARMONA_DEPLOYMENT_MACHINES_0_AGENT_URL` |  | Where the machine agent answers: an `http` URL with a host and a port, and no path, query or user info. |
| `carmona.deployment.machines[n].engine-url` | `CARMONA_DEPLOYMENT_MACHINES_0_ENGINE_URL` |  | What the registry gets as the engine's address: the same shape. |
| `carmona.deployment.machines[n].agent-key-file` | `CARMONA_DEPLOYMENT_MACHINES_0_AGENT_KEY_FILE` | `/run/secrets/agent_key` | The secret file with the agent's key: one line of 32 or more printable characters without spaces, a trailing newline trimmed. Not empty. It is read at start, and only when a machine is configured. |
| `carmona.deployment.machines[n].gpu-name` | `CARMONA_DEPLOYMENT_MACHINES_0_GPU_NAME` |  | The name shown in the offer. Not empty. |
| `carmona.deployment.machines[n].gpu-memory-gb` | `CARMONA_DEPLOYMENT_MACHINES_0_GPU_MEMORY_GB` |  | The card's nominal memory in GB. At least 1. |
| `carmona.deployment.machines[n].gpu-count` | `CARMONA_DEPLOYMENT_MACHINES_0_GPU_COUNT` |  | The number of cards. At least 1. The fit counts all of them for vLLM, which splits a model over 8 at most, and one for llama.cpp and basalt ([the fit rule](../services/catalog.md#does-a-model-fit)). |
| `carmona.deployment.machines[n].memory-fraction` | `CARMONA_DEPLOYMENT_MACHINES_0_MEMORY_FRACTION` |  | The share of the card's memory the engine may use. From 0.10 to 0.98. |
| `carmona.deployment.machines[n].price-per-hour-micro-brl` | `CARMONA_DEPLOYMENT_MACHINES_0_PRICE_PER_HOUR_MICRO_BRL` |  | The hourly price in millionths of a real: 0 to 1,000,000,000 (R$1,000 an hour; above that the service does not start). It is debited in slices for the time the engine serves, priced to the millisecond (`MeterMath.slice`). A price of 0 is never debited, never refused and never stopped for credit. |
| `carmona.deployment.machines[n].country` | `CARMONA_DEPLOYMENT_MACHINES_0_COUNTRY` |  | Shown in the offer. It also gives the [estimated latency](../services/catalog.md#latency), and only as a two-letter ISO code (`BR`) that the table has a row for: any other text is shown and gives no estimate. At most 128 characters. |
| `carmona.deployment.machines[n].place` | `CARMONA_DEPLOYMENT_MACHINES_0_PLACE` |  | Shown in the offer. At most 128 characters. |
| `carmona.deployment.rental.organizations` | `CARMONA_DEPLOYMENT_RENTAL_ORGANIZATIONS` | none | The ids (never names) of the organizations that may rent a new machine, comma separated. Nobody by default. It stops new rents only. [Rented machines](rented-machines.md): what is rented is billed by the provider. |
| `carmona.deployment.rental.budget-micro-usd` | `CARMONA_DEPLOYMENT_RENTAL_BUDGET_MICRO_USD` | `0` | All that may ever be spent on rented machines, in millionths of a US dollar. 0 or more. |
| `carmona.deployment.rental.max-price-per-hour-micro-usd` | `CARMONA_DEPLOYMENT_RENTAL_MAX_PRICE_PER_HOUR_MICRO_USD` | `2000000` | The highest price of an hour of one offer that may be rented (all its GPUs, and what the provider charges for its disk and address), in millionths of a US dollar. 1 to 10000000. |
| `carmona.deployment.rental.min-ram-gb` | `CARMONA_DEPLOYMENT_RENTAL_MIN_RAM_GB` | `60` | The memory a machine must have, for the share of its GPUs that is rented. |
| `carmona.deployment.rental.min-disk-gb` | `CARMONA_DEPLOYMENT_RENTAL_MIN_DISK_GB` | `80` | The free disk a machine must have, for the same share, in GiB as the provider lists it. A first filter only: a model has to fit in `docker-disk-share` of it. |
| `carmona.deployment.rental.docker-disk-share` | `CARMONA_DEPLOYMENT_RENTAL_DOCKER_DISK_SHARE` | `0.55` | The part of that disk that Docker of the image in `agent-image` gets: the weights of a model and 40 GiB more must fit in it (for an image model, `engine.omni-image-room-gib`: [the rule](rented-machines.md#the-disk-a-model-has-to-fit-in)). Above 0 and at most 1. Raise it only together with an image that gives Docker more. Lium's alone: of a virtual machine, the provider's client says what Docker gets. |
| `carmona.deployment.rental.min-driver` | `CARMONA_DEPLOYMENT_RENTAL_MIN_DRIVER` | `580` | The oldest GPU driver a machine rented from Lium may have, by its major number. Lium's alone: it is not asked of a virtual machine. |
| `carmona.deployment.rental.vllm-min-driver` | `CARMONA_DEPLOYMENT_RENTAL_VLLM_MIN_DRIVER` | `595` | The oldest driver a machine may have to run the image in `engine.image` or `engine.bitsandbytes-image`, by its major number: 595 because of [that image](own-machine.md#the-driver-the-engine-needs). On Lium the other images ask only `min-driver`. Of a [virtual machine](vm-machines.md#the-offers) this is the only driver setting asked, for those two images alone, and a launch asks it where the offer names a driver. Below `min-driver` the service does not start. |
| `carmona.deployment.rental.limit` | `CARMONA_DEPLOYMENT_RENTAL_LIMIT` | `4h` | How long a rented machine may run unless [more time](rented-machines.md#more-time) is added. From 3 m to 24 h. |
| `carmona.deployment.rental.idle` | `CARMONA_DEPLOYMENT_RENTAL_IDLE` | `60m` | How long a rented machine may serve no request before it is stopped. At least 1 m. |
| `carmona.deployment.rental.grace` | `CARMONA_DEPLOYMENT_RENTAL_GRACE` | `15m` | How long after the limit Lium and Runcrate are told to end the machine by themselves. The platform's total counts a run this far past its limit, whatever the provider. At least 1 m. |
| `carmona.deployment.rental.renting-timeout` | `CARMONA_DEPLOYMENT_RENTAL_RENTING_TIMEOUT` | `15m` | How long a machine rented from Lium may take to come up before the start is given up. At least 5 m. A virtual machine has `rental.vm.renting-timeout`. |
| `carmona.deployment.rental.max-download` | `CARMONA_DEPLOYMENT_RENTAL_MAX_DOWNLOAD` | `30m` | A rented machine whose download, at its pace so far, takes longer than this and is slow too is [given back](rented-machines.md#the-limits-of-a-run). |
| `carmona.deployment.rental.min-download-bytes-per-second` | `CARMONA_DEPLOYMENT_RENTAL_MIN_DOWNLOAD_BYTES_PER_SECOND` | `20000000` | The speed below which such a download counts as slow: both its average so far and the speed the agent reports at that look. 0 turns the rule off. |
| `carmona.deployment.rental.extend-past-net` | `CARMONA_DEPLOYMENT_RENTAL_EXTEND_PAST_NET` | `true` | Whether [more time](rented-machines.md#more-time) may move a time limit past the outer end that the row of a run keeps, at every provider; `false` refuses such a limit. Lium is told that end at the rent, and its planned removal, the limit plus `rental.grace`, moves with an extension, with no second end behind it: `false` is the brake should Lium stop moving it. |
| `carmona.deployment.rental.api-url` | `CARMONA_DEPLOYMENT_RENTAL_API_URL` | `https://lium.io/api` | The address of Lium's API. The catalog reads `<api-url>/executors`. |
| `carmona.deployment.rental.agent-image` | `CARMONA_DEPLOYMENT_RENTAL_AGENT_IMAGE` | empty | The image of the agent on a new Lium pod, as `repository@sha256:` and 64 lower-case hex digits, with no tag. The service does not start otherwise once `organizations` is not empty. |
| `carmona.deployment.rental.api-key-file` | `CARMONA_DEPLOYMENT_RENTAL_API_KEY_FILE` | `/run/secrets/lium_api_key` | The secret file with Lium's key: one line of 16 to 200 printable characters. [How and when it is read](rented-machines.md#when-the-key-file-is-read). |
| `carmona.deployment.rental.ssh-public-key-file` | `CARMONA_DEPLOYMENT_RENTAL_SSH_PUBLIC_KEY_FILE` | `/run/secrets/rental_ssh_pub` | The public key put on a new machine, one line. Read at each new rent. |
| `carmona.deployment.rental.vm.agent-image` | `CARMONA_DEPLOYMENT_RENTAL_VM_AGENT_IMAGE` | empty | The image of the agent on a rented virtual machine, as `repository@sha256:` and 64 lower-case hex digits, with no tag: the image a [machine of your own](own-machine.md#install-the-agent-on-the-machine) runs, not that of a Lium pod. Empty: no provider of virtual machines offers or rents anything. Once `organizations` is not empty, the service does not start with any other value. |
| `carmona.deployment.rental.vm.renting-timeout` | `CARMONA_DEPLOYMENT_RENTAL_VM_RENTING_TIMEOUT` | `30m` | `renting-timeout` of a rented virtual machine, which may install its GPU driver and restart before it is up. At least 5 m. |
| `carmona.deployment.rental.providers.<id>.api-url` | `CARMONA_DEPLOYMENT_RENTAL_PROVIDERS_<ID>_API_URL` | by `<id>` | The address of the API of a provider of virtual machines. `<id>` and its default: `upcloud` `https://api.upcloud.com/1.3`, `verda` `https://api.verda.com`, `runcratevm` `https://www.runcrate.ai/api/v1`, `hyperstack` `https://infrahub-api.nexgencloud.com/v1`, `digitalocean` `https://api.digitalocean.com`, `cloudrift` `https://api.cloudrift.ai`. |
| `carmona.deployment.rental.providers.<id>.api-key-file` | `CARMONA_DEPLOYMENT_RENTAL_PROVIDERS_<ID>_API_KEY_FILE` | `/run/secrets/<id>_api_key` | The secret file with that provider's key: lines of 8 to 200 printable characters without spaces, as many as the provider needs, read at each call. Without it that provider is off. |

Nothing is rented from a provider of virtual machines that has no client yet, such as CloudRift, whatever `rental.providers.*` holds for it.

With an organization listed, a budget and the keys, the service rents machines that the provider bills ([what a rental does](rented-machines.md#what-a-rental-does)). The ranges of the `rental.*` settings are enforced at start; `rental.organizations` also changes [what the catalog answers](rented-machines.md#what-the-catalog-shows) to the organizations it lists; `rental.limit`, `rental.idle`, `rental.max-download` and `rental.min-download-bytes-per-second` [end a run](rented-machines.md#the-limits-of-a-run); `rental.idle` is also shown (`idleMinutes` in the catalog, `idleLimitSeconds` of a deployment). `rental.extend-past-net` decides whether [more time](rented-machines.md#more-time) may go past the outer end of the rent, and what `extendable` of a deployment says.

The agent on the machine reads its own environment, not this table: `AGENT_LISTEN`, `AGENT_KEY_FILE`, `AGENT_ALLOWED_IMAGES`, `AGENT_MORE_IMAGES`, `AGENT_ENGINE_BIND`, `AGENT_CACHE_VOLUME`, `AGENT_DOCKER_SOCKET` and `AGENT_CACHE_DIR`, and three more for a machine reached over the open internet: `AGENT_TLS`, `AGENT_ENGINE_TLS_LISTEN` and `AGENT_KEY` (the key itself, used when `AGENT_KEY_FILE` is unset), described in [TLS mode](own-machine.md#tls-mode-for-a-machine-reached-over-the-open-internet). The last is the absolute path where the agent sees the model cache inside its container, `/cache` unless set. `AGENT_CACHE_VOLUME` names the volume of the model cache, `carmona-hf-cache` unless set, and with `-vllm` after it the volume of [what vLLM compiled](own-machine.md#watch-the-cache-volume). `AGENT_PULL_AT_START` makes it [pull its engine image at start](own-machine.md#the-image-pull). The [runbook](own-machine.md) says what each does, and its status answer is `{"version":"3",...,"download":true,...}`.

The [catalog](../services/catalog.md) has no setting: its sources, caches and the spacing of its reads are constants.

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
| `ENGINE_IMAGE` | `carmona/llm-d-inference-sim:v0.11.4-disconnect.2` | The simulator image. Set it to swap in another one, for example upstream's own (then run `SIM_STOCK=1 bash smoke.sh`). |
| `RECONCILE_EVERY` | `1h` | How often inference-service compares the engine's token counters with the stored usage (`carmona.inference.reconcile-every`). |
| `ENGINE_MAX_REQUEST_BODY_MB` | `4` | The largest body the simulator takes. Raise it to the largest body you send. |
| `REGISTRY_MAX_CONTEXT_WINDOW` | `131072` | One ceiling for model-service and inference-service. |
| `DB_NAME`, `DB_USER` | none | Database name and user, from `docker/.env`. See `docker/.env.example` for every name. |
| `DB_PASSWORD`, `VALKEY_PASSWORD`, `JWT_PRIVATE_KEY`, `ENGINE_API_KEY`, `VLLM_API_KEY`, `GRAFANA_ADMIN_PASSWORD`, `MINIO_ROOT_USER`, `MINIO_ROOT_PASSWORD`, `STORAGE_ACCESS_KEY`, `STORAGE_SECRET_KEY` | none | Secrets, set in the environment. |

The four secret files, `internal_token`, `model_key`, `engine_key_seed` and `agent_key`, are made by `docker/init-secrets.sh` and mounted from `docker/secrets/`. The last two are mounted in deployment-service by `compose.machine.yaml` only. Rented machines have more secret files: Lium's key (`lium_api_key`), an SSH public key (`rental_ssh_pub`) and the key of each provider of virtual machines (`<id>_api_key`). The operator makes them ([those of Lium](rented-machines.md#make-the-providers-key)), and no compose file mounts them yet.

## The production profile

`SPRING_PROFILES_ACTIVE=prod` is the profile production sets. It overrides four values and adds one start check.

The overrides:

| Service | Property | Dev default | Prod |
|---|---|---|---|
| gateway | `carmona.gateway.key-prefixes` | `cmn_test_,cmn_live_` | `cmn_live_` |
| gateway | `carmona.gateway.batch-enabled` | `true` | `false` |
| auth | `carmona.keys.prefix` | `cmn_test_` | `cmn_live_` |
| account | `spring.mail.properties.mail.smtp.starttls.required` | unset | `true` |

The start check is in account-service. With the profile on, the service does not start when `carmona.console.url` or `carmona.mail.from` has a `localhost`, `.local` or loopback host, or has no host, or when `spring.mail.host`, `spring.mail.username` or `spring.mail.password` is blank. The message names each wrong setting and never its value. Without the profile the check does not run.

Forgetting the profile fails nothing and logs nothing. The gateway then still accepts `cmn_test_` keys and still shows batch. After a deployment, check that an old `cmn_test_` key gets a 401 and that `POST /v1/batches` with a valid key gets a 404. `registration-open` is false in both profiles: only the local compose file turns it on.

## Where to look

- [Gateway `application.yaml`](https://github.com/carmonaai/back/blob/main/api/gateway-service/src/main/resources/application.yaml): routes, limits and the comments on the numbers.
- [Inference `application.yaml`](https://github.com/carmonaai/back/blob/main/api/inference-service/src/main/resources/application.yaml): every inference setting, with the commented blocks.
- [`InferenceProperties.java`](https://github.com/carmonaai/back/blob/main/api/inference-service/src/main/java/ai/carmona/inference/InferenceProperties.java): the rules that stop the start.
- [`compose.yaml`](https://github.com/carmonaai/back/blob/main/docker/compose.yaml): which variable sets which property on the local stack.
- [`compose.minio.yaml`](https://github.com/carmonaai/back/blob/main/docker/compose.minio.yaml): the batch storage variables.
