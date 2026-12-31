# DigitalOcean

The platform rents virtual machines from [DigitalOcean](https://www.digitalocean.com): a GPU Droplet with one GPU in Toronto (`tor1`), on demand. This page says what is its own. What holds for every provider of virtual machines is on [Virtual machines](../vm-machines.md), and what limits the money, the time limits, the release and the sweep on [Rented machines](../rented-machines.md).

## The key

- Sign-in is a token with custom scopes and an expiry date. The scopes cannot be changed once it is made.
- Narrowest rights: `droplet:create`, `droplet:read`, `droplet:delete`, `sizes:read`, `ssh_key:read`, `ssh_key:create`, `tag:read`, `tag:create`, `firewall:read` and `firewall:create`, and the read scopes DigitalOcean may ask for beside `droplet:create` (`regions:read`, `actions:read`, `image:read`, `snapshot:read`, `vpc:read`).
- A token cannot be narrowed to one droplet: `droplet:delete` deletes any droplet of the account. Use an account that holds nothing else.
- Put the token, one line, in the file that `carmona.deployment.rental.providers.digitalocean.api-key-file` names (default `/run/secrets/digitalocean_api_key`). Any other number of lines is no key. The file is read at each call, so a new token needs no restart; the first one does, for the [catalog](../vm-machines.md#the-offers) to list DigitalOcean.
- Put the public SSH key in the file that `carmona.deployment.rental.ssh-public-key-file` names: without it nothing is rented. It goes to the `root` account of the droplet, whose port 22 the [boot script](../vm-machines.md#the-first-boot) keeps closed.

## The account

- DigitalOcean charges a card afterwards and has no spending limit, only alerts by e-mail: set one. What bounds the spending is the [platform's own total](../rented-machines.md#the-platforms-own-total) and the number of GPU droplets the account is allowed.
- A new account may be allowed no GPU droplet: raise its resource limit first.
- One account serves one installation: the [sweep](../rented-machines.md#the-sweep) deletes every GPU droplet named `cm-<deployment id>-<run>` that this installation does not own.

## What is offered

- A size with one GPU that DigitalOcean says is available in `tor1`, of an NVIDIA card that `catalog/gpus.json` names with 16 GB or more, inside the platform's [price cap and floors](../rented-machines.md#what-can-be-offered). A size with no price that can be read, or one over US$100 an hour, is not offered.
- The price the platform counts is DigitalOcean's price of an hour of the size, read again before each rent. The disk and the public address come with the droplet. Traffic beyond what the size includes is billed on top, and the platform does not count it.
- Docker gets the droplet's disk less 20 GiB: of a 500 GiB disk that is 480 GiB, so a model of up to 440 GiB of weights fits ([the rule](../rented-machines.md#the-disk-a-model-has-to-fit-in)).

## A rented droplet

- It is made from DigitalOcean's plain image of Ubuntu 24.04 (`ubuntu-24-04-x64`), not from its image for AI, whose driver is older than 595: the [boot script](../vm-machines.md#the-first-boot) installs the driver and restarts once.
- Before a droplet is ordered the platform makes what the account lacks: the tag `cm`, the public SSH key and the cloud firewall `cm-agent` on that tag (in: TCP 7870 and 7871; out: all TCP, UDP and ICMP, without which nothing leaves the droplet). What is there under the name, or for the key under any name, is used as it is, so a `cm-agent` made by hand has to carry the tag and these rules. Where DigitalOcean refuses one of these calls, say for a scope the token lacks, the deployment fails `offer_gone` before any droplet is ordered.
- DigitalOcean has no idempotency key and names need not be unique, so a rent that got no answer is never sent again: the droplet is looked for by its name.
- It is billed by the second, a minute at least.
- DigitalOcean takes no end time, so the platform is the only timer. While it is down nothing deletes a droplet, which is billed until someone deletes it: a powered-off droplet is billed like a running one, so the boot script's power-off after 25 hours does not end the bill.
- A release deletes one droplet by its id, never by its tag.
- After a 429 nothing is sent to DigitalOcean until its `retry-after` has passed, a minute at most.

## Not yet checked against DigitalOcean

No call has been made to DigitalOcean itself. The client holds these, which only an account can show:

- the words of `gpu_info.model`, which the card table is asked with; a card under another word is not offered;
- `gib` as the unit of the card's memory, `memory` of a size in MiB and `disk` in GiB;
- that the price of a size holds the disk and the address;
- `links.pages.next` as the sign of a further page;
- the answer for a tag that is not there (404), and the fields of the lists of SSH keys and firewalls;
- which of the scopes above are needed;
- that the driver install and restart fit in `rental.vm.renting-timeout`.
