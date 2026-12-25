---
status: accepted
date: 2026-11-13
---

# Models are registered while the system runs, by a service of their own

## Context and problem statement

A user who rents a GPU must be able to load and test any model without a restart of the platform, so a deploy tool has to register what it has just started. The list of models therefore needs a home that can change at run time.

> **Amended by [ADR 0015](0015-a-deployment-changes-its-model-in-place.md).** A fifth call, `PUT /models/{id}/switching`, marks an entry whose model is being changed, and the next registration of its model id writes it again.

## Considered options

- **A service of its own, `model-service`, with the list in Postgres.** Four internal calls guarded by the shared secret register, read and retire an entry. inference-service follows the list on a timer.
- **The list inside inference-service.** It holds no database, and its request path must not wait for one.
- **A feed by version cursor and a `PUT`.** They add rules where a snapshot and a retire-then-register need none.
- **Zero price rows through a new price endpoint and a trigger migration.** Prices stay out of this step.
- **The engine key in a plain column, or in a mounted file per model.**

## Decision outcome

Chosen: `model-service`. Its four calls are `POST /models`, `GET /models/active`, `GET /models/{id}` and `DELETE /models/{id}`. A model that belongs to an organization is visible to that organization's keys alone. An organization's own model costs nothing per token, by a rule in `Price.at` (a model id that starts with `org-`).

### Consequences

- The list is a snapshot of the active entries, which heals itself after any missed step. A change is a retire and a register, which is also how a GPU rented for part of the day comes back on another address under the same name.
- The engine key is sealed (AES-256-GCM, with the model id as associated data), because inference-service needs it in clear to call the engine.
- The zero price is an invariant of the code. A price row, forgotten or superseded, would not be.
- A restart of inference-service while model-service is down serves the configured models only. This is a recorded gap: [the registry keeps no local copy](../reference/gaps.md).

## More information

- [Model](../services/model.md) describes the service.
- Code: [ModelController.java](https://github.com/carmonaai/back/blob/main/api/model/src/main/java/ai/carmona/model/ModelController.java), [KeyBox.java](https://github.com/carmonaai/back/blob/main/api/model-service/src/main/java/ai/carmona/model/KeyBox.java).
