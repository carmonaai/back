# Virtual machines

This page is for the person who runs the stack and wants it to rent virtual machines. [Rented machines](rented-machines.md) says what a rental does, what limits the money, the time limits, the release and the sweep; this page says what differs for a virtual machine.

## The providers

| Provider | Where | How time is billed | Can an end be asked of it | What ends the bill while the platform is down |
|---|---|---|---|---|
| [UpCloud](providers/upcloud.md) | Helsinki | by the started hour | no | the prepaid balance of the account, once used up |
| [Verda](providers/verda.md) | Finland, three locations | the platform counts started steps of ten minutes | no | the prepaid balance of the project, once used up: Verda then discontinues the instances and deletes their volumes |
| [DigitalOcean](providers/digitalocean.md) | Toronto | by the second, a minute at least | no | nothing: the card is charged afterwards |
| [Hyperstack](providers/hyperstack.md) | `CANADA-1` | by the started minute | no | nothing: billing goes on below a balance of zero |
| [Runcrate](providers/runcratevm.md) | Des Moines, Kansas City or Montreal | by the second, a minute at least | yes, a longest run | the end of that run, or the monthly budget of the environment where one is set |

Each name leads to what is that provider's own, and how to make its key.

## Settings

Nothing is offered until all of these hold, beside the price cap and the floors of RAM and disk, which are [those of every provider](rented-machines.md#what-can-be-offered):

- the organization is in `rental.organizations`;
- `rental.vm.agent-image` is set, the image of the agent pinned by digest;
- the provider's key file is readable (`rental.providers.<id>.api-key-file`): lines of 8 to 200 printable characters without spaces, as many as the provider needs.

A machine may take `rental.vm.renting-timeout` (30 minutes) to come up. The settings and their defaults are in [Settings by service](configuration.md#deployment-service).

## The offers

A provider of virtual machines sells types of machine, not particular machines. An offer is `<provider>:<type>@<region>:<cards>`, with 1, 2, 4 or 8 cards, the region written without spaces and the whole of 64 characters at most, what a launch takes; an offer whose id does not fit is not offered.

- **A machine of its own.** Every time an offer is read it gets a new machine id, `<provider>:<uuid>`. The launch writes it on the machine of the deployment, which keeps it through a pause and a resume. So two deployments on one type are two machines, and one never shows the other's type as held.
- **The catalog.** Each provider with a readable key is a source of the [catalog](../services/catalog.md#machines). Its list is kept 5 minutes and refreshed by a read, not by a timer: a read of the catalog or of the presets that finds none, or an older one, starts the next one on the catalog's own threads and does not wait for it. The source gives one row for each type and region, priced as its fewest cards. An organization that may rent reads it as a [Lium row](rented-machines.md#what-the-catalog-shows), one row for each number of cards the model fits. Which providers have a source is settled at start, so a key added later needs a restart. With a Runcrate key the public price list of Runcrate is not read.
- **The card and the price.** An offer is left out when it has no price above 0, or its card is one that `catalog/gpus.json` does not name, or has under 16 GB by the file or by the offer. These hold for every rented provider.
- **The disk.** The rule is [that of every rented machine](rented-machines.md#the-disk-a-model-has-to-fit-in), the weights and 40 GiB more (more for the [image engine](rented-machines.md#the-disk-a-model-has-to-fit-in)), held against what the provider's client says Docker gets of the disk. `rental.docker-disk-share` is Lium's alone.
- **The driver.** An offer that names no driver is taken to start every engine image, because the machine installs the driver it needs at its first boot. A driver it does name keeps no offer out, because `rental.min-driver` is not asked of a virtual machine, and it counts for `engine.image` and `engine.bitsandbytes-image` alone: those images need [`rental.vllm-min-driver`](rented-machines.md#what-can-be-offered) or newer, and of the 615 series 615.71.09 or newer.

No download speed is kept for a type, since each offer is a new machine. A deployment given back as too slow still says its own.

## The first boot

A client gives a new machine `rental/vm-boot.sh` of the deployment service as its user data (at Runcrate, its launch script), filled with the key and the images of the run, on Ubuntu 22.04 or 24.04. The script:

1. sets the machine to power itself off 25 hours after its first boot, before anything that can fail, and does it again at every boot;
2. closes the firewall to all but the agent (7870) and the engine (7871), and port 22 where the provider needs it, with keys only; a container on a network of Docker's, as the engine's is, can ask the metadata address, where the user data and so the key is, for nothing but DNS (the agent's container is on the host's network, which that rule does not reach; it holds the key already);
3. installs driver 595 where none or an older one is there, and restarts once;
4. installs Docker and the NVIDIA container toolkit where they are missing, and keeps Docker's data on the large disk where the machine has one mounted at `/ephemeral`;
5. starts the machine agent over TLS, as [a machine of your own](own-machine.md) runs it in TLS mode.

A step that fails ends the script: no agent starts, and the renting timeout deletes the machine.
