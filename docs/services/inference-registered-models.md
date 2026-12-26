# Registered models: what inference-service reads

How a model registered in model-service reaches inference-service without a restart: what the service reads, what it
accepts, what a retired model leaves behind, and what happens when model-service is down. This is a reference for
the operator. To add a model by configuration, see [Add a model](inference-add-a-model.md).

A model need not be in the configuration. [model-service](model.md) keeps a list of registered models in its database and
inference-service follows it while it runs ([why](../decisions/0004-models-registered-while-the-system-runs.md)). Nothing on a request's path calls model-service, a request waits for a read of the list
in [one case only](#a-name-that-is-not-in-the-list), and the models of the configuration stay as they are: always there, and first. The feature is on when `carmona.inference.registry.url` is set (compose:
`http://model:8080`); blank, it is off, none of the meters below exists and the service is as it was.

## Settings

| Key | Rule |
|---|---|
| `carmona.inference.registry.url` | model-service's address: an http or https url with a host and no user name or password. A refusal names the property and never quotes the url |
| `carmona.inference.registry.refresh-every` | `5s`: how often the list is read; at least 1s, with its unit |
| `carmona.inference.registry.max-context-window` | required when `url` is set, no default: the largest `context-window`, in tokens, a registered model may have. It also sizes the request-size limit ([Request size](inference-request-limits.md)), so a higher one takes a restart |
| `carmona.inference.registry.max-models` | `32`, at least 1: the most registered models at once. Each adds a scrape of its replicas and its series to the meters, so this bounds that fan-out; it is no measured limit |

The ceiling is one number with two readers that must agree: model-service refuses a registration above its own
(`carmona.model.max-context-window`), and inference-service neither follows a model above this one nor reads a body
bigger than it allows ([Request size](inference-request-limits.md)). Compose feeds both from one variable. A configured
model may not have an id that starts with `org-`: that namespace belongs to the models an organization registers for
itself, which are metered and never charged per token.

## How the list is read

**How the list is read.** One loop on a timer of its own (`ModelRosterSync`) asks `GET /models/active`, with the secret of
`carmona.internal.token-file` in the header of this one client and no other, in pages of 100. On its first page it names the version
it last applied whole, and an answer that nothing changed applies nothing. A list is applied only whole and only of one version: pages
whose versions differ (the list moved while it was read) drop that pass and count it `inconsistent`, and so do a page that fails, an
answer that is no page and one that does not come in time, counted `failed`. A dropped pass changes nothing, so **a model-service that
is down leaves every model that runs as it is**: inference-service keeps the last list it read, and what grows is the age of the list. After a failure the pause doubles up to a
minute, with a quarter of jitter either way; the loop has no circuit breaker, because this service has no Resilience4j.

## A name that is not in the list

**A name that is not in the list.** model-service can list a model that inference-service has not read yet. So a chat request whose model name
is not known waits for the end of the first read that starts after the request came, and looks the name up once more, for the caller's
organization as before: a model of another organization is still the 404 of a model that is not there. A read that already runs does not
count, because it may have read the list before the model was in it. It is the loop's own read, brought forward, and not a second caller, so
there is still one read at a time, and the requests that come before it starts share it. For all names together it is brought forward to no
sooner than 1 s after the end of the read before, so names that do not exist bring at most one read a second. A request waits 2.5 s at most in
all: the rest of a running read, that second and the read itself. While the reads are failing none is brought forward and such a request gets
its refusal at once, and a read that fails answers the requests that wait. At most 8 requests wait at a time in one instance, for all names and
callers together, and the next one gets its refusal at once: names that do not exist can hold no more than that.

So a model that is listed is known at its first chat while the reads work, one takes 0.75 s at most and fewer than 8 requests already wait.
Otherwise the chat is refused and a later one finds the model. The refusal is the 404, except before the first read
of the list has succeeded ([Start](#start-and-a-model-service-that-is-not-there)). The wait is before admission: it holds no slot of an organization or an engine and no
thread, but the request stays open, with its body in memory and its place in the gateway's cap of requests in flight. A model that is known
never waits, and `GET /v1/models` and `GET /v1/models/{id}` bring no read forward.

## What is applied

**What is applied.** Each entry is read by the rules of a configured model and never taken on trust: an id that breaks the model id
rule, a namespace that is not its owner's (`org-<owner id>`, and no `org-` for a model without one), an id that is a configured
model's (the configuration wins), a missing key, more than 16 replicas, a slot count that is absent (none is invented here) and a
window above the ceiling are all refused. The first `max-models` entries by id are read, and a running model beyond them goes like one
that left the list. An entry that breaks a rule is skipped alone, with its id and the rule in the log, and counted in
`carmona_inference_models_skipped`; a model that is running keeps its last good version, because failing closed would stop a
customer's model for a typo. **A model that changed is retired and then appeared again**, a changed replica list included, in one
swap: there is no rule that the replicas of a registered model cannot change. The cost is a transient: leases are keyed by a replica's
place in the list, so after the list changes the leases of the old model's running requests count against the engine now at that
place until they end, an over-count for as long as the longest of them and never a lost lease. A change of the [switching mark](model.md#retire-and-register-again)
alone closes nothing and rebuilds nothing: the entry and the mark are taken, and the running model stays.

## Who sees what

**Who sees what.** A configured model, and a registered one with no owner, is public. A registered model with an owner is listed by
`GET /v1/models` and found by a chat request for that organization's keys only. For every other caller, a model of another
organization, a retired one and an unknown one alike, it is the same `404 model_not_found` (before the first read of the list, the
same 503 for each, [Start](#start-and-a-model-service-that-is-not-there)), so no request can learn that a model
exists. The operator's tools (drain, the replica states, the scrape) see every model. A registered model with an owner is never
charged per token, so it is served to an organization with no credit ([the credit gate](gateway.md#the-credit-gate-and-the-brake-that-does-not-gate));
a public model is a 402 then.

## Retire

**Retire.** A new request no longer finds the model (404) and the listing drops it within one read. A request that is running holds
the model it found: its lease is renewed and given back through that model, its stream ends, and its usage event names the model and
is metered like any other. What goes: the readers of the model's leases, the contract check of its replicas, the health gate's
opinion of them and the gauges of the model. **What stays until a restart**, a few numbers for each id that was ever registered: the
lease budgets and the count of what this JVM holds, one engine-timeouts object, the counters and timers of the model, and, in Valkey,
the replica-state hash, which has no expiry. A model registered again under the same id takes these over.

## Start, and a model-service that is not there

**Start, and a model-service that is not there.** The first read is part of the start, cut at two seconds, after the replica states
and before the web server takes a connection. With model-service down the service still starts and serves the configured models (on an
installation with [no public model](inference-configuration.md#no-public-model), none until the first read). Until
the first read succeeds it cannot tell whether another name is a registered model, so a chat request or a `GET /v1/models/{id}` for
one is a 503 `server_busy` with `Retry-After: 5`, the same for every caller, and not the 404 that a client does not try again;
batch-service keeps such a line pending. `GET /v1/models` answers 200 with the configured models alone: they work, and a 503 would
hide them. The loop goes on reading, its pause doubling up to a minute while the reads fail. There is no local copy of the list, so a
restart while model-service is down forgets every registered model until it is back.

## Meters

**Meters.** Four exist only while the registry is on, and carry ids and counts, never an organization, a key or an address:
`carmona_inference_models_age_seconds` (seconds since the last good read, an "unchanged" answer included; from the start of the
process until the first one, so a model-service that never answered shows as growing and not as missing),
`carmona_inference_models{source}` (`configured` or `registered`), `carmona_inference_models_skipped` (the entries the last pass
refused: a registered model that is not being served) and `carmona_inference_models_refresh_total{outcome}` (`ok`, `failed`,
`inconsistent`, at 0 from the start). The alerts are [`ModelListStale`](../operations/alerts.md#modelliststale) and [`ModelEntrySkipped`](../operations/alerts.md#modelentryskipped).

**Back to:** [Inference](inference.md).
