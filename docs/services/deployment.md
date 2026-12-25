# Deployment

## What it is

`deployment-service` owns the `deployments` schema and keeps an organization's serving units: a name, a state, the machine and, one
line for each connect or launch, what its engines loaded. A unit comes in two ways. The operator connects an engine that already runs,
through the service's internal calls. Or an owner or an admin of the organization launches a model on a machine of the offers, and the
service starts the engine, checks it and registers it itself ([A launch](#a-launch)). Any member reads the deployments through the
gateway. The engine's address and key are not kept here: [model-service](model.md) is the only place that holds them. The operator hands
them over at a connect. For a launch the service derives the key from a seed and takes the address from its configuration.

A model and a deployment are not the same thing. A model is the name a caller sends in `model`, kept as a registry entry in model-service. A deployment is an organization's serving unit (machines plus the loaded model) in deployment-service, and its name is the model id `org-<organization id>/<name>`: one deployment is one owned model, and the loaded model behind it can change.

<figure class="cmn-figure">
<div class="cmn-flow" markdown="0">
<svg viewBox="0 0 760 310" role="img" aria-labelledby="dep-title" aria-describedby="dep-desc"
     xmlns="http://www.w3.org/2000/svg">
  <title id="dep-title">An engine connected to a deployment, and a member reading it</title>
  <desc id="dep-desc">The operator connects an engine with a call to deployment-service. The service registers the model id with
  model-service, then writes its own row: the state serving and a line for what was loaded. A member of the organization reads the
  deployment through the gateway, and the service first asks organization-service whether the caller is a member.</desc>
  <defs>
    <marker id="dep-arrow" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="6" markerHeight="6" orient="auto-start-reverse"><path class="cmn-arrow" d="M0 0 L10 5 L0 10 z"/></marker>
  </defs>
  <!-- Hops in reading order: the connect, the registration, the row, the member's read, the membership check. -->
  <g id="dep-hops">
    <path id="dep-hop1" class="cmn-link cmn-link--flow cmn-dash" d="M140 68 H224" marker-end="url(#dep-arrow)"/>
    <path id="dep-hop2" class="cmn-link cmn-link--flow cmn-dash" d="M374 68 H514" marker-end="url(#dep-arrow)"/>
    <path id="dep-hop3" class="cmn-link cmn-link--flow cmn-dash" d="M299 200 V236" marker-end="url(#dep-arrow)"/>
    <path id="dep-hop4" class="cmn-link cmn-link--accent cmn-dash" d="M140 178 H224" marker-end="url(#dep-arrow)"/>
    <path id="dep-hop5" class="cmn-link cmn-link--accent cmn-dash" d="M374 178 H514" marker-end="url(#dep-arrow)"/>
  </g>
  <g class="cmn-node cmn-node--entry cmn-node--soft" id="dep-operator" aria-labelledby="dep-operator-label"><rect x="20" y="40" width="120" height="56" rx="10"/><text id="dep-operator-label" x="80" y="60">Operator</text><text class="cmn-sub" x="80" y="78">curl and the secret</text></g>
  <g class="cmn-node cmn-node--flow" id="dep-service" aria-labelledby="dep-service-label"><rect x="224" y="40" width="150" height="160" rx="10"/><text id="dep-service-label" x="299" y="110">deployment-service</text><text class="cmn-sub" x="299" y="130">one name, one state,</text><text class="cmn-sub" x="299" y="146">one open line</text></g>
  <g class="cmn-node cmn-node--flow" id="dep-model" aria-labelledby="dep-model-label"><rect x="514" y="40" width="170" height="56" rx="10"/><text id="dep-model-label" x="599" y="60">model-service</text><text class="cmn-sub" x="599" y="78">the registry: address, key</text></g>
  <g class="cmn-node cmn-node--flow" id="dep-db" aria-labelledby="dep-db-label"><rect x="224" y="236" width="150" height="56" rx="10"/><text id="dep-db-label" x="299" y="256">Postgres</text><text class="cmn-sub" x="299" y="274">schema deployments</text></g>
  <g class="cmn-node cmn-node--soft" id="dep-gateway" aria-labelledby="dep-gateway-label"><rect x="20" y="150" width="120" height="56" rx="10"/><text id="dep-gateway-label" x="80" y="170">Gateway</text><text class="cmn-sub" x="80" y="188">a member's GET</text></g>
  <g class="cmn-node cmn-node--soft" id="dep-organization" aria-labelledby="dep-organization-label"><rect x="514" y="150" width="170" height="56" rx="10"/><text id="dep-organization-label" x="599" y="170">organization-service</text><text class="cmn-sub" x="599" y="188">is the caller a member?</text></g>
  <circle class="cmn-packet cmn-travel" r="5" style="offset-path: path('M140 68 H224'); --cmn-travel: 1.0s; --cmn-delay: 0s;"></circle>
  <circle class="cmn-packet cmn-travel" r="5" style="offset-path: path('M374 68 H514'); --cmn-travel: 1.1s; --cmn-delay: 0.4s;"></circle>
  <circle class="cmn-packet cmn-travel" r="4.5" style="offset-path: path('M299 200 V236'); --cmn-travel: 1.0s; --cmn-delay: 0.9s;"></circle>
  <circle class="cmn-packet cmn-packet--accent cmn-travel" r="4.5" style="offset-path: path('M140 178 H224'); --cmn-travel: 1.0s; --cmn-delay: 1.3s;"></circle>
  <circle class="cmn-packet cmn-packet--accent cmn-travel" r="4.5" style="offset-path: path('M374 178 H514'); --cmn-travel: 1.1s; --cmn-delay: 1.7s;"></circle>
  <rect class="cmn-label-plate" x="136" y="44" width="92" height="16" rx="4"/><text class="cmn-label" x="182" y="56">PUT .../engine</text>
  <rect class="cmn-label-plate" x="418" y="44" width="52" height="16" rx="4"/><text class="cmn-label" x="444" y="56">register</text>
  <rect class="cmn-label-plate" x="307" y="210" width="52" height="16" rx="4"/><text class="cmn-label" x="333" y="222">the row</text>
  <rect class="cmn-label-plate" x="148" y="156" width="72" height="16" rx="4"/><text class="cmn-label" x="184" y="168">any member</text>
  <rect class="cmn-label-plate" x="418" y="156" width="52" height="16" rx="4"/><text class="cmn-label" x="444" y="168">member</text>
</svg>
</div>
<figcaption>The top path writes and is the operator's: the engine is registered with model-service first, and only then does the service write
its own row, so a call that failed between the two is finished by the same call again. The lower path reads and is the member's: the
caller's membership is asked of organization-service before anything of the organization is read.</figcaption>
</figure>

<div class="cmn-legend">
  <span><i class="is-flow"></i> the operator's calls (solid)</span>
  <span><i class="is-accent"></i> a member's read (dashed)</span>
</div>

The operator's path, as the figure draws it:

1. **The operator creates a deployment** with `POST /organizations/{organization}/deployments`: a name, the machines it declares and,
   optionally, the model it will run (`declaredModel`). The organization must exist and must not be closed.
2. **The operator connects an engine** with `PUT /organizations/{organization}/deployments/{name}/engine`, the loaded model (a Hugging Face
   repository at a revision), the engine's key and its spec.
3. **The service registers the model id with model-service**, `org-<organization id>/<name>`, for that organization.
4. **Then it writes its row**: the state is `serving`, and one line records what was loaded.
5. **A member reads** `GET /organizations/{organization}/deployments` or `.../{name}` through the gateway; the service asks
   organization-service whether the caller is a member and answers only then.

## A launch

A launch is a row that a job drives. `POST .../deployments/launch` checks the caller, the offer, the balance and the model, then writes the deployment in the state `requested`, its machine row with `held` true and the first event in one transaction, and answers 202. The row is the queue. Every 5 seconds `DeploymentPipeline` claims up to four due rows (`next_run_at`, a lease, `FOR UPDATE SKIP LOCKED`), runs one step of each outside any transaction, and writes the next state and its event in one transaction, with a compare-and-set on the state, run, step and `wanted` it read. A write that finds the row changed writes nothing, so a step already running never overwrites a verb, a second instance or a restart. The reasons are in [ADR 0012](../decisions/0012-a-launch-is-a-row-that-a-pull-job-drives.md). The machine and its agent are in [ADR 0011](../decisions/0011-a-machine-is-driven-by-an-agent-that-starts-one-allowed-engine.md) and the [runbook](../operations/own-machine.md).

**The settings are the service's to choose.** A launch needs no `contextTokens` and no `slots`: what it leaves out, `EngineChooser` calculates for the model and the machine ([what a launch runs](catalog.md#what-a-launch-runs)), and what it asks is kept. The launch is the authority: it reads the model's facts, makes the choice and applies the fit rule to the final context at the key-value width of that choice, so it answers 422 `context_too_large`, `gpu_count_not_splittable` ([a number of cards vLLM cannot split the model over](catalog.md#does-a-model-fit)) or `model_does_not_fit` for what cannot run, and 400 `invalid_request` when the slots that were asked for and the queue add up to more than 64. Slots and queue are at most 64 together, and slots that were left out give way: the launch opens at most 64 less the queue, and at least 1. When the context was left out (asking only for the slots changes nothing) and no context of 2048 tokens can be chosen, a safetensors model is `model_does_not_fit` (the memory, the model's positions or the launch ceiling leave less than that), or `gpu_count_not_splittable`, which wins, on a number of cards vLLM cannot split it over. A GGUF is `context_too_large` when the model has fewer than 2048 positions, and `model_does_not_fit` when its file leaves no room for a context of 2048 ([GGUF repositories](catalog.md#gguf-repositories)). The spec that the row keeps is what ran: the image, the memory share, the key-value type (`fp8` on a card the table tags ampere or later, `auto` on any other or unknown one), the tool parser, the engine (`engine`, `engineReason`), where the numbers came from (`settingsOrigin`: `tested` or `automatic`, and `automatic` too for the tested pair cut to fewer slots by the queue) and the files the machine fetches (`downloadFiles`, the names the facts listed). A customer's `spec` shows `engine` (`vllm` for a row made before the field), `engineReason`, `settingsOrigin`, `file` and `preset` (both null until a launch names one), and never the image, the key-value type or the memory share. The registered model carries the same `engine` word, left out for `vllm`, so an entry stored before the field reads as `vllm`.

**A GGUF repository launches one of its files.** `file` names a version the facts list ([GGUF repositories](catalog.md#gguf-repositories)); left out, the launch takes the biggest that holds 8192 tokens a slot at 2 slots (or what was asked), and the settings then grow into the room of that file; the queue is counted after (with 63 in the queue and no slots asked, the file is picked for 2 slots and the launch runs 1). A name that is none of them is 400 `invalid_request`. The spec keeps `file`, the machine fetches every shard (`downloadFiles`), `contextTokens` is per slot, and the fit rule applies to the pool of all slots. On any other repository a `file` is kept in the spec and changes nothing.

**Launch by preset.** A launch with `preset` ([the presets](catalog.md#presets)) needs no `repository`, and reads nothing from Hugging Face. After the offer, the hold and the balance, the preset is looked up: an id the file does not have is 422 `preset_unknown`; a `soon` preset, or an offer whose card or number of cards is not the preset's, is 422 `preset_not_startable` (the test engine of basalt lifts the card rule, never the state). The spec is then the preset's: the pack's repository and revision are the model, `engine` is `basalt` with `engineReason` `engine_basalt_preset`, the context, the slots, the KV type and the PLE choice are the preset's and what the request asked for them is ignored (a queue is still the request's, and slots plus queue is at most 64), and `downloadFiles` is the one pack file, which the download step fetches like any other. With the test engine, `downloadFiles` is empty and the spec says `mock`, so the pipeline goes from `renting` to `starting_engine`. `settingsOrigin` stays null: a launch by preset is not labelled `tested`, also for the preset whose [numbers are our own](catalog.md#our-measurement). A token sent with a preset is checked for its shape and then dropped: the row holds none. The two words are in the [API reference](../api/reference-usage.md#errors-of-the-deployment-calls).

| State | The step does | Budget |
|---|---|---|
| `requested` | asks the machine's agent whether it answers, is free and allows the image; a rented machine is rented here | 2 min |
| `renting` | sends the download of the model's files to the agent | 5 min; 15 min on a rented machine |
| `downloading` | fetches the model's files onto the machine, with progress | 10 min plus the weights at 10 MiB/s, at most 4 h; and a stop after 5 min with no new byte |
| `starting_engine` | sends the engine's recipe to the agent (image by digest, model, revision, context, slots, queue and key) and waits while the agent pulls the image and starts the container | 10 min, counted again while the image pull moves; at most 40 min |
| `loading_model` | waits for the engine's `/health`; the engine starts from the files already on the machine | 15 min |
| `checking` | four checks (health, models, one completion, metrics), three tries at most, then registers the engine with model-service | 3 min |
| `serving` | reads the engine's `/health` every 30 seconds; while a [change of model](#the-change-of-model) is open it also moves the change on, and both happen every 5 seconds | none |
| `switching_model` | moves the [change of model](#the-change-of-model) on; the health watch does not run | none |
| `stopping` | retires the registry entry, stops the engine, frees the machine | 12 min |

A budget counts from the start of the state. Past one of the first six the deployment fails with the reason of that state (`machine_unreachable`, `renting_timeout`, `download_timeout`, `starting_timeout`, `loading_timeout` or `checking_timeout`). The budgets are settings of [configuration](../operations/configuration.md), and `DeploymentPipeline.stateLimit` is the one place that works them out: the pipeline ends a row by it and the answer shows the same figure as `stateLimitSeconds`. On a rented machine `renting` has the time of `rental.renting-timeout` instead. The budget of `downloading` follows the size of the model: 10 minutes plus the weights from the spec divided by 10 MiB/s (whole seconds), at most 4 hours. A model of 4 GiB gets 16 min 49 s, one of 106 GiB gets 3 h 10 min 54 s, and one of 400 GiB gets the 4 hours. The speed is a guess from one cold start and is a setting, not a constant. The budget of `starting_engine` follows the image pull: see below.

**Rented machines.** A launch on a rented machine has [gates of its own](../operations/rented-machines.md#the-gates-of-a-launch), all before the row is written. In `requested` the list of organizations that may rent is read again, and one that left it has its deployment fail `offer_gone`. The pipeline reads no list of the provider: the offer of a rent is built from the machine row and the spec, so a list that cannot be read is never taken for a machine that is gone. The rent itself reads the list, fresh, while the run has no row in `rental_run`; a run that has its row is rented with what the row holds. The image it is rented with names the engine (`basalt=` or `llamacpp=` in front, nothing for vLLM). The engine of a rented machine is trusted by the pin of its certificate, which an instance that did not make the rent reads from the newest open row of that address. Six reasons are for rented machines. `price_changed` says the machine costs more than the price it was launched at, or than the price ceiling of its launch or resume, and it is written on two paths: a rent refused for its price, where nothing was rented (the list shows a higher price, or the provider refuses the rent), and a running pod that is charged more, where the machine is deleted and the time to its deletion is counted. A refused rent, or a template the provider refuses before it, also writes `budget_short` (the spending limit is used up) or the `offer_gone` any machine can have; a start whose call to the agent finds that the provider stopped the pod or took it away writes `machine_taken` ([how that is read](../operations/rented-machines.md#the-agent-of-a-rented-machine)); in `checking` a failed check asks the agent once, so a pod taken then ends `machine_taken` too, and a pod that is not there before its agent was first reached ends `renting_timeout`; `time_limit` (the time limit ended) and `machine_too_slow` (the model downloaded too slowly) are the [limits of a run](../operations/rented-machines.md#the-limits-of-a-run); `idle_timeout` is the [idle stop](../operations/rented-machines.md#the-limits-of-a-run) of a serving deployment.

**The engine image.** A machine that does not have the engine's image pulls it first, and the agent says how far the pull is: `pull` in its [answer for the engine](../operations/own-machine.md#the-image-pull). `starting_engine` asks every 5 seconds. While a layer of the image changed in the last 30 seconds the pull is moving: the row keeps the bytes done, the total, the speed and the time of that move, writes them without an event, and the answer shows them as `download`. The 10 minutes of the state count from the last move, and never past 40 minutes from the start of the state, so a slow image does not end a start that goes well and a pull that only creeps still ends. A pull that has not changed for 30 seconds or more keeps its bytes with no speed and leaves the time of the last move, so the 10 minutes run on. The first answer that shows no pull clears the figures, and the time stays: an engine that starts after a long pull still has its 10 minutes. Past either limit the row fails `starting_timeout`. An agent that does not say how far the pull is behaves as before: 10 minutes from the start of the state and no `download`.

**The download.** `downloading` asks the agent every 5 seconds how far the files are. The row keeps the bytes done, the total, the speed the agent reports and the time of the last progress, and writes them without an event; they are cleared when the row leaves the state. A poll counts as progress when a byte arrived, or when the agent is only checking files (it also checks the start of a part file again, and then no byte arrives). A download with no progress for 5 minutes fails `download_timeout` before the agent is asked, so an agent that does not answer for that long ends the row the same way; before the first progress the stall counts from the start of the state. On a machine of your own the part files stay, and a resume continues them with a fresh budget. A rented machine is [deleted with its disk](../operations/rented-machines.md#releasing-a-machine) when it is released, so a resume there downloads the whole model again. An agent that restarted has forgotten the download: the pipeline sends the same request again and the agent goes on from its part files, so the progress starts above zero. A model that is already complete on the machine is answered as done at once, with no call to Hugging Face. When the agent says the download failed, its one word becomes the reason: `model_access_denied` when Hugging Face refused the token, `machine_disk_full`, `machine_memory_short`, and `download_failed` for every other word. An agent too old to fetch files fails the row in `requested` with `machine_outdated`. A cancel, a stop or a failure here enters `stopping` at its first step, which also cancels the download; the part files stay on a machine of your own, and the customer is billed nothing, because a run is billed only from `live` (a rented machine still counts against the platform's [own total](../operations/rented-machines.md#the-platforms-own-total)). The words are in the [API reference](../api/reference-usage.md#deployments).

**One way out.** Every exit goes through `stopping`, which lands in the state `wanted` names: `stopped` after a stop, `ended` after a cancel, an end or a closed organization, `failed` after a failure, with the reason kept on the row. The registry entry is retired first, so no request is routed to the engine. Then the engine is stopped and seen absent twice, and the machine is freed. The agent gives the engine its full 660 seconds to stop, except for a deployment that stopped before its checks passed: it never reached the registry, no request was routed to it, and its engine is stopped with a 10 second grace. A stop that cannot confirm the release, because the machine is off, lands after 12 minutes with the event `release_pending` and the hold still set. The releaser asks again every minute, and `resume` answers 409 `release_pending` meanwhile. A machine that never answers again is freed by one statement of the runbook. A rented machine differs: it is [deleted when it is released](../operations/rented-machines.md#releasing-a-machine), so no agent is asked to stop the engine, the provider says whether the machine is gone, and a late landing has the detail `removal_unconfirmed`.

**Verbs.** `cancel`, `stop`, `resume` and `end` are one compare-and-set and an event. They change nothing at a machine: the next tick does the work, and a verb wins over a step in flight. `resume` enters `requested` with the run plus one, so the machine is rented again. A `resume` with [`settings`](../api/reference-usage.md#post-organizationsorgdeploymentsnamecancel-stop-resume-and-end) sizes the spec again as a launch does and writes it in the same transaction, so the engine of the new run and its registry entry carry the new context, slots and queue. For a rented machine it first reads the provider's list for the price and asks who may rent and whether the budget holds ([limits of a run](../operations/rented-machines.md#the-limits-of-a-run)). A machine of your own reuses its cached weights; a rented machine lost its disk at the release and downloads the whole model again. `extend` is not one of these: it moves the time limit of a serving rented run and asks the provider to move the pod's end ([more time](../operations/rented-machines.md#more-time)). On a launched deployment the operator's `DELETE`s act as `stop` and `end` (reasons `operator_stopped` and `operator_ended`) and `PUT .../engine` is 409 `deployment_managed`.

**The watch and the audit.** Ten misses in a row of the engine's `/health` (5 minutes) fail a serving deployment: `engine_lost` when the agent answers and the engine does not run, `machine_lost` when the agent is silent too. The agent stands between the backend and the engine ([the engine's port](../operations/own-machine.md#the-engines-port)), so an outage of the agent counts as misses too; an engine that an older agent started is the exception. The line that serves keeps the moment of the first miss until a good read, and nothing is billed past it ([Money](../data/money.md#a-machine-hour-is-a-second-chain)). A deployment that fails writes one warning to the log with its id, the run, the state and the reason. A rented pod that the provider took away does not wait for ten misses: it fails at the first on which the agent says so, as `machine_taken`. A healthy rented deployment also has its token counters read, for the [idle stop](../operations/rented-machines.md#the-limits-of-a-run), except while a change of model is open; after a change that ends `failed` the idle time starts again. Every 5 minutes the audit asks each machine what it runs and stops an engine named `<deployment id>-<run>` that no deployment owns, with the event `orphan_stopped`. An engine with another name is left alone, hence one backend stack for each machine. After a restart the lease runs out and the next tick repeats the step, and every step can be repeated. A second pass, every minute, looks at the provider account and deletes the pods and templates that no row owns: [the sweep](../operations/rented-machines.md#the-sweep).

**The fit before a pause.** New settings for a running deployment are a `stop` and a `resume`, and a refusal of the resume comes when the model is offline and a rented machine is given back. [`GET .../fit`](../api/reference-usage.md#get-organizationsorgdeploymentsnamefit) asks first and writes nothing: the catalog's rule on the pinned file, with the numbers that resume would run. It reads Hugging Face as the catalog does, from its cache and its own places, so a page that asks often takes no place from a launch.

**The check before a change of model.** [`GET .../swap-check`](../api/reference-usage.md#get-organizationsorgdeploymentsnameswap-check) says whether another model could run on the machine of a serving deployment, and writes nothing. It sizes the model as a launch does, with the platform's own numbers and no preset, and asks the machine's agent once what it holds: its version, the engine images it allows, the free bytes and the cached models. The engine image is the one the machine lists, which may be an older build than the platform's. A gated model is read with the token the row holds, and never for a rented machine. Its reasons and estimates are in the [API reference](../api/reference-usage.md#get-organizationsorgdeploymentsnameswap-check). [`POST .../swap`](../api/reference-usage.md#post-organizationsorgdeploymentsnameswap) runs the same check and, where it fits, writes the change (`model_swap`, `from_spec` the row's spec) with the event `swap_started` in one transaction, against the row as it is then; the database allows one open change for a deployment. `DELETE` on the same path only marks it to be cancelled.

### The change of model

While a change is open the pipeline looks at it every 5 seconds (`ModelSwap`), under the claim of the row, so one worker at a time.

- **`downloading`.** The agent fetches the files of the new model, and its image where the engine changes, beside the old model, which goes on serving and is watched. The time allowed is the budget of `downloading` over the weights and that image, with the same stop after 5 minutes of no progress. A download that cannot be done (failed, refused or out of time) is not sent again: once the machine confirms the cancel, the change ends `failed` with the reason and the event `swap_failed`. The old model was never touched.
- **`waiting_batch`.** Every look tells batch-service to [hold the batches](batch.md#batches-wait-while-a-model-is-changed) of the deployment made after the first hold it answered: a batch sent while the old model finishes its open batches waits for the new model. When it says on two looks at least 10 seconds apart that no line is left, and the watch has no missed read open, the deployment goes to `switching_model` with the event `swap_switching`.
- **`draining`.** The registry entry is marked [as changing its model](model.md#retire-and-register-again), so inference-service refuses new requests with `model_switching`. The change then waits until inference-service counts no request of the model and the engine has none running or queued, on looks at least 15 seconds apart. A count that is not known keeps it waiting; only an engine that is gone or does not answer, with no request routed to it, is not waited for.
- **`stopping_old`.** No step of the pipeline goes further yet.

From `waiting_batch` on the hold goes first at every look, because batch-service drops a hold that is not repeated. In `switching_model` ten looks in a row that the machine does not answer, 30 seconds apart, fail the deployment `machine_lost`, and a machine the provider took away fails it `machine_taken` at once. A change marked to be cancelled is moved no further, and its batches stay held.

### Is a machine there

The service looks at every configured machine by itself: `GET /v1/status` on its agent, at the start and then every 10 seconds. A look has 5 seconds for the whole exchange, at most 3 of them to connect, and each machine has one look open at most, so a machine that hangs holds up no other. A look that answers 200 is a good one. A machine is there while its last good look is at most 60 seconds old, about six missed looks, and one good look brings it back.

The offers and the presets answer from that memory and ask no machine, so a far machine, whose new connection alone takes three round trips, never makes a reader wait. Each instance of the service keeps the memory for itself: after a start a machine is unavailable until its first look answers. Every other call to the agent (the launch, the pipeline, the audit) asks the machine at that moment, and the launch's own check of the machine is what decides. The GPU reading asks it too, but keeps the answer, "no reading" included, for 2 seconds (`GpuReads`): callers inside that time cost the machine no second call.

### Events

Each move of state and a few notes write a row of `deployment_event`, which `GET .../events` lists in order. The codes are `requested`, `renting`, `model_downloading`, `engine_starting`, `model_loading`, `checking`, `live`, `stopping`, `resumed`, `stopped`, `ended`, `failed`, `end_requested`, `engine_log`, `retire_failed`, `release_pending`, `released`, `orphan_stopped`, `extended`, `swap_started`, `swap_switching` and `swap_failed`, whose detail is the reason. `release_pending` of a rented machine has the detail `removal_unconfirmed`, `extended` the new time limit in UTC, as `20261220T150000Z`, and a `resumed` that changed the settings `settings_changed`. The one free text is `engine_log`, for an engine that failed before it served: the engine's own exception line from its log when there is one, otherwise the last lines of the log, masked, 500 characters at most. An engine that Docker could not pull or start has no log of its own: the lines are then [what Docker answered](../operations/own-machine.md#the-agents-routes), or the agent's own error text when Docker gave no answer, the cause last.

## The calls

The operator's four calls are the service's own: each needs the `X-Internal-Token` header (the secret file, read at start; the service
does not start without a valid one), and no gateway route reaches them. The reads and the customer's calls are the library's
`DeploymentController`, behind the gateway's deployment routes ([Gateway](gateway.md#the-route-table)).

| Call | Answers |
|---|---|
| `POST /organizations/{organization}/deployments` creates | `201` with the deployment; `400 invalid_request`; `409 deployment_name_taken`, `409 organization_closed` |
| `PUT /organizations/{organization}/deployments/{name}/engine` connects, or replaces | `200` with the deployment; `400`; `404 deployment_not_found`; `409 deployment_ended`; the registry's own 4xx, passed on as it wrote it |
| `DELETE /organizations/{organization}/deployments/{name}/engine` stops | `204`: the registry's entry is retired, and the deployment keeps its machines and its name |
| `DELETE /organizations/{organization}/deployments/{name}` ends | `204`: for good, its name stays taken and its history stays |
| `GET /organizations/{organization}/deployments?page=&size=` lists | `200`, every deployment of the organization, ended ones included, newest first; `size` is 20 when left out and cut to 100; a bad page or size is a `400` |
| `GET /organizations/{organization}/deployments/{name}` reads one | `200`, the same shape as an item of the list; `404 deployment_not_found` |
| the customer's thirteen: offers, launch, events, `gpu`, `fit`, `swap-check`, `swap` and its cancel, `cancel`, `stop`, `resume`, `end` and `extend` | the [API reference](../api/reference-usage.md#deployments) has the codes and fixed texts |

A call with no `id-account` is a bare 401; a caller that is not a member, or an organization nobody knows, gets organization-service's own 404, so
a stranger never learns what the organization has. Any member reads, whatever the role and whatever the organization's state. The eight actions, the change of model and its cancel among them, take an owner or an admin,
which `Role.managesDeployments()` says (else 403 `manager_required`), and a launch, a resume or a change of model needs an active organization (the cancel of a change does not). Errors carry a fixed text and a
`code`: no handler reads a message from an exception, so nothing from the database, the JSON mapper, a provider or the registry's address can reach a
response. A field the records do not have is a 400, not read with a default.

A deployment answers the fields of the [API reference](../api/reference-usage.md#deployments): the twelve states, the reason a deployment is not live, the machines with their price, what its engines
loaded, `declaredModel` and, for a launch, its `spec`. `declaredModel` is the Hugging Face repository the operator stated when it made the deployment, or null: a connect that loads another
repository leaves the two different, the loaded line being what runs. The create refuses a `declaredModel` that is not an `owner/name` of 200 characters at most, with the same
`400 invalid_request` as a bad name. Never in it: the engine's address or key, the provider's own id of a machine, the registry's id of the entry.

## A name is the model id

A deployment's `modelId` is `org-<organization id>/<name>`, written in one place (`Deployment.modelId`), and it never changes. The name follows the registry's rule for the name part of a model id (1 to 64 characters of `a-z`, `0-9`, dots, hyphens and underscores, from a letter or a digit), is unique in the organization for ever and is never renamed: an ended deployment keeps it. The loaded model is the part that changes. A connect on a deployment that already serves is a replace: the registry's entry is retired, the model is registered again under the same id, and the row closes the line that served and opens the next in one transaction. A request records its deployment by that id, so its history does not split at a swap ([Metering](metering-reads.md)).

At most one line of a deployment is open at a time, which a partial unique index enforces. The registry allows 32 active models, so at most 32 deployments serve at once until that setting is raised.

## Two steps, and no repair job

The operator's connect is two calls, the registry and then the row, with the registry called outside any transaction: its writes take turns under a lock, and a call that waits there must not hold a database connection. The registry answers a registration it already has with the same entry and a second retire with 204, so a call that failed between the steps is finished by repeating it, and a plain repeat writes nothing. There is no retry in a connect and no repair job for it; the pipeline registers a launched engine with tries of its own. A registry that is down, slow or open-circuit is a bare 503, logged by the class of what failed only, because the cause could quote the request, and the request holds the key.

## An organization that closes ends its deployments

`DeploymentSweeper` asks organization-service, once for each organization that has a deployment not ended, every `carmona.deployment.sweep-every` (1 minute, 5 s in compose; under 1 s the service does not start). It acts only on an explicit `closed`: a 404, a timeout or an open circuit ends nothing, and the next pass does it. Each deployment is then ended the way the operator's call ends it, the registry's entry retired first. A launched one goes through `stopping` with the reason `organization_closed`, so its engine is stopped and its machine freed. A sweep and a connect on one row end in `ended`, because a connect checks the state again when it writes and answers 409; an entry that a late connect registered is retired by model-service's own sweep.

## What a deployment costs

Only a launched deployment is metered; the operator's connects are not. A run is billed from its `live` event to the moment it leaves `serving` and `switching_model`, or to the watch's first missed read when no good read followed it, at the price its machine had when the run started (a `resume` takes the offer's price of that moment). `MeterJob` wakes every `carmona.deployment.meter.pass-every` (30 seconds) and debits each whole slice of `carmona.deployment.meter.slice` (5 minutes, 10 seconds to 1 hour) to billing-service, one call for a slice, and moves the run's line past it. A dead engine is not billed while the watch makes up its mind, about 5 to 6 minutes at the defaults. A price of 0 is metered and never debited: no call, no ledger row, and the deployment is never refused or stopped for credit.

At zero credit a launch or a resume of a priced machine is refused with 402 `insufficient_balance`, or with 503 `billing_unavailable` when the balance cannot be read; a repeat of a launch under the same key answers before that check. A deployment that serves or changes its model is stopped at the debit that leaves 0 or less: the event `stopping` has the detail `no_credit`, `stateReason` is `no_credit` and the state lands in `stopped`. A top-up restarts nothing, a `resume` does. Calls to the model need no credit: a model of the organization's own is never charged per token, so at zero credit it is served while the deployment serves ([the credit gate](gateway.md#the-credit-gate-and-the-brake-that-does-not-gate)).

The balance has no floor, and the overdraft is wider than one slice: [Money](../data/money.md#no-floor-under-the-balance) states the whole bound. The fields a customer reads are in the [API reference](../api/reference-usage.md#deployments).

## Why it is like this

**A service of its own, and a schema.** It was chosen over a second table in model-service. It costs two more repositories and every connect
is two calls. It buys a registry that stays the only holder of an engine's address and key, and a place for what the registry never kept: the machines, the history of what was loaded, the state.
**The name is the model id**, so callers never change what they type when the engine behind it does. **Nothing is deleted**, so an ended deployment's history and name survive and a request's
record always finds its deployment. **Pulled, not pushed**, as model-service's sweep is: a pass that missed is done by the next one. Both decisions are in the
[decisions record](../reference/decisions.md). The launch is in [ADR 0011](../decisions/0011-a-machine-is-driven-by-an-agent-that-starts-one-allowed-engine.md) and [ADR 0012](../decisions/0012-a-launch-is-a-row-that-a-pull-job-drives.md).

## What would change it

- **Two calls on one deployment at the same moment** can read the same row and write over each other; the open-line index refuses a second serving line. A lock on the deployment's row
  (`SELECT ... FOR UPDATE`) is the upgrade when changes are made often enough to meet.
- **A deployment is read with its machines and its loaded models in separate queries**, one plus two for each deployment, at most 201 for a page of 100 and with no snapshot between
  them. One query for each table and a `REPEATABLE READ` read are the upgrade if a page gets heavy.
- **The sweep is one status call for each organization with a deployment not ended**, per pass, with those deployments held in memory; an `organization.closed` event replaces it when that grows.
- **More than one loaded model for a deployment** needs a second naming level, and `GET /v1/models` shows the name and not what is loaded.
- **The operator's machines are declared, not checked** against any provider. The own machines of a launch are the configured ones, at most 8 ([Known gaps](../reference/gaps.md)). An organization in `rental.organizations` can also launch on a [rented offer](../operations/rented-machines.md#the-gates-of-a-launch), which is not a configured machine and does not count in the 8.

## Reference

### Tables, settings and calls out

The agent on the machine also fetches model files: `PUT`, `GET` and `DELETE /v1/download/{id}`, one download at a time. A download is accepted beside an engine only while the engine's container runs, and an accepted one goes on. The token of a gated model is in the body of the `PUT`, inside the private link, and the agent keeps it in memory only. A model that is complete in the agent's cache starts its engine offline. The routes and their answers are in the [runbook](../operations/own-machine.md#the-download-routes), the reasons in [ADR 0011](../decisions/0011-a-machine-is-driven-by-an-agent-that-starts-one-allowed-engine.md).

Schema `deployments`, migrations `V2026.11.15.001`, `.002`, `V2026.12.03.001`, `V2026.12.08.001`, `.002`, `V2026.12.09.001`, `V2026.12.16.001`, `V2026.12.17.001`, `V2026.12.24.001`, `.002` and `V2026.12.26.001`, `.002`:

| Table | Holds | Index |
|---|---|---|
| `deployment` | the name, the organization, the state and its start, the declared model, and for a launch where it goes (`wanted`), `reason`, `run`, `step`, `attempts`, `next_run_at`, `lease_until`, `spec`, `kv_tokens`, `idempotency_key`, `request_hash`, `activity_mark`, `activity_at` (for a rented run, `activity_mark` is the sum of the engine's prompt and answer tokens at the last reading that changed it or found a request running, `activity_at` is when the run started to serve or last showed either) and `hf_token_sealed` (the customer's token of a gated model, sealed for this row and null once it is `ended`; no answer shows it) | the name and the key are unique in the organization; `deployment_due` on `next_run_at` |
| `machine` | the machines of a deployment, in order, with the price in reais (and, for a rented machine, the price in US dollars the launch or the last resume read) and `held` | `machine_one_hold`: one row holds one machine |
| `loaded_model` | one line for each connect: repository, revision, `connected_at`, `stopped_at` and, for the meter, `price_per_hour_micro_brl`, `slice_ms` and `billed_until` (null with no meter) and `billed_micro_brl` (never null), under five checks named in the migration, and `first_miss_at` (null while the engine answers) | `(deployment_id, connected_at DESC)`, and a unique index that allows one open line for each deployment; the meter's columns have no index of their own |
| `rental_run` | one row for each run of a deployment that rents a machine, written before the provider is called: the machine and pod, the price, the ends asked, and when the pod was deleted and proven gone, with the address and the pin of its agent once that has [proved itself](../operations/rented-machines.md#the-agent-of-a-rented-machine) | `(deployment_id, run)` primary key; `executor_id` and `agent_host` among the rows that are not gone |
| `deployment_event` | one row for each move and note: `seq`, `happened_at`, `run`, `state`, `code`, `detail` | `(deployment_id, seq)` |
| `machine_speed` | one row for each rented machine that was measured: the speed of its newest measured model download (one that finished, or what had arrived when the machine was [given back as too slow](../operations/rented-machines.md#the-limits-of-a-run); one that failed or stalled records nothing), when, and whether it was given back for it | `offer_id` primary key |
| `model_swap` | one row for each change of the model of a deployment on the machine it has: what ran and what is to run (`from_spec`, `to_spec`), the `phase` and since when, the figures of the download, the answers and batch lines the old model still has (with `zeros_since`, the first look that found none of them), `reason`, and `ended_at`, set in the phases `done`, `failed`, `cancelled`, `rolled_back` and `ended` and in no other | `model_swap_one_open`: one open row for each deployment; `(deployment_id, run, ordinal)` is unique |

| Setting | Default | Meaning |
|---|---|---|
| `carmona.deployment.sweep-every` (`DEPLOYMENT_SWEEP_EVERY`) | 1m | how often the sweep asks about closed organizations; under 1 s the service does not start |
| `carmona.deployment.pipeline.*`, `.launch.*`, `.engine.*`, `.machines[n].*` | [configuration](../operations/configuration.md) | the tick and the budgets, the launch ceiling, the engine image and seed file, the machines |
| `carmona.deployment.rental.*` | [configuration](../operations/configuration.md) | the [rented machines](../operations/rented-machines.md): nothing is rented by default |
| `carmona.internal.token-file` | `/run/secrets/internal_token` | the secret of the four operator calls |

deployment-service calls organization-service (`member` on every read and action, `tenant` on create, launch, resume and in the sweep; 1 s connect and 3 s
read), model-service (register, mark a change of model and retire; 1 s connect and 5 s read), batch-service (the hold of a change of model; 1 s connect and 5 s read), inference-service (the count of requests of a model; 1 s connect and 3 s read) and billing-service (the debit of a slice and the read of the balance; 1 s connect and 5 s read). None of the calls is retried by the client: the caller, the next
pass or the pipeline asks again. A launch reads Hugging Face and calls no machine; the pipeline then calls the machine's agent and the engine, each with its own deadline
([timeouts](../architecture/resilience.md)). For rented machines the service also calls the provider (5 s to connect, 20 s for a whole call, 6 s for the read of the list behind an offer, which a customer may be waiting for): the offers, a fit, a launch, a resume and the pipeline read its list, an extend moves the pod's end (6 s for each of its two calls), the pipeline rents and deletes, and every minute the [rental sweep](../operations/rented-machines.md#the-sweep) lists the account's pods and templates and deletes those no row owns. The [catalog](catalog.md) reads public sites on threads of its own. The service counts eight series of its own, two of the pipeline, `carmona_deployment_pipeline_failures_total` and
`carmona_deployment_pipeline_orphans_stopped_total`, five of the meter and one of the rental sweep, `carmona_rental_sweep_total` ([metrics](../operations/metrics.md)); the standard JVM and HTTP series are on the management port 8081.

## Where to look

- [DeploymentResource.java](https://github.com/carmonaai/back/blob/main/api/deployment-service/src/main/java/ai/carmona/deployment/DeploymentResource.java): every call and every refusal's fixed text.
- [DeploymentService.java](https://github.com/carmonaai/back/blob/main/api/deployment-service/src/main/java/ai/carmona/deployment/DeploymentService.java): connect, stop, end, the launch and the verbs.
- [DeploymentPipeline.java](https://github.com/carmonaai/back/blob/main/api/deployment-service/src/main/java/ai/carmona/deployment/DeploymentPipeline.java): the steps, the watch and the audit.
- [ModelSwap.java](https://github.com/carmonaai/back/blob/main/api/deployment-service/src/main/java/ai/carmona/deployment/ModelSwap.java): the phases of a change of model.
- [machine-agent](https://github.com/carmonaai/back/tree/main/machine-agent): the agent on the machine, and [OwnMachineProvider.java](https://github.com/carmonaai/back/blob/main/api/deployment-service/src/main/java/ai/carmona/deployment/OwnMachineProvider.java), the backend's side of it.
- [DeploymentSweeper.java](https://github.com/carmonaai/back/blob/main/api/deployment-service/src/main/java/ai/carmona/deployment/DeploymentSweeper.java) — ending the deployments of a closed organization.
- [RentalSweeper.java](https://github.com/carmonaai/back/blob/main/api/deployment-service/src/main/java/ai/carmona/deployment/RentalSweeper.java): the sweep of the provider account.
- [MeterJob.java](https://github.com/carmonaai/back/blob/main/api/deployment-service/src/main/java/ai/carmona/deployment/MeterJob.java): the slices, the debit and the stop at zero credit.
- [DeploymentController.java](https://github.com/carmonaai/back/blob/main/api/deployment/src/main/java/ai/carmona/deployment/DeploymentController.java): the reads, the customer's calls and what each answers.
- [API reference: deployments](../api/reference-usage.md#deployments): the calls a caller can make.
- [create_tables.sql](https://github.com/carmonaai/back/blob/main/api/deployment-service/src/main/resources/db/migration/V2026.11.15.001__create_tables.sql) — the three tables and their checks.
