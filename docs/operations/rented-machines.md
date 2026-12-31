# Rented machines

This page is for the person who runs the stack and wants it to rent GPU machines from a provider. The service [rents the pod](#what-a-rental-does) of a run, [speaks to the agent on it](#the-agent-of-a-rented-machine), [ends it at its limits](#the-limits-of-a-run) and [deletes it](#releasing-a-machine). The provider whose public list the [catalog](../services/catalog.md) reads is the one the settings point at (`rental.api-url`, default `https://lium.io/api`). [Virtual machines](vm-machines.md) says what differs for a provider that rents those. No reais are needed to call the model of a rented machine: an organization's own model is served at zero credit ([the credit gate](../services/gateway.md#the-credit-gate-and-the-brake-that-does-not-gate)).

## What limits the money

In the order they are trusted:

1. **The budget of the key itself**, which you set at the provider and no program here can raise ([Lium's](#make-the-providers-key); [UpCloud](providers/upcloud.md) and [Verda](providers/verda.md) have none, and the balance of the account bounds it; [Hyperstack](providers/hyperstack.md) has none either, and bills on below a balance of zero).
2. **A deletion asked of the provider** (of Lium; UpCloud, Verda and Hyperstack take no end time, so there the platform is the only timer): the provider is told to delete the machine by itself at the time limit plus the grace (15 minutes by default), and [more time](#more-time) moves that planned removal later. The rent also names an outer end in whole hours, which the provider drops only when the removal is planned before the pod starts (the rent step asks for it at once, and this has never been seen to fail): there is no second end behind it. The record of each run keeps both times.
3. **The platform's own total**, in millionths of a US dollar, written before the provider is called (below).
4. **The sweep**, which deletes a pod of this installation that nothing owns ([below](#the-sweep)).

## The platform's own total

Each run of a deployment that rents a machine has one row in `deployments.rental_run`, written before the call to the provider.

- A run whose pod was deleted counts the price of an hour for the time from the rent until the provider [proved the pod gone](#releasing-a-machine).
- Every other run counts the price from the rent to the latest of three: the time limit plus the grace, the latest end asked of the provider, and now. A pod whose deletion keeps failing goes on costing, so it goes on counting.
- Each run counts in whole seconds, rounded up to the billing step of its provider and to the least that provider bills (Lium bills by the second and has no least, UpCloud by the started hour, Verda is counted by the started ten minutes, Hyperstack by the started minute), and the amount is rounded up to a millionth of a dollar. A run for which no rent call was ever sent, or whose rent the provider refused, counts nothing.
- The price is the one rented at until the running pod says another, which the service reads before it first reaches the agent. More than a cent an hour lower, the run takes it, and its cost and most shrink from the rent on. More than a cent above what was rented at, the run takes it too, the machine is deleted and the deployment fails `price_changed`. With a `maxPricePerHourMicroUsd`, any price above it ends the run the same way, also one within the cent; a run that did not take that price is counted at its own. The same word ends [a rent refused for its price](#what-a-rental-does), where nothing was rented and nothing is counted; here a machine was rented, and the time to its deletion is counted at the higher price. A pod that says no price changes nothing. A lower price is usually the provider's introductory price, which lasts at least 24 hours, as long as the longest limit, so it holds for the whole run; a deletion that keeps failing past it would be counted too low.
- A rent goes ahead only if the total, plus the price for the time limit and the grace, rounded up the same way, is at most `rental.budget-micro-usd`, which is 0 by default. One reservation at a time reads and writes the total.

A database restored from an older copy forgets what was spent, so after a restore only the budget of the provider's key binds; at [UpCloud](providers/upcloud.md) and [Verda](providers/verda.md), which have none, only the balance of the account bounds spending; at [Hyperstack](providers/hyperstack.md), which has none and bills on below zero, not even that does.

A deployment's [`rental`](../api/reference-usage.md#deployments) reads the same rows. `costSoFarMicroUsd` is what all its runs have cost, and `maxCostMicroUsd` what this total holds for them, so a run that ends at its time limit and is deleted seconds later stays under it.

## What the catalog shows

To an organization in `rental.organizations`, the [catalog](../services/catalog.md#machines) does not show a Lium row of its public list as it is: it shows what the provider offers of that executor (`lium:<executor id>:<cards>`), so that a row says what a launch of it would do. Where the provider offers nothing, or cannot be read, the list's row stays, with `rental_requirements`. Every other organization reads the list's rows with `market_price_only`. The rows of a [provider of virtual machines](vm-machines.md#the-offers) are read the same way.

- **Rows.** One for each number of cards on which the model fits. Where it fits on none, one row, of the largest number its engine takes, that says why. Only vLLM splits a model over the cards of a rented machine, so a GGUF is offered on one card, and on a machine that rents two or more only it is one row with `rental_requirements`. A model that is not named, or whose fit cannot be told, gets one row, of the fewest cards.
- **The disk.** Each row is asked the launch's disk test with the model's weights (of a GGUF, the file the row judges). A row that fails it is not rentable: `rental_requirements`.
- **The driver.** A row whose engine is vLLM is also asked the launch's driver test for `engine.image` ([what can be offered](#what-can-be-offered)). A row that fails it is not rentable: `rental_requirements`.
- **Money.** `pricePerHourMicroUsd` is the price of the cards of the row together, and `maxCostMicroUsd` that price for the time limit `rental.limit` and the grace after it, rounded as [a run is](#the-platforms-own-total), what the budget test of a launch holds (`limitMinutes` is the limit without the grace). `idleMinutes` is `rental.idle`. The budget is not asked here, so a launch can still end as `rental_budget_short`.
- **Available** says that no deployment of ours holds the machine. Whether the pod answers is not asked: it does not exist yet.
- **Presets** list a rented offer in `offerIds` when its card and number of cards are the preset's and no deployment of ours holds the machine. The disk, the driver and the money are asked by the launch.

## The gates of a launch

A machine rented from Lium is offered as `lium:<executor id>:<cards>`, with 1, 2, 4 or 8 cards, when Lium's list shows a machine that passes [the rules](#what-can-be-offered); the offer of a virtual machine has [another id and other rules](vm-machines.md#the-offers). These are the gates a launch on a rented machine has to pass, in this order, each before anything is written:

1. **Who may rent.** The organization is in `rental.organizations` and the id names a number of cards. Otherwise `offer_unknown`, and the provider is not asked.
2. **The offer.** `offer_unknown` when the provider has none or its list cannot be read, `offer_unavailable` when a deployment of ours already holds that machine. A launch that says `maxPricePerHourMicroUsd` is also refused here, `price_changed` with the price of the offer, when the offer costs more an hour.
3. **No token.** No Hugging Face token and no gated model, because the host of a rented machine can read what is on it: `rental_token_refused`.
4. **The model on the machine.** More than one card takes vLLM (`basalt` and `llamacpp` take one), the disk has to hold the model's weights, and for vLLM the machine's driver has to start the engine image (`rental.vllm-min-driver`): `rental_requirements`.
5. **The money.** The platform's total, plus this price for the time limit and the grace, is at most the budget (exactly the budget passes): `rental_budget_short`.

The first gate is asked a second time before the rent: an organization taken off the list after its launch has its deployment fail `offer_gone`, and nothing is rented.

A launch on a machine of your own goes through the second gate only, beside the check every launch runs that the model fits the machine's cards and their memory: nobody is asked who may rent, a Hugging Face token is taken, and there is no disk test and no rental budget. A [`resume`](../api/reference-usage.md#post-organizationsorgdeploymentsnamecancel-stop-resume-and-end) runs no second disk test. It does ask the driver again, for the image the new run would start (the one the deployment keeps, or with `settings` the current one): a machine in the list whose driver does not start it is refused `rental_requirements`, and nothing changes. **Retomar** on the website sends this call, but [is off](#what-can-be-offered) for some deployments that keep an older vLLM image.

## What can be offered

The list of machines is read from the provider and kept for 30 seconds. When an offer that a launch, a resume, the fit of a deployment or the [list of smaller models](../services/catalog.md#smaller-versions) names is not in the kept list, because the machine was held when the list was read or the id names none, it is worth one more read once the list is 3 seconds old: the request waits for that read, another one that missed in the same list takes the same answer, and a younger list is believed, so ids that name nothing make one instance of the service ask at most once every 3 seconds. The catalog and the presets ask for every number of cards of every machine and never cause that second read, and an offer that the list shows is never read for again. When the second read fails, the list stays as it was until its own 30 seconds end, and it is not read a second time in that while. When a read for an offer, with no kept list or with one over 30 seconds old, fails, that is kept for 30 seconds as a list with no machine in it, so a provider that is down is asked once in that time and not once for each row. A rent asks the provider every time. A read for an offer may have a customer waiting for it, so it has 6 s for the whole call (UpCloud's list is three calls, as is Hyperstack's, each with that time). Whoever asks, a rent too, one read of a list, all its calls together, is given up after 10 s; the other calls of the pipeline and the sweep have 20 s each. A number of cards of one Lium machine is offered only when `rental.organizations` is not empty, the key was read and all of this holds:

- that many cards are free, and the machine rents as few as that;
- the card is in the platform's table of GPUs and has at least 16 GB;
- the driver is at least `rental.min-driver` (580 as shipped), and a driver of the 615 series is 615.71.09 or newer;
- the share of the machine's RAM and free disk that goes with those cards is at least `rental.min-ram-gb` and `rental.min-disk-gb` (that share of the RAM also sizes the [cache in RAM](../services/catalog.md#what-a-launch-runs) of a launch);
- the price of those cards together is above zero and at most `rental.max-price-per-hour-micro-usd`;
- the machine's tier is `secure` or `spot`, it is not offered as spot only and no notice is scheduled on it;
- it has at least three free ports and the sysbox runtime.

The price cap and the two floors are the platform's own: they hold for every provider, on the price of the whole machine an hour, with what the provider charges for its disk and address. So is the need for an agent image: a provider with none set offers nothing and rents nothing. Lium's is `rental.agent-image`, that of the providers of virtual machines is `rental.vm.agent-image`, empty as shipped. So are a price above zero and a card that the table names with at least 16 GB. The other rules of the list are Lium's; what else is asked of a virtual machine is on [Virtual machines](vm-machines.md).

The image in `engine.image`, the one vLLM runs, asks more of the driver: `rental.vllm-min-driver` (595 as shipped, for [that image](own-machine.md#the-driver-the-engine-needs)). This is no rule of the offer, which stays for the other images. The [check before a change of model](../services/deployment.md#the-change-of-model) asks it where the new engine would run `engine.image`, of the driver the machine's cards say and not of the provider's list, and lets a driver it cannot read pass. A [launch](#the-gates-of-a-launch), a resume and [the rent](#what-a-rental-does) ask it of the image they would start, so a deployment that keeps an older vLLM image asks only `rental.min-driver` of a Lium machine, and no driver of a [virtual machine](vm-machines.md#the-offers).

The website does not get that far, a known limit: **Retomar** and **Alterar** take the machine from the [list of machines](../services/catalog.md#machines) read for the model, and that list judges a vLLM model by `engine.image` alone. So for a deployment made without a preset that keeps an older vLLM image, on a machine below `rental.vllm-min-driver`, **Retomar** is off, and **Alterar** on a serving one pauses it, which gives the machine back, and is then refused. The `resume` call without `settings` is not refused for the driver.

### The disk a model has to fit in

Docker does not get all of the share of the free disk that goes with the cards: the rest of a pod's disk is its volume and its own files. A model fits the disk of an offer when Docker's part of the share, `rental.docker-disk-share` of it, is at least the model's weights and 40 GiB more, which is what the engine image takes while it unpacks. For two of the eight cards of a machine with 2,100 GiB free, the share is 525 GiB and at the default, 0.15, Docker gets 78.75 GiB of it: a model of 34 GB fits and one of 65 GB does not.

`rental.min-disk-gb` is held against the share as listed, before Docker's part of it is taken. It is only a first filter: a machine can pass it and hold no model, as every share under 267 GiB (40 GiB / 0.15) does at the default.

The share belongs to the image pinned in `rental.agent-image`. The default is a careful figure for an image whose Docker keeps its data in its own folder. The start script in this repository, `machine-agent/rental-start.sh`, keeps it on the pod's volume, `/workspace`, when that is a mount of its own, writes one line to the pod's log with the folder it took, and has the agent measure its free space there. Raise the share only together with a pin of such an image. The share is Lium's alone: of a virtual machine, the provider's client says what Docker gets of the disk.

## What a rental does

The rent is one step of the start, safe to repeat: every time it looks at what the provider already has before it creates anything. A provider with no guard against a repeated create is never sent another create for a run after one that got no answer (Lium has a guard, the idempotency key of step 5): the pod is then only looked for by its name, until `requested` runs out of time (`machine_unreachable`).

1. While the run has no row yet, the rent reads the provider's list, fresh. Before that the pipeline reads no list: it takes the machine, the number of cards and the price from the machine row the launch wrote, so a list that cannot be read is never taken for a machine that is gone. If the machine is no longer offered, or its driver does not start the image of the run, the deployment fails `offer_gone`, and if its price is more than one cent an hour above the one the launch showed, or at all above the `maxPricePerHourMicroUsd` of the launch or the last resume, `price_changed`. If the list cannot be read, nothing is written and the step comes again.
2. The [row of the run](#the-platforms-own-total) is written, which counts the money before anything is asked of the provider. A total that no longer fits the budget fails the deployment `budget_short`.
3. The pod is looked for by its name, `cm-<deployment id>-<run>`. A pod that is there is taken over, and nothing more is rented: steps 4 and 5 are left out.
4. A template of the same name is made, or the one that is there is used: the agent image of `rental.agent-image` pinned by its digest, the ports 22, 7870 and 7871, the start script, and the settings of the agent, with a key made for this run alone.
5. The pod is rented with an idempotency key of the run, so that a repeat never rents a second one, and its id is stored at once.
6. The provider is told when to remove the pod (the time limit and the grace), and the template, which holds the agent's key, is deleted.

Steps 4 to 6 are Lium's. A virtual machine is ordered in one call that carries its user data ([the first boot](vm-machines.md#the-first-boot)): no template, no idempotency key and, at [UpCloud](providers/upcloud.md), [Verda](providers/verda.md) and [Hyperstack](providers/hyperstack.md), no end time. Hyperstack is asked once more, with the plain image, where it refuses [the image with the driver](providers/hyperstack.md#a-rented-machine) for the card.

A rent the provider refuses, with no pod of the name listed, closes the run at no cost and deletes the template, and the deployment fails `budget_short` (the budget or balance at the provider), `price_changed` or `offer_gone`. [Verda](providers/verda.md)'s 503 with the code `service_unavailable` (no capacity) is such a refusal (`offer_gone`). [Hyperstack](providers/hyperstack.md)'s 409 to a create, which says that the name is taken, is none: the run stays open and the machine is looked for by its name. A template of step 4 that the provider refuses (a 4xx other than 408, 425 and 429) fails the deployment at once with the same reasons: no rent call was sent, so the run is closed at no cost when it is released. Anything else (no answer, a timeout, a 429 or any other server error, a list that cannot be read, or a refusal while the pod is listed) ends nothing: the step comes again, on the open run when its row was written, until `requested` runs out of time (`machine_unreachable`).

## The agent of a rented machine

The start goes on through the agent of the pod, with the same calls and the same limits as on [a machine of your own](own-machine.md#the-agents-routes), over TLS pinned to the certificate that agent proved. The first call finds the agent:

1. The pod is read by its id. Its address is used only while the pod is `RUNNING`, together with the ports the provider opened for 7870 (the agent) and 7871 (the engine). A pod that does not say its address and both ports is read again at the next try.
2. The agent proves itself: it answers the sha256 of its certificate, and an HMAC under the key made for this run of that sha256 and of a number the service drew for this call. The call carries no key. A certificate or a proof that does not match stores nothing.
3. The address, the two ports and the pin are written together to the [row of the run](#the-platforms-own-total). The later calls of the service to the agent, and its checks of the engine, go there over TLS that accepts that certificate alone, and the calls to the agent carry the key of the run. Without the pin nothing is sent, and there is never a plain HTTP call.

An instance that restarted, or did not make the rent, reads the address and the pin from the row ([row 88 of the known gaps](../reference/gaps-ceilings.md)). A pod that restarts makes a new certificate, which the pin refuses.

When the first call finds a pod that is not `RUNNING`, and later whenever the agent does not answer, the status the provider gives the pod decides:

| Status of the pod | Before the agent was reached | After |
|---|---|---|
| `RUNNING`, `PENDING`, `START_PENDING`, `REBOOT_PENDING` | tried again | tried again |
| `CREATION_FAILED` | `machine_unreachable` | `machine_unreachable` |
| `FAILED`, `BROKEN`, `REBOOT_FAILED` | `machine_unreachable` | `machine_taken` |
| `STOPPED`, `STOP_PENDING` | `machine_taken` | `machine_taken` |
| `DELETING` | `machine_taken` | `machine_taken` |
| any other word, or none | tried again | tried again |
| no pod of that id | tried again | `machine_taken` |
| the pod cannot be read | tried again | tried again |

The words are Lium's. A virtual machine is read the same way by its own: at UpCloud `started` is as `RUNNING`, `maintenance` as `PENDING`, `stopped` as `STOPPED`, `error` as `FAILED`, and any other word is tried again.

A reason in the table ends a start in a state that calls the agent. `checking` asks the engine, and a failed check asks the agent once: a pod that was taken ends the deployment `machine_taken`, anything else keeps the reason of the check (`check_health` or another `check_*`). A pod that is not there before its agent was first reached is tried again until `renting_timeout`. A pod that the platform itself deletes is not read as taken: it deletes the pod of a run only when the deployment is stopping or has landed, and then no agent is asked. Tries end with the time of the state (`renting_timeout`, `download_timeout` and the others of [a launch](../services/deployment.md#a-launch)). A deployment that already serves is judged by the watch: when the engine's health fails the agent is asked once, and a taken pod ends the deployment at once, `failed` with the reason `machine_taken`, without waiting for the ten misses. Nothing is rented again by itself, and **Retomar** is the way on. A [budget of the provider's key](#make-the-providers-key) that is spent deletes the pods, and the platform cannot tell that from a machine the provider took: the deployment ends `machine_taken`, whose sentence then names the wrong cause.

## The limits of a run

The platform ends a run of its own accord in three cases. Each time the deployment goes through `stopping`, the machine is [deleted](#releasing-a-machine) with its disk, and nothing is rented again by itself.

- **The time limit.** A run ends `rental.limit` after its rent (4 hours by default), at the time kept in its row, which [more time](#more-time) moves later. The first step of the deployment that finds that time passed stops it: it lands `stopped` with the reason `time_limit`. This holds in every state from `requested` to `serving`, and in `switching_model`, also for an organization that has left `rental.organizations`. At Lium the deletion asked of the provider is only the net under it. [UpCloud](providers/upcloud.md), [Verda](providers/verda.md) and [Hyperstack](providers/hyperstack.md) have no such net: while the platform is down nothing deletes their server.
- **A slow download.** From the eighth minute of `downloading` a rented machine is given back when all three hold: at the pace so far the whole download takes more than `rental.max-download` (30 minutes by default), the average speed so far is below `rental.min-download-bytes-per-second` (20,000,000 by default; 0 turns the rule off), and the speed the agent reports at that look is below it too (no speed counts as below). The pace and the average are the bytes done over the time since the state began. A rented machine pulls the engine image on the same link while the model comes in, which lowers the average: hence the wait and the third condition. With no byte done or no total yet, the [stall rule of the download](../services/deployment.md#a-launch) covers it. The deployment lands `failed` with the reason `machine_too_slow`. How fast a machine rented from Lium really downloaded is kept for the machine (none is kept for a [virtual machine](vm-machines.md#the-offers)) and said on [its offer](../services/catalog.md#machines) as `measuredDownloadMbps`, once 12 GiB of the download of a launch or a resume have arrived (with fewer the image can still be coming in), renewed while bytes keep coming and so left behind however the download ends, or when the machine is given back here: the bytes over the time, or the last speed the agent reported where that is higher, at most twice the former.
- **No request.** A serving deployment whose engine has counted no new token and has had no request running for `rental.idle` (60 minutes by default) is stopped: it lands `stopped` with the reason `idle_timeout`, and **Retomar** rents again. It is not while a change of model is open. After a healthy `/health` the watch reads the engine's `/metrics` and takes the sum of the prompt and the answer tokens it has counted: `vllm:prompt_tokens_total` and `vllm:generation_tokens_total` on vLLM, `basalt_prompt_tokens_total` and `basalt_generation_tokens_total` on Basalt, `llamacpp:prompt_tokens_total` and `llamacpp:tokens_predicted_total` on llama.cpp. A request is what moves that sum, so a health read is none. llama.cpp and Basalt add an answer's tokens to it only when the request ends, so the watch also takes the engine's gauge of the requests running now (`vllm:num_requests_running`, `basalt_requests_running`, `llamacpp:requests_processing`): a long answer holds the machine. A running request starts the time again, and so does any change of the sum, downwards too (an engine that restarted counts from zero). The time starts when the deployment starts to serve, so set-up and download are never idle, and `rental.organizations` does not switch the rule off. The sum and its time are kept on the row, so a restart of the backend does not lose them. While `/metrics` cannot be read nothing is counted and nothing is stopped (one warning for the run), and the time limit still ends it. `idleSince` of the deployment says since when no request came; it is null while a change of model is open, because the counters are not read then.

**Pause and resume.** **Pausar** on the website (`stop`, of a deployment that serves or changes its model) deletes the machine and keeps the deployment. **Retomar** (`resume`, also of a failed one) rents the same offer as a new run: a new pod, a new time limit, and the model is downloaded again. A resume can also [change the context, the slots and the queue](../api/reference-usage.md#post-organizationsorgdeploymentsnamecancel-stop-resume-and-end); the price and the download are those of any resume. It reads the price of all the cards again; where the list does not show the offer, the last price stays and the rent decides. So **Retomar** after `price_changed` reads the provider's list again, and while the list stays under what the machine charges, each try can rent, delete and cost some minutes; nothing retries by itself, and [the budget](#the-platforms-own-total) caps it. It is refused, with nothing written and nothing rented:

- `wrong_state` after `machine_too_slow`, because it would rent the same machine (of a virtual machine, one of the same type): launch on another one;
- `offer_unknown` when the organization is no longer in `rental.organizations`;
- `price_changed`, with the price of the new run, when that is above the `maxPricePerHourMicroUsd` the call sent (the one it sends is also the ceiling of the new run, and none clears the one before);
- `rental_budget_short` when the total, plus this price for the time limit and the grace, is above the budget, the test a launch makes.

## More time

An owner or an admin adds 1 to 4 hours to the time limit of a deployment that serves or changes its model with [`extend`](../api/reference-usage.md#post-organizationsorgdeploymentsnameextend). The body says the limit the page shows, so a repeat, a second click or a second tab never adds twice. The later limit is refused with `invalid_request` when the organization is no longer in `rental.organizations` and when it is more than 24 hours after the rent. `rental.extend-past-net` is true by default, so a limit may go past the outer end named at the rent: the planned removal moves with it. Setting it false is the brake should the provider stop moving that removal: a limit is then also refused when it and the grace would end after the outer end, which with the defaults (a limit of 4 hours, a grace of 15 minutes, an outer end of 5 hours) refuses any more time.

Before anything is counted or asked, the organization must be active, as for a resume (`organization_not_active`): the platform pays for the machine.

The money is counted before the provider is asked. The platform's total plus the added hours at the run's price must be at most the budget (`rental_budget_short`), and the run's row takes the later end that is about to be asked, which `maxCostMicroUsd` follows. Then a Lium pod is told its new end (`schedule-removal`) and read back (at UpCloud, Verda and Hyperstack there is no end to tell, so the limit moves at once), and only then the limit moves and the deployment gets the event `extended`. A pod that does not show the new end (a minute of difference is allowed), or a provider that does not answer within 6 s a call, is 503 `provider_unavailable`: the limit stays where it was and the money stays counted as asked, so the total can be too high and never too low. The same body can be sent again. A stop pressed while the provider is asked wins: the call answers `wrong_state`, no limit moves, and what was counted stays counted until the machine is proven gone. What is left open is a [known gap](../reference/gaps-ceilings.md).

## Releasing a machine

A rented machine is released by deleting it, with its disk, so the hold on it is freed only when the provider proves it gone. No agent is asked: a machine that is gone has none. The service deletes the pod by its id and counts it gone only when, after an answered delete, the pod is not found by its id and the account lists no pod of its name (a pod found under the name with another id is deleted too). UpCloud deletes a stopped server only, so the first try stops it and a later one deletes it with its disks. An answered delete alone proves nothing: until that proof the delete is sent again at every try, and the run goes on costing. A pod that was asked for and never seen is given up 10 minutes after the last rent call. A run for which no rent call was ever sent (the provider refused the template, say) has nothing to wait for: it is closed at no cost the first time its release is tried. While the removal is not proven, the deployment stays in `stopping`. After the 12 minutes of that state it lands with the event `release_pending` and the detail `removal_unconfirmed`, keeps the hold, and the platform asks again every minute until the machine is gone (event `released`).

## The sweep

Every minute the deployment service lists, at each provider, the pods of its account and what a rent can leave there (at Lium a template, which costs nothing; elsewhere it can be a disk, which bills) and compares their names with its own rows. Only a name of the exact shape `cm-<deployment id>-<run>` is looked at, so a pod or a template of another name, such as one made by hand, is never touched.

- A pod is kept while the deployment of its name is at that run and has not landed (`stopped`, `failed` or `ended`), or still holds its machine. Every other pod is deleted. Of two pods under one run's name, the second one is deleted once the list also shows the one the run holds.
- A template is kept only while the deployment of its name is at that run and in `requested`, which is when a rent uses it. Every other one is deleted. A disk that bills goes under the name of its pod and is kept exactly as long as that pod would be.
- At most 5 pods and 5 leftovers of a provider are deleted in one pass.
- Each provider is swept on its own. A list that cannot be read, or a database that does not answer, stops that provider's pass before anything of it is deleted, and no other provider's. A delete that fails is a warning, and the next pass tries again; the pass that stops an UpCloud server counts as one that failed, and so does one that still finds a [Verda instance](providers/verda.md#a-rented-instance) listed right after its accepted delete: that stray instance may then raise no `RentalStrayDeleted`, while a volume left behind and deleted by a later pass still counts `pod_deleted`.
- What a pass deletes and what it cannot do is counted in `carmona_rental_sweep_total` ([metrics](metrics.md)). A pod or disk counted as deleted raises [`RentalStrayDeleted`](alerts.md#rentalstraydeleted), and a sweep that keeps failing raises [`RentalSweepFailing`](alerts.md#rentalsweepfailing). Both are only states in Grafana and Prometheus: nothing pages anybody.

The sweep does not ask `rental.organizations`. It runs at a provider whose key file was read; at one with no readable key it does nothing, and writes a warning every pass while a run at that provider is open. Its log lines name the deployment and the run, never an id of the provider.

## Make the provider's key

These are Lium's steps; the pages of the [providers of virtual machines](vm-machines.md) say how to make theirs. Make a key for this installation alone, never the default key.

1. Give it the scopes `read` and `rent` only. A default key also has `manage`, which with `account` pod visibility can edit and delete the other pods of the account.
2. Set its pod visibility to `own`.
3. Give it a lifetime budget, for example US$4. This is the one limit that holds whatever the platform does.
4. Put the key, one line of 16 to 200 printable characters, in the file that `carmona.deployment.rental.api-key-file` names (default `/run/secrets/lium_api_key`). It is never written to a log, an event or an error.
5. Put the public key to install on a new machine, one line, in the file that `carmona.deployment.rental.ssh-public-key-file` names (default `/run/secrets/rental_ssh_pub`).

One key serves one installation: every pod is named with the fixed prefix `cm-`, by which the installation finds its own ([row 83 of the known gaps](../reference/gaps-ceilings.md)): a second installation on the same key would delete the pods of the first.

## When the key file is read

Lium's key is read once, at start. A missing or malformed file never stops the start. With no well formed key in it, a warning that names the setting (never the path or the content) is written when an organization is listed in `rental.organizations`, when a run of a rented machine is still open, or when the file could be read and is malformed. The public key file is read at each new rent.

That key file is Lium's. The one of a provider of virtual machines (`rental.providers.<id>.api-key-file`) holds lines of 8 to 200 printable characters without spaces; an empty or missing one leaves that provider off. It is read at each call, so a changed one needs no restart, and a line that is not such a line warns at every read. Which providers the catalog lists is settled at start ([the settings](configuration.md#deployment-service)).

`carmona.deployment.rental.organizations` lists the ids of the organizations that may rent a new machine, and nobody is listed by default. Emptying it stops new rents only: the key is still read and the [sweep](#the-sweep) goes on, so that what is already rented can be deleted.

Every setting is listed in [Settings by service](configuration.md#deployment-service).
