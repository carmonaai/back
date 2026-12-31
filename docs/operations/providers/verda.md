# Verda

The platform rents virtual machines from [Verda](https://verda.com): an instance with one GPU in Finland (`FIN-01`, `FIN-02` or `FIN-03`), on demand, never a spot one. This page says what is its own. What holds for every provider of virtual machines is on [Virtual machines](../vm-machines.md), and what limits the money, the time limits, the release and the sweep on [Rented machines](../rented-machines.md).

## The key

- Sign-in is a client id and a client secret of a project. The provider offers no choice of rights.
- Narrowest: make them in a project that holds nothing else.
- Put the two, the id on the first line and the secret on the second, in the file that `carmona.deployment.rental.providers.verda.api-key-file` names (default `/run/secrets/verda_api_key`). Any other number of lines is no key. The file is read at each call, so a new secret needs no restart; the first one does, for the [catalog](../vm-machines.md#the-offers) to list Verda.
- The platform signs in with them for a token, which it keeps in memory until a minute before it ends. After a request answered "too many" nothing is sent to Verda until the time the answer names has passed, a minute at most.
- Put the public SSH key in the file that `carmona.deployment.rental.ssh-public-key-file` names: without it nothing is rented. The platform registers it in the project once and leaves it there. It goes to the `root` account of the instance, whose port 22 the [boot script](../vm-machines.md#the-first-boot) keeps closed.
- Verda names no spending limit for a key: what bounds the spending there is the prepaid balance of the project, so leave automatic top-up off and the balance small.
- One project serves one installation: the [sweep](../rented-machines.md#the-sweep) deletes every instance and volume named `cm-<deployment id>-<run>` that this installation does not own.

## What is offered

- An instance type with one GPU that Verda says is free in one of the three Finnish locations now, of a card that `catalog/gpus.json` names with 16 GB or more, inside the platform's [price cap and floors](../rented-machines.md#what-can-be-offered).
- The price the platform counts is the instance, at the price of its location where the list names one, and its 300 GB system volume at 0.20 US$ a GB-month of 730 hours. That volume price is a fixed figure: a change of Verda's is not followed. Only a price in US dollars from US$0.01 to US$20 an hour is read.
- Docker gets 280 GiB of the volume, so a model of up to 240 GiB of weights fits ([the rule](../rented-machines.md#the-disk-a-model-has-to-fit-in)).

## A rented instance

- It is made from Verda's image of Ubuntu 24.04 with CUDA and Docker; the [boot script](../vm-machines.md#the-first-boot) installs the driver it needs where an older one is there.
- Verda takes ten minutes ahead and gives back what was not used. The platform counts each run in started steps of ten minutes, which never counts too little.
- The platform asks for the instance at the price it read for it just before, the volume left out; where Verda's listed price is higher by then, Verda refuses and nothing is rented.
- Verda takes no end time, so the platform is the only timer. While it is down nothing deletes an instance, and the instance and its volume are billed until the balance of the project is used up, also after the boot script has powered the machine off at 25 hours: a shut-down instance still bills. The only protection is a small balance without automatic top-up.
- At a balance of zero Verda discontinues the instances and deletes their volumes, which can be restored for 96 hours.
- A release deletes the instance with its volume for good. The run is closed, and its cost ends, only once the instance is gone or discontinued and no volume of its name is left in the project or in its trash. A volume that is left is deleted by the release, and by the sweep. While Verda's list still shows an instance it was told to delete, the delete is not done: it is tried again, and a pass of the [sweep](../rented-machines.md#the-sweep) that ends so counts as one that failed, even where Verda accepted the delete. So does a pass that, right after deleting a volume of its name, still finds it listed. An instance that no deployment owns then counts `delete_failed` and not `pod_deleted`: if it is gone by the next pass, nothing more counts for it, and it raises no [`RentalStrayDeleted`](../alerts.md#rentalstraydeleted). A volume left behind and deleted by a later pass still counts `pod_deleted`.

## Not proven

No call to Verda has been made: what follows is read from its API pages or guessed, and a first rental settles it.

- The words of `model` in the list of instance types, which the card table must name; a card it does not name is not offered.
- That the project's SSH keys can be listed (`GET /v1/ssh-keys`), and the shape of that list.
- The fields of a volume and of the trash, and that a volume is deleted with `PUT /v1/volumes` and `is_permanent`.
- Whether the new id of an instance or of a key comes as plain text or as a JSON string (both are read).
- That the startup script sent with a new instance runs at its first boot, and which driver the image brings.
- That `price_per_hour` is what the whole instance costs an hour, and how `currency` spells US dollars (`usd` is read, in either case).
- That one answer holds each whole list: the API names no pages.
- That a discontinued instance keeps no attached volume. Where one stays and Verda refuses to delete it, the run stays open and billed until the volume is deleted by hand.
