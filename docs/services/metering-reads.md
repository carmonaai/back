# What a deployment's reads return

This page describes the three reads an organization makes of one deployment's records: the request list, one request, and the window. The records themselves are on [Request and refusal records](metering-records.md); how events are received, sealed and billed is on [Metering](metering.md).

## The three reads

A deployment's records are addressed by its name: its model id is `org-<organization id>/<name>`, built in
`UsageService.modelId` from the path, so a path names the records it may read and no other service is asked. Three reads
sit behind the gateway's route `usage-deployment` (one path each, 30 s), for a member of the organization with any role
and whatever the organization's state. They run in this order: a missing `id-account` is a bare 401, then
organization-service's `member`, whose 404 a stranger reads as it is, then the parameters (400 `invalid_request`), then
the permit, then the statements.

- `GET /usage/organizations/{organization}/deployments/{name}/requests` is the list: request records and refusal
  records in one list, newest first, 25 rows a page by default and 100 at most, with a cursor towards older rows. A
  `state` of `ok`, `error` or `cancelled` picks the request records and `refused` the refusal records. The first page
  says whether a refusal minute was capped (`refusalsCapped`).
- `GET /usage/organizations/{organization}/deployments/{name}/requests/{requestId}` is one request by its id, in either
  table. No record for that id and that deployment, whatever the reason, is a 404 `request_not_found`.
- `GET /usage/organizations/{organization}/deployments/{name}/window?from&to&bucket` is the window read, below.
- `GET /usage/organizations/{organization}/deployment-requests?from&to&bucket` is the request count and series of every deployment of the
  organization in one read, by the window's parameter rules. It is all or nothing (`notComputed` is `{"all": reason}` and `items` null), and
  it takes a permit like the others.

A statement of the list or the lookup cut at the 5 s cap of the JDBC URL is a 503 `read_timeout`. Each of the reads takes
one of four permits in a replica (`carmona.usage.record-reads-at-once`); a fifth read is refused at once with a 503
`server_busy` and `Retry-After: 2`. A call refused for who it is or for a bad parameter never uses a permit.

## The window read

The window read is what Visão geral of a deployment shows. `from` is required and at most 90 days back, `to` is optional
(a `to` after now is taken as now), the range is at least 300 s, and `bucket` is one of 60, 300, 900, 3600, 7200, 21600
or 86400 seconds, with at most 120 buckets in the range. A request is in the window by the start of its clock, `from`
included and `to` excluded. The answer is a 200 whenever the caller is a member and the parameters are right, with six
parts and the range it used:

| Part | What it is |
|---|---|
| `totals` | the counts by outcome and HTTP status, the rates over the range, the groups of percentiles (duration, queue wait, time to first token, time per output token, prefill, generation, generation speed), the throughput and the averages; the error rate and the throughput have no value when the window has no request |
| `series` | one entry for every bucket, an empty one included, with the bucket's requests, errors, percentiles, output throughput, peak concurrency and refused count |
| `concurrency` | the highest of the buckets' peaks |
| `refused` | the Refused count: the total, the count by error code, and whether a capped minute makes it a floor |
| `previousTotals` | the totals of the stretch of the same length that ends at `from`, with its two ends |
| `previousRefused` | that stretch's Refused count, with the total and the mark only |

A part that could not be computed is `null` and is named in `notComputed`, an object of part to reason:

| Reason | When |
|---|---|
| `over_limit` | the window holds more request records than `carmona.usage.numbers.record-limit`; `totals`, `series` and `concurrency` are then all named and nothing is computed from part of the records. `refused` has no limit of its own and still comes. The previous window has a count of its own against the same limit, which names `previousTotals` alone |
| `timeout` | a statement hit the 5 s cap, or the 20 s deadline of the read had passed before it was started (`carmona.usage.numbers.deadline`) |
| `beyond_retention` | the previous window starts before the 90 days the records are kept: both previous parts are named and no statement is asked. This is no error, as the range's own `from` may not be that old |
| `failed` | anything else; only the class of the exception is logged |

The limit is 1,500,000 request records. It was calibrated on Postgres 17 with its defaults: at that count every
statement stays under 3.5 s warm and the eight together under 14 s of the 20 s deadline, and at 2,000,000 the totals alone
take 4 s. As a steady request rate it is about 17 requests a second over 24 h, 2.5 over 7 d and 0.58 over 30 d: a window
over it comes back with its parts named `over_limit` and its Refused count still showing. The deadline starts when the
call reaches the service, before the membership check; after it no further statement is started, and the answer comes
within about 25 s. Nothing is retried. A window read never answers `read_timeout`: a cut statement is a part named
`timeout`. A name the organization does not have is a window of counts of 0, not a 404.
