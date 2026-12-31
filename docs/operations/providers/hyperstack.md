# Hyperstack

The platform rents virtual machines from [Hyperstack](https://www.hyperstack.cloud): a machine with one GPU in `CANADA-1`, on demand. This page says what is its own. What holds for every provider of virtual machines is on [Virtual machines](../vm-machines.md), and what limits the money, the time limits, the release and the sweep on [Rented machines](../rented-machines.md).

## The key

- Sign-in is an API key. It has no rights of its own and no expiry: it inherits the role of the user who made it, and carries all the account's rights with it.
- Narrowest: an account that holds nothing else. Delete the key by hand when it is no longer used.
- Put the key, one line, in the file that `carmona.deployment.rental.providers.hyperstack.api-key-file` names (default `/run/secrets/hyperstack_api_key`). Any other number of lines is no key. The file is read at each call, so a new key needs no restart; the first one does, for the [catalog](../vm-machines.md#the-offers) to list Hyperstack.
- Put the public SSH key in the file that `carmona.deployment.rental.ssh-public-key-file` names: without it nothing is rented. The platform makes an environment `carmona` in `CANADA-1` and registers the key there, each once. The name of the registered key is made from the public key itself, so another public key is registered beside the first. Port 22 is opened neither by the machine's rules at Hyperstack nor by the [boot script](../vm-machines.md#the-first-boot).
- Hyperstack names no spending limit. The account is prepaid, but billing goes on below a balance of zero: Hyperstack then hibernates the machines, which still bill their disk and address. Leave automatic top-up off and the balance small.
- One account serves one installation: the [sweep](../rented-machines.md#the-sweep) deletes every virtual machine of the account named `cm-<deployment id>-<run>`, in any environment, that this installation does not own.

## What is offered

- A flavor with one GPU that Hyperstack says is free in `CANADA-1` now, both on the flavor and in its stock list, of a card that `catalog/gpus.json` names with 16 GB or more (a `G` after the number of gigabytes is read as `GB`), inside the platform's [price cap and floors](../rented-machines.md#what-can-be-offered).
- The price the platform counts is the card and the public IPv4 address, both from Hyperstack's price list. A card under US$0.01 or over US$20 an hour is not offered, and without a price for the address nothing is.
- Docker keeps its data on the ephemeral disk of the flavor, so that is the disk the platform counts, a GB as 10^9 bytes ([the rule](../rented-machines.md#the-disk-a-model-has-to-fit-in)). A flavor whose ephemeral disk is under the disk floor is not offered.

## A rented machine

- It is made from Hyperstack's image of Ubuntu 24.04 with the driver 595 and Docker where that is listed for the region, else from the plain Ubuntu 24.04 image; a card that does not take the first gets the plain one. The [boot script](../vm-machines.md#the-first-boot) installs what is missing.
- It is asked with a public address, its ports not randomized, and a rule that lets TCP 7870 and 7871 in.
- Hyperstack bills by the minute, so the platform counts each run in started minutes.
- A name is taken only once: a create of a name that is there is refused, and the platform then looks for the machine by its name. A create that got no answer is not sent again.
- Hyperstack takes no end time, so the platform is the only timer. While it is down nothing deletes a machine, which is billed until it is deleted, also after the boot script has powered it off at 25 hours: a stopped machine bills in full.
- A release deletes the machine and never hibernates it. A delete that Hyperstack refuses, as while the machine is being made, is sent again. The run is closed once the machine is not found and no machine of its name is listed.
- `CREATING` and `BUILD` are read as pending, `ACTIVE` with an address as running, `ERROR` as failed, `SHUTOFF`, `HIBERNATING` and `HIBERNATED` as stopped, `DELETING` as deleting and `DELETED` as not there; any other word is tried again.

## Not proven

No call to Hyperstack has been made: what follows is read from its API pages or guessed, and a first rental settles it.

- The words of `gpu` in the list of flavors, which the card table and the price list must name, and that the stock list writes them the same way.
- That a price of the list is US dollars an hour for one GPU, and `PublicIP` for one address, and that a `discount_applied` there changes nothing of it.
- Which GB `ram` and `ephemeral` count (`ram` is read as GiB, `ephemeral` as 10^9 bytes), and that the ephemeral disk is mounted at `/ephemeral` at the first boot.
- That a name of 41 characters or more is taken: Hyperstack names 50 as the limit, and one of its examples 20. A name is never cut, because the sweep reads the deployment from it.
- The shapes of the lists of environments, keypairs and images, and that a taken name of an environment or a keypair is answered 409.
- Whether a card takes the image with the driver.
- That the user data runs at the first boot, and how long a machine takes to come up.
- Whether an id is a number or a text (both are read), that a read of a machine says its name, and that a page of the list past the last one is empty.
