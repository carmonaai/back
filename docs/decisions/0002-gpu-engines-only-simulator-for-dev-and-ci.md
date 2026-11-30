---
status: accepted
date: 2026-10-14
---

# Engines are GPU-only; development and CI run a simulated engine

## Context and problem statement

A CPU engine (llama.cpp with a small model) existed so the default stack and CI could run a real model without a GPU. Carmona will never serve from CPU, and a second engine contract has a cost: usage only at the end of a stream, and a prompt counter that excludes cache hits.

## Considered options

- **Keep llama.cpp as the development and CI engine.** Real tokens, but it is a second engine contract, and it cannot show fleet behaviour at the scale the platform has to prove.
- **Remove it; run a simulated engine by default and vLLM only on a GPU overlay.** The simulator is `llm-d-inference-sim`.

## Decision outcome

Chosen: remove the CPU engine. The default compose stack, the smoke test and the load drills use the simulated engine. The real vLLM engine runs only on the GPU overlay (`docker/compose.gpu.yaml`), where it serves as ground truth for the simulator.

### Consequences

- The simulator has to match vLLM's contract wherever the code depends on it: usage in streams, the token counters for the hourly reconciliation, the metric names that are scraped. The decision asks for real vLLM responses and metrics to be recorded as fixtures and for the simulator to be tested against them, so the two cannot drift apart unnoticed.
- The llama-specific code paths are gone: the engine kind `llama`, the estimated usage of a cancelled CPU stream, the reconciler's llama counter handling, the CPU compose profile and the scripts that assumed it.
- Numbers measured on the simulator prove the pipeline, not the speed of any card.

## More information

- Date: the first commit on `main` that names this decision is from 2026-10-14, in the pass that removed the CPU engine.
- Code: the engine is vLLM, always ([InferenceProperties.java](https://github.com/carmonaai/back/blob/main/api/inference-service/src/main/java/ai/carmona/inference/InferenceProperties.java)).
- [Running it locally](../operations/running.md) says what the default stack runs.
