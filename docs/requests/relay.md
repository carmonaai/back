# 4 · The relay

Step 4 of [the path of a request](index.md). [Admission](admission.md) left the request holding a permit for
a share of the engine, with its buckets charged and its slot reserved. Now it is a call to the engine, and
then a stream of server-sent events on its way back to a client that is still waiting.

## What it is

inference-service builds a fresh request from scratch, posts it to the model's engine, and forwards the
engine's server-sent events to the client one at a time, with a deadline on the first one and on the silence
between them. It retries once, and only while the client has not yet seen a byte.
A [picture request](../services/inference.md#a-picture-request) is relayed otherwise: one call, never retried, not
cancelled when the caller leaves. A [request for vectors](../services/inference.md#a-request-for-vectors) is passed on
as the engine's own bytes, in one call that is never retried. A [request to rerank](../services/inference.md#a-request-to-rerank) goes the way of a
non-streamed chat, its one retry included, and so does a [transcription](../services/inference.md#a-request-to-transcribe),
without the retry.

<figure class="cmn-figure">
<div class="cmn-flow" markdown="0">
<svg viewBox="0 0 760 280" role="img" aria-labelledby="rly-title" aria-describedby="rly-desc"
     xmlns="http://www.w3.org/2000/svg">
  <title id="rly-title">Relaying one engine stream to one client</title>
  <desc id="rly-desc">inference-service sends the rebuilt request through its own connection pool to the
  engine. A connect error or an engine 5xx before the first byte is retried once; a full pool is a 503 after
  one second. The engine's server-sent events come back one at a time to the client, with thirty seconds allowed
  for the first token, thirty between tokens, and six hundred for a whole non-streamed answer.</desc>

  <defs>
    <marker id="rly-arrow" viewBox="0 0 10 10" refX="9" refY="5"
            markerWidth="6" markerHeight="6" orient="auto-start-reverse">
      <path class="cmn-arrow" d="M0 0 L10 5 L0 10 z"/>
    </marker>
  </defs>

  <!-- Reading order: the call out, the retry, the stream back, then the pool's refusal. -->
  <g id="rly-hops">
    <path id="rly-hop1" class="cmn-link cmn-link--flow cmn-dash" d="M140 72 H180"
          marker-end="url(#rly-arrow)"/>
    <path id="rly-hop2" class="cmn-link cmn-link--flow cmn-dash" d="M304 72 H344"
          marker-end="url(#rly-arrow)"/>
    <path id="rly-retry" class="cmn-link cmn-link--quiet" d="M242 44 V34 H406 V44"
          marker-end="url(#rly-arrow)"/>
    <path id="rly-stream" class="cmn-link cmn-link--accent cmn-dash" d="M440 100 V170 H140"
          marker-end="url(#rly-arrow)"/>
    <path id="rly-busy" class="cmn-link" d="M242 100 V112" marker-end="url(#rly-arrow)"/>
  </g>

  <g class="cmn-node cmn-node--entry cmn-node--flow" id="rly-inference" aria-labelledby="rly-inference-label">
    <rect x="16" y="44" width="124" height="56" rx="10"/>
    <text id="rly-inference-label" x="78" y="64">Inference</text>
    <text class="cmn-sub" x="78" y="82">ChatHandler</text>
  </g>

  <g class="cmn-node cmn-node--flow" id="rly-pool" aria-labelledby="rly-pool-label">
    <rect x="180" y="44" width="124" height="56" rx="10"/>
    <text id="rly-pool-label" x="242" y="64">Connection pool</text>
    <text class="cmn-sub" x="242" y="82">64, idle 4 s</text>
  </g>

  <g class="cmn-node cmn-node--accent" id="rly-engine" aria-labelledby="rly-engine-label">
    <rect x="344" y="44" width="124" height="56" rx="10"/>
    <text id="rly-engine-label" x="406" y="64">Engine</text>
    <text class="cmn-sub" x="406" y="82">one SSE stream</text>
  </g>

  <g class="cmn-node cmn-node--danger" id="rly-full" aria-labelledby="rly-full-label">
    <rect x="160" y="112" width="152" height="44" rx="10"/>
    <text id="rly-full-label" x="236" y="130">503 pool full</text>
    <text class="cmn-sub" x="236" y="146">no queueing</text>
  </g>

  <g class="cmn-node cmn-node--soft" id="rly-client" aria-labelledby="rly-client-label">
    <rect x="16" y="142" width="124" height="56" rx="10"/>
    <text id="rly-client-label" x="78" y="162">Client</text>
    <text class="cmn-sub" x="78" y="180">one frame at a time</text>
  </g>

  <!-- The three deadlines, as a time axis rather than a distance. -->
  <path id="rly-axis" class="cmn-link" d="M40 232 H744" marker-end="url(#rly-arrow)"/>
  <path class="cmn-link" d="M180 224 V240"/>
  <path class="cmn-link" d="M420 224 V240"/>
  <path class="cmn-link" d="M680 224 V240"/>

  <!-- Packets: the call out, the retry behind it, then the tokens home. -->
  <circle class="cmn-packet cmn-travel" r="5"
          style="offset-path: path('M140 72 H180'); --cmn-travel: 0.5s; --cmn-delay: 0.1s;"></circle>
  <circle class="cmn-packet cmn-travel" r="5"
          style="offset-path: path('M304 72 H344'); --cmn-travel: 0.5s; --cmn-delay: 0.6s;"></circle>
  <circle class="cmn-packet cmn-travel" r="4.5"
          style="offset-path: path('M242 44 V34 H406 V44'); --cmn-travel: 1s; --cmn-delay: 1.4s;"></circle>
  <circle class="cmn-packet cmn-packet--accent cmn-travel" r="5"
          style="offset-path: path('M440 100 V170 H140'); --cmn-travel: 1.1s; --cmn-delay: 1s;"></circle>
  <circle class="cmn-packet cmn-packet--accent cmn-travel" r="5"
          style="offset-path: path('M440 100 V170 H140'); --cmn-travel: 1.1s; --cmn-delay: 1.25s;"></circle>
  <circle class="cmn-packet cmn-packet--accent cmn-travel" r="5"
          style="offset-path: path('M440 100 V170 H140'); --cmn-travel: 1.1s; --cmn-delay: 1.5s;"></circle>
  <circle class="cmn-packet cmn-packet--accent cmn-travel" r="5"
          style="offset-path: path('M440 100 V170 H140'); --cmn-travel: 1.1s; --cmn-delay: 1.75s;"></circle>
  <circle class="cmn-packet cmn-travel" r="4.5"
          style="offset-path: path('M242 100 V112'); --cmn-travel: 0.4s; --cmn-delay: 2.4s;"></circle>

  <!-- Labels last, each on its own plate. -->
  <rect class="cmn-label-plate" x="238" y="6" width="176" height="16" rx="4"/>
  <text class="cmn-label" x="326" y="18">one retry, before byte 1</text>
  <rect class="cmn-label-plate" x="180" y="176" width="170" height="16" rx="4"/>
  <text class="cmn-label" x="265" y="188">tokens, as generated</text>
  <rect class="cmn-label-plate" x="44" y="212" width="44" height="16" rx="4"/>
  <text class="cmn-label" x="66" y="224">time</text>
</svg>
</div>
<figcaption>The call leaves inference-service through its own pool and reaches the engine as one stream. The
quiet arc above it is the single retry, allowed only before the first byte reaches the client. The dashed
path below carries the tokens home, four of them drawn out to show that each is relayed separately. The axis
at the bottom is time, not distance: 30 s for the first token, 30 s of silence between tokens, 600 s for a
whole non-streamed answer.</figcaption>
</figure>

<div class="cmn-legend">
  <span><i class="is-flow"></i> a request travelling (solid)</span>
  <span><i class="is-accent"></i> a response coming back (dashed)</span>
  <span><i class="is-async"></i> the one allowed retry (dotted)</span>
  <span><i></i> a refusal (neutral line, outlined node)</span>
</div>

1. **inference-service rebuilds the request.** Nothing the client sent is forwarded: `model`, `n = 1`,
   `stream_options` and, in most cases, `max_tokens` are set here, `priority` comes from the tier and `cache_salt` from the
   organization (both for a vLLM engine only), and only ten allowlisted fields are copied from the client's body; the reasoning settings and, for a vLLM model,
   `response_format` are written anew from it.
2. **It goes out through a pool of 64 connections.** The pool is inference-service's own, not the default
   one: a request that cannot get a connection within one second is a 503 rather than a 45-second queue.
3. **The first byte is the deadline that matters.** Thirty seconds are allowed for the first event from the
   engine.
4. **A connect error or an engine 5xx before that first byte is retried once.** The retry is behind a
   `started` flag: once a token has reached the client, there is no second attempt, because it would replay
   tokens the client already has.
5. **A first-token timeout is not retried.** It becomes a 503: a timeout means the engine is overloaded, and
   one more request is the last thing it needs.
6. **Each server-sent event is relayed as it arrives**, one at a time and in order, through `concatMap`, as
   an SSE frame with the same `data:` payload. Keep-alive comments are dropped. The tracker reads each
   chunk for timing and usage and does not keep its text.
7. **Between tokens there is a second thirty-second deadline.** A stream that has gone silent is treated as
   a failed one, so a hung engine ends the request instead of holding the connection open. The deadline runs only
   while the next event is asked for. A caller that stops reading stops the asking once the buffers on the way are
   full, and is then ended by its own deadline of the same length, as `cancelled`, or as `ok` where the engine's stream
   had been read to its end and all of it handed on to the connection. That deadline runs only on a write that cannot be
   taken: an answer that fits in the buffers ends `ok` and nothing is closed
   ([The end, however it ends](ending.md)).
8. **After the first byte, an error ends the stream instead of changing the status**: an OpenAI-shaped error
   event, then `[DONE]`. An engine that fails a generation after its 200 says so in an event of its own, an `error`
   object with no `choices`. After a part of the answer it ends the stream in the same way, whatever code it carries:
   the caller gets the `engine_error` event and not the engine's text, and nothing is billed.
9. **A non-streamed chat, rerank, transcription or picture answer gets one whole-answer deadline of 600 s**, because it has no intermediate events
   to prove the engine is still working.
10. **A non-streamed answer has to be an answer.** For chat, with status 200 and an empty body, a body that is not JSON, or a
    JSON object with no `choices` array, it is the engine's failure: 502 `engine_error`, the lease given back, and an
    `error` event that nobody is billed for. For a rerank it is anything without `results`, each with a whole `index` and a number `relevance_score`, or without
    `usage.prompt_tokens`. For a transcription it is anything without its `text` and the fields of the asked format. For a picture the failure is anything but exactly one `data[0].b64_json`
    that starts like the asked kind. The check is on the parse the tracker already makes, so the answer is not
    read twice. A streamed one has to say something too: a stream that ends with no event, or with `[DONE]`
    alone, is the same 502 `engine_error`. One whose first event is an `error` object with no `choices` is answered as an HTTP answer of its
    code would be (vLLM refuses a schema so): a 4xx is the engine's refusal, with its body, and anything else the same
    502. It is not retried and not billed.
11. **An engine's answer comes in a bounded number of lines and pieces.** A piece is a chunk of the body as the service
    receives it. One event of a stream, which is what stands between two blank lines, is at most 1 MiB, in at most 4,096
    lines and pieces together, and never more characters than the
    [codecs' limit](../services/inference-request-limits.md#the-size-limit). Every other answer read from an engine (a
    whole answer, an error body, the `/metrics` and `/v1/models` pages) comes in at most one piece for every 256 bytes
    of that limit. What is read for a [picture request](../services/inference.md#a-picture-request) or a [request to
    transcribe](../services/inference.md#a-request-to-transcribe), its answer or its error body, is held instead to the
    16 MiB of a second client, in bytes and in pieces, whatever the models are, and the answer to a [request for
    vectors](../services/inference.md#a-request-for-vectors) to 96 MiB, of which none is held. Past
    a bound the reading ends and the connection is closed. To the caller it is the engine's failure:
    502 `engine_error` before the first event, the `engine_error` event and `[DONE]` after it. A vector answer past its
    bound after its first byte gets neither: the caller's connection is closed before the body ends. An answer with
    status 200 is not asked for again. A `/metrics` page past the bound is not read, and its replica counts as having answered.

## Why it is like this

**A limit in bytes alone does not say what an answer holds in memory.** Every line of an event and every received
piece of a body that is not complete is an object of its own, however small. So what is read with a limit of L bytes is
held in at most L / 256 such objects, which no honest answer comes near. An event can be large:
a tool call's arguments may arrive as one event, and 1 MiB is about twice the longest answer of a 131,072-token
window as one JSON string (an estimate).

**The upstream request is built from scratch, headers and body alike.** A field the client sends is a client
decision: `priority` would let a caller buy a place in the engine's queue, `cache_salt` would let one tenant
read the timing of another tenant's prefix cache, and `chat_template_kwargs` or a vLLM extension would reach a
component the client is not supposed to configure. What does survive — `temperature`, `stop`, `seed`, `tools`
— is an allowlist, so a field added to the OpenAI schema tomorrow is dropped until someone adds it on purpose. One
value is chosen by the client and written by the service: the reasoning level of a model whose entry lists levels,
checked against that list and sent as `reasoning_effort` (or under the entry's `chat_template_kwargs` name); for any
other model a level is ignored and nothing of it is sent. A second value is one boolean, `enable_thinking`, from
`chat_template_kwargs.enable_thinking` or from `reasoning_effort` `none`: the service writes it itself, and only when
the model has the switch (otherwise `none` is a 400, not ignored); on a model that lists `none` as a level, `none` is that level and no boolean is written. Nothing else of `chat_template_kwargs` gets through. A third, for a vLLM model only, is `response_format`: rebuilt from
the members vLLM reads, the client's schema among them, and never copied.

**The pool is a decision about failure, not about performance.** Reactor Netty's default provider queues a
request for a connection for 45 seconds; on a saturated engine that turns a slow answer into a stalled
gateway. A pool of 64 with a one-second acquire timeout converts the same condition into a 503 the caller can
act on. The pool is kept for each engine address, and admission never lets a replica hold more requests than it
has connections, so no queue is built behind the gate. The gateway's route holds 96 calls, for all engines
together, and at most 64 of one organization.

**An idle connection expires at 4 s, under the engines' 5 s keep-alive; one to a rented machine at 90 s.**
Reusing a socket the peer has just closed produces a connect error on a request that had already been sent,
which is a retry for no reason. A rented machine is reached over `https` through the agent's TLS proxy, which
closes no idle connection, and a new connection to it costs a TCP and a TLS handshake over a long link, so it
is kept through a quiet minute. TLS shows no certificate again on an open connection, so each reuse asks for
the address's pin: a connection opened under another pin than the address has now, or under one that is gone,
is closed. The readers of an engine's `/metrics` and `/v1/models` have a pool of their own with a 4 s limit for
every address, and the service switches off Reactor Netty's client log lines: they print the connection's
addresses, and the service logs a failed read by its class name.

**Thirty seconds for the first token is generous on purpose.** On this hardware TTFT p95 was 253–351 ms with
three tiers running at once, so 30 s is not a latency target — it is the ceiling that catches a sleeping GPU
or a model that has to be loaded, and it sits under nginx's 60 s read timeout so the failure surfaces here
with an OpenAI-shaped error rather than as a proxy timeout.

**The retry is limited to before the first byte because there is no other safe point.** A retried stream
after the first token cannot be reconciled with what the client already rendered; the only honest options are
an error event or a silent gap, and an error event is the one the SDK can see. For the same reason a 4xx is
never retried: it is an answer, not a failure.

**`onRetryExhaustedThrow` rethrows the engine's own error.** Without it Reactor reports "retries exhausted",
which maps to a generic 500; with it, an engine that answered 500 twice maps to 502 `engine_error` and a
connect failure maps to 503, so the caller learns which of the two happened.

**The whole answer is capped at 600 s because it has no heartbeat.** A streamed answer proves it is alive by
sending events; a buffered one sends nothing until it is done, so the only available guard is a total
deadline — and 600 s sits under the gateway's 660 s so the error comes from the service that knows why.

## What would change it

- **Choosing between engine replicas by queue depth or by prefix** does not exist. A model has a list of replicas
  and a request takes a slot on the better of two random ones by KV budget
  ([which replicas may take work](../inference/replicas.md)). The upgrade is fewest-waiting, or the Gateway
  API Inference Extension on Kubernetes.
- **A model that legitimately pauses for longer than 30 s between tokens** would trip the idle deadline. The
  fix is a per-model limit, not a larger global one, and it exists: a model's entry may set its own `ttft-timeout`,
  `idle-timeout` and `response-timeout` (the last at most the global 600 s, which the gateway's 660 s route wait and
  the shutdown phase are sized from) and its own `prefill` allowance, each falling back to the global key. A model
  that sets none keeps the 30 s, 30 s and 600 s of this page.
- **Tracing is not wired**, so a request's path across the engine call is not visible outside the metrics.
- **Reading every frame costs one JSON parse per chunk.** The tracker parses each event to read its timing and
  usage, which is the price of per-request TTFT and ITL without keeping the text. It is the first thing to
  revisit if the relay ever shows up in a profile.

## Where to look

- [`Engine.java`](https://github.com/carmonaai/back/blob/main/api/inference-service/src/main/java/ai/carmona/inference/Engine.java)
  — the pool, the retry rule and the two streaming timeouts.
- [`EngineBody.java`](https://github.com/carmonaai/back/blob/main/api/inference-service/src/main/java/ai/carmona/inference/EngineBody.java)
  — the lines and pieces an engine's answer may come in.
- [`ChatHandler.java`](https://github.com/carmonaai/back/blob/main/api/inference-service/src/main/java/ai/carmona/inference/ChatHandler.java)
  — the SSE response, what happens to an error before and after the first byte, and the end of a caller that takes
  nothing.
- [`Tracker.java`](https://github.com/carmonaai/back/blob/main/api/inference-service/src/main/java/ai/carmona/inference/Tracker.java)
  — one chunk at a time: first token, gaps, usage, and no text kept.
- [`ChatRequest.java`](https://github.com/carmonaai/back/blob/main/api/inference-service/src/main/java/ai/carmona/inference/ChatRequest.java)
  — the allowlist, `priority` and `cache_salt`.
- [`ApiError.java`](https://github.com/carmonaai/back/blob/main/api/inference-service/src/main/java/ai/carmona/inference/ApiError.java)
  — how an engine failure becomes a status and a code.

**Next:** [5 · The end, however it ends](ending.md) — the last frame has been written, and now the platform
has to decide what the request cost.
