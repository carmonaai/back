# Operate the Batch API

This page is for the person who runs the stack. It shows how to find out whether the Batch API is on, switch it
on or off, give it a bucket, change how long files live, and read a failure. How batch works inside is on
[Batch](../services/batch.md).

## Check whether it is on

In production the Batch API is off. Send any request to a batch path with a valid API key:

```bash
curl -i -X POST "$GATEWAY/v1/batches" -H "Authorization: Bearer $KEY" -H "Content-Type: application/json" -d '{}'
```

- `404` with the code `not_found`: the gateway is hiding it. `carmona.gateway.batch-enabled` is `false`.
- `400`: it is on, and the body was refused. That is the answer you want.

The default is `true` in `application.yaml` and `false` in `application-prod.yaml`. A stack that starts without
`SPRING_PROFILES_ACTIVE=prod` has batch on, and nothing logs it.

## Turn it on

1. Check that batch-service is healthy and has its bucket (the next section).
2. Set `CARMONA_GATEWAY_BATCHENABLED=true` in the gateway's environment. It outranks the profile file, so no
   rebuild is needed.
3. Restart the gateway. It reads the switch at start.
4. Run the check above again. You should see `400` now, not `404`.

To switch it off again, set the variable to `false` and restart the gateway. batch-service keeps running while
it is hidden, so batches already in progress finish, and the sweeps keep deleting expired files.

## Give it a bucket

batch-service keeps file content in an S3-compatible bucket and refuses to start without these variables:
`STORAGE_REGION`, `STORAGE_BUCKET`, `STORAGE_ACCESS_KEY` and `STORAGE_SECRET_KEY`. `STORAGE_ENDPOINT` is empty for
AWS S3 and a URL for MinIO or any other S3-compatible service. The credentials need to read, write and delete
objects in that one bucket and nothing else.

In compose, the overlay `docker/compose.minio.yaml` adds MinIO and sets these variables for batch:

```bash
docker compose -f compose.yaml -f compose.minio.yaml up -d
```

`docker/smoke.sh` runs its batch section against that overlay and fails without it. The tuning values, with
their defaults, are in the settings table of [Batch](../services/batch.md#settings) and in the [configuration reference](configuration.md#batch-service).

## Change how long files live

Files, uploaded and output alike, are deleted `carmona.batch.file-retention` after they are written. The default
is `7d`. Set it through the environment as `CARMONA_BATCH_FILERETENTION`, for example `3d`. A value under one minute stops the service at start, because a file that is
born expired would be deleted before its batch ran.

A new value applies to files written after the restart. Files already stored keep the `expires_at` they got.
The sweep runs hourly, at minute 17.

## Read a failure

| You see | Cause | What to do |
|---|---|---|
| `404 not_found` on `/v1/files` or `/v1/batches` | the gateway switch is `false` | turn it on, or accept it |
| `503 storage_unavailable` | the bucket did not answer | check the endpoint, credentials and the bucket |
| `503 storage_busy` with `Retry-After: 1` | all download permits are taken (`STORAGE_MAX_DOWNLOADS`, 16) | retry; raise the limit if it persists |
| `413 file_too_large` | the file is over 4 MB | split it; the cap is the gateway's and batch-service's |
| a batch stays `in_progress` | inference answered 429 (the model is busy), 402 (the organization has no credit) or any other 503 (not `model_switching`) for a line: the line stays `pending`, no attempt is counted, and the worker waits the answer's `retry-after-ms` or `retry-after` (between 0.1 and 5 s, 1 s if none) before the next line. It is tried again until it succeeds or the batch expires. A batch also waits while its deployment's model is being changed: a [hold](../services/batch.md#batches-wait-while-a-model-is-changed), or a `503 model_switching`, after which the worker takes other lines | check the model's load and the organization's balance |
| lines end `failed` | inference could not be reached (`server_error`), or answered a 5xx other than 503: each failure counts an attempt and the worker waits 1 s; the third failure fails the line with the last answer. Any other 4xx (a bad request, for example) fails the line at once, with that answer | check inference-service, or the line's body |
| a batch ends `expired` | its 24-hour window passed; the lines still pending failed with `batch_expired` | resubmit the failed lines |
| log line `batch ... could not finish` | the finisher could not write the files or commit; the next run tries again | check the bucket |
| log line `could not delete file` | a sweep could not delete an object; the row stays for the next run | check the bucket |

batch-service publishes no metric of its own. Watch its health endpoint on port 8081, the Prometheus `up` series
of the service ([ServiceDown](alerts.md#servicedown) fires on it), and its logs, which carry ids and counts and never file
content. For causes outside this table, see [Troubleshooting](troubleshooting.md#the-batch-section-fails).

## Check that a crash is safe

`docker/batch-bench.sh` is the exit check for the batch lane, and it needs the GPU overlay. It runs a 10,000-line
batch next to interactive traffic, and halfway through kills batch-service with `SIGKILL` while a worker holds
a line. It passes when the batch completes with every line answered, the engine ran some line twice, usage-service
holds exactly one event per line, and the interactive tiers kept their latency targets.
