# Verda

No client for [Verda](https://verda.com) is built yet, so the platform rents nothing from it. This page says how to make its key; what holds for every provider of virtual machines is on [Virtual machines](../vm-machines.md).

## The key

- Sign-in is a client id and a client secret of a project. The provider offers no choice of rights.
- Narrowest: make them in a project that holds nothing else.
- Put the two, the id on the first line and the secret on the second, in the file that `carmona.deployment.rental.providers.verda.api-key-file` names (default `/run/secrets/verda_api_key`).
