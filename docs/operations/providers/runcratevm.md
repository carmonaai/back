# Runcrate

No client for [Runcrate](https://www.runcrate.ai) is built yet, so the platform rents nothing from it. This page says how to make its key; what holds for every provider of virtual machines is on [Virtual machines](../vm-machines.md).

## The key

- Sign-in is an API key that belongs to one environment. Make an environment for this installation alone.
- Narrowest rights: a key that is not an owner's or admin's, with top-ups off.
- The environment's firewall opens port 22 only. An owner or admin adds the two rules the platform needs, TCP 7870 and 7871, once, in the provider's dashboard.
- Put the key, one line, in the file that `carmona.deployment.rental.providers.runcratevm.api-key-file` names (default `/run/secrets/runcratevm_api_key`).
