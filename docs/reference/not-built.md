# What is not built

**The things the backend does not do, and the things it was decided to leave out. [Known gaps](gaps.md) ranks the rest.**

This page is a list, not a plan. It holds two kinds of entry: what the request-records work left open, and what was ruled out of scope on purpose. Each line says what the code does today.

## Left open by the request-records work

The records and the numbers built on them are described in [ADR 0007](../decisions/0007-request-records-live-in-the-usage-events-table.md) and [ADR 0008](../decisions/0008-refusal-records-are-kept-apart-and-best-effort.md). These parts were not specified:

- **Retention per organization.** Request records are kept 90 days for everyone (`PartitionJob.RETENTION_DAYS`). The retention periods of the rest of the data wait for a decision.
- **Batch lines in the request list.** A batch line is stored with the mode `batch` and keeps its batch's creation time as its start, so the reads leave it out: a line with no passed-on moment is a batch line (`UsageRepository`, `BATCH_LINE`). Showing them needs a mark of their own and their true start.
- **Calls to a public model.** The list and the lookup by id are read by deployment name, and the index is on model id and start time. A call an organization makes to a public model belongs to no deployment, so it has no list.
- **A mark for numbers that come from a simulated engine.** Nothing on a record or a number says that the engine that answered was the simulator.
- **Refusals made before the deployment is known.** The gateway's own refusals (401, 402, 403 and its 429) and inference-service's before it finds the model leave no record. Only a refusal made after the model was found, for an organization's own model, gets one, and only 15 error codes qualify (`RefusalRecords`).
- **Credit before model.** An organization with no credit gets a 402 on every key before the gateway reads which model is called, so it cannot call its own model ([gap 44](gaps.md)).
- **A first password without a console.** An operator can open a verified account with a password nobody knows (`AccountService.provision`); the customer then sets one through the password-reset link, and no page in this repository takes that link.
- **Windows over the record limit.** A window that holds more than 1,500,000 request records is refused with `over_limit` and nothing is computed from part of it (`carmona.usage.numbers.record-limit`). The next step is hourly sums, which would make the percentiles approximate.
- **More from the request list.** It pages by a cursor and filters by state, API key and duration. It has no total count, no other sort order and no filter by HTTP status or error code, because its one index serves model id and start time, and each of those would read the whole range.

## Left out on purpose

- **Prompt and answer text.** No record holds the text of a request or an answer: a record has ids, the status and the moments the request reached. Storing text would reverse a recorded decision and needs a legal review first.
- **Tracing.** There is no tracing library and no collector. The request id is the key that ties one request together across the logs.
- **Cost per request.** The price of a model an organization registered itself is 0 per token (`Price`, ids that start with `org-`). A deployment on a machine priced above 0 is debited for the seconds its engine serves and shows its cost ([Money](../data/money.md), [Deployment](../services/deployment.md)); a machine priced 0 is never debited.
- **More than one loaded model per deployment.** A deployment's name is its one model id ([ADR 0005](../decisions/0005-a-deployments-name-is-its-model-id.md)).
- **Grouping deployments into a project.**
- **A schedule or idle minutes for a launch.** A launch body that carries `schedule` or `idle` is a 400, and nothing stores either or starts or stops a deployment by the clock.
- **A rented machine that looks after itself.** The service can offer, rent, reach and delete a machine of a rental provider ([rented machines](../operations/rented-machines.md)), and nobody may rent by default. Not built: the service ends no rental at its time limit (the provider is only asked to delete the pod after it), for want of requests, or because the model downloads too slowly, so `time_limit`, `idle_timeout` and `machine_too_slow` are never written; the watch of a serving deployment asks the agent only after the engine misses, so an agent that stops answering ends nothing by itself, and a machine the provider takes away while the deployment serves is not told apart (it ends as `machine_lost` after the watch's ten misses); a rental cannot be extended. And none of it has run against the real provider yet.
- **After zero credit.** A deployment stopped for credit stays `stopped` until the customer resumes it: nothing restarts it after a top-up. There is no floor under the balance, no warning before zero, no stop of the organization's other deployments at the first `noCredit`, and no cap on the unbilled time while billing is down. At zero credit the gateway also answers 402 to every key, so the customer's own deployment is unreachable, stopped or not ([gap 44](gaps.md); [Money](../data/money.md#stop-at-zero-credit)).
- **More than one engine for a launch, and a choice of precision.** A launch runs one engine on one machine. It has no replica count and no precision, and the engine's settings are the platform's.
- **Gated models without access, models that need code of their own and models the engine cannot run.** A launch of a gated model with no token is refused (`model_gated`), and so is one with a token the hub refuses (`model_access_denied`); a token the hub accepts lets it go on. A launch also refuses the other two (`model_needs_own_code`, `model_not_runnable`, `model_architecture_unsupported`).
- **A recording of real vLLM responses to test the simulator against.** [ADR 0002](../decisions/0002-gpu-engines-only-simulator-for-dev-and-ci.md) asks for it. No recorded fixtures exist; the vLLM engine on the GPU overlay is the ground truth.
