# DigitalOcean

No client for [DigitalOcean](https://www.digitalocean.com) is built yet, so the platform rents nothing from it. This page says how to make its key; what holds for every provider of virtual machines is on [Virtual machines](../vm-machines.md).

## The key

- Sign-in is a token with custom scopes and an expiry date. The scopes cannot be changed once it is made.
- Narrowest rights: `droplet:create`, `droplet:read`, `droplet:delete`, `regions:read`, `sizes:read`, `actions:read`, `image:read`, `snapshot:read`, `vpc:read`, `tag:create`, `tag:read`, `ssh_key:read`, `ssh_key:create`, `firewall:read`, `firewall:create`, `firewall:update`, `limits:read` and `account:read`.
- A token cannot be narrowed to one droplet: `droplet:delete` deletes any droplet of the account. Use an account that holds nothing else.
- Put the token, one line, in the file that `carmona.deployment.rental.providers.digitalocean.api-key-file` names (default `/run/secrets/digitalocean_api_key`).
