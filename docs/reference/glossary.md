# Glossary

**The vocabulary, in the sense this project uses it — including the words that mean something narrower here
than they do outside.**

## What it is

Every term a reader will meet on these pages that is either project-specific or used in a narrower sense than
elsewhere. Each entry says what it means *here* in one or two sentences and names the page that uses it. The
first table is alphabetical, because a glossary is looked up rather than read. The groups after it hold the words of customers, serving capacity, money and requests, in the wording of the project's own vocabulary file.

<figure class="cmn-figure">
<div class="cmn-flow" markdown="0">
<svg viewBox="0 0 760 280" role="img" aria-labelledby="gl-title" aria-describedby="gl-desc"
     xmlns="http://www.w3.org/2000/svg">
  <title id="gl-title">Where the words live on one request's path</title>
  <desc id="gl-desc">Four stages of one request, left to right: admission, the relay, the ending and the
  money. Each stage carries the terms used at that point — C and q, tier share and the virtual token counter
  at admission; TTFT, TPOT, continuous batching and cache salt during the relay; the usage event, settlement
  and goodput at the ending; the sealed window, micro-BRL, the ledger and the no-credit flag in the money
  stage.</desc>

  <defs>
    <marker id="gl-arrow-flow" viewBox="0 0 10 10" refX="9" refY="5"
            markerWidth="6" markerHeight="6" orient="auto-start-reverse">
      <path class="cmn-arrow" d="M0 0 L10 5 L0 10 z"/>
    </marker>
  </defs>

  <!-- Hops in reading order: admission, relay, ending, money. -->
  <g id="gl-hops">
    <path id="gl-hop1" class="cmn-link cmn-link--flow cmn-dash" d="M180 140 H212"
          marker-end="url(#gl-arrow-flow)"/>
    <path id="gl-hop2" class="cmn-link cmn-link--flow cmn-dash" d="M364 140 H396"
          marker-end="url(#gl-arrow-flow)"/>
    <path id="gl-hop3" class="cmn-link cmn-link--flow cmn-dash" d="M548 140 H580"
          marker-end="url(#gl-arrow-flow)"/>
  </g>

  <g class="cmn-node cmn-node--entry cmn-node--flow" id="gl-admission" aria-labelledby="gl-admission-label">
    <rect x="28" y="104" width="152" height="72" rx="10"/>
    <text id="gl-admission-label" x="104" y="126">Admission</text>
    <text class="cmn-sub" x="104" y="144">C and q · tier share</text>
    <text class="cmn-sub" x="104" y="160">VTC · admission-wait</text>
  </g>
  <g class="cmn-node cmn-node--flow" id="gl-relay" aria-labelledby="gl-relay-label">
    <rect x="212" y="104" width="152" height="72" rx="10"/>
    <text id="gl-relay-label" x="288" y="126">The relay</text>
    <text class="cmn-sub" x="288" y="144">TTFT · TPOT</text>
    <text class="cmn-sub" x="288" y="160">batching · cache_salt</text>
  </g>
  <g class="cmn-node cmn-node--flow" id="gl-ending" aria-labelledby="gl-ending-label">
    <rect x="396" y="104" width="152" height="72" rx="10"/>
    <text id="gl-ending-label" x="472" y="126">The ending</text>
    <text class="cmn-sub" x="472" y="144">usage event · settled</text>
    <text class="cmn-sub" x="472" y="160">goodput · status</text>
  </g>
  <g class="cmn-node cmn-node--money" id="gl-money" aria-labelledby="gl-money-label">
    <rect x="580" y="104" width="152" height="72" rx="10"/>
    <text id="gl-money-label" x="656" y="126">The money</text>
    <text class="cmn-sub" x="656" y="144">window · micro-BRL</text>
    <text class="cmn-sub" x="656" y="160">ledger · no_credit</text>
  </g>

  <!-- One packet per hop, in the order the request meets them. -->
  <circle class="cmn-packet cmn-travel" r="5"
          style="offset-path: path('M180 140 H212'); --cmn-travel: 0.8s; --cmn-delay: 0s;"></circle>
  <circle class="cmn-packet cmn-travel" r="5"
          style="offset-path: path('M364 140 H396'); --cmn-travel: 0.8s; --cmn-delay: 0.35s;"></circle>
  <circle class="cmn-packet cmn-packet--money cmn-travel" r="5"
          style="offset-path: path('M548 140 H580'); --cmn-travel: 0.8s; --cmn-delay: 0.7s;"></circle>
</svg>
</div>
<figcaption>One request, one stage at a time, with the project's own words placed where they are used.
The first node is where a request is admitted, the last is where it becomes money — and the money hop is a
different colour because it happens later, from a sealed window, not from the request itself.</figcaption>
</figure>

<div class="cmn-legend">
  <span><i class="is-flow"></i> the request moving through a stage (solid)</span>
  <span><i class="is-money"></i> the request becoming money, later (dashed, gold)</span>
</div>

1. At **admission**, a request meets `C` and `q`, its tier's share of the model's slots, and the virtual token
   counter that orders waiters.
2. During **the relay**, TTFT and TPOT are what the customer feels, and continuous batching plus `cache_salt`
   are what the engine does about it.
3. At **the ending**, the request's buckets are settled with the real token counts and a usage event goes out
   carrying ids and counts, never the prompt or the answer.
4. In **the money** stage, a sealed window is priced in micro-BRL into the ledger, and a balance that reaches
   zero sets the `no_credit` flag.

Terms that describe a practice rather than a stage — *ponytail*, *ceiling*, *trigger*, *defect*, *deliberate
deferral*, *unbuilt scope* — are defined below and used on [Decisions](decisions.md),
[Abandoned ideas](abandoned.md) and [Known gaps](gaps.md).

## The vocabulary

The terms of the machinery and of the practice, alphabetical. The words that are in the project's vocabulary file as well (Tier, Engine, Prompt cache, Cache hit ratio, Prompt layout contract, Usage event and TTFT) are in the groups below, with their pages named in the definition.

| Term | What it means here | Where it is used |
|---|---|---|
| Access log | One JSON line per request in the gateway's own file, refusals included: request id, method, path without the query, status, duration, client IP and ids. Daily files are kept 184 days, for Marco Civil art. 15 | [Gateway](../services/gateway.md) |
| Admission | The step before the engine where a request is charged against the rate buckets and takes a share of the model's slots. It decides 429 or go, and it is the only place fairness is enforced | [Admission](../requests/admission.md) |
| `admission-wait` | The 1.5 s a paying tier may wait for a slot when its tier is full. Trial, flex and batch lines are refused at once instead, because they are the traffic to shed first | [Capacity and fairness](../inference/capacity.md) |
| `batch-line` | The internal header batch-service sends when it runs a batch line through inference-service. It means priority 30, no rate buckets, credit checked per line, and batch prices; the gateway strips it from clients | [Batch API design](../operations/batch-api.md) |
| Bench | `docker/bench.sh` (three tiers at once through the gateway) and `docker/batch-bench.sh` (10,000 lines beside interactive traffic). Goodput is their pass mark, and a number they print is a measurement, not a price | [Observability](../operations/observability.md) |
| C and q | C is the number of concurrent requests the engine serves while still meeting the latency targets — 4 on the RTX 3050. q is how many more may wait in its queue — 2, because a longer queue pushes TTFT p95 past two seconds | [Capacity and fairness](../inference/capacity.md) |
| `cache_salt` | The per-organization salt inference-service puts on vLLM's prefix cache, so one tenant cannot detect another tenant's cached prompts by timing it | [Inference](../services/inference.md) |
| Cached tokens | The part of a request's prompt the engine served from its prefix cache, reported as `usage.prompt_tokens_details.cached_tokens` on the final usage chunk. Part of the input count, not an addition to it, and priced apart | [Prompt caching](../inference/prompt-caching.md) |
| Canary check | A `CANARY-<uuid>` string sent through every kind of request in the smoke test; every log, the access log and a database dump are then grepped for it. It is how "no personal data in logs" is held to | [Security and privacy](../architecture/security.md) |
| Ceiling | The limit a deliberate shortcut accepts, written next to the shortcut in a `ponytail:` comment together with the upgrade path | [Abandoned ideas](abandoned.md) |
| `cmn_test_` | The API-key prefix used outside production. Production uses `cmn_live_` and refuses `cmn_test_` before any lookup, so a test key cannot become a production key by accident | [Auth](../services/auth.md) |
| Continuous batching | The engine re-forms its batch at every generated token, so a request joins and leaves mid-flight. Iteration-level scheduling is the same thing under its paper name | [Batching](../inference/batching.md) |
| `custom_id` | The caller's own identifier for a batch line, unique within the file. The output and error files key on it, which is how a customer matches an answer to a request | [Batch API design](../operations/batch-api.md) |
| Defect | A bug, as distinct from a deliberate deferral or unbuilt scope. Sorting gaps into these three kinds is what stops "future work" from flattening them | [Known gaps](gaps.md) |
| Deliberate deferral | A shortcut taken on purpose, with a trigger that would revisit it. It is a decision, and calling it a bug would hide the honest rows | [Known gaps](gaps.md) |
| DPA | The data-processing agreement that makes the customer the controller of prompts and outputs and Carmona the operator. Sub-operators are named in it, and changes get 30 days' notice | [Security and privacy](../architecture/security.md) |
| Erasure | Deleting an account or closing an organization, which must also remove memberships, sessions and batch data. The sole owner of an active organization gets 409 instead, until the organization is closed | [Tenancy](../data/tenancy.md) |
| Exit check | The one runnable check that ends a phase — a bench, a smoke script, or SIGKILLing a service mid-call. Nothing starts before the previous phase's exit holds | [CI and shipping](../operations/ci.md) |
| Flex | `service_tier: "flex"`: a live request served in the batch lane, at batch prices, on spare capacity only. With no spare capacity it is refused at once with 429 `resource_unavailable` and is not billed | [Inference](../services/inference.md) |
| `FOR UPDATE SKIP LOCKED` | How a batch worker claims a line and holds it for the whole call. The row lock is the lease, so a crash simply makes the line claimable again | [Batch API design](../operations/batch-api.md) |
| Goodput | The share of requests that met every latency target. It is the pass mark for each bench, and it is why a 98% goodput at 4 concurrent requests counts for more than a fast average | [Capacity and fairness](../inference/capacity.md) |
| Grant | The internal, idempotent credit top-up (`POST /billing/grants`). With no payment provider, it is the only way credit enters a balance | [Billing](../services/billing.md) |
| `IdempotentRetryer` | The retry policy for calls that may safely be repeated. Usage events and grants are idempotent, so a retry cannot double-count | [Libraries](../services/libraries.md) |
| KV cache | The engine's per-request memory. It, not compute, is what limits concurrency here: with bf16 a 4096-token request did not fit on the prototype's card, so the cache is quantised to FP8 | [Capacity and fairness](../inference/capacity.md) |
| Ledger | The append-only table of money movements, one entry per (organization, model, mode) per window, with the balance updated in the same transaction. Database triggers refuse UPDATE, DELETE and TRUNCATE | [Money](../data/money.md) |
| Library versus service | A library holds a module's Feign controller interface and its `In`/`Out` records — the contract other services call. A service is the Spring Boot application that implements it and owns a Postgres schema | [Libraries](../services/libraries.md) |
| micro-BRL | The money unit: 1 BRL = 1,000,000, stored as a `bigint`. A window's cost is rounded half up exactly once, so a balance and the sum of its ledger can be compared to the last unit | [Money](../data/money.md) |
| `no_credit` flag | The Valkey key billing sets when `balance + credit_limit ≤ 0`. While it exists, the gateway answers 402 before the request reaches inference-service | [Billing](../services/billing.md) |
| Operator | Carmona's LGPD role for the customer's prompts and outputs: process on instruction only, no training, zero retention for synchronous requests | [Security and privacy](../architecture/security.md) |
| Partition job | The job that keeps daily usage partitions for 90 days, created ahead under an advisory lock rather than by an extension | [Schemas](../data/schemas.md) |
| Pix | The Brazilian instant-payment rail the product will take money on, once a payment provider is chosen. Until then, credit is granted by staff | [Decisions](decisions.md) |
| Ponytail | The house coding style: the least code that works, with each deliberate shortcut marked by a `ponytail:` comment naming its ceiling and upgrade path, and one runnable check behind non-trivial logic | [Decisions](decisions.md) |
| Priority | The number inference-service sends the engine per tier: enterprise 0, standard 10, trial 20, batch 30. Any priority a client sends is overwritten, never passed through | [Admission](../requests/admission.md) |
| PSP | Payment service provider — the open decision that stands between the platform and its first paying customer | [Decisions](decisions.md) |
| Rate bucket | A Valkey token bucket per organization and model, covering requests, input tokens and output tokens per minute, refilled and debited atomically by one Lua script. Refusals carry `retry-after` and `retry-after-ms` | [Admission](../requests/admission.md) |
| Reconciliation | Two checks with one purpose. Billing re-syncs every credit flag and compares every balance with the sum of its ledger every 10 minutes; inference-service compares each engine's own token counters with the usage stored, every hour. Both report; neither fixes anything | [Billing](../services/billing.md) |
| Reuse detection | A refresh cookie presented twice means it was copied, and every copy of that session ends. It is the one signal a stateless token cannot give | [Auth](../services/auth.md) |
| Revenue leak | Tokens the engine processed that never became a usage event, and so were never billed. The reconciliation exists to make them visible; `docker/revenue-check.sh` exits non-zero when the books and the ledger disagree | [Metering](../services/metering.md) |
| ROPA | The record of processing activities (LGPD art. 37): one table covering both of Carmona's roles, the controller side and the operator side | [Security and privacy](../architecture/security.md) |
| Sealed window | A usage window — 5 minutes, or 10 seconds in compose — that no longer accepts events, so billing can debit it exactly once. The seal job closes a window 60 seconds after it ends | [Metering](../services/metering.md) |
| Settlement | Giving back the output tokens a request reserved at admission and did not generate. It is written *before* the usage event and the metrics, because it is the correction the next request from that organization sees | [The end, however it ends](../requests/ending.md) |
| SLO | The latency targets per model class: TTFT and inter-token latency at p95, plus whole-request latency for non-streamed calls. Goodput is the share of requests that met all of them | [Observability](../operations/observability.md) |
| Smoke test | `docker/smoke.sh`: the end-to-end check CI runs, including the canary grep, the revoked-key path and the no-credit path | [CI and shipping](../operations/ci.md) |
| Tenant | The organization, in the code's older word. Prefer "organization" in prose. It is the unit of billing, of rate limiting and of identity; `tenant(id)` answers status and tier for API-key authentication, with ids only and no name | [Tenancy](../data/tenancy.md) |
| Tier share | The largest number of requests in flight on a model at which a tier is still admitted: trial `C/2`, standard `0.85·C`, enterprise `C+q` | [Capacity and fairness](../inference/capacity.md) |
| Trigger | The observable event that would bring a rejected idea back — a second consumer for an event, a file above 4 MB, a second replica. A rejection without one is a "never" | [Abandoned ideas](abandoned.md) |
| Unbuilt scope | A capability that does not exist at all, as opposed to one deferred on purpose. The payment rail and `/v1/embeddings` are this kind of gap | [Known gaps](gaps.md) |
| Virtual token counter (VTC) | The per-organization counter that orders *waiting* requests within a model: `estimatedInputTokens + max_tokens` is charged at admission and settled to the real counts, and the lowest counter goes first | [Capacity and fairness](../inference/capacity.md) |
| `x-ratelimit-*` | The headers on an admitted answer, covering requests and input tokens under OpenAI's names. There are no reset headers yet | [Admission](../requests/admission.md) |
| `__Host-carmona-rt` | The console's refresh cookie: HttpOnly, Secure, SameSite=Strict, Path=/, and deliberately no Domain — which is what the `__Host-` prefix requires | [Who is calling](../requests/identity.md) |
| 402 `insufficient_balance` | The answer when the credit flag is set. It is 402 rather than OpenAI's 429 `insufficient_quota` because SDKs retry 429s, and retrying cannot add credit | [The edge](../requests/edge.md) |

## People and customers

Who signs in, what they act for, and how an account comes to exist.

| Term | What it means here | Avoid |
|---|---|---|
| Account | A person who signs in, with an email and a password, to a client such as the console. Belongs to one or more organizations; what it may read or change in one comes from its membership there. | user |
| Session | An account's sign-in on one client, such as an app on one computer. It lasts while it is used and ends after 7 idle days, after 30 days, on sign-out, on a password reset, or when a copy of its secret is used. | login (the act of signing in), token (the short-lived proof a session hands out) |
| Acceptance | The evidence that an account's holder accepted one version of the terms or of the privacy notice, on a date, through a channel (at launch always `pilot_contract`). Append-only, holds the account id and no name or email, and stays after erasure. | consent (that is the LGPD legal basis, not this record) |
| Provisioning | The operator opens a verified account for a customer who signed the pilot contract (`POST /accounts/provision`, internal): no email is sent, the password is unusable until the customer sets one through the reset link, and the acceptance is recorded in the same step. Repeating it for one email returns the same account. | registration (that is the closed public sign-up) |
| Retention sweep | The daily job in account-service that erases accounts never verified after 7 days (with their links) and deletes expired links. Bounded per run, safe on several replicas at once. A verified or provisioned account is never swept. | cleanup, purge |
| Reset throttle | The limit of three unspent password-reset links per account in any hour. A fourth request still answers 202 but sends no mail; spending a link (a completed reset) frees its place. Requests for one account are served one after the other. | rate limit (that is the gateway's per-key bucket) |
| Organization | The customer entity that owns API keys, credit and limits. Everything is metered and limited per organization. An account acts for an organization by naming it, and its membership is checked every time; there is no current organization. It is **active**, **suspended** (set and lifted by the operator: its keys are refused while its deployments stay as they are) or **closed** (by one of its owners, for good: its deployments end). | tenant, customer, account, current organization, workspace, paused or blocked (say suspended), deleted (say closed) |
| Role | What an account's membership lets it do in one organization: **owner**, **admin** or **member**. Any role reads the organization's deployments, their requests and numbers, and its key list; owners and admins also create and revoke API keys. | permission, profile, user type |
| API key | The credential an organization's software sends to call models. It belongs to the organization, not to an account or to a deployment: any key of an organization calls any of its deployments. Its secret is shown once, when the key is created; owners and admins create and revoke, and any member sees the list. A key calls models and lists the ones it may call, nothing more: reading an organization's deployments, requests or keys takes an account's session. | token (what a session hands out), deployment key (there is none), secret key |
| Tier | An organization's service level: trial, standard or enterprise. Sets its share of a model's slots and its scheduling priority. See [Capacity and fairness](../inference/capacity.md). | plan, level |

## Serving capacity

What serves a model, how capacity is claimed, and the checks that decide whether a replica takes work.

| Term | What it means here | Avoid |
|---|---|---|
| Model | A named thing customers call, such as `qwen3-4b`, served by one or more engine replicas. |  |
| Engine | The GPU inference server that runs a model (vLLM). Java code never runs a model. There is no CPU engine. See [Inference](../inference/index.md). | backend, worker |
| Engine replica | One running copy of an engine for a model. | instance, pod, node |
| Registered model | A model added while the stack runs, by an internal call to model-service, instead of by settings. Either public, or owned by one organization: an owned model's id starts with `org-<organization id>`, only its owner can list or call it, and it is metered but never charged per token (the organization pays for the machine it rented). There is no change in place: a model is retired, then registered again. An owned one is the registry's side of a **deployment** and carries its name. | custom model, private model, deployment (the lasting unit an owned registered model belongs to) |
| Model registry | model-service's record of the registered models (schema `models`): each entry holds the engine's address and its key, sealed at rest. A version number rises on every change, so a reader gets a whole snapshot or "unchanged", never a feed of steps. | model list (that is `GET /v1/models`) |
| Model roster | inference-service's in-memory list of the models it can serve now: the models in its settings plus the registry's active entries, read every 5 s. A failed read keeps the last list, so a registry outage never stops a running model. | registry (the record in model-service), fleet (the replicas of one model) |
| Deployment | An organization's own serving unit: a name, the machines rented for it, and its **loaded model**. Its **model id** is `org-<organization id>/<name>` and never changes, so the loaded model can be swapped without the callers changing anything and without giving up the machines. One model id, so one loaded model at a time. It is **serving** while its registered model is active, **stopped** while nothing is registered for it (it and its machines stay, and a call gets the 404 of an unknown model), and **ended** once closed for good, which also happens when its organization closes; an ended deployment keeps its name, which is never given to another. While its organization is suspended, a serving deployment answers no call. | project (a group of deployments or of keys; there is none), endpoint (there is one address, the gateway's), registered model (the registry's entry that makes a deployment answer), instance |
| Machine | A computer rented from a GPU provider for one deployment, with one or more GPUs, known by the provider's own id for it. A deployment holds none, one or several. Declared by the operator and not checked against the provider, until the platform rents machines itself. | instance, node, server, GPU (a card inside a machine), engine replica (the running engine; it runs on a machine) |
| Loaded model | What a deployment's engines run: one Hugging Face repository at one revision, declared by the operator when the engine is connected. A deployment keeps the list of its loaded models, each with the time it was connected and the time it was stopped or replaced, so a request finds the one that answered it by its own time. | weights (only the files), model on its own (the name callers type, which for a deployment is its own name), registered model (the registry's entry: it holds the engine's address, not what is loaded) |
| Fleet | All engine replicas of one model. |  |
| Slot | One unit of an engine replica's concurrent capacity: a request it can run at once while still meeting its latency targets. Set by bench, not guessed. | concurrency, C |
| Lease | A request's time-limited claim on a slot of one engine replica, held while the request runs and released when it ends. Expires on its own if the holder dies. Replaces the single-replica permit. | permit, ticket |
| Batch lane | The low-priority lane used by batch lines and flex requests. Runs only while the model is at most half busy and bills at half price. |  |
| Gate | A check, read from memory only, that says whether an engine replica may take new work now (health, drain). An **eligible** replica is offered to the lease script with its slots and queue; an ineligible one with 0 and 0, so its running leases still count against the tier cap. When no replica of a model is eligible the request gets a 503 `engine_unavailable` before anything is charged. A gate that fails or answers nothing counts as eligible. | filter, circuit breaker (that is the gateway's, and counts only 504) |
| Health gate | The gate that takes a replica out of rotation only when nobody answered: a scrape that got no answer, or a refused or timed-out connect. A slow, busy or full engine is never unhealthy (an engine timeout means overload). Off until measured on the rented card. |  |
| Drain | The operator state that stops new work reaching one replica (or a model) while its running requests finish, so a rented card can be destroyed without cutting streams. Held in Valkey and read before readiness; `drained` becomes true when no lease is left. |  |
| Engine contract check | The startup and periodic comparison of what the engine says about itself (`/v1/models` context window, metric families, KV cache size, prefix-caching flag) with what the configuration assumes. Reports as gauges and one log line per change; it never stops the service unless fail-fast is switched on. |  |
| Prompt cache | The engine's reuse of the work it already did on the start of earlier prompts (vLLM's prefix cache): a request whose first tokens match a run of cached blocks skips computing them. Kept apart per organization by `cache_salt`, best effort, and empty after an engine restart. It matches a prefix only, so a change anywhere ends the match at that block. See [Prompt caching](../inference/prompt-caching.md). | response cache, semantic cache (no answer is stored and nothing is matched by meaning), KV cache (the engine's whole memory for running requests, which holds these blocks) |
| Cache hit ratio | The share of measured prompt tokens the engine served from its prompt cache: the `hit` tokens over `hit` plus `miss` tokens of `carmona_inference_prompt_cache_tokens_total`, read as a rate over a window. Counted once per engine run whose final usage chunk was seen, so a request cut before it is not counted (a batch line cut short after it is counted again with its re-run). A number per model and mode, never per organization. See [Prompt caching](../inference/prompt-caching.md). | cached share (the `none`, `partial` or `full` series of **First output** is the per-request form of it), cache usage (how full the KV cache is) |
| Prompt layout contract | The six rules for ordering a customer's prompt so the prompt cache can use it: everything that is the same on every request first, then the history appended unchanged, then everything that changes per request; one organization and one model name; checked with `usage.prompt_tokens_details.cached_tokens`; a change invalidates the cache at least from the first changed block on. A rule for the customer's prompt, not something the platform does to it: the platform adds no text and reorders nothing. See [Prompt caching](../inference/prompt-caching.md). | prompt template (the engine's chat template renders messages into tokens; the contract is about the order of what the customer sends) |

## Money

The two words that billing adds to the vocabulary.

| Term | What it means here | Avoid |
|---|---|---|
| Billing window | A fixed five-minute span, by request arrival time, into which usage events are grouped. Billed only after it is sealed. |  |
| Overshoot | Usage served after an organization's credit has run out but before the out-of-credit flag reaches the gateway. Bounded by lag, not prevented. | overdraft |

## Readiness

The words for testing without a GPU.

| Term | What it means here | Avoid |
|---|---|---|
| Simulated engine | A stand-in that imitates an engine's latency, metrics and errors without a GPU, so a fleet can be tested on one machine. The engine in development and CI. |  |
| Launch-ready | Passes the scorecard on a simulated fleet: load, fault, fairness, metering, restore and rolling-deploy drills. The bar for accepting a large company. |  |

## Requests and answers

What a request leaves behind, and the words for how it ended.

| Term | What it means here | Avoid |
|---|---|---|
| Refused parameter | An OpenAI request field that changes the answer and that the engine path does not honour (`response_format` other than text, `logprobs` other than false, any `top_logprobs`, any `logit_bias`). The request gets a 400 `unsupported_parameter` naming the field, before the first byte even when it asks to stream; a JSON null counts as unset. Fields that do not change the answer (`user`, `metadata`, `store`, `top_k`, `min_p`, `reasoning_effort` for a model that lists no level) are ignored: accepted and not sent on. | unsupported parameter (that is the error code), silently dropped |
| Client address | The IP of the caller as the gateway sees it. It is the TCP peer, unless the peer is a **trusted proxy** (a network listed in `carmona.gateway.trusted-proxies`, empty by default): then it is the last entry of the single `X-Forwarded-For` line, the one the proxy wrote. It keys the anonymous rate-limit bucket (login) and is the `client_ip` of the access log. A client that reaches the gateway directly cannot choose it; one behind the proxy can prepend entries but cannot change the last one. | remote address, source IP (that is the proxy) |
| Final usage chunk | The one last chunk of a stream whose request set `stream_options.include_usage`: `choices` is `[]` and `usage` holds the totals; every earlier chunk has `usage: null`. Without the option the client sees no usage at all. The engine reports usage on every chunk (billing needs it), the client sees only this one, and the usage event is written from the same numbers. | usage on every chunk (that is the engine's stream, not the client's) |
| Model id | What a client puts in `model` and in `GET /v1/models/{id}`, and what billing prices. It may contain a slash (`carmona/chat-standard`), which the OpenAI SDKs send in the path as `%2F`; the gateway accepts that encoded slash for this one GET and refuses it everywhere else. | model name (vLLM's `served-model-name` is the engine's side of the same string) |
| Hidden batch | The Files and Batch API (`/v1/files...`, `/v1/batches...`) is built and runs, and is not offered at launch ([ADR 0009](../decisions/0009-the-batch-api-is-built-and-hidden-in-production.md)). While `carmona.gateway.batch-enabled` is false (the production profile; the harness and CI keep it true) the gateway answers every method on those paths with the 404 `not_found` of an unknown URL, before the API key is looked at, so a caller cannot tell hidden from absent. batch-service keeps running; offering it later is one setting. | disabled (the service runs), removed (the routes stay in the table) |
| Fixed text | The `detail` of an error body, written in the Resource and chosen by the error's code (a `Refusal.Why`, a status, an exception class); never read from an exception, so no text from the JDK, a library, the database or a downstream service reaches a client. A downstream 4xx may be relayed as the body the other service itself wrote (its own fixed text), never as the message of the exception that carried it. | error message (that is the exception's text, which stays on the server) |
| Usage event | What inference-service reports, once, when a request that reached the engine ends: ids, token counts, its **outcome** and its **moments**, never prompt or answer text. What billing is built on. A refused request leaves none. See [Metering](../services/metering.md). | usage record, log line |
| Request record | What an organization can read about one of its requests. It is the request's **usage event** as its organization reads it: every timing and stage is derived from the event's **moments** when read, and nothing is kept twice. The organization reads the timings and the stages, never the moments themselves. It exists once the request has ended; a request still running has none yet. | request log, trace, usage event (the same thing as billing and the operator see it) |
| Request id | The id the gateway gives a request when it accepts it, whatever id the client sent. It comes back with the response, is kept in the request's **request record** or **refusal record** and in the gateway's access line, and is what one request is read by. | trace id, correlation id, event id (the usage event's own key, which no customer sees) |
| Outcome | How a request that reached the engine ended: `ok`, `error` (the platform or the engine failed; its tokens are never billed) or `cancelled` (the client left; billed for what was generated). Not the HTTP status, which says what the client received and is 200 for a stream that failed or was cut midway. | status on its own (say outcome or HTTP status), result |
| Refused request | A request that Carmona answered with an error before making any engine call: the key check, a bad parameter, a guard, a limit, no slot or no replica. Nothing was generated and nothing is billed. It has no **usage event** and no **outcome**, and it is not counted in the error rate, which is about requests that reached the engine. | failed request (one that reached the engine and ended `error`), rejected request, error on its own |
| Refusal record | What an organization can read about one of its **refused requests**: its time, HTTP status, error code, key and the **moments** it reached. It exists only when Carmona knew which deployment the request was for, which is when the refusal came after the model was found; a refusal by the gateway has none. Best effort, unlike a **usage event**: capped per deployment per minute, and one may be missing. | request record (that is a request that reached the engine), refusal log, usage event |
| Capped minute | A clock minute, by the start of the requests' clocks, in which a deployment's **refusal records** reached their limit, so some refusals of that minute have no record. A count of refused requests over a stretch that holds one is a floor. | throttled minute, rate-limited minute (the limit is on the records kept, not on the requests) |
| Finish reason | Why the model stopped generating, from a closed list: `stop`, `length`, `tool_calls`, `content_filter` or `other`. A request that ended without one has none; a refused request never has one. | stop reason, the engine's own text for it (never kept) |

## Moments, stages and timings

One request has one clock. Every timing is the span between two moments of it.

| Term | What it means here | Avoid |
|---|---|---|
| Moment | A point in one request's life, kept as whole milliseconds from the start of its clock, which is the gateway accepting it: passed on, understood, engine call, first token, first answer token, last token and end. Every timing and every stage of the **latency breakdown** is the span between two moments. | timestamp (a moment is a length from the request's own start, not a time of day), event |
| Request duration | The time from the gateway accepting a request until the last of its answer is sent, or until a cut is seen. The number a customer compares with their own stopwatch; it leaves out only the network between the customer and the gateway. | latency on its own (say which timing), response time, processing time |
| Latency breakdown | The stages of one request, in order and never overlapping: **gateway time**, **receiving**, **queue wait**, **first output** and **generation time**. Each is the span between two neighbouring moments of the request, so their sum never exceeds the **request duration**. A non-streamed request has one engine stage in place of the last two, from the engine call to the end. | trace, timeline |
| Gateway time | The first stage: from the gateway accepting a request until it passes it on, which is the key check and the limits. Carmona's own work, where **receiving** is mostly the client's. | gateway latency, overhead |
| Receiving | The second stage: from the gateway passing a request on until its body is read and parsed. It grows with the prompt's size and the client's upload speed. | upload (it includes the parse), parse time |
| Queue wait | The third stage: the seconds from the request body being parsed until its lease is taken, including the paying-tier wait for a slot. It is the time the customer spends in Carmona's queue, not the engine's (`carmona_inference_queue_wait_seconds`). | engine queue (the wait inside the engine, after the lease), queue time |
| First output | The fourth stage: the seconds from the lease being taken until the first token of any kind, reasoning included, reaches the relay. For operators it is split by how much of the prompt came from the cache (`none`, `partial` or `full`); for one request it splits into **engine queue**, **prefill** and a remainder when the engine sent its **engine timing report**. The one number that shows what a 32k-token prompt costs a customer. | TTFT (that counts from the gateway's acceptance), prefill (only the engine's part of it) |
| Engine queue | The time a request waits inside the engine before the engine starts work on it, as the engine itself reports it. Short by design, because Carmona admits no more than an engine's slots and queue places. | queue wait (Carmona's queue, before the engine call), queue time |
| Prefill | The time the engine takes to read the prompt, from starting work on a request to its first token, as the engine itself reports it. The **prompt cache** shortens it. | TTFT (the engine's own report uses that name for it), first output (the whole stage, measured by Carmona) |
| Engine timing report | What an engine says about one request's own timing: its **engine queue**, its **prefill** and its generation time. It comes with the request's final usage, so a request cut or failed before then has none. | engine metrics (the engine's totals over all its requests) |
| Generation time | The last stage: from a request's first token to its last, reasoning included. Measured at the relay for a streamed request and taken from the **engine timing report** for a non-streamed one. | decode time, duration |
| TTFT | Time to first token: from the gateway accepting a streamed request until its first token of any kind, reasoning included, reaches the relay. A non-streamed request has none, because nothing reaches the client before the end. See [The relay](../requests/relay.md). | first output (the engine's stage inside it), time to first byte, latency |
| Time to first answer token | From the gateway accepting a streamed request until its first token of content or of a tool call. Equal to **TTFT** for a model that does not think. | TTFT |
| Thinking | The span between a request's first token and its first answer token, while the model produces reasoning. The first part of its **generation time**; absent for a model that does not think. | reasoning time, reasoning tokens (a count, not a time) |
| TPOT | Time per output token: a request's **generation time** divided by its output tokens less one, counting every output token, reasoning included. Needs at least two output tokens. | ITL (the gap between two single tokens, an aggregate for operators), latency per token |
| Generation speed | How fast one request generates, in output tokens per second between its first token and its last: the inverse of **TPOT**. A number per request, read over a window as percentiles. | tokens per second on its own, throughput (the deployment's total) |

## Windows and numbers

The numbers a deployment reads about its requests are computed over a window.

| Term | What it means here | Avoid |
|---|---|---|
| Throughput | What a deployment produces over a **window**: the output tokens of its requests that ended `ok` or `cancelled`, which are the tokens that are billed, divided by the window's seconds. The tokens of a request that ended `error` are left out. It rises with traffic, where **generation speed** falls with it. | tokens per second on its own, generation speed (one request's pace) |
| Window | The stretch of time a deployment's numbers are computed over: a range that ends no later than now and starts no earlier than 90 days ago, which is how long request records are kept. A request belongs to a window by the start of its clock. Every number read about a deployment is a count, a rate or a percentile over one window; none is a reading of this instant. | billing window (the five-minute span billing seals, by arrival time), period, range on its own |
| Previous window | The stretch of the same length that ends where a **window** begins; what the window's numbers are compared with. No comparison is given when it has no value, reaches further back than the request records are kept, or starts before the deployment was created. | last period, baseline |
| Bucket | One point of a chart: a fixed slice of a **window**, on clock boundaries, so it holds the same requests every time it is read. Its numbers are computed from its own requests, the same way as the window's; a window's percentile is never computed from its buckets' percentiles. The newest bucket is partial, because requests still running have no record yet. | step, interval, billing window |
| Concurrency | How many of a deployment's requests are in progress at one instant: accepted by the gateway and not yet ended. Read from **request records**, so it counts requests that reached the engine and have ended. **Peak concurrency** is the highest it reached in a **window** or a **bucket**. | slots (what an engine replica can run at once), in flight (the operator's count of the leases held now), active requests and queue depth (counts of this instant, which no customer can read yet) |
| Error rate | The requests of a **window** that ended `error`, divided by all its requests that reached the engine. A `cancelled` request is in the divisor and is not a failure; a **refused request** is in neither part and is counted beside it. | failure rate, error share (the operator's alert, which also counts refusals) |

## Guards and allowances

| Term | What it means here | Avoid |
|---|---|---|
| First-event allowance | The time the engine may take to send its first stream event, sized from the prompt (a base plus a per-token cost, up to a ceiling) so a cold 32k prefill is not cut by the flat 30 s timeout. Off by default. |  |
| Guard | A check on the request body after parsing that may rewrite or refuse it before admission (control-token guard, role check). Guards fail closed. Contrast **observer** (told after the fact, fails open) and **gate** (about the replica, not the body). |  |
| Neutralize | Make a control string in client text harmless by inserting a zero-width space after its first character, the same way every time, so the engine's tokenizer sees plain text and prefix caching still matches. The default for the control-token guard; refusing with a 400 is the option. |  |
| Observer | A listener told once when a request ends (finish reason, failure kind, first output). It can never change the answer or hold up billing. |  |
