---
status: accepted
date: 2026-12-10
---

# The catalog is a package of deployment-service, and the server's fit rule is the only one

## Context and problem statement

A customer who is about to launch a model needs three answers first: which machines can be offered, which models exist, and whether this model fits that machine at the context they want. The first two are public information, read from the price lists of two sites, the central bank's dollar rate and the model pages of Hugging Face. The third is the rule the launch already applies. [ADR 0012](0012-a-launch-is-a-row-that-a-pull-job-drives.md) made the launch read a model's facts and refuse one that cannot fit, with `ModelFacts.fits`. The question was where the three reads live, and who does the fit arithmetic: the server, or the console in front of the customer.

## Considered options

- **A new service with its library.** Each module under `api/` is its own repository, so this costs two more for three reads that have no table. The fit rule and the Hugging Face reads already live in deployment-service, and a second service would copy them or call them.
- **model-service** ([ADR 0006](0006-the-deployment-has-a-service-of-its-own.md)). It keeps sealed engine keys behind internal routes. The catalog's reads are public and a customer asks for them.
- **A fit rule in the console.** A second copy of the rule that drifts from the launch: the console would say a model fits, and the launch would refuse it.
- **A package of deployment-service.** Chosen.

## Decision outcome

Chosen: the catalog is a package of deployment-service, behind three `GET` routes of the gateway. It stores nothing and has no table. [Catalog](../services/catalog.md) describes it.

- **One fit rule.** The catalog calls `ModelFacts.fits`, the call a launch makes, with the same overhead and the same width of the key-value cache. A market machine is sized at 0.90 of its memory, because no engine runs on it. The console shows the verdict and the reason, and does no arithmetic of its own.
- **Threads and permits of its own.** The price sources refresh on threads of the catalog's own, not on the scheduling pool. The Hugging Face reads have a bulkhead of two places and a pacer of one operation a second for the instance, and they take no permit of the launch. So a catalog read cannot starve the pipeline or refuse a launch.
- **Information, not offers.** A market offer has `rentable` false and the reason `market_price_only`. A launch names only a machine the platform runs itself, and it never reads the catalog.
- **Two public price lists and a rate.** The public price lists that are on are `lium` and `runcrate` (`CatalogSources.MARKET_SOURCES`), and the exchange rate is the central bank's. A change of that set is an edit and a deploy. A [provider of virtual machines](../operations/vm-machines.md) with a key is a source too, and with a Runcrate key the public list of Runcrate is not read.

### Consequences

- The console shows the server's verdict. A change of the rule changes the launch and the catalog together.
- **A market offer cannot be launched.** The platform has no way to rent at the price sites. A client treats a null `rentable` as not rentable.
- **Caches belong to a replica,** and a failure is never kept. Two replicas read a cold key once each, and two customers who ask one cold key at the same moment both read it.
- **No throttle of its own for an account.** The gateway's flood brake counts the calls like any other. One customer's reads share the two places of the instance and can make another's answer 503; they cannot touch a launch.
- **A pass is not a proof.** Sliding-window and latent attention count as full attention, so such a model is counted larger than the engine holds (a linear-attention layer is not counted), and the launch refuses more models than before. On one card the engine's own part grows with the weights by a rule from few measurements, so a refusal there can be early ([recorded ceilings](../reference/gaps-ceilings.md)).
- **Market offers come from those lists and the providers the platform rents from only,** and a card that is under 16 GB or that `catalog/gpus.json` does not name is left out of the public lists and of Lium's offers. The offers of a [provider of virtual machines](../operations/vm-machines.md) are not held to the 16 GB floor, and [UpCloud](../operations/providers/upcloud.md) offers only cards that `catalog/gpus.json` names.

## More information

- [Catalog](../services/catalog.md) has the reads, the fields, the sources and the limits. [Deployment](../services/deployment.md) describes the service that holds it.
- Related: [ADR 0006](0006-the-deployment-has-a-service-of-its-own.md) and [ADR 0012](0012-a-launch-is-a-row-that-a-pull-job-drives.md).
