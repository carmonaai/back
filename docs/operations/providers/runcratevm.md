# Runcrate

The platform rents virtual machines from [Runcrate](https://www.runcrate.ai): a machine with one GPU on a datacenter host in Des Moines, Kansas City or Montreal, on demand. This page says what is its own. What holds for every provider of virtual machines is on [Virtual machines](../vm-machines.md), and what limits the money, the time limits, the release and the sweep on [Rented machines](../rented-machines.md).

## The key

- Sign-in is an API key that belongs to one environment. Make an environment for this installation alone.
- Narrowest rights: a key that is not an owner's or admin's, with top-ups off.
- The environment's firewall opens port 22 only. An owner or admin adds the two rules the platform needs, TCP 7870 and 7871, once, in the provider's dashboard. The platform neither adds nor checks them: without them a machine is rented, never answers and is deleted at the renting timeout.
- Put the key, one line, in the file that `carmona.deployment.rental.providers.runcratevm.api-key-file` names (default `/run/secrets/runcratevm_api_key`). Any other number of lines is no key. The file is read at each call, so a new key needs no restart; the first one does, for the [catalog](../vm-machines.md#the-offers) to list Runcrate.
- Put the public SSH key in the file that `carmona.deployment.rental.ssh-public-key-file` names: without it nothing is rented. It is added to the account once, under the name `cm-` and 8 hex digits, and port 22 of a rented machine takes that key only, no password.

## The account

- Runcrate takes prepaid credit. Leave automatic recharge off.
- Set a monthly budget on the environment, in the dashboard: at its end Runcrate terminates the on-demand machines.
- One environment serves one installation: the [sweep](../rented-machines.md#the-sweep) deletes every machine named `cm-<deployment id>-<run>` that this installation does not own.
- A machine is given its launch script, which holds the key of its run, and the members of the workspace may be able to read it: let in only who may have that key.

## What is offered

- A type of instance with `deployment_type` `vm`, one GPU, ports that are reached without a mapping (`port_mapped` false), no minimum charge beyond one minute, not marked community or spot, of an NVIDIA card that `catalog/gpus.json` names with 16 GB or more, inside the platform's [price cap and floors](../rented-machines.md#what-can-be-offered).
- Only the three cities: the city is what stands before the first comma of the type's `region` or `location`, with case, spaces and hyphens left aside. An offer is `runcratevm:<instance type id>@<region>:1`, the region `des-moines`, `kansas-city` or `montreal`. An id over 64 characters is not offered.
- The price the platform counts is Runcrate's `hourly_rate`, read again before each rent. A type with no price that can be read, or one over US$100 an hour, is not offered.
- Runcrate states no stock: a type that is listed is taken to be there.
- Docker gets the machine's disk less 20 GiB: of 625 GiB that is 605 GiB, so a model of up to 565 GiB of weights fits ([the rule](../rented-machines.md#the-disk-a-model-has-to-fit-in)).

## A rented machine

- The [boot script](../vm-machines.md#the-first-boot) is the machine's launch script. No image is named, and no community or spot machine is asked for. No idle shutdown is set, which would end a machine that serves with nobody logged in.
- It is ordered with a longest run, from the time of the order to the time limit plus the grace, of 5 minutes to 7 days. Runcrate counts it from when the machine runs and terminates the machine at its end, so while the platform is down the bill stops then, a little after the platform would have deleted it.
- [More time](../rented-machines.md#more-time) asks for the new longest run, counted from when the machine was made, and reads the machine back: it has to show an end no more than a minute earlier than the one asked. Past 7 days, or where the machine does not show it, the call is 503 `provider_unavailable`.
- Runcrate has no idempotency key and names need not be unique, so a rent that got no answer is never sent again: the machine is looked for by its name.
- Where Runcrate answers the order with a price more than a cent above the one rented at, the delete is sent at once. If it ends the machine, the deployment fails `price_changed` and the [platform's total](../rented-machines.md#the-platforms-own-total) counts nothing for the run, although a machine was rented and Runcrate bills a minute at least. If it does not (a `202`, say), the run stays open and the next rent step takes the machine over: the deployment fails `price_changed` only once the machine runs and a read says the price in `cost_per_hour`. Where no read says it, the machine is kept and counted at the price it was rented at.
- It is billed by the second, a minute at least.
- A release deletes one machine by its id. Runcrate may answer that it has not ended it yet (`202`, its minimum charge): the delete is sent again, and the run goes on costing until the machine is gone or `terminated`.

## Not yet checked against Runcrate

No call has been made to Runcrate itself. The client holds these, which only an account can show:

- the shape of an instance type's id: one with `:`, `@` or a space, or too long for an offer, is offered nowhere, and one that changes from list to list is gone at the rent;
- how a region is written;
- `gpu_type` as the card table is asked with it, and `vram_gb`, without which a card sold in two memory sizes is offered only when its name says which;
- the words of `tier` and `pricing` for a community or spot machine;
- that `hourly_rate` and `cost_per_hour` are US dollars for the whole machine, disk and address included;
- the shape of a list (`data`, `meta.hasMore`, `meta.cursor`, the `cursor` parameter) and of a read (`data`, `ip`, `created_at`, `auto_stop_at`): a machine that does not say `created_at` keeps the end it was made with, and every extend of it is refused;
- the answer for an SSH key the account already holds (409), and that a key without an owner's rights may make keys, instances and changes to their longest run;
- that the launch script runs as a file, is taken at its size and leaves the machine reachable after the restart for the driver;
- that the machine's image takes the boot script's driver and Docker steps;
- that all of it fits in `rental.vm.renting-timeout`.
