---
status: accepted
date: 2026-11-14
---

# The internal-secret guard is copied, not shared, and a check keeps the copies equal

## Context and problem statement

Eight services hold a copy of the `InternalToken` class, which guards their internal endpoints with a shared secret (account, auth, batch, billing, deployment, model, organization and usage). The decision was taken when there were five; deployment-service, batch-service and usage-service have since joined with a sixth, a seventh and an eighth copy. inference-service reads the secret with a class of its own, `InternalSecret`: it sends the secret to usage-service and model-service, and it checks it on its one internal route, `GET /internal/in-flight`. Some literals must also be spelled alike in more than one module: the secret's header and line, the Valkey key names, the API key alphabet and prefix, the identity headers, and the shape of a model id. The architecture review asked for a shared module.

## Considered options

- **A shared module.** It breaks the recorded rule that a library holds a Feign interface and its records and no behaviour. A change of that rule would be an architecture decision of its own.
- **Copies, kept equal by a check that CI runs.** `docker/check-copies.sh` fails when the copies differ in anything but the imports of the callees and the `CALLEES` set, and it pins the literals that two modules must spell alike. `docker/check-copies-guards.sh` breaks one thing at a time in a scratch copy and proves that each guard fails.

## Decision outcome

Chosen: no shared module, and the check. The class had not been edited since the rename of 2026-10-15, so drift was a risk and not a daily cost. The check turns drift into a loud failure in seconds instead of a 401 somewhere in the smoke test. The comment in each copy names the check.

### Consequences

- The check reads source files only: no stack, no Docker, no build. CI runs it in its own job, `checks`, which does not wait for the build.
- It has two named ceilings: it does not see a rename inside a file that keeps another occurrence of the literal, and in the copies the range of the callees may differ in anything.
- The same review decided to leave other points alone, and they stay recorded in [Decisions](../reference/decisions.md): a null tier still throws in three places ([known gaps](../reference/gaps.md)), and `AuthService` keeps its shape.

## More information

- Code: [check-copies.sh](https://github.com/carmonaai/back/blob/main/docker/check-copies.sh).
- [CI and shipping](../operations/ci.md) lists the steps of the workflow.
