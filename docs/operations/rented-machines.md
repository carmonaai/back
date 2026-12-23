# Rented machines

This page is for the person who runs the stack and wants it to rent GPU machines from a provider. **No code path rents a machine yet.** What exists is the record of the money, the [gates of a launch](#the-gates-of-a-launch), the settings, the two key files, the [release](#releasing-a-machine) of a rented machine and the [sweep](#the-sweep) of pods nobody owns; the calls that rent and delete the pod of a run are not written. The provider whose public list the [catalog](../services/catalog.md) reads is the one the settings point at (`rental.api-url`, default `https://lium.io/api`).

## What limits the money

In the order they are trusted:

1. **The budget of the key itself**, which you set at the provider and no program here can raise (next section).
2. **A deletion asked of the provider** (not built yet): at the rent the provider is to be told to delete the machine by itself after the time limit and the grace, with an outer end in whole hours. The record of each run has a place for both ends.
3. **The platform's own total**, in millionths of a US dollar, written before the provider is called (below).
4. **The sweep**, which deletes a pod of this installation that nothing owns ([below](#the-sweep)).

## The platform's own total

Each run of a deployment that rents a machine has one row in `deployments.rental_run`, written before the call to the provider.

- A run whose pod was deleted counts the price of an hour for the time from the rent to the answered delete.
- Every other run counts the price from the rent to the latest of three: the time limit plus the grace, the latest end asked of the provider, and now. A pod whose deletion keeps failing goes on costing, so it goes on counting.
- Each run counts in whole seconds and is rounded up to a millionth of a dollar.
- A rent goes ahead only if the total, plus the price for the time limit and the grace, is at most `rental.budget-micro-usd`, which is 0 by default. One reservation at a time reads and writes the total.

A database restored from an older copy forgets what was spent, so after a restore only the budget of the provider's key binds.

## The gates of a launch

A rented machine is offered as `lium:<executor id>:<cards>`, with 1, 2, 4 or 8 cards. Nothing answers such an id yet, so a launch on one ends as `offer_unknown`. These are the gates it has to pass, in this order, each before anything is written:

1. **Who may rent.** The organization is in `rental.organizations` and the id names a number of cards. Otherwise `offer_unknown`, and the provider is not asked.
2. **The offer.** `offer_unknown` when the provider has none, `offer_unavailable` when a deployment of ours already holds that machine.
3. **No token.** No Hugging Face token and no gated model, because the host of a rented machine can read what is on it: `rental_token_refused`.
4. **The model on the machine.** More than one card takes vLLM (`basalt` and `llamacpp` take one), and the disk has to hold the model's weights: `rental_requirements`.
5. **The money.** The platform's total, plus this price for the time limit and the grace, is at most the budget (exactly the budget passes): `rental_budget_short`.

The first gate is asked a second time before the rent: an organization taken off the list after its launch has its deployment fail `offer_gone`, and nothing is rented.

A launch on a machine of your own goes through the second gate only, beside the check every launch runs that the model fits the machine's cards and their memory: nobody is asked who may rent, a Hugging Face token is taken, and there is no disk test and no rental budget. A resume (**Retomar** on the website) runs no second disk test.

## Releasing a machine

A rented machine is released by deleting it, with its disk, so the hold on it is freed only when the provider proves it gone. No agent is asked: a machine that is gone has none. While the removal is not proven, the deployment stays in `stopping`. After the 12 minutes of that state it lands with the event `release_pending` and the detail `removal_unconfirmed`, keeps the hold, and the platform asks again every minute until the machine is gone (event `released`).

## The sweep

Every minute the deployment service lists the pods and the templates of the provider account and compares their names with its own rows. Only a name of the exact shape `cm-<deployment id>-<run>` is looked at, so a pod or a template of another name, such as one made by hand, is never touched.

- A pod is kept while the deployment of its name is at that run and has not landed (`stopped`, `failed` or `ended`), or still holds its machine. Every other pod is deleted, at most 5 in one pass.
- A template is kept only while the deployment of its name is at that run and in `requested`, which is when a rent uses it. Every other one is deleted.
- A list that cannot be read, or a database that does not answer, stops the pass before anything is deleted. A delete that fails is a warning, and the next pass tries again.

The sweep does not ask `rental.organizations`. It runs when the key file was read; with no readable key it does nothing, and writes a warning every pass while a run of a rented machine is open. Its log lines name the deployment and the run, never an id of the provider.

## Make the provider's key

Make a key for this installation alone, never the default key.

1. Give it the scopes `read` and `rent` only. A default key also has `manage`, which with `account` pod visibility can edit and delete the other pods of the account.
2. Set its pod visibility to `own`.
3. Give it a lifetime budget, for example US$4. This is the one limit that holds whatever the platform does.
4. Put the key, one line of 16 to 200 printable characters, in the file that `carmona.deployment.rental.api-key-file` names (default `/run/secrets/lium_api_key`). It is never written to a log, an event or an error.
5. Put the public key to install on a new machine, one line, in the file that `carmona.deployment.rental.ssh-public-key-file` names (default `/run/secrets/rental_ssh_pub`).

One key serves one installation: every pod is named with the fixed prefix `cm-`, by which the installation finds its own ([row 83 of the known gaps](../reference/gaps-ceilings.md)): a second installation on the same key would delete the pods of the first.

## When the key file is read

The key is read once, at start. A missing or malformed file never stops the start. With no well formed key in it, a warning that names the setting (never the path or the content) is written when an organization is listed in `rental.organizations`, when a run of a rented machine is still open, or when the file could be read and is malformed. The public key file is read at each new rent.

`carmona.deployment.rental.organizations` lists the ids of the organizations that may rent a new machine, and nobody is listed by default. Emptying it stops new rents only: the key is still read and the [sweep](#the-sweep) goes on, so that what is already rented can be deleted.

Every setting is listed in [Settings by service](configuration.md#deployment-service).
