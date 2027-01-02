# The usage event, refusal records and the logs

What a request leaves behind when it ends or is refused: the usage event that billing is built from, the refusal
record an organization can read for its own deployment, and the log lines. This is a reference page.

## The usage event

`UsageEvent` is usage-service's `UsageEventIn` shape: `eventId`, `requestId`, `organizationId`, `apiKeyId`,
`model`, `mode`, `tier`, `inputTokens`, `cachedInputTokens`, `outputTokens`, `status`, `startedAt`, `durationMs`,
`reasoningTokens`, and the thirteen fields of the request record ([why they ride on the event](../decisions/0007-request-records-live-in-the-usage-events-table.md)): `passedOnMs`, `understoodMs`, `engineCallMs`,
`firstTokenMs`, `firstAnswerTokenMs`, `lastTokenMs`, `streamed`, `httpStatus`, `errorCode`, `finishReason`, `engineQueueMs`,
`enginePrefillMs` and `engineGenerationMs`. Ids, counts and moments — never the prompt, the answer, or the caller's address.

The fields after `outputTokens` describe the request and are no part of the bill. `reasoningTokens` is what the engine reported in
`completion_tokens_details.reasoning_tokens`, the last value it reported, never more than `outputTokens`; it is
a part of `outputTokens` and is never added to it, to a price or to the engine reconciliation. `ttftMs` and `firstOutputMs` are no longer sent: `firstTokenMs` (first token of any kind, reasoning included)
and `firstAnswerTokenMs` (first content or tool call) replace them, and usage-service still accepts the two old fields from an older
instance. Each of the new ones is null when the engine or the service could not know it (an engine without a reasoning parser, a
non-streamed answer, a stream that produced nothing), never 0.

The moments are whole milliseconds from the start of the request's clock, which is the **gateway accepting it**, not this
service receiving it. The gateway tells this service how long it held the request in the header `gateway-held-ms`
([Gateway](gateway.md#the-chain-in-the-order-it-runs)); the service adds its own clock to it and never subtracts one machine's time from
another's. A header that is absent, not whole digits or over ten minutes counts as none, and a batch line, which did not pass the
gateway, starts its clock when it reaches this service. So `carmona_inference_ttft_seconds` is the time from the gateway's
acceptance to the first token of any kind of a streamed request, the gateway's own time and the queue wait included. A request that
was not streamed has no sample in it. `carmona_inference_first_output_seconds` is shorter on purpose: it runs from the engine call to that same
first token, so it measures the engine's prefill and not the wait.

The engine's own timing report (`engineQueueMs`, `enginePrefillMs`, `engineGenerationMs`) is on the engine's clock and is
never added to or taken from the moments; the stack's simulated engine is started with `--enable-per-request-metrics`, and the report it sends is the one the app shows.

Four details are decisions rather than plumbing:

- **The outcome is the event's status.** How a request ends — ok, an error of ours, or cancelled by a client
  that hung up or stopped reading its stream — sets `status`, and `Tracker` follows the request without keeping its text to be able to say
  which happened. A request for vectors is also `cancelled` when, while its answer is still being read from the engine, the client takes
  nothing of its vectors for the idle time or is still taking them at the write deadline, and it is billed the input estimate.
- **`mode` is `sync` unless the request came from batch-service, or asked for `flex`.** Both of those run in
  the lane with its own price rows, so both are recorded as `batch`.
- **A batch line's event id is a name-based UUID of `(batch, line)`, and its `startedAt` is the batch's
  creation time.** So however many times a line is retried or a worker is killed, the event's identity is the
  same and it is stored, and billed, once.
- **An engine's answer that is no answer is an error of ours.** A non-streamed chat answer with status 200 whose body
  is empty, is not JSON or is not an object with a `choices` array, a rerank answer without its results' scores or its
  prompt tokens, a transcription without its text and the fields of the asked format, or a picture answer that is anything but exactly
  one `data[0].b64_json` that starts like the asked kind, is the engine's failure: the caller gets 502 `engine_error`,
  the event is an `error` one, the slot is given back and
  the failure is counted as any engine failure is. An answer of vectors that is not one vector for each text with its
  `usage` is the same failure. An empty body, or one that is not JSON from its first piece, fails before anything is
  sent: the caller gets that 502 and the event has its status. Any other fault is found when bytes have gone out: the
  event is an `error` one with the status 200. Nobody is billed for it, because usage-service leaves `error` events out of the window sums that
  billing charges and out of the customer's summary ([Metering](metering.md)). The check reads the answer the tracker already parses for its usage, so
  there is no second parse, and nothing the engine sent reaches the caller's answer, the event or a log. An object with an empty `choices` array still
  passes: the rule is the shape, and the usage says what was spent. Before it, an engine that answered 200 with nothing was passed on as an empty 200 and
  billed as `ok` on the input estimate, which a run against the simulator met. A streamed request is held to the same: a stream that ends with no event
  at all (an empty body, comment lines alone), or with `[DONE]` alone, is the same failure, and as nothing has been sent yet the caller gets the same 502.

The event goes to the Valkey stream `usage:events`; a relay delivers batches to usage-service every second and
deletes them once they are stored. A killed instance loses nothing: the stream is append-only on disk, and an
entry that was never confirmed is claimed again after `carmona.inference.usage-claim-after` (60 s).
[Metering](metering.md) takes it from there.

## Refusal records and the request id in the logs

A request refused for an organization's own deployment is no usage event. If the refusal came after
the model was found, the model is the caller's own, and the code is one of twenty-two (`unsupported_n`, `unsupported_parameter`,
`invalid_messages`, `unsupported_content`, `invalid_max_tokens`, `unsupported_service_tier`, `invalid_reasoning_effort`,
`context_length_exceeded`, `control_token_in_content`, `invalid_role`, `nesting_too_deep`, `rate_limit_exceeded`, `model_busy`,
`resource_unavailable`, `engine_unavailable`, `model_switching`, `model_not_chat`, `model_not_image`, `model_not_embedding`, `model_not_rerank`, `model_not_transcription`, `invalid_request`), `RefusalRecords` leaves a record. A refusal of a public model, of a batch line, before the
model is found or by the gateway leaves none.

The record is best effort ([why](../decisions/0008-refusal-records-are-kept-apart-and-best-effort.md)), the opposite of a usage event, because money is charged from the event and nothing from a refusal. On the
request's path it does memory alone and never waits or throws: it takes the allowance of the deployment's clock minute
(`carmona.inference.refusal-records.per-minute`, 60, counted by each replica) and offers the record to a bounded buffer of 10,000. A
timer posts the buffer to `POST /usage/refusals` once a second, in batches of at most 1000, and the last post is made at shutdown. A record
that is not made or not delivered is counted and never kept, in `carmona_inference_refusal_records_left_out_total{model,reason}`, where
the reason is `cap` (above the minute's allowance), `buffer_full` (the new record is the one dropped) or `post_failed` (a batch that
usage-service did not take is not posted again, so a service that is down cannot keep old records ahead of fresh ones). Nothing goes
through Valkey. The three series start at 0 for each model of an organization's own, so the first loss is an increase of 1.
The record holds ids, the status and code that were answered and the moments the request reached, no text of the request. The
replica's memory is the ceiling: a restart without its last post loses what the buffer held.

The service writes no line for each request, but it writes one when a request failed, and the line carries `request_id`, the key of the gateway's
access line. A request that ended as `error` leaves a WARN `request failed` with the id, the model, the code, the HTTP status when it has one and
the duration, and never a message. A failure **before the first byte**, for a request that got as far as the engine, leaves one WARN line (`request failed`) when the engine refused it with a 4xx, and two with the same request id when the answer is a 5xx: that line, and
`chat request failed` with the code and the exception's class, written when the 5xx answer is built. A failure after the first byte of a stream leaves
the first only, since the stream is no HTTP error.

**Back to:** [Inference](inference.md).
