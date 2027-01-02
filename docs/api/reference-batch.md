# API reference: files and batches

OpenAI's Files and Batch endpoints, for work that can wait up to 24 hours at the batch lane, at batch prices. The design is on
[Batch API design](../operations/batch-api.md); this page is the contract.

!!! warning "Hidden in production for now"
    The gateway has a switch for these routes. While it is off, which is how production ships, every method of
    `/v1/files` and `/v1/batches` answers 404 `not_found` before the key is even looked at, the same for every
    caller. The local stack turns it on.

The caller is an API key on every route. Errors use the OpenAI shape, with `type` `invalid_request_error` (`server_error` for `storage_busy`), and a
file or batch of another organization is the same 404 `not_found` as one that does not exist. Variables used
below: `G` the gateway, `KEY` an API key.

There is no list of files and no list of batches: `GET /v1/files` and `GET /v1/batches` pass the gateway, but batch-service has no handler for them and answers with an error status. Keep the ids you are given.

## The input file

One request per non-empty line, as JSON:

```json
{"custom_id":"req-1","method":"POST","url":"/v1/chat/completions","body":{"model":"carmona/qwen3-4b","messages":[{"role":"user","content":"Say hi."}],"max_tokens":16}}
```

`custom_id` is a unique non-empty string. `method` is `POST` and `url` is `/v1/chat/completions`. `body` is a
chat request with a `model`, and every line of a file uses the same model. A line runs as a chat request
that never streams, with the rules of the [inference routes](reference.md#post-v1chatcompletions), and takes text only: a
line with a message part that is not text (a picture) is refused at creation, 400 `invalid_line`. A file holds
at most 50,000 requests, and a file is at most 4 MB.

## POST /v1/files

Uploads the input file as `multipart/form-data`, with a `Content-Length`. OpenAI's Node SDK given a read stream sends
none: [what to pass instead](index.md#rules-for-a-v1-request).

| Form field | Rule |
|---|---|
| `file` | The file. Required and not empty |
| `purpose` | `batch`, the only one |

```bash
curl -s "$G/v1/files" -H "Authorization: Bearer $KEY" -F purpose=batch -F file=@requests.jsonl
```

200:

```json
{"id":"file-4f1c...","object":"file","bytes":214,"created_at":1790000000,"expires_at":1790604800,
 "filename":"requests.jsonl","purpose":"batch"}
```

A file is deleted 7 days after it is written (the shipped retention, `carmona.batch.file-retention`; see [Configuration](../operations/configuration.md#batch-service)), and `expires_at` says when. Errors: 400
`invalid_purpose`, 400 `empty_file`, 400 `invalid_upload` (not multipart, or without the fields), 413
`request_too_large` from the gateway for a body over 4 MB (`file_too_large` is the service's own backstop at the same size), 503 `storage_unavailable`.

## GET /v1/files/{id}

```bash
curl -s "$G/v1/files/$FILE_ID" -H "Authorization: Bearer $KEY"
```

200: the file object above. 404 `not_found`.

## GET /v1/files/{id}/content

The file's bytes, as `application/octet-stream`. This is how you read the output and error files of a batch.

```bash
curl -s "$G/v1/files/$OUTPUT_FILE_ID/content" -H "Authorization: Bearer $KEY"
```

200. 404 `not_found`, also for a file the 7-day sweep has just removed. 503 `storage_busy` with `Retry-After: 1`
when all the download slots are taken; 503 `storage_unavailable`.

A line of an output or error file is:

```json
{"id":"batch_req_...","custom_id":"req-1","response":{"status_code":200,"request_id":"...","body":{}},"error":null}
```

In the output file `response` holds the answer and `error` is null; in the error file `response` is null and
`error` is `{"code","message"}`. Lines come in input order. A line that did not run within the batch's 24 hours is
an error line with the code `batch_expired`.

## DELETE /v1/files/{id}

```bash
curl -s -X DELETE "$G/v1/files/$FILE_ID" -H "Authorization: Bearer $KEY"
```

200: `{"id":"...","object":"file","deleted":true}`. 404 `not_found`.

## POST /v1/batches

Creates a batch from an uploaded file. The whole file is checked first, and a bad line anywhere creates nothing.

| Request field | Rule |
|---|---|
| `input_file_id` | A file with purpose `batch` of this organization |
| `endpoint` | `/v1/chat/completions` |
| `completion_window` | `24h` |

```bash
curl -s "$G/v1/batches" -H "Authorization: Bearer $KEY" -H "Content-Type: application/json" \
  -d '{"input_file_id":"'"$FILE_ID"'","endpoint":"/v1/chat/completions","completion_window":"24h"}'
```

200: the batch object.

| Field | Meaning |
|---|---|
| `id`, `object` | `batch_...`, and `batch` |
| `endpoint`, `model`, `input_file_id`, `completion_window` | As created; `model` is the file's |
| `status` | `in_progress`, `cancelling`, `completed`, `expired` or `cancelled` |
| `output_file_id`, `error_file_id` | Set when the batch ended and there is something to put in each; null otherwise |
| `request_counts` | `total`, `completed`, `failed` |
| `created_at`, `in_progress_at`, `expires_at` | Unix seconds. `expires_at` is 24 hours after creation |
| `cancelling_at`, `completed_at`, `expired_at`, `cancelled_at` | Unix seconds, null until they happen |
| `errors`, `finalizing_at`, `failed_at`, `metadata` | Always null |

Errors, all 400: `invalid_json`, `invalid_request` (the body is not an object), `unsupported_endpoint`,
`invalid_completion_window`, `invalid_input_file`, `empty_file` (no request in the file),
`too_many_requests_in_file`, `mixed_models`, and `invalid_line` (the message says which line and why).

## GET /v1/batches/{id}

```bash
curl -s "$G/v1/batches/$BATCH_ID" -H "Authorization: Bearer $KEY"
```

200: the batch object. 404 `not_found`.

## POST /v1/batches/{id}/cancel

Lines already running finish; the rest are dropped. The batch goes to `cancelling`, then `cancelled`.

```bash
curl -s -X POST "$G/v1/batches/$BATCH_ID/cancel" -H "Authorization: Bearer $KEY"
```

200: the batch object. Repeating it on a batch that is `cancelling` is 200. 404 `not_found`. 409 `batch_finished` for a
batch that already ended.

## Codes of these routes

| Status | `code` | Where |
|---|---|---|
| 400 | `invalid_purpose`, `empty_file`, `invalid_upload` | Upload |
| 400 | `invalid_json`, `invalid_request`, `unsupported_endpoint`, `invalid_completion_window`, `invalid_input_file`, `too_many_requests_in_file`, `invalid_line`, `mixed_models` | Create |
| 404 | `not_found` | Any route, for a file or batch you cannot see |
| 409 | `batch_finished` | Cancel |
| 413 | `request_too_large` (gateway), `file_too_large` | Upload |
| 503 | `storage_unavailable`, `storage_busy` | Upload and download |

The gateway's own codes, such as `gateway_busy` and `batch_unavailable`, are in the [overview](index.md#codes-the-gateway-writes).
