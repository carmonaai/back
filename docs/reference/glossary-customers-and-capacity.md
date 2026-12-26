# Glossary: customers and capacity

**The words of accounts, serving capacity, money and readiness, in the sense this project uses them.**

The alphabetical list of the machinery and the practice is on [Glossary](glossary.md). The words of requests and timings are on [Glossary: requests and timings](glossary-requests-and-timings.md).

## People and customers

Who signs in, what they act for, and how an account comes to exist.

| Term | What it means here | Avoid |
|---|---|---|
| Account | A person who signs in, with an email and a password, to a client such as the console. Belongs to one or more organizations; what it may read or change in one comes from its membership there. | user |
| Session | An account's sign-in on one client, such as an app on one computer. It lasts while it is used and ends after 7 idle days, after 30 days, on sign-out, on a password reset, or when a copy of its secret is used. | login (the act of signing in), token (the short-lived proof a session hands out) |
| Acceptance | The evidence that an account's holder accepted one version of the terms or of the privacy notice, on a date, through a channel (`pilot_contract` for a provisioned account, `self_signup` for one that registered itself and verified its email). Append-only, holds the account id and no name or email, and stays after erasure. | consent (that is the LGPD legal basis, not this record) |
| Provisioning | The operator opens a verified account for a customer the operator onboards (`POST /accounts/provision`, internal): no email is sent, the password is unusable until the customer sets one through the reset link, and the acceptance is recorded in the same step. Repeating it for one email returns the same account. | registration (that is the closed public sign-up) |
| Retention sweep | The daily job in account-service that erases accounts never verified after 7 days (with their links) and deletes expired links. Bounded per run, safe on several replicas at once. A verified or provisioned account is never swept. | cleanup, purge |
| Reset throttle | The limit of three unspent password-reset links per account in any hour. A fourth request still answers 202 but sends no mail; a completed reset, or a change of e-mail, ends every reset link of the account and frees the three places. Requests for one account are served one after the other. | rate limit (that is the gateway's per-key bucket) |
| Organization | The customer entity that owns API keys, credit and limits. Everything is metered and limited per organization. An account acts for an organization by naming it, and its membership is checked every time; there is no current organization. It is **active**, **suspended** (set and lifted by the operator: its keys are refused while its deployments stay as they are) or **closed** (by one of its owners, for good: its deployments end). | tenant, customer, account, current organization, workspace, paused or blocked (say suspended), deleted (say closed) |
| Role | What an account's membership lets it do in one organization: **owner**, **admin** or **member**. Any role reads the organization's deployments, their requests and numbers, and its key list; owners and admins also create and revoke API keys. | permission, profile, user type |
| API key | The credential an organization's software sends to call models. It belongs to the organization, not to an account or to a deployment: any key of an organization calls any of its deployments. Its secret is shown once, when the key is created; owners and admins create and revoke, and any member sees the list. A key calls models and lists the ones it may call, nothing more: reading an organization's deployments, requests or keys takes an account's session. | token (what a session hands out), deployment key (there is none), secret key |
| Tier | An organization's service level: trial, standard or enterprise. Sets its share of a model's slots and its scheduling priority. See [Capacity and fairness](../inference/capacity.md). | plan, level |

## Serving capacity

What serves a model, how capacity is claimed, and the checks that decide whether a replica takes work.

| Term | What it means here | Avoid |
|---|---|---|
| Model | A named thing customers call, such as `qwen3-4b`, served by one or more engine replicas. A model is the name a caller sends in `model`, a registry entry in model-service; a **deployment** is an organization's serving unit (machines plus the loaded model) in deployment-service, whose name is the model id `org-<organization id>/<name>`. |  |
| Engine | The GPU inference server that runs a model (vLLM). Java code never runs a model. There is no CPU engine. See [Inference](../inference/index.md). | backend, worker |
| Engine replica | One running copy of an engine for a model. | instance, pod, node |
| Registered model | A model added while the stack runs, by an internal call to model-service, instead of by settings. Either public, or owned by one organization: an owned model's id starts with `org-<organization id>`, only its owner can list or call it, and it is metered but never charged per token (the organization pays for the machine it rented). A model registered by hand is retired, then registered again; a deployment changes its model in place ([the change of model](../services/deployment.md#the-change-of-model)). An owned one is the registry's side of a **deployment** and carries its name. | custom model, private model, deployment (the lasting unit an owned registered model belongs to) |
| Model registry | model-service's record of the registered models (schema `models`): each entry holds the engine's address and its key, sealed at rest. A version number rises on every change, so a reader gets a whole snapshot or "unchanged", never a feed of steps. | model list (that is `GET /v1/models`) |
| Model roster | inference-service's in-memory list of the models it can serve now: the models in its settings plus the registry's active entries, read every 5 s. A failed read keeps the last list, so a registry outage never stops a running model. | registry (the record in model-service), fleet (the replicas of one model) |
| Deployment | An organization's own serving unit: a name, the machines rented for it, and its **loaded model**. Its **model id** is `org-<organization id>/<name>` and never changes, so the loaded model can be swapped without the callers changing anything and without giving up the machines. One model id, so one loaded model at a time. It is **serving** while its registered model is active; **switching model** (`switching_model`) while that model stays registered but new requests are refused, because the deployment's model is being changed; **stopped** while nothing is registered for it (it and its machines stay, and a call gets the 404 of an unknown model); and **ended** once closed for good, which also happens when its organization closes; an ended deployment keeps its name, which is never given to another. While its organization is suspended, a serving deployment answers no call. | project (a group of deployments or of keys; there is none), endpoint (there is one address, the gateway's), registered model (the registry's entry that makes a deployment answer), instance |
| Machine | A computer rented from a GPU provider for one deployment, with one or more GPUs, known by the provider's own id for it. A deployment holds none, one or several. Declared by the operator and not checked against the provider, except a machine the platform [rents itself](../operations/rented-machines.md). | instance, node, server, GPU (a card inside a machine), engine replica (the running engine; it runs on a machine) |
| Loaded model | What a deployment's engines run: one Hugging Face repository at one revision, declared by the operator when the engine is connected. A deployment keeps the list of its loaded models, each with the time it was connected and the time it was stopped or replaced, so a request finds the one that answered it by its own time. | weights (only the files), model on its own (the name callers type, which for a deployment is its own name), registered model (the registry's entry: it holds the engine's address, not what is loaded) |
| Fleet | All engine replicas of one model. |  |
| Slot | One unit of an engine replica's concurrent capacity: a request it can run at once while still meeting its latency targets. Set by bench, not guessed. | concurrency, C |
| Lease | A request's time-limited claim on a slot of one engine replica, held while the request runs and released when it ends. Expires on its own if the holder dies. Replaces the single-replica permit. | permit, ticket |
| Lane | Which of three paths a request takes through inference-service, decided once. **Interactive**: the live request (`auto`, `default` or no `service_tier`), with its tier's priority and share and the organization's buckets and cap. **Flex**: a live request with `service_tier: flex`; it runs in the batch lane but keeps the organization's buckets and cap. **Batch line**: a line run by batch-service; it runs in the batch lane with no buckets and no organization cap. | path |
| Batch lane | The low-priority lane used by batch lines and flex requests. Runs only while the model is at most half busy. |  |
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
| Launch-ready | Passes the scorecard on a simulated fleet: load, fault, fairness, metering, restore and rolling-deploy drills. |  |
