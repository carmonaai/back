# UpCloud

No client for [UpCloud](https://upcloud.com) is built yet, so the platform rents nothing from it. This page says how to make its key; what holds for every provider of virtual machines is on [Virtual machines](../vm-machines.md).

## The key

- Sign-in is an API token. It always carries an expiry date, and can be tied to the address ranges it is used from.
- Narrowest rights: a token made by a member of the account with limited access, with an expiry date and, where the platform has a fixed address, `allowed_ip_ranges`.
- Put the token, one line, in the file that `carmona.deployment.rental.providers.upcloud.api-key-file` names (default `/run/secrets/upcloud_api_key`).
