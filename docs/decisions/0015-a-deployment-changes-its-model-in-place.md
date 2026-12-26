---
status: accepted
date: 2026-12-25
---

# A deployment changes its model in place, on the machine it has

## Context and problem statement

A deployment that the platform launched served one model for its whole life. To run another one, its owner launched a second deployment: another machine or another wait for the same one, and, because [a name is the model id](0005-a-deployments-name-is-its-model-id.md), another model id in every caller. The question was how a new model takes the place of the old one on a machine that is already there, and what a caller sees while it does.

## Considered options

- **Launch a second deployment.** Not chosen: the callers must change the model id they send, and the files and the engine's image are fetched from the start.
- **Stop the old model, then fetch the new one.** Not chosen: the API would refuse for the whole download.
- **Run both engines at once and move the traffic.** Not chosen: the card must hold both models.
- **Keep the deployment `serving` while its requests are refused.** Not chosen: a state that says the model is served while the API answers errors is confusing.
- **Fetch the new model beside the old one, then switch, under a state of its own.** Chosen.

## Decision outcome

Chosen: the change runs on the machine the deployment has, in phases the pipeline drives ([the change of model](../services/deployment.md#the-change-of-model)). The model id, the keys, the machine, the price and the time limit stay.

- **The old model serves while the new one is fetched.** The agent downloads beside the running engine.
- **The old model finishes its batches first.** A batch that still runs when the new model is ready is finished by the old model, and the switch waits for it. A batch sent meanwhile waits for the new model.
- **No answer is cut.** New requests are refused with 503 `model_switching` and a `Retry-After`. Every request accepted before, the queued ones too, is answered before the old engine stops.
- **A state of its own.** The deployment is `switching_model` from the moment new requests are refused.
- **A new model that cannot serve brings the old one back** (`rolled_back`). Only a way back that fails fails the deployment. A change can be cancelled until the old engine is to stop.
- **The customer's settings travel.** What was set by hand (context, slots, queue) goes to the new model where the model allows it, what was left automatic is calculated again, and a number that could not be kept is remembered for the next change. With no file named, the GGUF file is the one of the try with no numbers of the customer, and the numbers never change it.
- **Money.** Nothing new is rented. The line of the run closes when the old engine is to stop and a new one opens, at the same price, when the change ends, so nothing is billed between the two; what a rented machine costs at the provider runs on.

This changes [ADR 0011](0011-a-machine-is-driven-by-an-agent-that-starts-one-allowed-engine.md): the agent holds one engine and one download, not one slot for both, and it may start an image of a second list, `AGENT_MORE_IMAGES`. It changes [ADR 0012](0012-a-launch-is-a-row-that-a-pull-job-drives.md): a deployment has twelve states, not eleven, and a deployment with an open change is looked at every 5 seconds. It adds a fifth call, `PUT /models/{id}/switching`, to the registry of [ADR 0004](0004-models-registered-while-the-system-runs.md).

### Consequences

- The API of the deployment does not answer during the switch: the answers that are still running, then the stop, the start and the checks of the new engine.
- There is a seventh table, `model_swap`, one open row for a deployment.
- No health watch runs in `switching_model`. A machine that dies while old answers are waited for is found only by its silence ([recorded ceilings](../reference/gaps-ceilings.md)).
- A machine can change its model only when its agent says version 3 and lists an image of the new engine (`machine_too_old`).
- The estimate of when requests are answered again is a constant for `basalt` and for `llamacpp`; for `vllm` it grows with the size of the new model's weights.

## More information

- [Deployment](../services/deployment.md#the-change-of-model) describes the phases, their budgets and the money. The calls are in the [API reference](../api/reference-usage.md#post-organizationsorgdeploymentsnameswap), and by chat they are `deployment_swap` and `deployment_swap_cancel` ([MCP](../services/mcp.md)).
- Related: [ADR 0004](0004-models-registered-while-the-system-runs.md), [ADR 0006](0006-the-deployment-has-a-service-of-its-own.md), [ADR 0011](0011-a-machine-is-driven-by-an-agent-that-starts-one-allowed-engine.md) and [ADR 0012](0012-a-launch-is-a-row-that-a-pull-job-drives.md).
