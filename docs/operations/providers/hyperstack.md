# Hyperstack

No client for [Hyperstack](https://www.hyperstack.cloud) is built yet, so the platform rents nothing from it. This page says how to make its key; what holds for every provider of virtual machines is on [Virtual machines](../vm-machines.md).

## The key

- Sign-in is an API key. It has no rights of its own and no expiry: it inherits the role of the user who made it, and carries all the account's rights with it.
- Narrowest: an account that holds nothing else. Delete the key by hand when it is no longer used.
- Put the key, one line, in the file that `carmona.deployment.rental.providers.hyperstack.api-key-file` names (default `/run/secrets/hyperstack_api_key`).
