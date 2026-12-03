# API reference: balance, usage and deployments

What an organization has left, what it used, and how its deployments are doing. Every route here takes an
access token, and any member of the organization may read: the role does not matter, and neither does the
organization's status. A caller who is not a member gets 404, the same as for an organization that does not
exist, and that 404 comes before the service's own checks of your parameters (a value out of range, a rule broken). A value that does not parse, or a missing `from` or `to` on the summary, is refused first, as a 400.

The routes answer `application/problem+json` (see the [overview](index.md#errors)). Every 400 has the code `invalid_request`: a value out of range, a rule broken, a parameter that does not parse (a bad number or time in `limit`, `size`, `bucket`, `from` or `to`) and a parameter the route needs and did not get (`from` on requests and window, `bucket` on window). The one exception is a missing `from` or `to` on the summary route: that is a 400 with `title` and `status` and no `code`. A service behind the one you called that did not answer is a bare 503.

Variables used below: `G` the gateway, `TOKEN` an access token, `ORG` an organization id, `DEP` a deployment name.
Times are ISO-8601 instants in UTC; money is in micro-BRL (1 BRL is 1,000,000).

## GET /billing/organizations/{id}/balance

The prepaid balance.

```bash
curl -s "$G/billing/organizations/$ORG/balance" -H "Authorization: Bearer $TOKEN"
```

| Response field | Meaning |
|---|---|
| `organizationId` | The organization |
| `amountMicroBrl` | What it has |
| `creditLimitMicroBrl` | The credit it may go into |
| `noCredit` | `true` when the gateway refuses its next `/v1` request with 402. This is the flag the gateway reads; the two amounts say what the organization has |

`/v1` requests are refused while `amountMicroBrl + creditLimitMicroBrl` is 0 or less. Credit is added by the
operator, not through the gateway.

## GET /usage/organizations/{id}/summary

What the organization used in a period, in groups.

| Query | Rule |
|---|---|
| `from`, `to` | Required. Instants, at most 31 days apart. Events are counted by arrival time, `from` included and `to` excluded |
| `groupBy` | `model` (default), `day`, `hour` or `apiKey` |
| `limit` | Default 50. From 1 to 100, and to 745 for `hour`. More groups than `limit` is a 400, never a silent cut |
| `apiKeyId` | Keeps one key's usage. An unknown key, or one of another organization, matches nothing: 200 with an empty list |

```bash
curl -s "$G/usage/organizations/$ORG/summary?from=2026-11-01T00:00:00Z&to=2026-11-08T00:00:00Z&groupBy=day" \
  -H "Authorization: Bearer $TOKEN"
```

200: an array of groups.

| Field | Meaning |
|---|---|
| `group` | The model id, the UTC day (`yyyy-MM-dd`), the UTC hour (the instant it starts at) or the key's id, never the key |
| `inputTokens` | Input tokens, cached ones included |
| `cachedInputTokens` | The part of the input served from the prompt cache |
| `outputTokens` | Output tokens, thinking ones included |
| `reasoningTokens` | The part of the output that engines reported as thinking, already inside `outputTokens` and the price. Null when no request of the group reported it, never 0 |
| `costMicroBrl` | The cost, or null when no price covers the group: the tokens are still reported |

A day or hour with no usage is not listed. Requests that ended in `error` are left out of the sums.

## Deployments

A deployment is a model that an organization runs on its own machines. Members read it here; the operator creates
and ends it.

| Field | Meaning |
|---|---|
| `id`, `organizationId`, `name` | `name` is what the paths use |
| `modelId` | What callers send as `model`: `org-<organization id>/<name>`, and it never changes |
| `state` | `serving`, `stopped` or `ended`, since `stateSince` |
| `createdAt` | When it was made |
| `machines[]` | The computers rented for it, in the order the operator declared: `provider`, `gpuName`, `gpuCount`, `gpuMemoryGb` (of one GPU), `place`. Any field but `provider` may be null |
| `loadedModels[]` | What its engines ran, newest first, at most 100: `repository` and `revision` on Hugging Face, `connectedAt`, and `stoppedAt` (null while it serves) |
| `declaredModel` | The Hugging Face repository the operator declared when it made the deployment, or null. A deployment that never connected has no `loadedModels` line; a client shows `loadedModels[0].repository`, else this, else `modelId` |

The engine's address and key never appear.

### GET /organizations/{org}/deployments

The organization's deployments, ended ones included, newest first. `page` and `size` as on the [console page](reference-console.md)
(default size 20, a larger one is taken as 100).

```bash
curl -s "$G/organizations/$ORG/deployments" -H "Authorization: Bearer $TOKEN"
```

200: an array of deployments. 400 `invalid_request` for a `page` below 0, a `size` below 1, or a `page` or `size` that is not a number.

### GET /organizations/{org}/deployments/{name}

One deployment, in the same shape.

```bash
curl -s "$G/organizations/$ORG/deployments/$DEP" -H "Authorization: Bearer $TOKEN"
```

200. 404 `deployment_not_found` for a name the organization does not have.

## Requests of a deployment

### GET /usage/organizations/{org}/deployments/{name}/requests

The deployment's requests, newest first, as records the organization can read. Requests that came from a batch are
left out. A name the organization does not have has no rows: 200 with an empty page.

| Query | Rule |
|---|---|
| `from` | Required, at most 90 days back, before `to` |
| `to` | Optional. A `to` in the future is taken as now |
| `state` | `ok`, `error`, `cancelled` or `refused`, given once or several times. None means all |
| `apiKeyId` | One key. An unknown key matches nothing |
| `minDurationMs`, `maxDurationMs` | Bounds on the duration, both ends included |
| `size` | Default 25. A size over 100 is taken as 100; below 1 is a 400 |
| `cursor` | The `next` of the page before. A text only this service reads; one it cannot read is a 400 |

A request is in the range by the start of its clock, `from` included and `to` excluded. Pages go towards older rows.

```bash
curl -s "$G/usage/organizations/$ORG/deployments/$DEP/requests?from=2026-11-30T00:00:00Z&state=error&size=10" \
  -H "Authorization: Bearer $TOKEN"
```

200:

| Field | Meaning |
|---|---|
| `rows[]` | The requests (below) |
| `next` | The cursor of the next older page, null when none is older |
| `from`, `to`, `readAt` | The range used (`to` is now when you left it out or sent a later one), and the server's time |
| `refusalsCapped` | On the first page of a range: `true` when a clock minute of it reached the limit of refusal records, so some refusals have no row. Null on a page fetched with a cursor |

A row is a request record (`state` `ok`, `error` or `cancelled`) or a refusal record (`state` `refused`, a request
turned away before the engine). A value a request does not have is null, never 0.

| Row field | Meaning |
|---|---|
| `requestId` | The id, the `X-Request-Id` the answer carried |
| `startedAt`, `endedAt` | Whole milliseconds |
| `state`, `httpStatus` | The outcome, and the HTTP status the client got (null when the client left before any answer) |
| `errorCode`, `finishReason` | Codes only |
| `apiKeyId`, `streamed` | The key used, and whether the request streamed |
| `inputTokens`, `cachedInputTokens`, `outputTokens`, `reasoningTokens` | As in the summary. Null on a refusal |
| `durationMs` | Total time |
| `ttftMs`, `firstAnswerTokenMs`, `thinkingMs` | Only for a streamed request |
| `generationMs`, `tpotMs`, `generationSpeed` | Time generating, milliseconds per output token (two output tokens or more), and tokens a second |
| `stages[]` | The time breakdown: `stage` (`gateway`, `receiving`, `queue_wait`, `first_output`, `generation`, or `engine` for a request that did not stream), `startMs`, `endMs` from the start of the request, and the engine's own `engineQueueMs`, `enginePrefillMs`, `engineGenerationMs` and `remainderMs` when the engine reported them |

### GET /usage/organizations/{org}/deployments/{name}/requests/{requestId}

One request, as the row the list shows, among the 90 days of records kept.

```bash
curl -s "$G/usage/organizations/$ORG/deployments/$DEP/requests/$REQUEST_ID" -H "Authorization: Bearer $TOKEN"
```

200: the row. 404 `request_not_found` when no record has that id for that deployment of that organization (also for a
batch line or another deployment's request).

Two 503s come from the read. `read_timeout`: a statement took over 5 seconds. `server_busy`, with `Retry-After: 2`: four
reads of the service are already running. `server_busy` applies to the list and the window as well; `read_timeout` does
not apply to the window, which reports a cut part as `timeout` in `notComputed` inside a 200.

## GET /usage/organizations/{org}/deployments/{name}/window

The deployment's numbers over a stretch of time, cut into buckets.

| Query | Rule |
|---|---|
| `from` | Required, at most 90 days back, before `to` |
| `to` | Optional; a future `to` is taken as now. The range is at least 300 seconds |
| `bucket` | Required. Seconds: 60, 300, 900, 3600, 7200, 21600 or 86400. The range holds at most 120 buckets, counted from `from` (send a `from` on a boundary of your own clock) |

A name the organization does not have is a window of zero counts, not a 404. A value out of range, a `bucket` or time that does not parse, and a missing `from` or `bucket` are all 400
`invalid_request`.

```bash
curl -s "$G/usage/organizations/$ORG/deployments/$DEP/window?from=2026-11-30T09:00:00Z&to=2026-11-30T10:00:00Z&bucket=300" \
  -H "Authorization: Bearer $TOKEN"
```

200 whenever the caller is a member and the parameters are right, even if a part could not be computed:

| Field | Meaning |
|---|---|
| `from`, `to`, `bucketSeconds`, `computedAt` | The range used, the bucket, and when the numbers were computed |
| `totals` | The window's numbers: `requests`, `ok`, `error`, `cancelled`, `timeouts`, `httpStatuses` (count by status; `no_answer` for a client that left first), `requestsPerSecond`, `requestsPerMinute`, `errorRate` (0 to 1), and `duration`, `queueWait`, `ttft`, `tpot`, `prefill`, `generation`, `generationSpeed`, each with `p50`, `p95`, `p99` (each group has an `avg` key: a number for `duration` and `queueWait`, null for the others), `throughput` (`output`, `input`, `total` tokens a second), `inputTokensPerRequest`, `outputTokensPerRequest` |
| `series[]` | One entry per bucket from `from`: `start`, `partial`, `requests`, `requestsPerMinute`, `errors`, `durationP50`, `durationP95`, `ttftP50`, `ttftP95`, `outputThroughput`, `refused`, `refusedCapped`, `peakConcurrency` |
| `concurrency` | The window's peak concurrency |
| `refused` | The Refused count: `total`, `byCode` and `capped` (`true` makes the total a floor) |
| `previousTotals`, `previousRefused` | The same numbers for the stretch of equal length that ends at `from`. `previousTotals` also holds that stretch's two ends in `from` and `to` (both are null inside `totals`). `previousRefused` has `total` and `capped` and a null `byCode` |
| `notComputed` | An object from the name of each part that is null to the reason: `over_limit` (more than 1,500,000 request records in the window), `beyond_retention` (the previous window starts before the 90 days kept), `timeout`, or `failed`. Empty when nothing is missing |

Times are in milliseconds, and the percentiles are over the requests that ended `ok` and have the value. What has
nothing to be computed from is null, never 0; the counts and rates of a window with no request are 0. A batch line
is in no number. The Refused count is best effort: a 0 means none was recorded.

## Codes of these routes

| Status | `code` | Where |
|---|---|---|
| 400 | `invalid_request` | A value out of range, a rule broken, or a parameter that is missing or does not parse (`limit`, `size`, `bucket`, `from`, `to`) on a usage or deployment read. Only a missing `from` or `to` on the summary is a 400 with no `code` |
| 404 | `deployment_not_found` | One deployment |
| 404 | `request_not_found` | One request |
| 503 | `read_timeout` | The list of a deployment's requests and one request |
| 503 | `server_busy` | The list, one request and the window |

A 404 for a caller who is not a member has no code.
