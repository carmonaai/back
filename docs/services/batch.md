# Batch

## What it is

`batch-service` implements OpenAI's Files and Batch API: you upload a JSONL file, create a batch, and poll it
until it finishes, then read an output file and an error file. It is the cheap lane: a batch line is billed at
the batch price, and it runs only on capacity the interactive tiers are not using. This page tells the design
once. [Operate the Batch API](../operations/batch-api.md) is the short page for switching it on and running it.

!!! warning "Batch answers 404 in production"
    The production profile sets `carmona.gateway.batch-enabled: false`, so the gateway answers every method on
    `/v1/files...` and `/v1/batches...` with the 404 of an unknown URL. The service itself keeps running. The
    default in `application.yaml` is `true`, so a laptop, CI and the compose harness have it on.


<figure class="cmn-figure">
<div class="cmn-flow" markdown="0">
<svg viewBox="0 0 760 280" role="img" aria-labelledby="batch-title" aria-describedby="batch-desc"
     xmlns="http://www.w3.org/2000/svg">
  <title id="batch-title">A batch file becoming answers, with the row lock as the lease</title>
  <desc id="batch-desc">A file is uploaded and stored, validated as a whole, then split into lines. Two workers
  claim a line each by holding its database row lock for the whole call to inference-service; the answer and
  any error are written out by the finisher when the batch ends.</desc>

  <defs>
    <marker id="batch-arrow-flow" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="6" markerHeight="6"
            orient="auto-start-reverse"><path class="cmn-arrow" d="M0 0 L10 5 L0 10 z"/></marker>
  </defs>

  <!-- Hop order: upload, validate, claim, call, finish. -->
  <g id="batch-hops">
    <path id="batch-hop1" class="cmn-link cmn-link--flow cmn-dash" d="M126 92 H164" marker-end="url(#batch-arrow-flow)"/>
    <path id="batch-hop2" class="cmn-link cmn-link--flow cmn-dash" d="M300 92 H338" marker-end="url(#batch-arrow-flow)"/>
    <path id="batch-hop3" class="cmn-link cmn-link--flow cmn-dash" d="M476 74 V48 H522" marker-end="url(#batch-arrow-flow)"/>
    <path id="batch-hop4" class="cmn-link cmn-link--flow cmn-dash" d="M476 110 V136 H522" marker-end="url(#batch-arrow-flow)"/>
    <path id="batch-hop5" class="cmn-link cmn-link--accent cmn-dash" d="M636 92 H676" marker-end="url(#batch-arrow-flow)"/>
  </g>

  <g class="cmn-node cmn-node--entry cmn-node--soft" id="batch-client" aria-labelledby="batch-client-l">
    <rect x="14" y="68" width="112" height="48" rx="10"/>
    <text id="batch-client-l" x="70" y="88">Client</text>
    <text class="cmn-sub" x="70" y="104">uploads JSONL</text>
  </g>

  <g class="cmn-node cmn-node--flow" id="batch-file" aria-labelledby="batch-file-l">
    <rect x="164" y="68" width="136" height="48" rx="10"/>
    <text id="batch-file-l" x="232" y="88">File</text>
    <text class="cmn-sub" x="232" y="104">validated whole</text>
  </g>

  <g class="cmn-node cmn-node--flow" id="batch-lines" aria-labelledby="batch-lines-l">
    <rect x="338" y="68" width="138" height="48" rx="10"/>
    <text id="batch-lines-l" x="407" y="88">Lines</text>
    <text class="cmn-sub" x="407" y="104">one row each</text>
  </g>

  <g class="cmn-node cmn-node--flow" id="batch-worker-a" aria-labelledby="batch-worker-a-l">
    <rect x="522" y="26" width="114" height="44" rx="10"/>
    <text id="batch-worker-a-l" x="579" y="44">Worker</text>
    <text class="cmn-sub" x="579" y="59">holds the lock</text>
  </g>

  <g class="cmn-node cmn-node--flow" id="batch-worker-b" aria-labelledby="batch-worker-b-l">
    <rect x="522" y="114" width="114" height="44" rx="10"/>
    <text id="batch-worker-b-l" x="579" y="132">Worker</text>
    <text class="cmn-sub" x="579" y="147">the other line</text>
  </g>

  <g class="cmn-node cmn-node--accent" id="batch-out" aria-labelledby="batch-out-l">
    <rect x="676" y="68" width="72" height="48" rx="10"/>
    <text id="batch-out-l" x="712" y="88">Output</text>
    <text class="cmn-sub" x="712" y="104">+ errors</text>
  </g>

  <g class="cmn-node cmn-node--soft" id="batch-inference" aria-labelledby="batch-inference-l">
    <rect x="522" y="196" width="200" height="48" rx="10"/>
    <text id="batch-inference-l" x="622" y="216">inference-service</text>
    <text class="cmn-sub" x="622" y="232">priority 30, batch price</text>
  </g>
  <path id="batch-hop6" class="cmn-link cmn-link--quiet" d="M579 158 V196" marker-end="url(#batch-arrow-flow)"/>
  <path id="batch-hop7" class="cmn-link cmn-link--quiet" d="M640 196 V158"/>

  <circle class="cmn-packet cmn-travel" r="5"
          style="offset-path: path('M126 92 H164'); --cmn-travel: 1.1s; --cmn-delay: 0s;"></circle>
  <circle class="cmn-packet cmn-travel" r="5"
          style="offset-path: path('M300 92 H338'); --cmn-travel: 1.1s; --cmn-delay: 0.3s;"></circle>
  <circle class="cmn-packet cmn-travel" r="5"
          style="offset-path: path('M476 74 V48 H522'); --cmn-travel: 1.3s; --cmn-delay: 0.6s;"></circle>
  <circle class="cmn-packet cmn-travel" r="5"
          style="offset-path: path('M476 110 V136 H522'); --cmn-travel: 1.3s; --cmn-delay: 0.8s;"></circle>
  <circle class="cmn-packet cmn-packet--accent cmn-travel" r="5"
          style="offset-path: path('M636 92 H676'); --cmn-travel: 1.2s; --cmn-delay: 1.2s;"></circle>

  <rect class="cmn-label-plate" x="452" y="176" width="112" height="16" rx="4"/>
  <text class="cmn-label" x="508" y="188">one line at a time</text>
  <rect class="cmn-label-plate" x="150" y="46" width="164" height="16" rx="4"/>
  <text class="cmn-label" x="232" y="58">stored in object storage</text>
  <rect class="cmn-label-plate" x="486" y="248" width="136" height="16" rx="4"/>
  <text class="cmn-label" x="554" y="260">admitted on spare capacity</text>
</svg>
</div>
<figcaption>The file is stored in the bucket, validated whole and split into lines. Two workers each claim one
line by holding its row lock for the call into inference-service, at the batch price. The finisher writes the
output and error files when the batch ends.</figcaption>
</figure>

<div class="cmn-legend">
  <span><i class="is-flow"></i> a line moving through the batch lane (solid)</span>
  <span><i class="is-accent"></i> the finished output (dashed)</span>
  <span><i class="is-async"></i> the call into inference (dotted)</span>
</div>

1. **You upload a file** to `POST /v1/files` with `purpose=batch`. The service streams it into the bucket under
   the key `{organization}/{file id}` and writes a metadata row. The file is deleted 7 days later.
2. **You create a batch**, and the file is read from the bucket and validated whole, then and there: unique
   `custom_id`s, every line a `POST` to `/v1/chat/completions`, one model, at most 50,000 lines, and a `24h`
   window. A bad line is a `400` that names it.
3. **The lines become rows.** One `batch_line` row per non-empty line, inserted with the batch row in one
   transaction.
4. **Workers claim lines**, two at a time, by taking a row's lock and holding it for the whole call to
   `inference-service`.
5. **Each line runs** with the batch's identity and a `batch-line` marker, which means the batch lane: priority
   30, no rate buckets, no per-organization cap, and a share of the model's slots that is half of them.
6. **The finisher ends the batch** and writes `{batch}_output.jsonl` and `{batch}_error.jsonl` to the bucket, in
   input order.

## How a batch is switched on

The gateway has one switch, `carmona.gateway.batch-enabled`. `BatchHiddenFilter` reads it at start. While it is
`false` the filter answers `404 not_found` to every method on `/v1/files/**` and `/v1/batches/**`, before the
API key is looked at, so a caller cannot tell hidden from absent. The path is matched decoded, so
`/v1/%62atches` is hidden too.

| Where | Value |
|---|---|
| `gateway-service` `application.yaml` | `true` |
| `gateway-service` `application-prod.yaml` | `false` |
| env `CARMONA_GATEWAY_BATCHENABLED` | outranks the profile file |

To offer batch in production, set `CARMONA_GATEWAY_BATCHENABLED=true` and restart the gateway. No rebuild is
needed. A deployment that forgets `SPRING_PROFILES_ACTIVE=prod` keeps batch visible and nothing logs it.

## Validate the whole file up front

`BatchService.stage()` reads the file line by line and refuses the batch unless every line is well formed.
`custom_id` is non-empty, at most 512 characters and unique. `method` is exactly `POST` and `url` exactly
`/v1/chat/completions`. `body` is an object with a `model`, and the model is the same on every line. The file
holds at most 50,000 requests. The batch body must say `completion_window` `24h`. Streaming is not an option,
so each body gets `stream: false` and loses `stream_options`. Message content is text only: a content part of
another type, or a content that is an object, is 400 `invalid_line`, so no picture is stored with a line.

OpenAI accepts a file into a `validating` state and fails the batch later. This API refuses at creation, with
the line number: `Line 7: custom_id must be a unique, non-empty string.` That costs one pass over a file the
service reads anyway.

The pass reads the bucket and holds no database connection. Accepted lines go to a temporary file. A second
pass inserts them, 1,000 per statement, in one short transaction. A bad line anywhere creates nothing.

## A worker claims a line and holds the lock

The claim is one query: the first `pending` line of an `in_progress` batch that has not expired, ordered by the
batch's creation time, then batch id, then line number, `FOR UPDATE OF l SKIP LOCKED`. It passes over some lines of
a model that is being changed ([below](#batches-wait-while-a-model-is-changed)): under a hold, only the lines of
batches created after the hold's `createdAfter`, while older batches are still claimed; after a
`503 model_switching`, all of the model's lines for 5 to 10 s. It runs in a
transaction that stays open for the whole call to `inference-service`. The row lock is the lease. A killed worker
loses its connection, PostgreSQL rolls the transaction back, and the line is `pending` again. `SKIP LOCKED` lets the
second worker take the next line instead of waiting.

The call goes to `carmona.batch.inference-url` with `id-organization`, `id-api-key`, `tier` and
`batch-line: {batchId} {line} {batchCreatedAt}`, and an 11-minute timeout, above `inference-service`'s own
10-minute ceiling. The gateway strips `batch-line` from every inbound request, so a client cannot claim the
batch lane by sending it.

| Answer | What happens |
|---|---|
| `200` | the line is `done`; the answer is its line in the output file |
| another `4xx` | the line is `failed` with the answer; it goes to the error file |
| `503` with code `model_switching` | rollback like the next row, but no wait: the worker takes another line at once and [leaves that model alone](#batches-wait-while-a-model-is-changed) |
| `429`, `402`, any other `503` | rollback: the line stays `pending`, `attempts` unchanged, and the worker waits |
| `5xx`, or no answer | `attempts` counts up; the third failure makes the line `failed` |

`429`, `402` and `503` are not the line's fault. The model was busy, the organization has no credit, or the
service was unavailable. Except after `model_switching`, the wait is the server's `retry-after-ms` or `retry-after`, clamped to 100 to 5,000 ms,
and 1,000 ms when neither is sent.

## Batches wait while a model is changed

A change of a deployment's model must not put two models into one output file: a batch sent while the old
model finishes its open batches waits for the new model. batch-service
has one internal path for that, `/internal/batch-holds`. deployment-service sends it a `PUT` with
`{"model", "createdAfter"}`, the model as the batch names it and a time in Unix seconds, at every look of a
[change of model](deployment.md#the-change-of-model), from the phase `waiting_batch` on, and no more once a cancel is asked in that phase or the change is given up there because
it got no answer for 10 minutes.
When the change has ended it sends a `DELETE` with `?model=`.

- **The hold.** While it lives, no worker claims a line of a batch of that model created after `createdAfter`.
  Older batches and other models run as usual.
- **The count.** The answer, `{"linesLeft": n}`, is the lines still `pending` of the model's `in_progress`, unexpired
  batches created up to `createdAfter`. A line being answered is still `pending`, so it counts. A cancelled, finished
  or expired batch counts nothing. A batch whose insert began before `createdAfter` can commit after a count, so one
  `0` is not proof: ask again.
- **The end.** The `DELETE` releases the hold of a model, and the lines that waited are claimed again. deployment-service
  sends it once a change has ended `done`, `rolled_back`, `cancelled` or `failed`. A hold that is not released ends by
  itself 2 minutes after the last `PUT`: when the release failed, or the deployment left by a verb or a failure of its
  own, so nothing stays stuck. A later `PUT` deletes the ended rows. A batch keeps its 24 h window while it waits.

Apart from the hold, a worker that is answered `503 model_switching` takes no line of that model for the answer's
`Retry-After`, held to 5 to 10 s (5 s without one), and runs other lines in the meantime. Without that,
two workers on the oldest batch of one such model would stop every batch behind it. The wait is short because the
worker is the platform's own caller: right after a release inference-service can still refuse until its next
[read of the registry](inference-registered-models.md). Each instance keeps this in memory and learns it from its own
`503`.

## Billed once, however often a line runs

The usage event id of a line is `UUID.nameUUIDFromBytes("batch {batchId} {line}")`, and its `started_at` is the
batch's creation time. `usage_event` has the primary key `(event_id, started_at)`, so a second report of the
same line is a no-op. Only a run that answered reports. A line cut short by a crash reports nothing, and
`inference-service` logs it as cut short and not billed. A line that fails (`status` other than `ok`) is not
reported either, so a batch is billed for the lines that were answered.

## The finisher, and what a batch ends as

`BatchFinisher.finish()` runs every `finish-every` (2 s). For each running batch it takes the batch row
`FOR UPDATE SKIP LOCKED`, so one instance at a time, and asks what the batch needs.

| State | What the finisher does | Ends as |
|---|---|---|
| `in_progress` | nothing, until no line is `pending` | `completed` |
| `cancelling` | deletes the pending lines | `cancelled` |
| past `expires_at` | fails the pending lines with `batch_expired` | `expired` |

Lines being run are locked and skipped, so they finish normally. Once nothing is pending, the finisher writes
the output file from the `done` lines and the error file from the `failed` ones, streamed from a database cursor
into the bucket. A file with no lines is not written, so a clean batch has no `error_file_id`. It stores the
counts, sets the status, and deletes the lines, all in one transaction. The file ids come from the batch id, so
a finish that did not commit overwrites the same objects the next time.

Two more jobs live in the same class.

- **`expireFiles()`**, cron `0 17 * * * *`, deletes every file past `expires_at`, object first and row second.
  A failed delete leaves the row, and the next run finds it.
- **`eraseClosed()`**, every `erase-every` (1 minute; 5 s in compose), asks organization-service `tenant(id)`
  for each organization that still has batch data. An organization answered as `closed` loses its files at
  once, and its running batches become `cancelling` with `erase = true`, so they end with no output or error
  file. Only an explicit `closed` erases: a 404 or an unreachable service never does.

## The 4 MB limit

The gateway caps a `/v1` body at `carmona.gateway.request-body.max-size`, 4 MB. Only `POST /v1/chat/completions` (the
larger `chat-max-size`), `POST /v1/audio/transcriptions` (a fixed 26,000,000 bytes) and `/v1/images/generations` (a fixed
32 KiB) have their own cap. batch-service sets
`spring.servlet.multipart.max-file-size` and `max-request-size` to 4 MB too, and answers `413 file_too_large`
if it is reached anyway. OpenAI allows 200 MB. Moving the files to object storage removed the database as the
limit. The gateway's body cap is what is left, and both numbers have to be raised together.

## Differences from OpenAI's Batch API

| | OpenAI | Carmona |
|---|---|---|
| Upload size | 200 MB | 4 MB |
| Validation | asynchronous, `validating` then `failed` | synchronous, a `400` naming the line |
| List endpoints, `metadata` | supported | not built |
| Models per batch | not restricted | one |
| Completion window | `24h` and longer | `24h` only |
| File lifetime | until deleted | 7 days, then a sweep deletes it |
| Run order | not visible | the batch lane: priority 30, on spare capacity |

## Why it is like this

**The row lock is the lease.** The alternative is a `claimed_at` column, a worker id and a reaper that returns
stale claims. That is three mechanisms where the lock is none, and a lock cannot go stale: a commit, a rollback
or a dead connection releases it. The price is a transaction as long as a call, which is why there are two
workers and not fifty.

**Validate on create, not on run.** A batch is worth something only if it finishes. Refusing a bad file up
front saves the customer from finding line 9,731 after an hour of GPU time.

**Files in S3, rows in Postgres.** The content is customer data and can be large, so it lives in a bucket and
is never held whole in memory: an upload is buffered in 8 MiB parts. The database keeps the metadata: size,
SHA-256, object key, expiry. The object is written first and the row second, so a row never points at nothing.
Production points `STORAGE_ENDPOINT` at any S3-compatible service, or leaves it empty for AWS S3.

**A 429 is not a failure.** A full model, no credit and an unavailable service all roll the line back. Only
another `4xx` is a verdict on the request itself.

## What would change it

| Ceiling | Would change if |
|---|---|
| Two workers, one line each | per-line cost drops, or throughput matters more than crash-simplicity |
| First in, first out across batches | one organization's batch starves another's. A line the model keeps refusing, such as `402` for an organization with no credit, is retried at the head of the queue until its batch expires. |
| 4 MB uploads | the gateway cap is raised per route, together with the multipart limits |
| No per-line rate buckets | batch traffic ever has to be limited for a tenant's own good |
| A running batch keeps its creation identity | a revoked key should stop it. Closing the organization already does. |
| Orphan objects after a crash between object and row | a reconcile sweep that lists the bucket against the rows is built |

## Reference

### Endpoints

These seven are behind the gateway's API-key chain, route `batch`. Another organization's file or batch answers
`404 not_found`. Errors have OpenAI's shape: `{"error": {"message", "type", "code"}}`.

| Method and path | Answers |
|---|---|
| `POST /v1/files` (multipart `file`, `purpose=batch`) | `200` with the file; `400 invalid_purpose`, `empty_file`, `invalid_upload`; `413 file_too_large` |
| `GET /v1/files/{id}` | `200` with the file; `404` |
| `GET /v1/files/{id}/content` | `200`, streamed from the bucket; `404`; `503 storage_busy` with `Retry-After: 1` |
| `DELETE /v1/files/{id}` | `200` `{"id", "object": "file", "deleted": true}`; `404` |
| `POST /v1/batches` | `200` with the batch; `400 invalid_request`, `unsupported_endpoint`, `invalid_completion_window`, `invalid_input_file`, `invalid_line`, `mixed_models`, `too_many_requests_in_file`, `empty_file`, `invalid_json` |
| `GET /v1/batches/{id}` | `200` with the batch; `404` |
| `POST /v1/batches/{id}/cancel` | `200`; `404`; `409 batch_finished` |

Any of them can answer `503 storage_unavailable` when the bucket does not answer. A request without the
identity headers the gateway sets is `401 invalid_api_key`. A batch is `in_progress`, `cancelling`, `completed`,
`expired` or `cancelled`. Downloads are limited to `max-downloads` at once; the next one is the `503`.

One more path is internal: no gateway route reaches it, and it needs the
[internal secret](../architecture/hardening.md#7-internal-endpoints-carry-a-shared-secret-override-7).

| Method and path | Answers |
|---|---|
| `PUT /internal/batch-holds` `{"model", "createdAfter"}` | `200` `{"linesLeft": n}`, also for a model with no batch; `400 invalid_request` (`model` blank or over 128 characters, `createdAfter` not above 0), `invalid_json`; `401` |
| `DELETE /internal/batch-holds?model=<id>` | `204`, also when the model has no hold; `400 invalid_request` (`model` missing, blank or over 128 characters); `401` |

### Tables (schema `batch`)

| Table | Holds |
|---|---|
| `file` | one row per file: `organization_id`, `purpose` (`batch` or `batch_output`), `filename`, `bytes`, `sha256`, `object_key` (unique), `created_at`, `expires_at`. No content. |
| `batch` | the identity the lines run with (`organization_id`, `api_key_id`, `tier`), `endpoint`, `model`, the three file ids, `status`, `total`, `completed`, `failed`, `created_at`, `expires_at` (24 h later), `cancelling_at`, `finished_at`, `erase` |
| `batch_line` | the lines of a running batch: `status` (`pending`, `done`, `failed`), `attempts`, `body`, `result`. Deleted when the batch ends. |
| `batch_hold` | one row per held model: `model`, `created_after`, `until` (2 minutes after the last call); the release deletes the row |

### Settings

| Key | Default | Meaning |
|---|---|---|
| `carmona.batch.inference-url` | `http://inference:8080` | where lines run |
| `workers` | `2` | lines in flight per instance |
| `poll-every` | `500ms` | how often an idle worker looks |
| `finish-every` | `2s` | the finisher |
| `erase-every` | `1m` | the erasure sweep |
| `expire-cron` | `0 17 * * * *` | the file expiry sweep |
| `file-retention` | `7d` | age at which a file is deleted; at least 1 minute or the service does not start |
| `storage.endpoint`, `region`, `bucket`, `access-key`, `secret-key` | none | `STORAGE_ENDPOINT` (empty means AWS S3), `STORAGE_REGION`, `STORAGE_BUCKET`, `STORAGE_ACCESS_KEY`, `STORAGE_SECRET_KEY` |
| `storage.max-downloads` | `16` | downloads streaming at once (`STORAGE_MAX_DOWNLOADS`) |
| `storage.download-timeout` | `15m` | one download in total (`STORAGE_DOWNLOAD_TIMEOUT`) |
| `storage.attempt-timeout`, `call-timeout` | `30s`, `2m` | one S3 attempt, one S3 call with retries |
| `carmona.internal.token-file` | `/run/secrets/internal_token` | the secret of the internal route; the service does not start without it |

### Calls out and metrics

Feign: `OrganizationController.tenant`, from the erasure sweep, with a 1 s connect and 3 s read timeout and the
circuit breaker. Plain HTTP: `POST {inference-url}/v1/chat/completions`, once per line. No Valkey, no stream.
batch-service publishes no metric of its own, only the health and Prometheus endpoints on port 8081. The jobs
are the worker poll, the finisher, the erasure sweep and the file expiry, on a scheduling pool of 4 threads.

## Where to look

- [`BatchWorker.java`](https://github.com/carmonaai/back/blob/main/api/batch-service/src/main/java/ai/carmona/batch/BatchWorker.java): the claim, the call, the outcome per status.
- [`BatchService.java`](https://github.com/carmonaai/back/blob/main/api/batch-service/src/main/java/ai/carmona/batch/BatchService.java): upload, validation and the batch lifecycle.
- [`BatchFinisher.java`](https://github.com/carmonaai/back/blob/main/api/batch-service/src/main/java/ai/carmona/batch/BatchFinisher.java): finishing, expiry, erasure.
- [`BatchRepository.java`](https://github.com/carmonaai/back/blob/main/api/batch-service/src/main/java/ai/carmona/batch/BatchRepository.java): `FOR UPDATE SKIP LOCKED`, the whole lease.
- [`Bucket.java`](https://github.com/carmonaai/back/blob/main/api/batch-service/src/main/java/ai/carmona/batch/Bucket.java): the S3 client, parts, download permits.
- [`BatchHiddenFilter.java`](https://github.com/carmonaai/back/blob/main/api/gateway-service/src/main/java/ai/carmona/gateway/BatchHiddenFilter.java): the switch that hides it in production.
- [API reference: files and batches](../api/reference-batch.md): the routes as a caller sees them.
- [Configuration](../operations/configuration.md): the storage variables, `file-retention` and the production profile.
- [Troubleshooting](../operations/troubleshooting.md#the-batch-section-fails) and [Alerts](../operations/alerts.md): a batch section of the smoke test that fails, and the rules that watch the stack.
