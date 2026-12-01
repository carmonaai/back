---
status: accepted
date: 2026-11-14
---

# A deployment's name is its model id, and never changes

## Context and problem statement

An organization's deployment serves a model that may be swapped, stopped and connected again. What callers type in `model` must not change when that happens.

## Considered options

- **The name is the model id: `org-<organization id>/<name>`, never renamed, unique in the organization for ever.** One loaded model at a time.
- **A name that follows the model.** A new id at each swap: every caller changes and the history splits.
- **A rename call.**

## Decision outcome

Chosen: the first option. An ended deployment keeps its name, so a name is never given to another deployment. The name follows the registry's rule for the name part of a model id.

### Consequences

- The loaded model can be swapped, stopped and connected again without the callers changing anything and without giving up the machines.
- The same id is the key of every record of the deployment's requests. usage-service builds it from the path (`UsageService.modelId`), so a path names the records it may read and no other service is asked.
- `GET /v1/models` shows the name, not what is loaded.
- More than one loaded model per deployment would need a second naming level.

## More information

- [Deployment](../services/deployment.md) describes the service.
- Code: [UsageService.java](https://github.com/carmonaai/back/blob/main/api/usage-service/src/main/java/ai/carmona/usage/UsageService.java).
