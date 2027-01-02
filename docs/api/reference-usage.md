# API reference: balance, usage and deployments

What an organization has left, what it used, and how its deployments are doing, and how it launches and stops them. Every route here takes an
access token. Any member of the organization may read: the role does not matter, and neither does the
organization's status. The eight deployment actions (launch, cancel, stop, resume, end, extend, the change of model and its cancel) are for an owner or an admin. A caller who is not a member gets 404, the same as for an organization that does not
exist, and that 404 comes before the service's own checks of your parameters (a value out of range, a rule broken). A value that does not parse, or a missing `from` or `to` on the summary, is refused first, as a 400.

The routes answer `application/problem+json` (see the [overview](index.md#errors)). Every 400 has the code `invalid_request`: a value out of range, a rule broken, a parameter that does not parse (a bad number or time in `limit`, `size`, `bucket`, `from` or `to`) and a parameter the route needs and did not get (`from` on requests and window, `bucket` on window). The one exception is a missing `from` or `to` on the summary route: that is a 400 with `title` and `status` and no `code`. A service behind the one you called that did not answer is a bare 503.

Variables used below: `G` the gateway, `TOKEN` an access token, `ORG` an organization id, `DEP` a deployment name.
Times are ISO-8601 instants in UTC; money is in micro-BRL (1 BRL is 1,000,000).

## GET /billing/organizations/{id}/balance

The prepaid balance.

```bash
curl -s "$G/billing/organizations/$ORG/balance" -H "Authorization: Bearer $TOKEN"
```

| Response field | Meaning |
|---|---|
| `organizationId` | The organization |
| `amountMicroBrl` | What it has |
| `creditLimitMicroBrl` | The credit it may go into |
| `noCredit` | `true` while a `/v1` call that would cost reais is refused with 402. This is the flag the platform reads; the two amounts say what the organization has |

While `amountMicroBrl + creditLimitMicroBrl` is 0 or less, a `/v1` call that would cost reais is refused: a public model, files and batches (under the `prod` profile files and batches are a 404 `not_found` before that). A model the organization registered for itself is still served, and the model list still answers. A launch or a resume of a priced machine is refused on the same condition (402 `insufficient_balance`), and a deployment that is running is stopped by the platform, with the reason `no_credit`, at the debit that reaches it ([Deployments](#deployments)). Credit is added by the
operator, not through the gateway.

## GET /billing/organizations/{id}/ledger

The credit history: what came in and what went out, newest first. Any member of the organization may read it.

```bash
curl -s "$G/billing/organizations/$ORG/ledger?from=2026-12-02T00:00:00Z&kind=token_usage&kind=machine_hours&size=25" \
  -H "Authorization: Bearer $TOKEN"
```

| Query | Rule |
|---|---|
| `from` | Required. An instant, at most 90 days before the moment of the call, and before `to`. Included. An entry older than 90 days cannot be read through this route |
| `to` | Optional. An instant, excluded. Empty, or later than now, means now |
| `kind` | Repeat it to keep several: `top_up`, `grant`, `adjustment`, `refund`, `token_usage`, `machine_hours`. None keeps all. Any other value is a 400 |
| `size` | Default 25. A value over 100 is taken as 100; below 1 is a 400 |
| `cursor` | The `next` of the page before, unchanged. A text that is not one is a 400 |

| Response field | Meaning |
|---|---|
| `rows` | The page, newest first (by `at`, then `id`) |
| `next` | The cursor of the next page, or `null` on the last |
| `from`, `to` | The range the read used |
| `readAt` | The instant of the snapshot. Pages after the first read the same snapshot, so an entry written after the first page never appears in a later one |

| Row field | Meaning |
|---|---|
| `id` | The id of the newest entry of the row, unique per row |
| `at` | The time of that entry |
| `kind` | `top_up`, `grant`, `adjustment`, `refund`, `token_usage` or `machine_hours` |
| `day` | `yyyy-MM-dd` in UTC, for `token_usage` and `machine_hours` only, else `null` |
| `amountMicroBrl` | The amount as stored: credit is positive, spend is negative. For a usage row, the sum of its entries |
| `balanceAfterMicroBrl` | The balance of the whole ledger just after the newest entry of the row. A filter never changes it, and the newest row without a filter is the `amountMicroBrl` of the balance route |
| `entries` | How many ledger entries the row sums, 1 for every kind but the two usage kinds |
| `reference` | `top_up` only: the text stored with the top-up (the payment id and the operator tag). `null` for every other kind |
| `deploymentId` | `machine_hours` only: the deployment the hours belong to. `null` for every other kind |

A usage row is a sum. Token usage is one row per UTC day; machine hours are one row per UTC day and deployment. The two are never mixed, and a day cut by `from` or `to` sums only the entries inside the range. Every other kind is one entry per row. The label of a row is the console's to choose from `kind`; there is no description field. The rows are not a running chain: rows of different usage groups interleave in time, so `balanceAfterMicroBrl` holds per row, not from one row to the next.

A request that needs more than 5 seconds of the database is a 503 with the code `read_timeout`; narrow `from`.

## GET /usage/organizations/{id}/summary

What the organization used in a period, in groups.

| Query | Rule |
|---|---|
| `from`, `to` | Required. Instants, at most 31 days apart. Events are counted by arrival time, `from` included and `to` excluded |
| `groupBy` | `model` (default), `day`, `hour` or `apiKey` |
| `limit` | Default 50. From 1 to 100, and to 745 for `hour`. More groups than `limit` is a 400, never a silent cut |
| `apiKeyId` | Keeps one key's usage. An unknown key, or one of another organization, matches nothing: 200 with an empty list |

```bash
curl -s "$G/usage/organizations/$ORG/summary?from=2026-11-01T00:00:00Z&to=2026-11-08T00:00:00Z&groupBy=day" \
  -H "Authorization: Bearer $TOKEN"
```

200: an array of groups.

| Field | Meaning |
|---|---|
| `group` | The model id, the UTC day (`yyyy-MM-dd`), the UTC hour (the instant it starts at) or the key's id, never the key |
| `inputTokens` | Input tokens, cached ones included |
| `cachedInputTokens` | The part of the input served from the prompt cache |
| `outputTokens` | Output tokens, thinking ones included |
| `reasoningTokens` | The part of the output that engines reported as thinking, already inside `outputTokens` and the price. Null when no request of the group reported it, never 0 |
| `costMicroBrl` | The cost, or null when no price covers the group (the tokens are still reported). A deployment's model, an id that starts with `org-`, is never charged per token: its cost is 0, also while pricing cannot be read |

A day or hour with no usage is not listed. Requests that ended in `error` are left out of the sums.

## Deployments

A deployment is a model that an organization runs on a machine. Members read it. An owner or an admin launches, cancels, stops, resumes, ends and extends it, and changes its model. How a launch becomes a running engine is in [Deployment service](../services/deployment.md) and [ADR 0012](../decisions/0012-a-launch-is-a-row-that-a-pull-job-drives.md), and the machines are in [Run the stack on an own machine](../operations/own-machine.md) and [ADR 0011](../decisions/0011-a-machine-is-driven-by-an-agent-that-starts-one-allowed-engine.md). The five actions and the cancel of a change of model answer 409 `deployment_not_managed` on a deployment the operator made.

| Field | Meaning |
|---|---|
| `id`, `organizationId`, `name` | `name` is what the paths use |
| `modelId` | What callers send as `model`: `org-<organization id>/<name>`, and it never changes |
| `state` | `requested`, `renting`, `downloading`, `starting_engine`, `loading_model`, `checking`, `serving`, `switching_model`, `stopping`, `failed`, `stopped` or `ended`, since `stateSince`. A launch goes through the first six to `serving`; a [change of model](#post-organizationsorgdeploymentsnameswap) goes to `switching_model`. The operator's deployments are `serving`, `stopped` or `ended` |
| `stateReason`, `stateReasonText` | Why the deployment failed, was cancelled, ran out of credit, or was stopped or ended by the platform: a word and its fixed text, from the [table of reasons](#reasons). It stays after the landing. Null when there is none, and after a stop or end the customer asked for |
| `createdAt` | When it was made |
| `machines[]` | The machine of a launch, or the computers the operator declared, in that order: `provider`, `gpuName`, `gpuCount`, `gpuMemoryGb` (of one GPU), `place`, `pricePerHourMicroBrl`. Any field but `provider` may be null. The price is 0 while the machine has none, null on the operator's |
| `loadedModels[]` | What its engines ran, newest first, at most 100: `repository` and `revision` on Hugging Face, `connectedAt`, `stoppedAt` (null while it serves), and `file`, the one file of the repository that ran (a GGUF, such as `UD-IQ4_XS/...-00001-of-00002.gguf`), which tells two lines of one repository and revision apart; null for any other model, for a deployment of the operator's calls and for a line older than the field |
| `declaredModel` | The Hugging Face repository the operator declared when it made the deployment, or null. A deployment that never connected has no `loadedModels` line; a client shows `loadedModels[0].repository`, else this, else `modelId` |
| `spec` | What was asked at the launch, or at the last resume with `settings` (after a [change of model](#post-organizationsorgdeploymentsnameswap), what that kept of it), and what the service chose for what was left out: `repository`, `revision` (the pinned commit), `offerId`, `contextTokens`, `slots`, `queue`, `weightsBytes`, `country`, `engine`, `engineReason`, `settingsOrigin` (`tested` or `automatic`), `file` and `preset` (null when none), and `readsImages` (true when the deployment serves [pictures](reference.md#pictures), else null). `asked` holds only the numbers the customer sent (`contextTokens`, `slots`, `queue`), at the launch or at the last [resume with `settings`](#post-organizationsorgdeploymentsnamecancel-stop-resume-and-end), and after a change of model those of them the new model runs with: `{}` when the service chose all three, null when this is not known (a deployment stored before the field, a preset, or an image, embedding, rerank or speech to text model). A deployment of an image model also has `task` `image` and `image`, the facts of its pictures, and has no `contextTokens`, `slots` or `queue`. One of an [embedding or rerank model](../services/catalog.md#embedding-and-rerank-models) has `task` `embedding` or `rerank` and the object of that name: `window` (the longest text, in tokens), of an embedder `vectorWidth`, and `storedBits` and `runBits` for files stored in 32 bits; it has no `contextTokens`, `slots` or `queue` either. One of a [speech to text model](../services/catalog.md#speech-to-text-models) has `task` `transcription` and `transcription`, always with all four: `maxFileBytes` and `maxSeconds` (the limits of one sound file), `storedBits` and `runBits` (also when both are 16); it has no `contextTokens`, `slots` or `queue`. No other deployment has `task`, `image`, `embedding`, `rerank` or `transcription`. The facts are the preset's for an [image preset](../services/catalog.md#image-presets); for a model [picked by name](../services/catalog.md#image-models-by-name) `preset` is null, and `image` gets `secondsPerPicture` and `measuredOn` (what the check before it served timed, and the card) only once that check has passed. Null on the operator's |
| `costSoFarMicroBrl` | What the deployment has cost since it went live, over all its runs, in micro-BRL: the part debited plus the served time not yet debited, the open run counted as `servedSeconds` counts it. Never below `debitedMicroBrl` |
| `debitedMicroBrl` | What the balance has been debited for it. Equal to `costSoFarMicroBrl` once the meter has caught up, within one slice and one pass: the ledger can lag by that much |
| `servedSeconds` | The time it has served, over all its runs, in whole seconds, the open run counted to now. While the watch misses the engine's health, it is counted to the first missed read, or to what is already debited when that is later; a good read counts it to now again. The miss is noted once the agent has been asked, so a read made in between counts past it, and that comes off once |
| `download` | What is coming in: the model while `state` is `downloading`, the engine's image while it is `starting_engine` and the machine says how far the pull is. Null when nothing is, and in every other state. `doneBytes`, `totalBytes` (for the model, the sum of the files the machine was told to fetch; for the image, 0 while the machine does not know it) and `bytesPerSecond` (null while no speed is measured, never 0; a pull that stands still has none). The time left is the client's to work out |
| `stateLimitSeconds` | How long the state the deployment is in may last, in whole seconds from `stateSince`: the budget of [the state](../services/deployment.md#a-launch), which for `downloading` follows the size of the model, for `starting_engine` grows while the engine's image comes in and for `checking` is five times as long on an image model picked by name. The state can end later than that: a step is judged by when it was due ([a launch](../services/deployment.md#a-launch)). Null for `serving` and `switching_model`, for the landed states, on the operator's deployments and in the first answer of a launch (the 202); a replay and every read carry it |
| `rental` | The money of a rented machine, which stays on a stopped, failed or ended deployment; null on a machine of your own and on the operator's. Amounts are millionths of a US dollar: `pricePerHourMicroUsd` (the whole offer, all its GPUs), `costSoFarMicroUsd` (all the runs of the deployment, each from its rent until its pod was proven gone, or to now) and `maxCostMicroUsd`, the most that comes to: what the deleted runs cost plus what [the platform's own total](../operations/rented-machines.md#the-platforms-own-total) holds for a run not deleted. It is never below the cost; a run not deleted is in it with the grace after its time limit, a margin for the delete; with no run open or to come it equals the cost. The price, `limitAt`, `tier` and `machineRemoved` are the last run's. `limitAt` is when the run [is ended](../operations/rented-machines.md#the-limits-of-a-run). `idleLimitSeconds` is `rental.idle`, the time without a request after which the machine [is stopped](../operations/rented-machines.md#the-limits-of-a-run), and `idleSince` is the time since which a serving deployment has had none (null in every other state, and while a [change of model](#post-organizationsorgdeploymentsnameswap) is open, because the token counters are not read then). `country` is the offer's, `tier` is `on-demand` or `spot`, `machineRemoved` says whether the provider proved the machine gone, and `extendable` whether the run could be given one more hour by [`extend`](#post-organizationsorgdeploymentsnameextend) (the budget is not asked here). While the deployment is `requested` and its run is not written yet, after a launch or a `resume`, `maxCostMicroUsd` has that run in it, at the last price read, for `rental.limit` and the grace. Before the first run there is the price, a cost of 0, and `limitAt`, `tier` and `machineRemoved` are null; a deployment that left `requested` with no run has a maximum of 0 |
| `answerSpeed` | How fast the engine answers one user, [as the platform measured it itself](../services/deployment.md#a-launch) after the last launch, resume or change of model that served: `tokensPerSecond` (one decimal) of one answer from its first text to its last, the thinking of a model that thinks included; `firstTokenMs`, the wait for the first text, the network between the platform and the machine included; and `measuredAt`. A deployment that stopped, failed or ended keeps the figure of its last run. Null while it is not measured, always for an image, embedding, rerank or speech to text model, when the measure could not be made (it is not tried again), after a `resume` or a change of model that ended `done` until the new engine is measured, and on the operator's. One exception: a change of model, in the same run, back to the repository, revision and file the stored figure is of (no other model was measured since) shows that earlier figure as soon as it ends `done`, and keeps it if the new measure fails; `measuredAt` says when it was taken |
| `measuredDownloadMbps` | The download speed the platform measured on the machine of a run it [gave back as too slow](../operations/rented-machines.md#the-limits-of-a-run), in Mbps. Absent from every other answer |
| `swap` | The newest [change of model](#post-organizationsorgdeploymentsnameswap) of the current run, open or ended; null when the run has had none. `phase` is `downloading`, `waiting_batch`, `draining`, `stopping_old`, `starting`, `finishing`, `going_back`, `done`, `failed`, `cancelled`, `rolled_back` or `ended`. `from` and `to` are the two repositories, with ` (file.gguf)` for one GGUF file. `download` is as above, for the new model. `answersRunning` and `batchLinesLeft` are what the old model still has to answer, null while not known. `readyAt` is a guess of when requests are answered again, said only while `state` is `switching_model`. In `going_back` it is the old model that is awaited: its own `switchSeconds`, counted from when the registry was told of the way back, as `model_switching` says it. Until that mark is written `readyAt` counts from the start of `going_back`, and `model_switching` still names the change forward. `reason` says why it did not end as asked. `startedAt`, and `endedAt`, null while it is open |

The three cost fields (`costSoFarMicroBrl`, `debitedMicroBrl` and `servedSeconds`) are null for a deployment the operator made and 0 for a launched one that never went live. On a machine with a price of 0 the seconds count and both amounts stay 0. In a [change of model](../services/deployment.md#the-change-of-model) all three stop counting time from the moment the old engine is to stop until a model serves again. There is no figure for a month and no breakdown by run. How the meter debits is in [Deployment service](../services/deployment.md#what-a-deployment-costs).

The engine's address and key never appear, and neither does a machine's address.

### GET /organizations/{org}/deployments

The organization's deployments, ended ones included, newest first. `page` and `size` as on the [console page](reference-console.md)
(default size 20, a larger one is taken as 100).

```bash
curl -s "$G/organizations/$ORG/deployments" -H "Authorization: Bearer $TOKEN"
```

200: an array of deployments. 400 `invalid_request` for a `page` below 0, a `size` below 1, or a `page` or `size` that is not a number.

### GET /organizations/{org}/deployments/{name}

One deployment, in the same shape.

```bash
curl -s "$G/organizations/$ORG/deployments/$DEP" -H "Authorization: Bearer $TOKEN"
```

200. 404 `deployment_not_found` for a name the organization does not have.

### GET /organizations/{org}/offers

200: the platform's own machines only, each with `id` (what `offerId` takes), `gpuName`, `gpuCount`, `gpuMemoryGb` (of one GPU), `country`, `place`, `pricePerHourMicroBrl` (0 while there is no price) and `available`, which is false while a deployment holds the machine or when the service has had no good answer from it in the last 60 seconds. The service [asks the machines by itself](../services/deployment.md#is-a-machine-there): this request asks none. It never carries a provider name or an address. The [catalog](../services/catalog.md), at `GET /organizations/{org}/catalog/offers`, lists these machines with whether a model fits each, beside the market offers, which are information. An organization in `rental.organizations` finds the [rented offers](../operations/rented-machines.md#what-the-catalog-shows) there, not in this call, and `offerId` takes the `id` of a rentable one too.

### POST /organizations/{org}/deployments/launch

Owner or admin. The header `Idempotency-Key` is required: 1 to 64 printable characters without a space, belonging to the organization.

| Field | Rule |
|---|---|
| `name` | Required. 1 to 64 of `a-z`, `0-9`, `.`, `_`, `-`, from a letter or digit. A name is never used again, even after the deployment ended |
| `repository` | Required. A Hugging Face repository, `owner/name` |
| `revision` | A branch, tag or commit. Left out or empty, the head of `main`. The deployment keeps the commit it resolved to |
| `offerId` | Required. One `id` of the offers |
| `contextTokens` | 256 up to the ceiling of the stack (131072 unless the operator changed it). Left out, the service calculates the context the machine can hold for the model |
| `slots` | Requests run at once, 1 to 64. Left out, the service calculates it: from 1 to 62, from 1 to 8 for a GGUF ([how](../services/catalog.md#what-a-launch-runs)) |
| `queue` | Requests held waiting, 0 to 64, 2 when left out. `slots` plus `queue` is at most 64. Slots that the service calculates give way to the queue, down to 1; slots that were asked for, and the slots of a preset, do not: the sum above 64 is a 400 `invalid_request` |
| `huggingFaceToken` | The Hugging Face token of the owner, for a model that is gated: `hf_` and 20 to 200 letters or digits. A blank string is no token. The service reads the model with it, keeps it sealed in the deployment's row until the deployment ends and sends it to the machine only to download the files ([how it is kept](../architecture/security.md#the-hugging-face-token-of-a-gated-model)). It is never in an answer, an event, a log line or the idempotency hash |
| `file` | One `.gguf` file of the repository: a name or a path of 204 characters or less that ends in `.gguf`, with no `..` segment and no `//`. Kept in `spec.file`, and part of the idempotency hash when sent. A listed file whose header, read before anything is rented, says it is not the model is 422 `model_not_runnable`; a file the lookup passed over (an adapter or draft smaller than the model) is not in the list and is 400 `invalid_request` ([GGUF repositories](../services/catalog.md#gguf-repositories)) |
| `preset` | The name of a preset ([Catalog](../services/catalog.md#presets)): lower-case letters, digits and hyphens, 1 to 64 characters, from a letter or a digit. With it `repository` may be left out, and what is sent for the model, `revision`, `contextTokens`, `slots`, `file` and `huggingFaceToken` is ignored: the pack, the context, the slots and the engine are the preset's. Of an [image preset](../services/catalog.md#image-presets) `queue` is ignored too. Kept in `spec.preset`, and part of the idempotency hash when sent |
| `maxPricePerHourMicroUsd` | The most an hour of a rented machine may cost, in millionths of a US dollar: a positive whole number, anything else is a 400. A rented offer whose price, for all its cards, is above it is 409 `price_changed`, and the body carries that price as `pricePerHourMicroUsd`; an equal price passes. It is a hard limit of the run, not by a cent: it is compared in this call, again [at the rent](../operations/rented-machines.md#what-a-rental-does) before anything is rented, and with what the running pod says it is charged; above it at either of the last two the deployment fails `price_changed`. It is never a price that is charged. Without it the rent allows one cent an hour above the price of the launch, and the running pod one cent more above the price rented at. With a machine of the configuration (`own:`) it is a 400 `invalid_request`: its price is a setting of the stack in reais, not a listing that moves. Part of the idempotency hash when sent |

With [image models by name](../services/catalog.md#image-models-by-name) on, a `repository` of an image model takes no `contextTokens`, `slots` or `file`: each of them is 400 `invalid_request`, and `queue` is ignored. One card must hold it, else it is 422 `model_does_not_fit`. It runs one picture at a time.

With [embedding and rerank models](../services/catalog.md#embedding-and-rerank-models) on, a `repository` of one takes no `contextTokens`, `slots` or `file` either (400 `invalid_request`), and `queue` is ignored. One card must hold it, else it is 422 `model_does_not_fit`. It runs 16 requests at once. With [speech to text models](../services/catalog.md#speech-to-text-models) on, a `repository` of one is taken the same way, and it runs 4 requests at once.

Nothing needs setting. Without `contextTokens`, `slots` and `queue` the model gets what the machine holds, the requests share it, and two more may wait. Long conversations use more of the card's memory, so fewer of them run at the same time; a GGUF sets each slot's share aside at launch instead. The three fields only change that: how long one conversation may be, how many run at once and how many wait.

A field the table does not name, such as a schedule, an idle time, a replica count, a precision, an engine or an image, is a 400. A token, a file or a preset that does not have the shape above is a 400 `invalid_request`, and the answer never repeats it.

```bash
curl -s -X POST "$G/organizations/$ORG/deployments/launch" \
  -H "Authorization: Bearer $TOKEN" -H "Idempotency-Key: $(uuidgen)" \
  -H "Content-Type: application/json" \
  -d '{"name":"chat","repository":"example-org/example-model","offerId":"'"$OFFER"'","contextTokens":8192,"slots":4}'
```

202: the deployment in the state `requested`, with `spec` filled and the header `Location: /organizations/{org}/deployments/{name}`. The same request again under the same key answers 200 with that header and the deployment as it is by then. Poll the deployment or its events until it is `serving` or `failed`.

The checks run in this order, and a refusal leaves nothing behind: role, organization status, body and header, key, name, offer, balance, model. A launch on a rented offer (`lium:`, or one of a [virtual machine](../operations/vm-machines.md#the-offers)) has more checks: who may rent, asked before the offer; the price against `maxPricePerHourMicroUsd` (`price_changed`), right after the offer; the Hugging Face token, asked before the model, and a gated model is refused the same way (`rental_token_refused`); and after the model the cards, the disk and the driver (`rental_requirements`), then the budget (`rental_budget_short`) ([the gates of a launch](../operations/rented-machines.md#the-gates-of-a-launch)). The balance is read only for a machine with a price above 0, and a repeat under the same key answers first. For a chat model the service reads its size from Hugging Face (up to 18 seconds, or 30 for a model that may draft, and longer for a [GGUF repository](../services/catalog.md#gguf-repositories), by the headers it reads; with the token when one was sent) and refuses one that does not fit the machine. A launch the facts check refuses (422, `model_gated` or `model_access_denied`) leaves no row, so its key stays free and the same key can be sent again with a token. The token is not part of what a key stands for: the same key with another token, or none, answers the first row, so a changed token needs a new key. For a chat model the rule counts 1.40 GiB for the engine itself on each card it uses, plus, when it uses only one, 7 % of the card bytes: the weights, 2 bytes less for each 32-bit value counted as run in 16 ([models stored in 32 bits](../services/catalog.md#models-stored-in-32-bits)), and for a [bitsandbytes copy](../services/catalog.md#bitsandbytes-copies) 1.07 times the download (a GGUF, which llama.cpp serves and which is sized on one card, counts 0.50 GiB instead), refuses a number of cards that vLLM cannot split the model over (`gpu_count_not_splittable`), and reads the numbers of the model from the top of its `config.json` or from its `text_config` ([Catalog](../services/catalog.md#does-a-model-fit) has the rule). An image model launched by its repository has a read time and a fit rule of its own ([image models by name](../services/catalog.md#image-models-by-name)).

### GET /organizations/{org}/deployments/{name}/events

The steps of a deployment, oldest first. `after` is the last `seq` the client has (default 0, below 0 is a 400); `size` is the most to return (default 50, a larger one is taken as 100, below 1 is a 400).

200: an array of `seq`, `happenedAt`, `run` (1 for the launch, plus one for each resume), `state`, `code` and `detail`. `code` is one of the [event codes](../services/deployment.md#events). `detail` is null, an id, a reason word, a flag name, `settings_changed` (a `resumed` that changed the context, the slots or the queue) or, for `extended`, the new time limit in UTC, as `20261220T150000Z`. `release_pending` of a rented machine has the detail `removal_unconfirmed`: the provider has not proved the machine gone, so it may still bill it. The one free text is `engine_log`, for an engine that failed before it served: the engine's own exception from its log (for a pydantic error its line and the two after it), or else the last lines of the log, 500 characters at most, with the key masked. For an engine that could not be pulled or started, those lines are what Docker answered, or the agent's own error text when Docker gave no answer (a timeout, a dead socket), the cause last. 404 `deployment_not_found` for an unknown name.

### GET /organizations/{org}/deployments/{name}/gpu

What the GPU card or cards of the deployment's machine show now. Any member reads it, with the refusals of the events read above: no identity header is a 401 with no body, a caller who is not a member gets the 404 first, and a name the organization does not have is 404 `deployment_not_found`. It takes no body and no query.

```json
{"readAt":"2026-12-10T20:00:00.000Z",
 "gpus":[{"index":0,"memoryUsedMib":5123,"memoryTotalMib":8192,"utilizationPercent":37,"temperatureC":61,"powerWatts":142.31}]}
```

200 always, for a member. `gpus` has one object per card, ascending by `index`, and a number the card does not report is `null`. `readAt` is the moment deployment-service took the reading from the machine, in the time format of the events. An empty `gpus` means there is no reading now: the deployment has no engine on a machine (it is asked, ended, stopped, failed or stopping, or its machine is not rented yet), the machine does not answer, its agent is older and has no such route, the engine's container is not running, or `nvidia-smi` could not be run or read. A missing reading is never an error status. The values are the whole card's, not the engine's share, so another process on the card counts. Nothing is stored: the service keeps one answer for 2 seconds per engine, so callers in a loop cost the machine one read in 2 seconds. The machine's side is in [the agent's routes](../operations/own-machine.md#the-agents-routes).

### GET /organizations/{org}/deployments/{name}/fit

Whether the deployment's model fits its machine with other settings, asked before a pause. Any member reads it, with no body. The query takes `contextTokens`, `slots` and `queue`, each optional: the numbers of the `settings` of a [`resume`](#post-organizationsorgdeploymentsnamecancel-stop-resume-and-end), with its ranges and its limit of `slots` plus `queue`. A number left out is chosen by the service.

```bash
curl -s "$G/organizations/$ORG/deployments/$DEP/fit?contextTokens=8192&slots=4" -H "Authorization: Bearer $TOKEN"
```

200: the `fit` object of the [catalog](../services/catalog.md#does-a-model-fit), for the repository, commit and file of `spec`, on the offer of `spec`. A rented deployment whose offer the list does not show (its own pod holds the cards, or the list could not be read) is judged on the machine it has rented: its card, number of cards and memory. When it fits, `contextTokens`, `slots` and `kvCacheDtype` are what a `resume` with the same `settings` runs. The memory of pictures is counted only when the deployment serves them (`spec.readsImages`). It says nothing about price or about whether the machine can be had again after the pause. Every state but `ended` answers, a serving one too, and nothing is written. A gated model whose numbers cannot be read without a token is `cannot_tell` with `needs_access` unless a member of the organization [checked it with a token](../services/catalog.md#check-with-a-token) in the last 30 minutes, naming the commit of `spec.revision`: the token the deployment holds is not used.

| Status | Code | When |
|---|---|---|
| 400 | `invalid_request` | a number out of range, `slots` plus `queue` above 64, or a deployment of a preset, of an image, embedding, rerank or speech to text model, or one the operator made |
| 404 | `deployment_not_found` | the organization has no deployment of this name |
| 409 | `deployment_ended` | the deployment is `ended` |
| 422 | `offer_unknown` | the machine of your own left the configuration, or a rented deployment has no machine to judge on |
| 503 | | Hugging Face gave no usable answer, or no place for the read came free: no body |

A call with no `id-account` is a 401 with no body, and a caller who is not a member gets the 404 of the organization first.

### GET /organizations/{org}/deployments/{name}/swap-check

Whether another model could take the place of the one a deployment serves, on the machine it has. Any member reads it, with no body. It only answers: nothing is written, and the machine is only asked, for its status and, rented and before a change to one of the platform's two vLLM images, for its cards; [the change itself](#post-organizationsorgdeploymentsnameswap) runs the same check again. The query takes `model`, the Hugging Face repository, and optionally `revision` and `file` as a [launch](#post-organizationsorgdeploymentslaunch) takes them.

```bash
curl -s "$G/organizations/$ORG/deployments/$DEP/swap-check?model=Qwen/Qwen3-8B" -H "Authorization: Bearer $TOKEN"
```

200, also for a model that cannot. A number nobody knows, or that a check ended before it reached, is `null`.

| Member | What it says |
|---|---|
| `verdict` | `fits`, `does_not_fit`, or `cannot_tell` when the model's numbers could not be had |
| `reason` | `null` on `fits`, else one word, below |
| `model`, `revision`, `file` | what was asked, resolved: the commit, and for a GGUF repository the file judged (the one asked, else the one a launch with no numbers of its own would pick) |
| `files` | the files of a GGUF repository, as in the catalog's [fit](../services/catalog.md#does-a-model-fit), each judged without the context and slots of `asked` |
| `asked` | the `contextTokens`, `slots` and `queue` the customer set by hand, at the launch or at a resume with `settings`, also those a change of model since could not keep; `null` when none was set, and for a deployment of a preset or of an image, embedding, rerank or speech to text model |
| `now`, `then` | `contextTokens`, `slots`, `queue` and `engine` of what runs and of what would run. The context and slots of `asked` are kept where the new model can take them (a GGUF repository: in the `file` judged), the context before the slots, and its queue always; a context or slots left to the service are calculated for the new model, and a queue nobody set is 2. A number of `then` that differs from the one in `asked` could not be kept: it is remembered, and comes back at a later change to a model that can take it |
| `textOnly` | `true` when the new model reads images and would run as text, because what is asked does not fit with pictures and fits as text ([catalog](../services/catalog.md#what-a-launch-runs)); else null. The other numbers are then those of the run as text, except `files`, which are judged without the context and slots of `asked`, and with pictures unless such a run fits only as text |
| `bytesToDownload` | the weights still to fetch: what the machine's cache already holds of the asked repository is taken off, when that is not the repository that runs now and not a GGUF one. The cache is counted by repository, so of a GGUF repository the whole file counts, also one that is already on the disk |
| `diskFreeBytes` | the free bytes of the model cache, as the machine's agent says them |
| `downloadSeconds` | the weights, and 40 GiB of engine image when the engine changes, at the speed last measured on this rented machine; `null` with no measurement |
| `switchSeconds` | an estimate of the time with no answers, by the new engine: `basalt` 20, `llamacpp` 60, `vllm` 200 plus 5 for each 10^9 bytes of the new model's weights (all of them, also those the machine holds), rounded up to a whole second, and 60 more when the new engine [drafts](../services/catalog.md#what-a-launch-runs) |
| `minutesLeft` | the whole minutes a rented run has left; `null` on a machine of your own |
| `storedBits`, `runBits` | 32 and 16 when the new model is stored in 32 bits and run in 16, whatever the `verdict`, as the [lookup says them](../services/catalog.md#models-stored-in-32-bits); else `null`, also when the model could not be read |

The reasons, in the order they are tried. The first that holds is the answer:

| Reason | When |
|---|---|
| `swap_running` | a change of model of this deployment is open |
| `not_serving` | the deployment is not `serving` |
| `rental_token_refused` | a gated model on a rented machine, to which no token is sent |
| `model_not_runnable` | the `file` asked of a GGUF repository is listed and is not the model by its header. A file the lookup passed over is not listed: the call is 400 `invalid_request` |
| `rental_requirements` | a model that only one card can serve (a GGUF file) on a rented machine of two or more cards, as a launch refuses it. A full disk is `disk_too_small` |
| a word of the catalog's [fit](../services/catalog.md#does-a-model-fit), such as `model_does_not_fit`, `needs_access` or `model_access_denied` | the model cannot run on this machine, or its numbers could not be had. A gated model is read with the token the deployment holds, on a machine of your own only |
| `same_model` | the repository, the commit and, for GGUF, the file are what runs now |
| `machine_too_old` | the machine's agent is older than version `3`, or it lists no image of the engine the model needs, for a [bitsandbytes copy](../services/catalog.md#bitsandbytes-copies) the reference in `engine.bitsandbytes-image` itself |
| `rental_requirements` | rented only, where the new engine would run the image in `engine.image` or `engine.bitsandbytes-image`: the driver of one of the cards does not start it by [the test a launch makes](../operations/rented-machines.md#what-can-be-offered) (`rental.vllm-min-driver`). The driver is read as the [GPU figures](#get-organizationsorgdeploymentsnamegpu) are, and one that cannot be read refuses nothing |
| `disk_too_small` | the free bytes, with those of the cached models not in use and not the new one, are under the download and 5 GiB, plus 40 GiB of engine image where the change would run another image than the one that runs now, also of the same engine (a [bitsandbytes copy](../services/catalog.md#bitsandbytes-copies)). A machine that holds that image already is counted the same. An agent that says no free bytes checks the room itself |
| `too_little_time` | rented only: download and switch, in whole minutes rounded up, and 10 minutes more, are not under `minutesLeft` |
| `model_gated` | a gated model on a machine of your own and the deployment holds no token that opens |

| Status | Code | When |
|---|---|---|
| 400 | `invalid_request` | `model`, `revision` or `file` missing or malformed, a `file` the GGUF repository does not have, or a deployment the operator made |
| 404 | `deployment_not_found` | the organization has no deployment of this name |
| 409 | `deployment_ended` | the deployment is `ended` |
| 409 | `image_swap_refused` | the deployment is of an image model, or the model asked is an image model or the model of an image preset |
| 409 | `task_swap_refused` | the model asked is an [embedding or rerank model](../services/catalog.md#embedding-and-rerank-models) or a [speech to text model](../services/catalog.md#speech-to-text-models) |
| 422 | `offer_unknown` | the machine of your own left the configuration, or a rented deployment has no machine to judge on |
| 503 | `model_facts_unavailable`, or no body | Hugging Face or the machine gave nothing usable |

A call with no `id-account` is a 401 with no body, and a caller who is not a member gets the 404 of the organization first.

### POST /organizations/{org}/deployments/{name}/swap

Owner or admin. Changes the model of a serving deployment on the machine it has: the model id and the keys stay, and the old model goes on serving while the new one is fetched. The body is `{"model": "Qwen/Qwen3-8B"}`, with `revision` and `file` optional, as in the [check](#get-organizationsorgdeploymentsnameswap-check). The check runs again, and the change is opened only where it says `fits`; the new model runs with the numbers of its `then`. 202 with the deployment, whose `swap` is in the phase `downloading`; 200 with it when the open change is of the same model, revision and file and its cancel has not been asked. The event is `swap_started`. The change then runs on its own ([the change of model](../services/deployment.md#the-change-of-model)): it fetches the new model, waits for the open batches (a batch sent while the old model finishes its open batches waits for the new model), moves the deployment to `switching_model`, where new requests are refused with `model_switching`, and waits for the running requests. It then stops the old engine, starts the new one under the same engine id and key, checks it and registers it: the deployment is `serving` again, the change is `done` and the event is `swap_done`. Where the new model cannot serve, the change goes to `going_back`: the old engine is started again, the change ends `rolled_back` and the event is `swap_rolled_back`; where that fails too, the deployment fails. A download that cannot be done ends the change `failed`, and the old model goes on; so does a wait for the open batches that gets no answer about them for 10 minutes (`batches_unreachable`).

| Status | Code | When |
|---|---|---|
| 400 | `invalid_request` | as in the check |
| 403 | `manager_required` | the caller is not an owner or an admin |
| 404 | `deployment_not_found` | the organization has no deployment of this name |
| 409 | `swap_running`, `not_serving`, `machine_too_old`, `same_model`, `too_little_time` | the check's reason of the same word; `swap_running` also when another change was opened meanwhile, and for the model of the open change once its cancel has been asked |
| 409 | `organization_not_active` | the organization is not active, as for a `resume` |
| 409 | `deployment_ended` | the deployment is `ended` |
| 409 | `image_swap_refused` | the deployment is of an image model, or the model asked is an image model or the model of an image preset |
| 409 | `task_swap_refused` | the model asked is an [embedding or rerank model](../services/catalog.md#embedding-and-rerank-models) or a [speech to text model](../services/catalog.md#speech-to-text-models) |
| 422 | the other reasons of the check | `disk_too_small`, `rental_token_refused`, `rental_requirements`, `model_gated` and the words of the fit, also those of a `cannot_tell` |
| 422 | `offer_unknown` | the machine left the configuration, or a rented one on an organization that may no longer rent |
| 503 | `model_facts_unavailable`, or no body | Hugging Face or the machine gave nothing usable |

### DELETE /organizations/{org}/deployments/{name}/swap

Owner or admin, no body. Asks to cancel the open change while the old engine still runs, in the phases `downloading`, `waiting_batch` and `draining`: 202 with the deployment. 200 when the newest change of the run is `cancelled` already. 409 `swap_too_late` in every other phase, and when the run has had no change. The change then ends `cancelled`, with the event `swap_cancelled`, once the machine confirms that the download is gone and, in `draining`, once the registry has the old model again ([the change of model](../services/deployment.md#the-change-of-model)).

### POST /organizations/{org}/deployments/{name}/cancel, stop, resume and end

Owner or admin. Only `resume` takes a body, and it is optional. 202 with the deployment when the call moved it, 200 when it was already there.

| Action | Does | From | 200 when |
|---|---|---|---|
| `cancel` | Ends one that is being made, reason `cancelled` | `requested` to `checking` | `stopping` or `ended` for good |
| `stop` | Stops the engine, frees the machine | `serving`, `switching_model` | `stopping` or `stopped` |
| `resume` | Rents the machine again, as a new run | `stopped` or `failed` | already live, with no other `settings` |
| `end` | Ends it for good | any state but `ended` | `ended` |

From any other state the answer is 409 `wrong_state`, except `stop` and `resume` of an `ended` deployment: 409 `deployment_ended`. The machine is stopped after the answer, so `stopping` lasts a while. `resume` also needs an active organization (409 `organization_not_active`), a free machine (409 `offer_unavailable`) and no release left from the last run (409 `release_pending`). It meets the same balance check as a launch, at the price of the new run (the offer's now, else the last run's): 402 `insufficient_balance` or 503 `billing_unavailable`. A `resume` of a rented deployment may send `{"maxPricePerHourMicroUsd": 2500000}`, with the rule of the launch: when the price of the new run is above it, 409 `price_changed` with `pricePerHourMicroUsd`, and nothing changes. It is the ceiling of the new run, held at the rent and on the running pod like the one of a launch, and a `resume` without it clears the one before. On an own machine the field is a 400 `invalid_request`. A repeat that finds the deployment on its way again is 200, whatever price ceiling it names, when it has no `settings` or the ones in `spec.asked`. `end` of a `stopped` or `failed` deployment goes straight to `ended`.

A `resume` may also send `{"settings": {"contextTokens": 8192, "slots": 4, "queue": 2}}`, each number optional. The new run starts the engine with them; the name, the model id, the repository, the revision, the file and the offer stay. Without `settings` the deployment keeps its numbers. With it, a number left out is chosen by the service, as at a [launch](#post-organizationsorgdeploymentslaunch) without it, so `{}` makes all three automatic again, and a number a change of model could not keep is forgotten. The ranges, the limit of `slots` plus `queue` and the fit check are those of a launch, with the same refusals, except for [pictures](reference.md#pictures): the fit is judged with the pictures the deployment serves (`spec.readsImages`), with no fallback to text. A refusal changes nothing. A gated model is read with the token the deployment still holds; one that no longer opens (the operator changed the engine key seed) counts as none, so a gated model is 422 `model_gated` and a public one goes on without it. An offer the list no longer shows cannot be sized (422 `offer_unknown`), and a deployment of a preset or of an image, embedding, rerank or speech to text model takes no `settings` (400 `invalid_request`). On a deployment already on its way, the answer is 200 when `settings` equals its `spec.asked` and 409 `wrong_state` when it does not.

On a rented machine `stop` deletes the machine with its disk, and `resume` rents again, at the price of that moment and with a new time limit. That `resume` is 409 `wrong_state` after the reason `machine_too_slow`, 422 `offer_unknown` once the organization may not rent, 422 `rental_requirements` when the machine's driver [does not start the image of the new run](../operations/rented-machines.md#what-can-be-offered), and 422 `rental_budget_short` when the spending limit does not hold the price for the time limit and the grace. Its price in reais is 0, so no balance is asked ([limits of a run](../operations/rented-machines.md#the-limits-of-a-run)).

### POST /organizations/{org}/deployments/{name}/extend

Owner or admin. More time for a rented machine whose deployment serves or is changing its model: `{"hours": 2, "limitAt": "2026-12-20T14:00:00.000Z"}`, with `hours` from 1 to 4 and `limitAt` the limit of `rental.limitAt` that the caller shows. 202 with the deployment when this call moved the limit. 200 with the deployment when the stored limit is already `limitAt` plus `hours`, so the same body can be sent again. Compared to the millisecond.

| Status | Code | When |
|---|---|---|
| 400 | `invalid_request` | `hours` outside 1 to 4, no `limitAt`, an organization that may no longer rent, a limit more than 24 hours after the rent, or (only with `rental.extend-past-net` false) an end past the outer one named at the rent |
| 409 | `wrong_state` | neither `serving` nor `switching_model` on a rented machine (also one stopped while the provider was being asked), or a stored limit that is neither `limitAt` nor `limitAt` plus `hours` |
| 409 | `organization_not_active` | the organization is not active. A repeat of a call that already moved the limit is still 200 |
| 422 | `rental_budget_short` | the budget for rented machines does not hold the added hours |
| 503 | `provider_unavailable` | the provider did not confirm the new end. The limit stays, and the same body can be sent again |

The role and the unknown name are answered as for the other actions. [More time](../operations/rented-machines.md#more-time) says why a limit can be refused and what is written first.

### Errors of the deployment calls

Each code has one fixed English text, never a word of a provider, an engine or an exception. A caller who is not a member gets the 404 first. No identity header is a 401 with no body.

| Status | Code | Text |
|---|---|---|
| 400 | `invalid_request` | the request is invalid |
| 402 | `insufficient_balance` | the prepaid balance is used up |
| 403 | `manager_required` | only an owner or an admin of the organization can do this |
| 404 | `deployment_not_found` | no deployment has this name |
| 409 | `organization_not_active` | the organization is not active |
| 409 | `deployment_name_taken` | the organization has a deployment with this name already: a name is not given again, also after the deployment ended |
| 409 | `offer_unavailable` | the machine is not available now |
| 409 | `wrong_state` | the deployment is not in a state where this can be done |
| 409 | `release_pending` | the machine of the last run is still being released, try again later |
| 409 | `deployment_managed` | the platform runs the engine of this deployment, so no engine can be connected to it |
| 409 | `deployment_not_managed` | this deployment was made by the operator, so this can be done only by the operator |
| 409 | `deployment_ended` | the deployment has ended for good |
| 409 | `price_changed` | the machine costs more per hour than the price that was sent, nothing was rented |
| 409 | `swap_running` | a change of the model is running already |
| 409 | `not_serving` | the deployment is not serving |
| 409 | `machine_too_old` | the machine cannot change to this model, its agent is too old or does not allow the engine |
| 409 | `same_model` | the deployment runs this model already |
| 409 | `too_little_time` | the time left on the machine is too short for the change |
| 409 | `swap_too_late` | there is no change of the model that can still be cancelled |
| 422 | `offer_unknown` | no machine is offered under this id |
| 422 | `idempotency_conflict` | this idempotency key was used with another request |
| 422 | `model_not_found` | the model repository was not found or is private |
| 422 | `model_gated` | the model is gated, send the token of an account that has access |
| 422 | `model_not_servable` | the model has no weights or no configuration that the engine can serve |
| 422 | `model_needs_own_code` | the model needs code of its own, which the platform does not run |
| 422 | `model_facts_incomplete` | the configuration of the model does not say enough to size it |
| 422 | `context_too_large` | the context is larger than the model supports |
| 422 | `model_does_not_fit` | the model does not fit the machine at this context |
| 422 | `gpu_count_not_splittable` | the model cannot be split over this number of GPUs |
| 422 | `model_not_runnable` | the model is not one the engine can run, for example a format made for another runtime or a draft model |
| 422 | `model_architecture_unsupported` | the architecture of the model is not supported by the engine versions the platform runs |
| 422 | `model_access_denied` | the model needs access that the token does not give |
| 422 | `model_kind_not_supported` | the platform does not run this kind of model yet |
| 422 | `model_file_form_not_supported` | the model comes in a file form that the platform does not load, such as an adapter, a single checkpoint file or only pickle files |
| 422 | `model_no_chat_template` | the model has no chat template, so it cannot answer a chat |
| 422 | `model_pooling_unknown` | the platform cannot tell how this model turns its output into a vector or a score |
| 422 | `rerank_needs_template` | this reranker needs instructions that the platform does not give yet |
| 422 | `model_english_only` | this speech to text model understands English only, and the platform does not run it yet |
| 422 | `preset_unknown` | the preset does not exist |
| 422 | `preset_not_startable` | the preset cannot be started on this machine |
| 422 | `image_connect_refused` | an image model cannot be connected, launch it from the presets |
| 409 | `image_swap_refused` | the model of a deployment cannot be changed from or to an image model |
| 409 | `task_swap_refused` | a deployment cannot change to or from an embedding, rerank or transcription model |
| 422 | `rental_token_refused` | a rented machine takes no Hugging Face token |
| 422 | `rental_budget_short` | the spending limit for rented machines is used up, nothing was rented |
| 422 | `rental_requirements` | the machine does not meet the requirements for renting (memory, disk, driver, number of cards or price) |
| 422 | `disk_too_small` | the disk of the machine does not hold the new model |
| 422 | `needs_access` | the model is gated and the deployment holds no token that can read it |
| 422 | `architecture_unsupported` | the architecture of the model is not supported by the engine versions the platform runs |
| 503 | `model_facts_unavailable` | the model information could not be read now, try again later |
| 503 | `billing_unavailable` | the balance could not be read |
| 503 | `provider_unavailable` | the provider did not confirm the new end, try again later |

`machine_too_old` is also the answer for a machine that allows a vLLM image but does not list the reference in `engine.bitsandbytes-image`, when the new model is a [bitsandbytes copy](../services/catalog.md#bitsandbytes-copies). The body of `price_changed` also has `pricePerHourMicroUsd`, what the machine costs now. A repository that is not read as an image model, is not a GGUF one and has `model_index.json` (whatever else its tag says) or the tag `text-to-image` is answered `model_not_runnable` where it is no chat model and has a `config.json` and safetensors weights in its root, and `model_not_servable` without them; a [GGUF repository](../services/catalog.md#gguf-repositories) that is not read as an image model is judged by its tag and its file headers instead, so one tagged `text-to-image` is `model_not_runnable`. With [image models by name](../services/catalog.md#image-models-by-name) on, one so tagged with no `config.json` and no `model_index.json` is read as an image model and is `model_file_form_not_supported`. `model_not_runnable` is also the answer for a listed `file` of a GGUF repository whose header says it is no model (a file the lookup passed over is not listed and is 400 `invalid_request`).

### Reasons

`stateReason` is one of these words and `stateReasonText` its text. A client shows the text for a word it does not know: a reason can be added later. `batches_unreachable` is only ever the `reason` of a [change of model](#post-organizationsorgdeploymentsnameswap), never a `stateReason`.

| Reason | Text |
|---|---|
| `offer_gone` | the machine is no longer offered |
| `machine_busy` | the machine is in use by something else |
| `machine_unreachable` | the machine did not answer |
| `image_not_allowed` | the machine refused the engine image |
| `engine_failed` | the engine failed to start |
| `renting_timeout` | the machine took too long to be ready |
| `starting_timeout` | the engine took too long to start |
| `loading_timeout` | the model took too long to load |
| `checking_timeout` | the checks before going live took too long |
| `check_health` | the engine did not report healthy |
| `check_models` | the engine does not serve the expected model |
| `check_completion` | the engine did not answer a test request |
| `check_metrics` | the engine does not publish the metrics the platform needs |
| `registry_refused` | the platform could not register the engine |
| `engine_lost` | the engine stopped answering while the deployment was live |
| `machine_lost` | the machine stopped answering while the deployment was live |
| `cancelled` | the deployment was cancelled |
| `organization_closed` | the organization was closed |
| `operator_ended` | the platform ended this deployment |
| `operator_stopped` | the platform stopped this deployment |
| `no_credit` | the prepaid balance ran out |
| `download_failed` | the model could not be downloaded |
| `download_timeout` | the model took too long to download |
| `model_access_denied` | the model needs access that the token does not give |
| `machine_disk_full` | the machine has no room for the model |
| `machine_memory_short` | the machine has too little memory for the model |
| `machine_outdated` | the agent on the machine is too old for this launch |
| `time_limit` | the time limit of the rented machine ended and it was deleted |
| `idle_timeout` | the deployment had no request for the time allowed and the rented machine was deleted |
| `price_changed` | the machine costs more than the price it was launched at, so it was not kept; if it had already started, the minutes until its deletion were charged |
| `budget_short` | the spending limit for rented machines is used up |
| `machine_taken` | the provider took the rented machine out of service |
| `machine_too_slow` | the rented machine downloaded the model too slowly and was deleted |
| `batches_unreachable` | the platform could not ask for the open batches, so the model was not changed |
| `image_does_not_fit` | the model did not fit in the memory of the card when it made a picture |
| `image_too_slow` | the model took too long to make one picture |
| `check_vectors` | the engine answered a test request with wrong vectors or scores |
| `check_transcription` | the engine answered the test sound with no text |

A price above the `maxPricePerHourMicroUsd` of the [launch](#post-organizationsorgdeploymentslaunch) or the last resume is
`price_changed` too, with the same text. For an embedding, rerank or speech to text model, `check_metrics` also means that
the engine counted no prompt token for the check's request.

## Requests of a deployment

### GET /usage/organizations/{org}/deployments/{name}/requests

The deployment's requests, newest first, as records the organization can read. Requests that came from a batch are
left out. A name the organization does not have has no rows: 200 with an empty page.

| Query | Rule |
|---|---|
| `from` | Required, at most 90 days back, before `to` |
| `to` | Optional. A `to` in the future is taken as now |
| `state` | `ok`, `error`, `cancelled` or `refused`, given once or several times. None means all |
| `apiKeyId` | One key. An unknown key matches nothing |
| `minDurationMs`, `maxDurationMs` | Bounds on the duration, both ends included |
| `size` | Default 25. A size over 100 is taken as 100; below 1 is a 400 |
| `cursor` | The `next` of the page before. A text only this service reads; one it cannot read is a 400 |

A request is in the range by the start of its clock, `from` included and `to` excluded. Pages go towards older rows.

```bash
curl -s "$G/usage/organizations/$ORG/deployments/$DEP/requests?from=2026-11-30T00:00:00Z&state=error&size=10" \
  -H "Authorization: Bearer $TOKEN"
```

200:

| Field | Meaning |
|---|---|
| `rows[]` | The requests (below) |
| `next` | The cursor of the next older page, null when none is older |
| `from`, `to`, `readAt` | The range used (`to` is now when you left it out or sent a later one), and the server's time |
| `refusalsCapped` | On the first page of a range: `true` when a clock minute of it reached the limit of refusal records, so some refusals have no row. Null on a page fetched with a cursor |

A row is a request record (`state` `ok`, `error` or `cancelled`) or a refusal record (`state` `refused`, a request
turned away before the engine). A value a request does not have is null, never 0.

| Row field | Meaning |
|---|---|
| `requestId` | The id, the `X-Request-Id` the answer carried |
| `startedAt`, `endedAt` | Whole milliseconds |
| `state`, `httpStatus` | The outcome, and the HTTP status the client got (null when the client left before any answer). One exception: a [transcription](../services/inference.md#a-request-to-transcribe) that the engine refused with a 4xx and an `error` object (not 401 or 403) has the engine's status here and `engine_rejected` as `errorCode`, while the client got 400 `invalid_request` or 413 `request_too_large` |
| `errorCode`, `finishReason` | Codes only |
| `apiKeyId`, `streamed` | The key used, and whether the request streamed |
| `inputTokens`, `cachedInputTokens`, `outputTokens`, `reasoningTokens` | As in the summary. Null on a refusal |
| `durationMs` | Total time |
| `ttftMs`, `firstAnswerTokenMs`, `thinkingMs` | Only for a streamed request |
| `generationMs`, `tpotMs`, `generationSpeed` | Time generating, milliseconds per output token (two output tokens or more), and tokens a second |
| `stages[]` | The time breakdown: `stage` (`gateway`, `receiving`, `queue_wait`, `first_output`, `generation`, or `engine` for a request that did not stream), `startMs`, `endMs` from the start of the request, and the engine's own `engineQueueMs`, `enginePrefillMs`, `engineGenerationMs` and `remainderMs` when the engine reported them |

### GET /usage/organizations/{org}/deployments/{name}/requests/{requestId}

One request, as the row the list shows, among the 90 days of records kept.

```bash
curl -s "$G/usage/organizations/$ORG/deployments/$DEP/requests/$REQUEST_ID" -H "Authorization: Bearer $TOKEN"
```

200: the row. 404 `request_not_found` when no record has that id for that deployment of that organization (also for a
batch line or another deployment's request).

Two 503s come from the read. `read_timeout`: a statement took over 5 seconds. `server_busy`, with `Retry-After: 2`: four
reads of the service are already running. `server_busy` applies to the list and the window as well; `read_timeout` does
not apply to the window, which reports a cut part as `timeout` in `notComputed` inside a 200.

## GET /usage/organizations/{org}/deployments/{name}/window

The deployment's numbers over a stretch of time, cut into buckets.

| Query | Rule |
|---|---|
| `from` | Required, at most 90 days back, before `to` |
| `to` | Optional; a future `to` is taken as now. The range is at least 300 seconds |
| `bucket` | Required. Seconds: 60, 300, 900, 3600, 7200, 21600 or 86400. The range holds at most 120 buckets, counted from `from` (send a `from` on a boundary of your own clock) |

A name the organization does not have is a window of zero counts, not a 404. A value out of range, a `bucket` or time that does not parse, and a missing `from` or `bucket` are all 400
`invalid_request`.

```bash
curl -s "$G/usage/organizations/$ORG/deployments/$DEP/window?from=2026-11-30T09:00:00Z&to=2026-11-30T10:00:00Z&bucket=300" \
  -H "Authorization: Bearer $TOKEN"
```

200 whenever the caller is a member and the parameters are right, even if a part could not be computed:

| Field | Meaning |
|---|---|
| `from`, `to`, `bucketSeconds`, `computedAt` | The range used, the bucket, and when the numbers were computed |
| `totals` | The window's numbers: `requests`, `ok`, `error`, `cancelled`, `timeouts`, `httpStatuses` (count by status; `no_answer` for a client that left first), `requestsPerSecond`, `requestsPerMinute`, `errorRate` (0 to 1), and `duration`, `queueWait`, `ttft`, `tpot`, `prefill`, `generation`, `generationSpeed`, each with `p50`, `p95`, `p99` (each group has an `avg` key: a number for `duration` and `queueWait`, null for the others), `throughput` (`output`, `input`, `total` tokens a second), `inputTokensPerRequest`, `outputTokensPerRequest` |
| `series[]` | One entry per bucket from `from`: `start`, `partial`, `requests`, `requestsPerMinute`, `errors`, `durationP50`, `durationP95`, `ttftP50`, `ttftP95`, `outputThroughput`, `refused`, `refusedCapped`, `peakConcurrency` |
| `concurrency` | The window's peak concurrency |
| `refused` | The Refused count: `total`, `byCode` and `capped` (`true` makes the total a floor) |
| `previousTotals`, `previousRefused` | The same numbers for the stretch of equal length that ends at `from`. `previousTotals` also holds that stretch's two ends in `from` and `to` (both are null inside `totals`). `previousRefused` has `total` and `capped` and a null `byCode` |
| `notComputed` | An object from the name of each part that is null to the reason: `over_limit` (more than 1,500,000 request records in the window), `beyond_retention` (the previous window starts before the 90 days kept), `timeout`, or `failed`. Empty when nothing is missing |

Times are in milliseconds, and the percentiles are over the requests that ended `ok` and have the value. What has
nothing to be computed from is null, never 0; the counts and rates of a window with no request are 0. A batch line
is in no number. The Refused count is best effort: a 0 means none was recorded.

## GET /usage/organizations/{org}/deployment-requests

The request count and the series of every deployment of the organization over one range, in one read. The list of
deployments uses it to draw a sparkline and a total on each row without one window call per deployment.

| Query | Rule |
|---|---|
| `from`, `to`, `bucket` | The rules of the window above, word for word: `from` required and at most 90 days back, `to` optional, the range at least 300 seconds, `bucket` one of the seven lengths, at most 120 buckets counted from `from` |

Any member of the organization may call it; a caller who is not a member gets the same 404 as on the window, before any
parameter is looked at. A broken rule is a 400 `invalid_request`, and a call with no account is a bare 401.

200 whenever the caller is a member and the parameters are right:

| Field | Meaning |
|---|---|
| `from`, `to`, `bucketSeconds`, `computedAt` | The range used, the bucket, and when the numbers were computed |
| `items[]` | One entry for each deployment that has a request in the range, most `requests` first and then by `name`: `name` (the deployment's name), `requests` (the count over the range, the sum of the series) and `series[]` with `start` and `requests` for every bucket of the range, an empty bucket with 0. Null when the read could not be computed |
| `notComputed` | Empty when `items` is there. Otherwise `{"all": reason}`: `over_limit` (more than 1,500,000 request records of the organization's deployments in the range, or more than 60,000 rows of deployment and bucket), `timeout` or `failed` |

A deployment with no request in the range is not listed: when `notComputed` is empty, a name that is missing is a count of 0. A
deployment that has been ended is listed while its records last (90 days). The read is all or nothing, so a number that was not
computed is never a 0. A batch line and a refused request are in no count, as in the window's totals. The read takes one of the same
four permits as the list and the window, and is refused at once with a 503 `server_busy` and `Retry-After: 2` when none is free; a
statement cut at the 5 second cap is `timeout` inside a 200, never a `read_timeout`.

```bash
curl -s "$G/usage/organizations/$ORG/deployment-requests?from=2026-12-08T00:00:00Z&to=2026-12-09T00:00:00Z&bucket=7200"   -H "Authorization: Bearer $TOKEN"
```

## Codes of these routes

| Status | `code` | Where |
|---|---|---|
| 400 | `invalid_request` | A value out of range, a rule broken, or a parameter that is missing or does not parse (`limit`, `size`, `bucket`, `from`, `to`) on a usage or deployment read. Only a missing `from` or `to` on the summary is a 400 with no `code` |
| 404 | `deployment_not_found` | One deployment |
| 404 | `request_not_found` | One request |
| 503 | `read_timeout` | The list of a deployment's requests, one request and the credit history |
| 503 | `server_busy` | The list, one request, the window and the deployment requests |

A 404 for a caller who is not a member has no code.
