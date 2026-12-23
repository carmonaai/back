# Rented machines

This page is for the person who runs the stack and wants it to rent GPU machines from a provider. **No code path rents a machine yet.** What exists is the record of the money, [what the catalog shows](#what-the-catalog-shows), the [gates of a launch](#the-gates-of-a-launch), the settings, and the two key files; the calls to the provider and the sweep of pods nobody owns are not built. The provider whose public list the [catalog](../services/catalog.md) reads is the one the settings point at (`rental.api-url`, default `https://lium.io/api`).

## What limits the money

In the order they are trusted:

1. **The budget of the key itself**, which you set at the provider and no program here can raise (next section).
2. **A deletion asked of the provider** (not built yet): at the rent the provider is to be told to delete the machine by itself after the time limit and the grace, with an outer end in whole hours. The record of each run has a place for both ends.
3. **The platform's own total**, in millionths of a US dollar, written before the provider is called (below).
4. **A sweep** that deletes a pod of this installation that nothing owns. Not built yet.

## The platform's own total

Each run of a deployment that rents a machine has one row in `deployments.rental_run`, written before the call to the provider.

- A run whose pod was deleted counts the price of an hour for the time from the rent to the answered delete.
- Every other run counts the price from the rent to the latest of three: the time limit plus the grace, the latest end asked of the provider, and now. A pod whose deletion keeps failing goes on costing, so it goes on counting.
- Each run counts in whole seconds and is rounded up to a millionth of a dollar.
- A rent goes ahead only if the total, plus the price for the time limit and the grace, is at most `rental.budget-micro-usd`, which is 0 by default. One reservation at a time reads and writes the total.

A database restored from an older copy forgets what was spent, so after a restore only the budget of the provider's key binds.

## What the catalog shows

To an organization in `rental.organizations`, the [catalog](../services/catalog.md#machines) does not show a Lium row of its public list as it is: it shows what the provider offers of that executor (`lium:<executor id>:<cards>`), so that a row says what a launch of it would do. Where the provider offers nothing, or cannot be read, the list's row stays, with `rental_requirements`. While no rental provider is written, that is every Lium row. Every other organization reads the list's rows with `market_price_only`.

- **Rows.** One for each number of cards on which the model fits. Where it fits on none, one row, of the largest number its engine takes, that says why. Only vLLM splits a model over the cards of a rented machine, so a GGUF is offered on one card, and on a machine that rents two or more only it is one row with `rental_requirements`. A model that is not named, or whose fit cannot be told, gets one row, of the fewest cards.
- **The disk.** Each row is asked the launch's disk test with the model's weights (of a GGUF, the file the row judges). A row that fails it is not rentable: `rental_requirements`.
- **Money.** `pricePerHourMicroUsd` is the price of the cards of the row together, and `maxCostMicroUsd` that price for the time limit `rental.limit` (`limitMinutes`). `idleMinutes` is `rental.idle`. The budget is not asked here, so a launch can still end as `rental_budget_short`.
- **Available** says that no deployment of ours holds the machine. Whether the pod answers is not asked: it does not exist yet.
- **Presets** list a rented offer in `offerIds` when its card and number of cards are the preset's and no deployment of ours holds the machine. The disk and the money are asked by the launch.

## The gates of a launch

A rented machine is offered as `lium:<executor id>:<cards>`, with 1, 2, 4 or 8 cards. Nothing answers such an id yet, so a launch on one ends as `offer_unknown`. These are the gates it has to pass, in this order, each before anything is written:

1. **Who may rent.** The organization is in `rental.organizations` and the id names a number of cards. Otherwise `offer_unknown`, and the provider is not asked.
2. **The offer.** `offer_unknown` when the provider has none, `offer_unavailable` when a deployment of ours already holds that machine.
3. **No token.** No Hugging Face token and no gated model, because the host of a rented machine can read what is on it: `rental_token_refused`.
4. **The model on the machine.** More than one card takes vLLM (`basalt` and `llamacpp` take one), and the disk has to hold the model's weights: `rental_requirements`.
5. **The money.** The platform's total, plus this price for the time limit and the grace, is at most the budget (exactly the budget passes): `rental_budget_short`.

A machine of your own goes through none of them. A resume (**Retomar** on the website) runs no second disk test.

## Make the provider's key

Make a key for this installation alone, never the default key.

1. Give it the scopes `read` and `rent` only. A default key also has `manage`, which with `account` pod visibility can edit and delete the other pods of the account.
2. Set its pod visibility to `own`.
3. Give it a lifetime budget, for example US$4. This is the one limit that holds whatever the platform does.
4. Put the key, one line of 16 to 200 printable characters, in the file that `carmona.deployment.rental.api-key-file` names (default `/run/secrets/lium_api_key`). It is never written to a log, an event or an error.
5. Put the public key to install on a new machine, one line, in the file that `carmona.deployment.rental.ssh-public-key-file` names (default `/run/secrets/rental_ssh_pub`).

One key serves one installation: every pod is named with the fixed prefix `cm-`, by which the installation finds its own ([row 83 of the known gaps](../reference/gaps-ceilings.md)).

## When the key file is read

The key is read once, at start. A missing or malformed file never stops the start. With no well formed key in it, a warning that names the setting (never the path or the content) is written when an organization is listed in `rental.organizations`, when a run of a rented machine is still open, or when the file could be read and is malformed. The public key file is read at each new rent.

`carmona.deployment.rental.organizations` lists the ids of the organizations that may rent a new machine, and nobody is listed by default. Emptying it stops new rents only: the key is still read, so that what is already rented can be deleted.

Every setting is listed in [Settings by service](configuration.md#deployment-service).
