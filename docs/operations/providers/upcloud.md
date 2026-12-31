# UpCloud

The platform rents virtual machines from [UpCloud](https://upcloud.com): a server with one GPU in Helsinki (`fi-hel2`), on demand, never a spot plan. This page says what is its own. What holds for every provider of virtual machines is on [Virtual machines](../vm-machines.md), and what limits the money, the time limits, the release and the sweep on [Rented machines](../rented-machines.md).

## The key

- Sign-in is an API token. It always carries an expiry date, and can be tied to the address ranges it is used from.
- Narrowest rights: a token made by a member of the account with limited access, with an expiry date and, where the platform has a fixed address, `allowed_ip_ranges`.
- Put the token, one line, in the file that `carmona.deployment.rental.providers.upcloud.api-key-file` names (default `/run/secrets/upcloud_api_key`). Any other number of lines is no key. The file is read at each call, so a new token needs no restart; the first one does, for the [catalog](../vm-machines.md#the-offers) to list UpCloud.
- Put the public SSH key in the file that `carmona.deployment.rental.ssh-public-key-file` names: without it nothing is rented. It goes to the `root` account of the server, whose port 22 the [boot script](../vm-machines.md#the-first-boot) keeps closed.
- UpCloud names no spending limit for a token: what bounds the spending there is the prepaid balance of the account, so leave automatic top-up off.
- One account serves one installation: the [sweep](../rented-machines.md#the-sweep) deletes every server and disk named `cm-<deployment id>-<run>` that this installation does not own.

## What is offered

- A plan with one GPU that UpCloud says is free in the zone now, of a card that `catalog/gpus.json` names with 16 GB or more, inside the platform's [price cap and floors](../rented-machines.md#what-can-be-offered). What the answer about free cards looks like is not documented by UpCloud; an answer the client cannot read offers nothing.
- The price the platform counts is the plan, a 300 GB MaxIOPS disk and the public IPv4 address. Only the plan and the address are read from UpCloud's price list; the disk is a fixed 0.25 US$ a GB-month of 730 hours, so a change of UpCloud's disk price is not followed. The list's figures are read as cents, which the API does not say: a plan under US$0.10 or over US$20 an hour is not offered, and without a price for the address nothing is.
- Docker gets 280 GiB of the disk, so a model of up to 240 GiB of weights fits ([the rule](../rented-machines.md#the-disk-a-model-has-to-fit-in)).

## A rented server

- It is made from UpCloud's template of Ubuntu 24.04 with the NVIDIA driver, with its firewall off at UpCloud: the [boot script](../vm-machines.md#the-first-boot) closes all but the agent and the engine.
- It is billed by the started hour, so a run of ten minutes counts one hour.
- UpCloud's API names no end time, so the platform is the only timer. While it is down nothing deletes a server, which goes on costing until the balance of the account is used up (the boot script powers it off after 25 hours, which is no delete).
- UpCloud deletes a stopped server only: a release stops it, and a later try deletes it with its disks and backups. In the [sweep](../alerts.md#rentalsweepfailing) such a stop counts once as a failed delete.
- A disk left alone while its run is not over is kept until it is, and the platform's total does not count it: about US$0.10 an hour, under US$3 for the longest run. The sweep deletes it after that.

## Not proven

No call to UpCloud has been made: what is read from its API pages or guessed is settled by a first rental, among it the unit and the names of the price list, the shape of the answer about free cards, the id of the template, and whether the power-off after 25 hours ends what the card costs.
