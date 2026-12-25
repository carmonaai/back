# Architecture decisions

**The large decisions of the backend, one file each: what was asked, what was weighed, what was chosen and what it costs.**

An architecture decision record (ADR) is a short file that keeps one decision next to its reason. These files follow the MADR layout: a front matter with the status and the date, then the context, the options considered, the outcome and its consequences. The decision log in [Reference](../reference/decisions.md) holds every smaller choice, as one row each, and links here when a row has a record of its own.

A decision is added here only when its date and its reason are on record. A decision with a thin record stays a row in the log.

| No. | Decision | Date | Status |
|---|---|---|---|
| [0001](0001-slot-leases-in-shared-store.md) | In-flight capacity is shared across replicas through slot leases in Valkey | 2026-10-07 | accepted |
| [0002](0002-gpu-engines-only-simulator-for-dev-and-ci.md) | Engines are GPU-only; development and CI run a simulated engine | 2026-10-07 | accepted |
| [0009](0009-the-batch-api-is-built-and-hidden-in-production.md) | The Files and Batch API is built, and hidden in production | 2026-10-11 | accepted |
| [0003](0003-any-model-by-settings.md) | A model is an entry of settings, and nothing in the backend is named after one model | 2026-11-12 | accepted |
| [0004](0004-models-registered-while-the-system-runs.md) | Models are registered while the system runs, by a service of their own | 2026-11-13 | accepted |
| [0005](0005-a-deployments-name-is-its-model-id.md) | A deployment's name is its model id, and never changes | 2026-11-14 | accepted |
| [0006](0006-the-deployment-has-a-service-of-its-own.md) | A deployment has a service of its own | 2026-11-14 | accepted |
| [0007](0007-request-records-live-in-the-usage-events-table.md) | Request records live in the usage event's table | 2026-11-14 | accepted |
| [0008](0008-refusal-records-are-kept-apart-and-best-effort.md) | Refusal records are kept apart, best effort, capped, and never counted in the error rate | 2026-11-14 | accepted |
| [0010](0010-no-shared-module-for-the-internal-secret.md) | The internal-secret guard is copied, not shared, and a check keeps the copies equal | 2026-11-14 | accepted |
| [0011](0011-a-machine-is-driven-by-an-agent-that-starts-one-allowed-engine.md) | A machine is driven by an agent that starts one allowed engine and nothing else | 2026-12-08 | accepted |
| [0012](0012-a-launch-is-a-row-that-a-pull-job-drives.md) | A launch is a row that a pull job inside deployment-service drives; it amends 0006 | 2026-12-08 | accepted |
| [0013](0013-a-machine-hour-is-debited-by-one-guarded-call.md) | A machine hour is debited by one guarded call that the deployment's own meter makes | 2026-12-09 | accepted |
| [0014](0014-the-catalog-is-a-package-of-deployment-service.md) | The catalog is a package of deployment-service, and the server's fit rule is the only one | 2026-12-10 | accepted |
| [0015](0015-a-deployment-changes-its-model-in-place.md) | A deployment changes its model in place, on the machine it has; it amends 0004, 0011 and 0012 | 2026-12-25 | accepted |

The numbers follow the order in which the records were written. The table is in date order.

## Statuses

- **accepted**: the code follows it today.
- **superseded**: a later record replaced it. The old file stays, with a line that names the new one.

Nothing is superseded yet. [ADR 0012](0012-a-launch-is-a-row-that-a-pull-job-drives.md) amends [ADR 0006](0006-the-deployment-has-a-service-of-its-own.md) without replacing it: the old file keeps its text and carries two lines that name the change. [ADR 0015](0015-a-deployment-changes-its-model-in-place.md) amends ADR 0004, ADR 0011 and ADR 0012 the same way. A decision that is reversed gets a new record and a new number. The old one is not edited, because the reason it was taken is part of the history.

## Adding a record

Copy the shape of the latest file. Give it the next number, a status, a date and a title that states the decision. Write the options that were really weighed and the cost that was accepted. Leave out a reason that is not on record, and leave out the names of the people who decided.
