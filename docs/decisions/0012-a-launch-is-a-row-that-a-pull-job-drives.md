---
status: accepted
date: 2026-12-08
---

# A launch is a row that a pull job inside deployment-service drives

## Context and problem statement

A customer launches a model on a machine with one call. What follows takes minutes and has many steps: reach the machine, claim it, start the engine, wait for the weights, check the engine, register it. Any step can fail, and the backend can restart, or run as two replicas, in the middle of any of them. [ADR 0006](0006-the-deployment-has-a-service-of-its-own.md) gave a deployment a service of its own, with three states and an operator who connects an engine by hand. The question was where the steps live and what drives them.

> **Amended by [ADR 0015](0015-a-deployment-changes-its-model-in-place.md).** A deployment has a twelfth state, `switching_model`, and while a change of model is open the pipeline looks at it every 5 seconds.

## Considered options

- **A new service for the pipeline.** Each module under `api/` is its own repository, so this costs a pair of repositories and their CI. The steps need the deployment rows, the registry call and a sweeper pattern that already live in deployment-service.
- **A queue between services.** One more moving part to run, for work that already is a row.
- **A thread for each launch, in memory.** Simple, and lost at the first restart.
- **A pull job in deployment-service, with the row as the queue.** Chosen.

## Decision outcome

Chosen: the pipeline is part of deployment-service, and the deployment row is its queue. This amends ADR 0006, which keeps its text and carries two lines that name the change.

- **One step per claim.** A scheduled job takes one due row at a time (`next_run_at`, `lease_until` and `FOR UPDATE SKIP LOCKED`), runs one step of the row's state outside any transaction, and ends it with one compare-and-set `UPDATE` on `(id, state, run, step, wanted)`. The event row is written in the same transaction. A step that finds the row changed writes nothing, so a late writer after a restart, a lease takeover or a customer's verb is harmless.
- **Eleven states:** `requested`, `renting`, `downloading`, `starting_engine`, `loading_model`, `checking`, `serving`, `stopping`, `failed`, `stopped` and `ended`. `serving` stays the word for live because it is the word the API says today.
- **One cleanup path.** `stopping` retires the registry entry, stops the engine and releases the machine, then lands in the state that `wanted` names. A failure, a cancel, a stop, an end and a closed organization all use it, so two cleanups never race each other on one machine.
- **A verb only changes the row.** A customer's `cancel`, `stop`, `resume` or `end` writes the row and an event and answers 202. The pipeline is the only code that touches a machine or the registry, so a verb is fast, can be repeated and never waits for a machine.
- **The hold.** A machine row holds its machine for one deployment at a time: `machine.held` and a unique partial index. The pipeline frees the hold, retries every minute and never gives up by itself. Freeing a hold while an engine may still run would be a lie.
- **The watch and the audit.** While a deployment is `serving`, the engine's own `/health` is asked every 30 seconds, and ten misses in a row turn the deployment into `failed`. The agent stands between the backend and the engine, so an outage of the agent counts as misses too (an engine that an older agent started is the exception). Every five minutes an audit stops any engine named `<deployment id>-<run>` that no active row owns.
- **The engine's key is derived.** It is an HMAC-SHA256 of the deployment id and the run, keyed by the secret file `engine_key_seed`, and it is stored nowhere. A new run is a new key. Because the key is the same on every repeat, a registration that is sent twice is identical, and the registry answers it as a repeat.
- **A launch is repeatable and refuses early.** `Idempotency-Key` is required: the same key and body answer 200 with the same row, another body is a 422. The model's facts are read from Hugging Face and a spec that cannot fit is refused before anything is written.
- **No schedule and no idle time.** The request does not carry them, and a body that does is a 400. A stored stop that never runs would cost the customer money once hours are debited, for a promise the platform does not keep.
- **A failed engine says why in one place.** The service keeps one piece of the engine's log and does not classify failures: the engine's own exception line when the log has one (the last line of a process other than the API server that names an error or an exception, else the last such line that names no process; one that only says a worker failed gives way to any other; a line that names no process is never taken when it is the wrapper's own `Engine core initialization failed`), otherwise the last lines. A pydantic error keeps the two lines after its own, where its message is. Masked and cut to 500 characters, it is the event `engine_log`.

The record builds no billing. The machine row keeps the price of the offer, and a line opens when a deployment goes `serving` and closes in the transaction that leaves it. A later debit of machine hours reads those two.

### What changes in ADR 0006

ADR 0006 said that deployment-service passes the engine's address and key on and keeps none, and that a deployment is `serving`, `stopped` or `ended`. Both stay true for the operator's connect. For a deployment the platform launches, there are eleven states, and the service reads the engine's address from its own configuration and derives the key each time it needs it. It stores neither in its database. model-service stays the only place that keeps a key, sealed.

### Consequences

- deployment-service now also calls Hugging Face, the machine agent and the engines, and not only the other services through Feign.
- **One backend stack per machine.** The audit stops every engine of the platform's shape that its own database does not know. Two stacks that share a machine would stop each other's engines.
- **A hold can outlive its machine.** A machine that is wiped, or removed from the configuration, never confirms that it is free. Its hold stays until the operator frees it with one SQL statement ([runbook](../operations/own-machine.md#free-a-hold-that-is-stuck)). This was chosen over giving up after a time.
- **A resume starts again at `requested`.** The hold was released at the stop, so the machine is rented again. The weights stay in the machine's cache volume, so a resume is faster than the first start.
- **The registry limits where a live engine can be.** The registry refuses an engine address that is not public `https`, unless two flags are set. The test stack sets them and production does not. In production, a launch on an own machine ends `failed` with the reason `registry_refused` until TLS in front of engines exists.
- **A stop can leave one entry behind.** If the registry cannot be reached during a stop, the pipeline gives up after three tries with the event `retire_failed` and goes on, so the machine side is cleaned. One entry may stay registered for an engine that is gone. The registry's replica health already drops it from routing, and the operator can retire it by its id.
- The service has two metrics for this, `carmona_deployment_pipeline_failures_total` and `carmona_deployment_orphans_stopped_total`, and no alert rule yet. [Known gaps](../reference/gaps.md) says so.

> **Correction, 2026-12-10.** The second metric is `carmona_deployment_pipeline_orphans_stopped_total`; the name above lacks `pipeline_`.

> **Update, 2026-12-24.** The alerts [`DeploymentFailed`](../operations/alerts.md#deploymentfailed) and [`OrphanEngineStopped`](../operations/alerts.md#orphanenginestopped) read the two counters.

> **Correction, 2026-12-23.** A resume on a rented machine is not faster: the machine and its disk are deleted at the stop, so the weights are downloaded again ([limits of a run](../operations/rented-machines.md#the-limits-of-a-run)).

> **Update, 2026-12-25.** A [change of model](../services/deployment.md#the-change-of-model) keeps the line open when the deployment leaves `serving` for `switching_model`. A cancel in `draining` goes back to `serving` on the same line. Otherwise the line closes in the transaction that moves the change from `draining` to `stopping_old`, or before that with any other way out of `switching_model`. A new line opens in the transaction that ends the change `done` or `rolled_back`.

## More information

- [Deployment](../services/deployment.md) describes the service. [Run the stack on an own machine](../operations/own-machine.md) is the runbook.
- Related: [ADR 0006](0006-the-deployment-has-a-service-of-its-own.md), [ADR 0005](0005-a-deployments-name-is-its-model-id.md) and [ADR 0011](0011-a-machine-is-driven-by-an-agent-that-starts-one-allowed-engine.md), the agent that the pipeline calls.
