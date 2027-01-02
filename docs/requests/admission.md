# 3 · Admission

Step 3 of [the path of a request](index.md). [Who is calling](identity.md) left the request authenticated,
with `id-organization`, `id-api-key` and `tier` on its headers. Here it has to earn a share of the engine
before it is allowed near it.

## What it is

Two refusals come before the rest. A chat for a model that is being changed is answered 503 `model_switching`
([Inference](../services/inference.md#what-the-service-refuses)). Then a call that arrives with `credit: none`, the organization's prepaid balance being
used up, is answered 402 `insufficient_balance` when the model is a public one, and nothing is charged, held or waited
for; a model the organization registered for itself (`org-`) goes on, for it is never charged per token.

Admission is then a check of the replicas and two gates in a fixed order. First it asks which engine replicas may
take new work (the [replica gates](../inference/replicas.md)); with none, the answer is a
503 at once. Then come three per-minute buckets in Valkey, and then two in-flight caps held as slot leases in Valkey ([why](../decisions/0001-slot-leases-in-shared-store.md)),
which every inference-service replica counts. Failing the buckets is an immediate 429; failing a cap is a 429 too,
unless the tier pays — those may wait 1.5 seconds for a slot first. An organization's own deployment, a model with an
`org-` id that only its owner can call, that names no limits for the caller's tier has neither the buckets nor the
organization cap. The machine still bounds it, and so does the gateway, ahead of admission
([own deployments](#an-own-deployment-has-no-tier-limits)).

<figure class="cmn-figure">
<div class="cmn-flow" markdown="0">
<svg viewBox="0 0 760 280" role="img" aria-labelledby="adm-title" aria-describedby="adm-desc"
     xmlns="http://www.w3.org/2000/svg">
  <title id="adm-title">The admission decision, from the rate buckets to a permit or a 429</title>
  <desc id="adm-desc">An admitted request is first charged against three per-minute buckets in one Lua
  script; an empty bucket refuses it at once with a 429. Requests that pass are then checked against the
  tier's share of the model's slots and the organization's own in-flight cap. A paying tier that meets a cap
  waits up to 1.5 seconds, polling, while a lower virtual token counter goes first; trial, flex and batch
  lines are refused immediately. Passing both gates yields a permit that is held until the request ends.</desc>

  <defs>
    <marker id="adm-arrow" viewBox="0 0 10 10" refX="9" refY="5"
            markerWidth="6" markerHeight="6" orient="auto-start-reverse">
      <path class="cmn-arrow" d="M0 0 L10 5 L0 10 z"/>
    </marker>
  </defs>

  <!-- Reading order: down the decision, then the two refusals, then the wait loop. -->
  <g id="adm-hops">
    <path id="adm-hop1" class="cmn-link cmn-link--flow cmn-dash" d="M142 92 H178" marker-end="url(#adm-arrow)"/>
    <path id="adm-hop2" class="cmn-link cmn-link--flow cmn-dash" d="M304 92 H340" marker-end="url(#adm-arrow)"/>
    <path id="adm-hop3" class="cmn-link cmn-link--flow cmn-dash" d="M466 92 H502" marker-end="url(#adm-arrow)"/>
    <path id="adm-hop4" class="cmn-link cmn-link--flow cmn-dash" d="M628 92 H664" marker-end="url(#adm-arrow)"/>
    <path id="adm-bucket" class="cmn-link" d="M79 120 V186" marker-end="url(#adm-arrow)"/>
    <path id="adm-cap" class="cmn-link" d="M403 120 V186" marker-end="url(#adm-arrow)"/>
    <path id="adm-wait" class="cmn-link cmn-link--flow cmn-dash" d="M596 120 V186" marker-end="url(#adm-arrow)"/>
    <path id="adm-poll" class="cmn-link cmn-link--quiet" d="M622 186 V120" marker-end="url(#adm-arrow)"/>
    <path id="adm-timeout" class="cmn-link" d="M565 120 V158 H440 V186" marker-end="url(#adm-arrow)"/>
  </g>

  <g class="cmn-node cmn-node--entry cmn-node--flow" id="adm-buckets" aria-labelledby="adm-buckets-label">
    <rect x="16" y="64" width="126" height="56" rx="10"/>
    <text id="adm-buckets-label" x="79" y="84">Lua buckets</text>
    <text class="cmn-sub" x="79" y="102">three, one script</text>
  </g>

  <g class="cmn-node cmn-node--flow" id="adm-share" aria-labelledby="adm-share-label">
    <rect x="178" y="64" width="126" height="56" rx="10"/>
    <text id="adm-share-label" x="241" y="84">Tier share</text>
    <text class="cmn-sub" x="241" y="102">of the model's slots</text>
  </g>

  <g class="cmn-node cmn-node--flow" id="adm-org" aria-labelledby="adm-org-label">
    <rect x="340" y="64" width="126" height="56" rx="10"/>
    <text id="adm-org-label" x="403" y="84">Organization cap</text>
    <text class="cmn-sub" x="403" y="102">maxInFlight</text>
  </g>

  <g class="cmn-node cmn-node--flow" id="adm-waitnode" aria-labelledby="adm-waitnode-label">
    <rect x="502" y="64" width="126" height="56" rx="10"/>
    <text id="adm-waitnode-label" x="565" y="84">Bounded wait</text>
    <text class="cmn-sub" x="565" y="102">1.5 s, paying tiers</text>
  </g>

  <g class="cmn-node cmn-node--accent" id="adm-permit" aria-labelledby="adm-permit-label">
    <rect x="664" y="64" width="80" height="56" rx="10"/>
    <text id="adm-permit-label" x="704" y="84">Permit</text>
    <text class="cmn-sub" x="704" y="102">held to the end</text>
  </g>

  <g class="cmn-node cmn-node--danger" id="adm-429buckets" aria-labelledby="adm-429buckets-label">
    <rect x="24" y="186" width="160" height="56" rx="10"/>
    <text id="adm-429buckets-label" x="104" y="206">429 buckets</text>
    <text class="cmn-sub" x="104" y="224">rate_limit_exceeded</text>
  </g>

  <g class="cmn-node cmn-node--danger" id="adm-429caps" aria-labelledby="adm-429caps-label">
    <rect x="300" y="186" width="180" height="56" rx="10"/>
    <text id="adm-429caps-label" x="390" y="206">429 caps</text>
    <text class="cmn-sub" x="390" y="224">model_busy · too many in flight</text>
  </g>

  <g class="cmn-node cmn-node--soft" id="adm-vtc" aria-labelledby="adm-vtc-label">
    <rect x="520" y="186" width="180" height="56" rx="10"/>
    <text id="adm-vtc-label" x="610" y="206">Lowest counter first</text>
    <text class="cmn-sub" x="610" y="224">waiters give way</text>
  </g>

  <!-- Packets, staggered so the decision reads in order. -->
  <circle class="cmn-packet cmn-travel" r="5"
          style="offset-path: path('M142 92 H178'); --cmn-travel: 0.5s; --cmn-delay: 0.1s;"></circle>
  <circle class="cmn-packet cmn-travel" r="5"
          style="offset-path: path('M304 92 H340'); --cmn-travel: 0.5s; --cmn-delay: 0.6s;"></circle>
  <circle class="cmn-packet cmn-travel" r="5"
          style="offset-path: path('M466 92 H502'); --cmn-travel: 0.5s; --cmn-delay: 1.1s;"></circle>
  <circle class="cmn-packet cmn-travel" r="5"
          style="offset-path: path('M628 92 H664'); --cmn-travel: 0.5s; --cmn-delay: 1.6s;"></circle>
  <circle class="cmn-packet cmn-travel" r="4.5"
          style="offset-path: path('M79 120 V186'); --cmn-travel: 0.6s; --cmn-delay: 0.9s;"></circle>
  <circle class="cmn-packet cmn-travel" r="4.5"
          style="offset-path: path('M403 120 V186'); --cmn-travel: 0.6s; --cmn-delay: 1.4s;"></circle>
  <circle class="cmn-packet cmn-travel" r="5"
          style="offset-path: path('M596 120 V186'); --cmn-travel: 0.6s; --cmn-delay: 1.9s;"></circle>
  <circle class="cmn-packet cmn-travel" r="4.5"
          style="offset-path: path('M622 186 V120'); --cmn-travel: 0.6s; --cmn-delay: 2.5s;"></circle>
  <circle class="cmn-packet cmn-travel" r="4.5"
          style="offset-path: path('M565 120 V158 H440 V186'); --cmn-travel: 0.7s; --cmn-delay: 2.1s;"></circle>

  <!-- Labels last, each on its own plate. -->
  <rect class="cmn-label-plate" x="122" y="44" width="76" height="16" rx="4"/>
  <text class="cmn-label" x="160" y="56">x-ratelimit-*</text>
  <rect class="cmn-label-plate" x="90" y="146" width="110" height="16" rx="4"/>
  <text class="cmn-label" x="145" y="158">bucket empty</text>
  <rect class="cmn-label-plate" x="272" y="146" width="120" height="16" rx="4"/>
  <text class="cmn-label" x="332" y="158">waited, no slot</text>
</svg>
</div>
<figcaption>A request walks the decision left to right and top to bottom: buckets first, then the two caps,
then either a permit or a wait. The refusal at the buckets is immediate; the refusal at the caps is either
immediate (trial, flex, batch) or arrives after the 1.5-second wait (standard, enterprise).</figcaption>
</figure>

<div class="cmn-legend">
  <span><i class="is-flow"></i> a request travelling (solid)</span>
  <span><i class="is-async"></i> the wait's next look (dotted)</span>
  <span><i></i> a refusal (neutral line, outlined node)</span>
</div>

1. **One Lua script charges three buckets** for the pair (organization, model): requests per minute, input
   tokens per minute, and output tokens per minute. One script, one round trip, one hash slot (the keys are
   `rl:{<organization id>:<model id>}:requests`, `:input` and `:output`) — so the three
   cannot disagree about the same arrival.
2. **Input is charged on an estimate**: the request body's UTF-8 length ÷ 4 (for a request with [pictures](../api/reference.md#pictures), the length without their base64 ÷ 4,
   plus a count by their pixels; for a [request for vectors](../api/reference.md#post-v1embeddings), the UTF-8 length of its texts alone ÷ 4; for a [request to rerank](../api/reference.md#post-v1rerank), of its documents and of the query once for each, ÷ 4). Counting real tokens would mean
   a GPU round trip to `/tokenize`, and that endpoint is not covered by the engine's API key. A [picture request](../api/reference.md#post-v1imagesgenerations) and a [transcription](../api/reference.md#post-v1audiotranscriptions) are charged one request and no tokens.
3. **Output is charged at the full `max_tokens`** the request is allowed to generate (the number the service sends; when it sends none, the number named or the model's default cap, on an organization's own deployment no more than the window less the input estimate, and at least 1), and the unused part is
   given back when the request ends. OpenAI counts `max_tokens` toward its limits for the same reason: the
   budget has to be reserved before it is spent.
4. **A bucket below 1 refuses the request at once** with 429 `rate_limit_exceeded` and the exact wait for the
   bucket that ran dry, in `retry-after-ms`.
5. **The model's share for this tier is checked next**, against the slot leases the model's requests hold in
   Valkey. The check runs in the same Lua script (`lease-take.lua`) that takes the slot, so every inference-service
   replica counts the same slots. Trial, flex and the batch lines get half of the slots, `C/2`; standard gets 85
   percent of them, `0.85·C`; enterprise gets `C+q`. `C` and `q` are the slots and the queue places of the
   model's engine replicas added up, and a share is at least 1 (`tierCap`). On a model with `C = 4` and `q = 2`
   that is 2, 3 and 6. Next comes the organization's own `max-in-flight` (2, 4 and 16 in the shipped tiers), which
   caps what one customer can take of it. The leases are sorted sets, `lease:{<model id>}:<replica number>`
   for each replica and `lease:{<model id>}:org:<organization id>` for each organization. Last, the script picks the replica: the better of two random ones with a
   free slot and room in its KV token budget ([Which replicas may take work](../inference/replicas.md)). What the request weighs in that budget is
   its input estimate plus `max_tokens` counted at 8,192 at most, and never more than the model's context window: input and answer together
   never take more of one sequence. A larger `max_tokens` is a permission, not a forecast: the engine shares its memory by real use and pauses
   a request when it runs short.
   The per-minute limits of the three buckets and that `max-in-flight` belong to the tier: the global `tiers`
   unless the model's own entry has a `tiers.<tier>` of its own, which replaces the four limits for that model
   alone. Admitting and settling look the limits up the same way, so a request is refunded against the limits
   that admitted it. The shares `C/2`, `0.85·C` and `C+q` stay global fractions of the model's own `C` and `q`.
6. **A paying tier that meets a cap waits**, polling every 100 ms for up to `admission-wait`, 1500 ms by
   default. Trial, flex and batch lines are refused at once: they are the traffic meant to be shed first.
7. **While several organizations wait for one model, the lowest counter goes first.** Each organization has a
   virtual token counter — tokens served plus the weights (step 5) of its requests in flight — and a waiter whose
   counter is higher gives way for a poll.
8. **Passing both gates returns a permit** that carries the reservation, held until the request ends and
   released there, however it ends.

## An own deployment has no tier limits

A model whose id starts with `org-` is an organization's own deployment: the organization pays for the whole machine, and
only it can call the model. When the model's registration has no `tiers.<tier>` for the caller's tier, admission treats the
call differently from steps 1 to 6:

- **No buckets.** The script of step 1 does not run and no `x-ratelimit-*` header is set (a number made up for the client
  would be a lie), nothing is written under `rl:`, and settlement charges no bucket either. A prompt larger than the tier's
  whole per-minute input is bounded by the model's context window alone.
- **No organization in-flight cap in admission** (`max-in-flight`). The only organization that can call the model is its owner.
- **The whole fleet for live calls**, whichever tier the key has: `C+q`, what enterprise gets (`tierCap`), so
  `carmona_inference_capacity` reads that for every tier of the model.
- **Batch and flex keep half of the slots**, `C/2`, as on every model. That is no limit of the tier: it keeps the
  customer's own batch from starving the customer's own chat.

A registration that does name limits for a tier keeps them for that tier, buckets and `max-in-flight` included; its other
tiers have none. What protects the machine does not change: the replica gates and their 503, the wait for a slot and its
bounds, the KV token budget, the context and output ceilings, the timeouts. No credit is asked for a call to an own model,
whatever its limits: it is never charged per token. The gateway's flood brake per
key (a burst of 6,000 and 100 a second, [API](../api/index.md)) stays too: it is a backstop for the machine, not a quota. So do the
organization's 64 calls at once on the inference route, per gateway replica, whatever the key or the model: the gateway
refuses the next with 429 `gateway_busy`, before admission ([the route table](../services/gateway.md#the-route-table)).
Every other model keeps every limit of its tier.

## What admission answers

Every refusal is an OpenAI-shaped body. A 429 carries `retry-after` in whole seconds, rounded up and at least 1, and
`retry-after-ms` in milliseconds. The `x-ratelimit-*` headers are set before the buckets answer and stay on a refusal.

| Refused because | Status | `code` | Wait told |
|---|---|---|---|
| the model of the deployment is being changed, looked at before every other line of this table | 503 | `model_switching` | half of the seconds left until the new model is ready (the old one, where a change goes back), 5 to 60, in `Retry-After` |
| a bucket is below 1 (requests, input tokens or output tokens) | 429 | `rate_limit_exceeded` | the exact time that bucket needs to refill, in `retry-after-ms` |
| the organization holds its `max-in-flight` | 429 | `rate_limit_exceeded` | 1,000 ms |
| the tier's share of the model's slots is taken, no replica has a free place, or none has room in its KV token budget for the request | 429 | `model_busy` | 1,000 ms |
| a flex request finds no spare capacity | 429 | `resource_unavailable` | 1,000 ms |
| no replica of the model may take new work (health gate, drain) | 503 | `engine_unavailable` | the soonest replica's wait, at least 1,000 ms, in `retry-after-ms`; `Retry-After` reads 5 |
| the model is a public one and the organization has no credit (a call with `credit: none`, or a batch line) | 402 | `insufficient_balance` | none |
| a batch line's credit check could not be made | 503 | `credit_check_unavailable` | `Retry-After: 5` |

Only a 429 is waited for, and only by the paying tiers (step 6). A 503 would be the same a poll later, so it is
answered at once. The 503 headers are worth reading with care: inference-service's error handler sets `Retry-After: 5`
on every 503 but `model_switching`, so for `engine_unavailable` the header does not carry the gate's own wait, and `retry-after-ms` does
(`ApiErrorHandler`). The codes of the other refusals, the ones before admission, are in
[Inference](../services/inference.md#what-the-service-refuses).

## Why it is like this

**Two gates, in this order, because they answer different questions.** The buckets answer "is this caller
sending more than its plan allows?" and the caps answer "is there room on this GPU right now?". Both live in
Valkey, so every replica of inference-service decides from the same numbers. A cap is a lease, not a counter in one
JVM: a request's claim on one slot of one engine replica is a Valkey entry with an expiry that its holder renews
while the request runs, so a holder that dies frees its slot within one `lease-ttl` (30 s as shipped). The price is
a Lua round trip for each try at a slot. With Valkey down each replica admits against its share of the slots
(`slots / expected-replicas`, counted from the leases it holds itself), and the engine's own limits are the
backstop.

**Priority alone does not protect anyone.** vLLM's `--scheduling-policy priority` orders its waiting queue; it
never evicts a request that is already running. With a full engine, trial traffic enqueued first keeps the GPU
until it drains, whatever the priority of the enterprise request behind it. Reserved shares are what leave room.

**The caps are per tier *and* per organization** because the failure has two directions: the tier share stops
one tier from eating another's capacity, and the organization cap stops one customer from eating its tier's.
Without the second, the first is a promise the loudest tenant can break.

**Paying tiers wait; the cheap ones do not.** A slot frees on the order of one engine step, so the 1.5 seconds holds many polls of 100 ms and is far under the
30 s first-token timeout.
Retrying a 429 costs a round trip and a new admission; waiting 200 ms costs neither. Trial, flex and batch are
refused at once because they exist to use capacity nobody else wants.

**The wait polls instead of waking on release.** A permit-released sink would admit a waiter the instant a slot
frees, and the code says plainly that it is worth writing only if the poll interval ever shows up in the
queue-wait p95. Until then, one 100 ms timer is less machinery than a signalling path.

**The virtual token counter orders waiters, and limits nobody.** A plain in-flight count lets one organization
with several requests hold every slot of its tier while another waits. The counter is what makes a waiter give
way; a new request still passes through the same `acquire()`, so the counter cannot let anyone past their cap.

**The output budget is reserved, not measured, so a request can overshoot.** A request is admitted while each
bucket holds at least 1, so the last request through can push the output bucket to `-max_tokens`. Refusing
anything that would not fit instead makes a customer's *first* request of the minute fail whenever its
`max_tokens` exceeds the whole per-minute budget.

**The input estimate overshoots further.** The same rule lets the input bucket take the whole estimate of one request,
whatever its size: a request is not refused for being larger than a tier's whole per-minute input limit. In a run
against the simulator a body of 5 MiB, 1,310,720 estimated tokens, was admitted for a trial organization, whose bucket holds
20,000, and its `x-ratelimit-remaining-tokens` read 0: the header is clamped there (`Math.max(0, input)` in `Admission`),
while `buckets.lua` lets the level go negative. When the request ends, settlement replaces the estimate with the engine's
own prompt count (the simulator counted 6 tokens for that body), so what stays owed is the real prompt's, about 52 minutes
of a 20,000-a-minute bucket for a prompt of 1,048,576 tokens. A request that ends in an error is settled on the usage it
has. What a second request of that organization got was not tried; by the script it is refused with a 429 while the bucket
is below 1. A model that serves such windows gets `tiers` of its own, sized from the bench
([Adding a model](../services/inference-add-a-model.md)).

**Valkey down skips the buckets and keeps a share of the caps.** A GPU that stops serving is worse than a rate
limit that is briefly not enforced, and the skipped charge is not lost: settlement writes the real counts either
way. The caps fall back to each replica's own share of the slots, so for a while the fleet can admit more than the
caps allow, and the engine's own limits bound it.

**Batch and flex use spare capacity only.** A batch line skips the buckets and the organization cap and takes
the model at half of `C`; a flex request keeps its own buckets and cap (an own deployment with no limits for the tier has none) but takes the same half. Both run at
priority 30, behind every interactive tier, and both are recorded in mode `batch`, which has its own price rows.
A batch line never passed the gateway's credit check, so admission reads the flag for it: if the organization has a
`no_credit:{organization}` key in Valkey and the model is a public one, it is answered 402 `insufficient_balance`, and
if Valkey cannot say, 503 `credit_check_unavailable`, for an own model too.

## What would change it

- **The order of waiters is per replica.** The in-flight caps are leases in Valkey, so a second replica of
  inference-service shares them. The virtual token counters that order the waiters are in each JVM's memory, so two
  replicas order their own waiters and not the fleet's.
- **The admission wait is a poll every 100 ms.** If that interval shows up in the queue-wait p95, the upgrade
  is a sink that admits a waiter when a permit is released.
- **The virtual counters are swept by a scan** on every admission and settlement, and an organization that
  comes back after ten idle minutes starts from zero. A timer-driven sweep or an LRU is the fix if a model
  ever gathers thousands of organizations.
- **The input estimate, bytes ÷ 4 for text, is wrong in both directions.** JSON punctuation inflates the body; a body
  of one-letter words deflates it. The correction only lands at settlement.
- **`x-ratelimit-*` reports requests and input tokens, and has no output-token header**, even though the
  output bucket is the one most likely to refuse a request that asks for a large `max_tokens`.

## Where to look

- [`Admission.java`](https://github.com/carmonaai/back/blob/main/api/inference-service/src/main/java/ai/carmona/inference/Admission.java)
  — both gates, the wait, the counter and the settlement.
- [`buckets.lua`](https://github.com/carmonaai/back/blob/main/api/inference-service/src/main/resources/buckets.lua)
  — the three buckets, their linear refill and the exact wait they return.
- [`ChatRequest.java`](https://github.com/carmonaai/back/blob/main/api/inference-service/src/main/java/ai/carmona/inference/ChatRequest.java)
  — the input estimate, `max_tokens` and the lane.
- [`application.yaml`](https://github.com/carmonaai/back/blob/main/api/inference-service/src/main/resources/application.yaml)
  — `admission-wait`, `max-connections`, the three tiers and each model's `slots` and `queue`.
- [`Metrics.java`](https://github.com/carmonaai/back/blob/main/api/inference-service/src/main/java/ai/carmona/inference/Metrics.java)
  — the queue-wait timer and the in-flight and capacity gauges.

**Next:** [4 · The relay](relay.md) — the permit is held, the slot is taken, and the request goes to the
engine for an answer.
