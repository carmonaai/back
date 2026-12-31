---
status: accepted
date: 2026-11-12
---

# A model is an entry of settings, and nothing in the backend is named after one model

## Context and problem statement

The backend was first sized around one model and one public alias. The goal is that a user who rents a GPU can load and test any model, optimized or not, and that the popular models are optimized later, once usage shows which they are. The first worked example, a model with a context window of 1,048,576 tokens and reasoning that is always on, could not be carried by the launch settings: one 4 MB body limit for everything, one 30 s wait for the first event, one set of tiers, and a `reasoning_effort` that was ignored.

## Considered options

- **A model is an entry of `carmona.inference.models`; every limit that depends on a model or its hardware can be set per model, with the global value as the fallback.**
- **A profile per model in code.** That is code per model, the opposite of the goal.
- **Guessed defaults for slots, queue and prefill.** Against the rule that they are measured.
- **A model list that changes while the system runs, in the same step.** It needs a home for the list and a protected internal call, so it became the next step ([ADR 0004](0004-models-registered-while-the-system-runs.md)).

## Decision outcome

Chosen: the first option. A model nobody has measured can still be added with the safe settings. The service refuses to start when a model leaves out one of the four values it cannot guess (a chat model's context window and maximum output, slots and queue), instead of guessing them. This supersedes the launch decisions of one model and one public alias for what the backend can serve: the public name is a field of an entry.

### Consequences

- Adding a model is a settings change. [Adding a model](../services/inference-add-a-model.md) is the how-to, and [Configuration of inference-service](../operations/configuration-inference.md#the-model-entry) lists every field of an entry.
- The limits that stay global (the health gate, the contract check and `admission-wait`) are recorded as [known gaps](../reference/gaps.md).

## More information

- Code: the `Model` record in [InferenceProperties.java](https://github.com/carmonaai/back/blob/main/api/inference-service/src/main/java/ai/carmona/inference/InferenceProperties.java).
