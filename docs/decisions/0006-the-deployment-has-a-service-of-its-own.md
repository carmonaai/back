---
status: accepted
date: 2026-11-14
---

# A deployment has a service of its own

## Context and problem statement

A deployment keeps what the model registry does not: the machines the operator declared, one line for each loaded model, and a state (serving, stopped or ended). The question was where that lives.

> **Amended by [ADR 0012](0012-a-launch-is-a-row-that-a-pull-job-drives.md).** A deployment that the platform launches has ten states, from `requested` to `serving`, then `stopping`, `failed`, `stopped` and `ended`. The three states above are the ones of a deployment that the operator connects by hand.

## Considered options

- **A service of its own, `deployment-service`, with the library `deployment` and the schema `deployments`.**
- **A second table in `model-service`.** This was the recommendation. It means fewer repositories and one call, with a unit of an organization living inside the registry.

## Decision outcome

Chosen: a service of its own, against the recommendation. The registry stays the only place that keeps the engine's address and key. deployment-service passes them on and keeps none.

> **Amended by [ADR 0012](0012-a-launch-is-a-row-that-a-pull-job-drives.md).** For a deployment that the platform launches, deployment-service reads the engine's address from its own configuration and derives the engine's key each time it needs it. It stores neither in its database. The sentence above still holds for the operator's connect.

### Consequences

- Every connect is two calls (the registry, then the row). A call that failed between them is finished by the same call again.
- Cost accepted: two more repositories, `deployment` and `deployment-service`.

## More information

- [Deployment](../services/deployment.md) describes the service. [Service boundaries](../architecture/boundaries.md) lists the modules.
- Related: [ADR 0004](0004-models-registered-while-the-system-runs.md) and [ADR 0005](0005-a-deployments-name-is-its-model-id.md).
