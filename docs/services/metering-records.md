# Request and refusal records

This page holds the two records that usage-service keeps besides the billing events: the request record, which is extra columns on the usage event's own row, and the refusal record, which is a table of its own. How events are received, sealed and billed is on [Metering](metering.md); the reads that show these records to an organization are on [what a deployment's reads return](metering-reads.md).

## The request record: thirteen more columns of the same row

A request record is the usage event's own row. `V2026.11.15.001__request_record.sql` adds thirteen nullable columns to
`usage_event` and two indexes, `(model, started_at DESC)` and `(request_id)`. Nothing is backfilled and nothing has a
`CHECK`: a value that does not fit is stored as null, "not reported", for the reason `reasoningTokens` is. The seal,
`usage_window` and the statements billing reads do not change.

| Columns | What they hold |
|---|---|
| `passedOnMs`, `understoodMs`, `engineCallMs` | whole milliseconds from the start of the request's clock, which is the gateway accepting it, to the gateway having passed it on, the body being read and parsed, and the engine call starting |
| `firstTokenMs`, `firstAnswerTokenMs`, `lastTokenMs` | the same clock to the first token of any kind (reasoning included), to the first token of content or of a tool call, and to the last token; null when the request was not streamed |
| `streamed` | whether the call was streamed |
| `engineQueueMs`, `enginePrefillMs`, `engineGenerationMs` | the engine's own timing report, on the engine's clock; null when the engine sent none |
| `httpStatus`, `errorCode`, `finishReason` | what inference-service answered (200 for a stream that failed midway), the platform's code, and a closed list of finish reasons, never the engine's own text. One exception: for a [transcription](inference.md#a-request-to-transcribe) that the engine refused with a 4xx and an `error` object (not 401 or 403), they hold the engine's status and `engine_rejected`, while the caller was answered 400 `invalid_request` or 413 `request_too_large` |

A batch line is left out of every read of records (it has no request of its own to show); a flex request is a request
like any other. Time to first token, in the operator's histogram and in these columns, runs from the gateway's
acceptance of the request to the first token of any kind, so a thinking model reads shorter than its first answer token
and the gateway's own time is inside it.

## The refusal record: a table of its own

A request the platform refused is not a usage event. The seal counts every row of `usage_event` as a request of a
billing window, and the totals compared with the engines' counters count every row too, and nothing was generated or
billed for a refusal. So `V2026.11.17.001__refused_request.sql` makes a table, `refused_request`, keyed by
`(request_id, started_at)` and partitioned by day like `usage_event`, with one index `(model, started_at DESC)`.
A row holds four ids, an HTTP status, a code, the two moments the request reached (`passed_on_ms`, `understood_ms`,
null when not reached) and the duration to the refusal; no prompt, no answer, no message.

`POST /usage/refusals` takes 1 to 1000 records, beside `POST /usage/events`, with the internal token and no gateway route. It is
best effort, the opposite of the events: a record that does not fit (a text blank or too long, a status outside 100 to
599, a code outside the twenty-two of `RefusalRecord`, a missing start or duration) is left out, the rest is stored, and the
answer is 202 whatever was left out. A resend is stored once. Only refusals of an organization's own deployment get a
record: inference-service sends at most 60 a minute for a deployment (`carmona.inference.refusal-records.per-minute`),
and usage-service reads its own `carmona.usage.refusal-records-per-minute` (60) to tell a capped minute, in which the
count is a floor. A refusal of a public model, of a batch line or by the gateway leaves none.
