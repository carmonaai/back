# Request size and the body budget

How big one request body may be in inference-service, what happens to a body that is too big, and how many bytes
of bodies the service holds at once. This page explains the limits and names the settings that move them; the
settings themselves are in the [configuration of inference-service](../operations/configuration-inference.md#request-bodies). The gateway has its own caps
in front of these ([Gateway](gateway.md#what-v1requestfilter-refuses)).

## The size limit

The request-size limit follows the settings of the models; it is not a constant, except for [sound](#the-bound-for-sound). The most the service accepts of any
other request is the biggest `context-window` of its models times 16 bytes (`BodyLimit`, from `maxBodyBytes`; with the registry on, the larger of that and `carmona.inference.registry.max-context-window` times 16 bytes, read at start; with
[no public model](inference-configuration.md#no-public-model), that second figure alone), and 16 MiB at least where a request may bring
[pictures](../api/reference.md#pictures): where a configured model reads them, or the registry is on, for a registered model may. The
codecs that read a request are given that figure, never less than Spring's own 256 KiB. Those that read an answer, a
non-streamed chat answer of an engine among them, are given it without the 16 MiB that is there for the pictures of a
request; the engines' `/metrics` page and usage-service are read with that one too. What an engine answers to [a
picture request](inference.md#a-picture-request), or to [a request to transcribe](inference.md#a-request-to-transcribe), is the exception: a second client reads it with 16 MiB, for bytes and
for pieces, whatever the models are. A model with a
window of 1,048,576 tokens takes bodies of up to 1,048,576 × 16 = 16,777,216 bytes (16 MiB), and a smaller model
in the same service is still held to its own bound. With image models alone, which have no window, and the registry off,
the figure is 256 KiB, so that a chat request is told 400 `model_not_chat`. A transcription model has a window: with
such models alone, and the registry off, the other routes are held to the biggest of their windows times 16 bytes, and a
longer chat body is 413 `request_too_large` instead (the path of sound has [its own bound](#the-bound-for-sound)).
[A picture request](inference.md#a-picture-request)
has its own cap of 32 KiB, and [a request for vectors](inference.md#a-request-for-vectors) or [to rerank](inference.md#a-request-to-rerank) one of 4 MiB. The latter is held
to the largest bound as well, which is under 4 MiB where the registry is off and every configured model is small and
reads no pictures. A model that reads pictures takes 16 MiB at least, their base64
not counted against its window. The declared `Content-Length` is checked against the largest
bound first, on the head of the request and before the model is known (`BodyDrain`; on the transcription path the bound
[for sound](#the-bound-for-sound) is checked instead), so a request over it answers
`request_too_large` (where pictures can be sent the message names the sizes), ahead of `context_length_exceeded`, which needs the model and so comes after the parse. On
every path but the transcription path, a body with no declared length is cut by the codecs as it is read, with the same `request_too_large`, and the rest of it is not read first (no caller
sends one, the gateway requires a length: [gaps](../reference/gaps.md)); on the transcription path it is 411 `length_required`, with the body unread. A non-streamed
chat, rerank, transcription or picture answer of an engine that is longer than what is read of an answer is the engine's failure (a 502), no longer a 413. A whole answer of an
engine is also held to a number of pieces taken from the limit it is read with (the 16 MiB for a picture or a transcription); one
event of a stream is held to a fixed 1 MiB, in at
most 4,096 lines and pieces ([the relay](../requests/relay.md)).

The bytes do not say what the parsed tree costs, which goes by the pieces of JSON: each value, name and bracket. A body of
more than 1,000,000 of them is 413 `request_too_large`; a tree of that many was measured at up to 77 MB. Of the bodies of more
than 100,000, an instance takes one at a time: its place is taken before the tree is built and given back when the request
ends, however it ends, and another that arrives meanwhile is `503 server_busy`, counted with the budget's refusals. The pieces
are counted before any tree is built and before the model is looked up, and only for a body of more than 100,000 characters,
since a piece is at least one. A request for vectors or to rerank is held to 10,000 of them, whatever its length (400
`invalid_request`), and takes no such place.

An answer of vectors is the one answer of an engine that is never held: it is passed on as it arrives, up to 96 MiB,
and cut over that.

## The bound for sound

The transcription path, `POST /v1/audio/transcriptions` ([a request to transcribe](inference.md#a-request-to-transcribe)),
has a bound of its own and is counted in the budget. Where sound can be sent (a configured model has `task: transcription`, or the registry is on) it
takes a declared length of up to 26 MiB (27,262,976 bytes: a sound file of 25,000,000 bytes and the fields around it), and
one byte more is 413 `request_too_large` with a message that names no picture size. Where sound cannot be sent the path
has the bound of every other route. The other routes keep their own bound either way. The parts of a
`multipart/form-data` body are read under sizes of their own, which the codec size of `BodyLimit` does not reach: one part
up to 27 MB, held in memory and not written to a file, 8 parts, and 4 KB of headers for a part (`spring.webflux.multipart`
in `application.yaml`).

## The answer waits for the body

The answer to a refused length waits for the body. The service reads what is left of it and throws it away, every buffer released as it arrives and nothing
kept, parsed or reserved, and sends the 413 when the last byte is in, so that no sender is still writing when the answer goes out, whatever a platform does with a
connection that is closed on bytes nobody read. The reading is
bounded by `carmona.inference.body.drain-up-to`, 64MB unless set, which should be at least the gateway's `chat-max-size` (32MB as shipped) so that every body the
gateway lets through is read to its end; a declared length above it is answered at once with `Connection: close`, and its body is never read. The cost is
bandwidth spent on a body that is thrown away, and the service has no timeout of its own on it: the gateway's body timeouts cut a slow sender. On every path but the
transcription path, the default of 64 MiB leaves something to read only while the biggest window is under 4,194,304 tokens (4,194,304 × 16 = 67,108,864 bytes =
64 MiB); for a model with that window or more every length refused there is already above the setting, nothing is read and the early answer with the close is what comes
back, so raise `drain-up-to` together with `chat-max-size`. A refused body reserves nothing from the budget and is not counted by
`carmona_inference_body_refused_total`, which is the `503 server_busy`
count: it is one more 413 in `http_server_requests_seconds_count` ([Observability](../operations/observability.md)).

## The budget for bodies in flight

The bound says how big one body may be, not how many may be in flight. A JSON body is on the heap as text, as a parsed
tree and as the text sent to the engine, and a sound file as its bytes, so a burst of large ones could exhaust the heap and take every running
stream with it. Before the body of a chat request, of a request for vectors or to rerank, or of one on the transcription path is read it reserves the length it
declares from a budget of `carmona.inference.body.budget`, a tenth of the JVM's maximum heap unless the setting says otherwise (and never under 26 MiB where sound
can be sent), and gives it back when its exchange ends, however it ends. With no declared length it reserves, on the transcription path, the
[bound for sound](#the-bound-for-sound) (26 MiB only where sound can be sent), and on the other three the largest bound a model takes ([the size limit](#the-size-limit)), also
for vectors and rerank, which read no more than 4 MiB. One organization (the one the gateway names; calls that name none count together) holds at most half of the
budget, and never less than one request of the largest size any path reads, so the requests it keeps open leave room for the others. A request that does not fit,
in that share or in the whole budget, is
`503 server_busy`, its body unread and the engine not called; the budget has to be at least the largest size any
path reads, or the service does not start. Where sound can be sent that is 26 MiB at least, and an unset budget is
raised to 26 MiB when a tenth of the heap is less. Where pictures can be sent and sound cannot it is 16 MiB at least,
so an unset budget needs a heap of 160 MiB or more. A few large requests with pictures from one organization fill its
share: the next is `503 server_busy`. Sound files are as large: with a heap of 1 GB a tenth is about 100 MB, so one
organization has room for one or two of the largest uploads at a time, and a much smaller heap has room for one in all.
They take the room of every other request while they are held, so a service that takes sound wants a `budget` set by
hand. A body longer than `carmona.inference.body.offload-above` (256 KB, measured on the
body's text, so a body of multi-byte characters is offloaded at a larger size in bytes) is parsed and guarded on a
worker of the service's own, so that megabytes of JSON do not stall every stream the event-loop thread serves; a
guard must not rely on which thread it runs on. A refusal is logged as a WARN, as every 5xx of the service is.
The meters are `carmona_inference_body_reserved_bytes` and `carmona_inference_body_refused_total`
([Observability](../operations/observability.md)). Everything the budget says about the heap is an estimate
derived from the copies the code makes, not a measurement; the comment in `application.yaml` says so too.

## Where to look

- [`BodyLimit.java`](https://github.com/carmonaai/back/blob/main/api/inference-service/src/main/java/ai/carmona/inference/BodyLimit.java) — the largest body any model takes.
- [`BodyDrain.java`](https://github.com/carmonaai/back/blob/main/api/inference-service/src/main/java/ai/carmona/inference/BodyDrain.java) — the 413 that waits for the body.
- [`BodyBudget.java`](https://github.com/carmonaai/back/blob/main/api/inference-service/src/main/java/ai/carmona/inference/BodyBudget.java) and [`BodyReservation.java`](https://github.com/carmonaai/back/blob/main/api/inference-service/src/main/java/ai/carmona/inference/BodyReservation.java) — the reservation and the 503 `server_busy`.

**Back to:** [Inference](inference.md).
