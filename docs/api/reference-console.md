# API reference: sessions, accounts, organizations and keys

The console routes that manage who you are and what you own. They answer `application/problem+json` (see the
[overview](index.md#errors)); a `code` is listed where the route has one. The inference routes are on the
[routes page](reference.md).

Variables used below: `G` is the gateway, `TOKEN` an access token from `POST /auth/login`, `ORG` an organization id.

Every list takes `page` (from 0, default 0) and `size` (default 20, a larger size is taken as 100). A `page` below
0 or a `size` below 1 is a 400.

## Sessions

### POST /auth/register

Opens an account. Public, but closed by default: while the gateway has public sign-up closed, the answer is 403
`registration_closed` (the local stack opens it). The account must verify its email before it can log in.

| Request field | Rule |
|---|---|
| `name` | 1 to 256 characters, no control character |
| `email` | A valid address, at most 256 characters |
| `password` | 8 to 128 characters |
| `termsVersion` | The version of the terms of use that is current now (today `placeholder-1`), exactly; spaces around it are ignored |
| `privacyVersion` | The version of the privacy notice that is current now (today `placeholder-1`), exactly |

```bash
curl -s -X POST "$G/auth/register" -H "Content-Type: application/json" \
  -d '{"name":"Ada","email":"ada@example.com","password":"correct-horse-battery","termsVersion":"placeholder-1","privacyVersion":"placeholder-1"}'
```

202 with no body, whether the email is new or already has an account: an owner of a known email gets an email
instead, so the route does not say who has an account. 400 with `code` `invalid_name`, `invalid_email` or
`invalid_password` for the first field that breaks its rule (name, then email, then password), and a fixed `detail`.
400 `terms_required`, with the `detail` "accept the current terms of use and privacy notice", when either version is missing or is not
the current one. It is checked before the email is looked up, so a known and an unknown address get the same answer, and nothing is
saved and no email is sent. There is no route yet to read the current versions. The two versions are kept with the account until its
email is verified, then they become two acceptances in its data export. 403 `registration_closed`. 429 `rate_limit_exceeded` when the password got no [turn](../services/account.md#passwords) within 2 s; a known and an unknown address get it alike, so repeat the call. 503, a bare answer that does not tell the cause. Among others: the email could not be sent (the sign-up is rolled back, nothing is saved), or auth-service stopped waiting for account-service (3 seconds) while account-service went on to save the account. A 503 on this route may therefore hide a saved account. Repeat the call: it is safe and answers 202.

### POST /accounts/verify-email

Confirms an address with the token in the verification email (the link is valid for 24 hours). Public.

```bash
curl -s -X POST "$G/accounts/verify-email" -H "Content-Type: application/json" -d '{"token":"..."}'
```

204 with no body. 400 `invalid_link` when the link is invalid, used or expired.

### POST /accounts/verify-email/resend

Public. Mails a new verification link (valid for 24 hours) when the address has an account that is not verified yet.
An account has at most 3 unspent verification links issued in an hour, the link of the sign-up among them, so the
sign-up and two resends fill the hour: the next request mails nothing until one of them is used or is more than an
hour old. The links already mailed keep working. It is not closed with the sign-up.

```bash
curl -s -X POST "$G/accounts/verify-email/resend" -H "Content-Type: application/json" -d '{"email":"ada@example.com"}'
```

202 with no body for every address: one with no account, one already verified, one over the limit and one that gets
the mail all answer the same, so the route does not say who has an account. The mail is sent after the answer, so the
mail server's speed does not show in it, and a mail that fails is not reported: its link is taken back and the call can
be repeated.

### POST /auth/login

Public. Returns an access token and sets the refresh cookie.

```bash
curl -s -X POST "$G/auth/login" -H "Content-Type: application/json" \
  -d '{"email":"ada@example.com","password":"correct-horse-battery"}'
```

200 with `{"token": "..."}` and `Set-Cookie: __Host-carmona-rt=...` (`HttpOnly`, `Secure`, `SameSite=Strict`,
`Path=/`), and `Cache-Control: no-store`. Send the token as `Authorization: Bearer <token>`; it is good for 15
minutes. 401 with `code` `invalid_credentials` and detail "wrong email or password" for a wrong password or an unknown email (the same body, byte for byte). The same code and detail answer a sign-in that had begun when the account's password was reset; signing in again with the new password works. 403 with `code` `email_not_verified` when the
password is right and the email is not verified yet; `POST /accounts/verify-email/resend` sends a new link.
429 `rate_limit_exceeded` with `Retry-After` (seconds) after 10 wrong passwords for one e-mail from one client
address within 15 minutes, counted from the first: from that address the right password is refused too, other
addresses are not, and a password reset clears the count. That clear is best effort: if it fails, the reset still
succeeds and the count runs out on its own within 15 minutes
([auth-service](../services/auth.md#wrong-passwords-at-sign-in)). 429 `rate_limit_exceeded` without `Retry-After`
also answers when the password got no [turn](../services/account.md#passwords) within 2 s; that try is not counted.

### POST /auth/refresh

Public; the credential is the cookie, sent as a `Cookie` header. Returns a new token and a new cookie: the cookie
rotates on every refresh, so use the one from the last answer.

```bash
curl -s -X POST "$G/auth/refresh" -H "Cookie: __Host-carmona-rt=$RT"
```

200 with `{"token": "..."}` and the new `Set-Cookie`. One case answers 200 with a token and no `Set-Cookie`: a
cookie that the last refresh spent less than 10 seconds ago, which is what a second tab or a reload sends (the service cannot tell it from a copy). Keep the cookie you hold: the first refresh set it, and the session lives
on. 401, with the cookie expired, when the cookie is unknown or expired, or was spent more than 10 seconds
ago: a spent cookie that is used again after that ends its session. A session ends after 7 days
without a refresh, or 30 days after login.

### POST /auth/logout

Public; the credential is the cookie. Ends the session the cookie names, also when a refresh has since replaced the
secret it holds, and expires the cookie.

```bash
curl -s -X POST "$G/auth/logout" -H "Cookie: __Host-carmona-rt=$RT"
```

204 with an expired `Set-Cookie`.

### POST /auth/logout-all

Caller: token. Ends every session of the account, this one included, deletes its personal tokens and expires the
cookie. It needs no cookie: the account is the one in the token.

```bash
curl -s -X POST "$G/auth/logout-all" -H "Authorization: Bearer $TOKEN"
```

204 with no body and an expired `Set-Cookie`, also when the account had no session. 401 `invalid_token` without a
valid token. Access tokens already issued stay valid until they expire (up to 15 minutes); the other devices
cannot refresh. Resetting the password does the same.

### GET /auth/whoami

Caller: token. Returns the account.

```bash
curl -s "$G/auth/whoami" -H "Authorization: Bearer $TOKEN"
```

200: `{"id": "...", "name": "...", "email": "..."}`.

The five session routes also check the browser `Origin` header, as the [overview](index.md#who-is-calling-two-credentials)
says. A request with no `Origin`, such as curl, passes.

## Personal tokens

A [personal token](../services/auth.md#personal-tokens) is the credential an account gives to an AI client. Its
fields:

| Token field | Meaning |
|---|---|
| `id` | The token's id, used to revoke it |
| `name` | 1 to 64 characters, no control character |
| `scope` | `read`, `manage` or `spend`, each including the one before |
| `hint` | The last 4 characters of the token |
| `token` | The secret. Only in the answer of create |
| `createdAt`, `expiresAt`, `lastUsedAt` | ISO-8601 instants; `lastUsedAt` is null when the token was never used, moves at most once a minute, and is only in the list |

### POST /auth/personal-tokens

Caller: token. Body `name`, `scope`, `expiresInDays` (1 to 365, 30 when left out) and `password`, the account's.

```bash
curl -s -X POST "$G/auth/personal-tokens" -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" \
  -d '{"name":"laptop","scope":"read","expiresInDays":30,"password":"..."}'
```

201 with `id`, `name`, `scope`, `hint`, `token`, `createdAt` and `expiresAt`, a `Location` header and
`Cache-Control: no-store`. 400 `invalid_name`, `invalid_scope` or `invalid_expires_in_days`; 403
`wrong_password`; 409 `token_limit_reached` (10 tokens that have not expired); 429 `rate_limit_exceeded` after
5 wrong passwords, until an hour after the fifth attempt, and when the password got no
[turn](../services/account.md#passwords) within 2 s (that attempt is one of the 5).

### GET /auth/personal-tokens

Caller: token. 200 with the account's tokens, newest first, not paged, the expired ones too until they are deleted
30 days after their date.

```bash
curl -s "$G/auth/personal-tokens" -H "Authorization: Bearer $TOKEN"
```

### DELETE /auth/personal-tokens/{id}

Caller: token. Revokes the token: it is deleted.

```bash
curl -s -X DELETE "$G/auth/personal-tokens/$PAT_ID" -H "Authorization: Bearer $TOKEN"
```

204, or 404 for an unknown id or another account's.

## Account recovery and the account itself

### POST /accounts/confirm-email

Public. Moves the login of an account to the new address, with the token of the link mailed to that address (see `POST /accounts/{id}/email-change`).

```bash
curl -s -X POST "$G/accounts/confirm-email" -H "Content-Type: application/json" -d '{"token":"..."}'
```

204, and from then on the login is the new address and the old one no longer signs in. No session ends: the console sessions stay open, and `GET /auth/whoami` shows the new address at once. Reset links mailed before stop working. 400 `invalid_link` for a bad, used or expired link, and also when the address was taken by another account meanwhile or the account is gone.

### POST /accounts/password-reset

Public. Mails a reset link, valid for 1 hour, to a known email. An account holds at most 3 unused links issued in the last hour: past that the request mails nothing, and a link that was used no longer counts.

```bash
curl -s -X POST "$G/accounts/password-reset" -H "Content-Type: application/json" -d '{"email":"ada@example.com"}'
```

202 with no body, whether the email has an account or not, and whether or not the mail server works: the mail is
sent after the answer, so its speed and its failures do not show. A mail that fails is not reported: its link is
taken back and the call can be repeated.

### POST /accounts/password-reset/confirm

Public. Sets a new password with the token of the email. It also verifies the email, and ends every session,
personal token and other reset link of the account.

```bash
curl -s -X POST "$G/accounts/password-reset/confirm" -H "Content-Type: application/json" \
  -d '{"token":"...","password":"a-new-password"}'
```

204. 400 `invalid_password` for a password outside 8 to 128 characters (the link is not used up), or 400 `invalid_link` for a bad, used or expired link. 429 `rate_limit_exceeded` when the password got no [turn](../services/account.md#passwords) within 2 s (the link is not used up).

### GET /accounts/{id}

Caller: token, and `id` must be the token's own account: any other id is 403 (an account reads only itself).

```bash
curl -s "$G/accounts/$ACCOUNT" -H "Authorization: Bearer $TOKEN"
```

200: `{"id", "name", "email"}`.

### PUT /accounts/{id}

Caller: token, own account (403 otherwise). Changes the name. Body `{"name": "..."}`, 1 to 256 characters, no control character, surrounding spaces removed. 200 with `{"id", "name", "email"}`; 400 `invalid_name` for a name outside the rule; the new name is in `GET /auth/whoami` at once. The email is changed with `POST /accounts/{id}/email-change`.

```bash
curl -s -X PUT "$G/accounts/$ACCOUNT" -H "Authorization: Bearer $TOKEN"   -H "Content-Type: application/json" -d '{"name": "Ana Maria"}'
```

### POST /accounts/{id}/email-change

Caller: token, own account (403 otherwise). Asks to move the login to another address. Body `{"email": "ana.new@example.com", "password": "..."}`: the new address and the current password.

```bash
curl -s -X POST "$G/accounts/$ACCOUNT/email-change" -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" -d '{"email":"ana.new@example.com","password":"..."}'
```

202 with no body, and the same bytes whether a link was mailed to the new address, the address belongs to another account (verified or not), or it is the account's own: only the mailbox of the new address tells. When a link is mailed, a notice also goes to the old address, naming the new one masked (`a***@example.com`) and saying that nothing changed yet. The link (24 hours, one use) is posted to `POST /accounts/confirm-email`; the login changes only then, and other sessions stay open. 400 `invalid_email` for an address outside the rule (checked first). 403 `wrong_password` for a wrong or missing password (never 401, which would sign the console out). 429 `rate_limit_exceeded` with detail "too many attempts, try again later" when the account has used its 3 requests of the hour: every request takes a place, a wrong password included, so a password cannot be guessed here faster than 3 an hour; the same 429 answers when another request holds the account at that moment or has just erased it, and when the password got no [turn](../services/account.md#passwords) within 2 s (that request has used its place). Pending links die when one of them is used and when the password is reset. The console page that receives the link is `/confirm-email?token=...`.

### GET /accounts/{id}/export

Caller: token, own account (403 otherwise). What Carmona holds about the person, for access and portability.

```bash
curl -s "$G/accounts/$ACCOUNT/export" -H "Authorization: Bearer $TOKEN"
```

| Response field | Meaning |
|---|---|
| `account` | `id`, `name`, `email` |
| `organizations[]` | `id`, `name`, `status`, `tier`, `role` of each membership |
| `acceptances[]` | `document` (`terms` or `privacy`), `version`, `acceptedAt`, `channel` |
| `personalTokens[]` | `name`, `scope`, `hint`, `createdAt`, `expiresAt`, `lastUsedAt` of each personal token; never the token |
| `exportedAt` | When the export was made |

Prompts and answers are not kept, so they are not in it.

### DELETE /accounts/{id}

Caller: token, own account (403 otherwise). Erases the account: its memberships first, then its sessions, then
the account.

```bash
curl -s -X DELETE "$G/accounts/$ACCOUNT" -H "Authorization: Bearer $TOKEN"
```

204. 409 `last_owner` while the account is the only owner of an organization that is not closed: the account
stays. The body also has `organizations`, an array of `{"id", "name"}` ordered by `id`: every organization that is
not closed (a suspended one too) where the account is the only owner. Make another member an owner or close each
one first.

```json
{"title":"Conflict","status":409,"detail":"an open organization keeps an owner: make another member an owner or close it first","code":"last_owner","organizations":[{"id":"...","name":"My team"}]}
```

## Organizations

An organization has an `id`, a `name`, a `status` (`active`, `suspended` or `closed`), a `tier` (`trial`,
`standard` or `enterprise`) and the caller's `role` (`owner`, `admin` or `member`). Status and tier are the
operator's to change.

### POST /organizations

Caller: token. Creates an organization with the caller as its owner. It starts `active` on the `trial` tier, with
a zero balance, so until credit is added a `/v1` call to a public model is 402.

```bash
curl -s -X POST "$G/organizations" -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" -d '{"name":"My team"}'
```

201 with the organization and `Location: /organizations/{id}`:
`{"id", "name", "status", "tier", "role": "owner"}`. 400 for a name outside 1 to 256 characters. 409
`organization_limit` when the account already owns 3 open organizations (the shipped limit; closing one frees a slot).

### GET /organizations

Caller: token. The organizations the account belongs to, ordered by organization id, one page at a time.

```bash
curl -s "$G/organizations?page=0&size=20" -H "Authorization: Bearer $TOKEN"
```

200: an array of the organization object above.

### GET /organizations/{id}

Caller: a member of the organization. 

```bash
curl -s "$G/organizations/$ORG" -H "Authorization: Bearer $TOKEN"
```

200: the organization object. 404 for a non-member, the same as for an id that does not exist: both carry `title` and `status` and no `code`, on purpose.

### PUT /organizations/{id}

Caller: the owner. Renames the organization. Request: `name`, 1 to 256 characters once the spaces at both ends are
removed. Names are not unique: another organization may have the same one.

```bash
curl -s -X PUT "$G/organizations/$ORG" -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" -d '{"name":"Platform team"}'
```

200: the organization object with the new name; `GET /organizations` and `GET /organizations/{id}` show it from
then on. 400 for a name outside the rule, with a `detail` alone. 403 `owner_required` for an admin or a member. 404
for a non-member, the same as for an id that does not exist; it comes before every other answer, so a bad name tells
a stranger nothing. 409 `organization_not_active` for a closed organization. A suspended one can be renamed.

### DELETE /organizations/{id}

Caller: the owner. Sets the status to `closed`, final: the API keys stop working at once.

```bash
curl -s -X DELETE "$G/organizations/$ORG" -H "Authorization: Bearer $TOKEN"
```

204. 403 `owner_required` for a member who is not the owner. 404 for a non-member. 503 `cache_eviction_failed`: the
organization is closed, but the gateway may keep the old key for up to 60 seconds; repeat the call to evict it.

### GET /organizations/{id}/members

Caller: any member. Query: `page`, `size`. The members of the organization, ordered by account id.

```bash
curl -s "$G/organizations/$ORG/members" -H "Authorization: Bearer $TOKEN"
```

200: an array of `{"organizationId", "accountId", "role", "name", "email", "createdAt"}`. Every member sees the name, e-mail and
joined date of every other member, whatever the role. `createdAt` is the moment the account joined, in UTC, never null. `name` and
`email` are null when the account cannot be read: it no longer exists, or account-service did not answer in time (the list does not
fail for it, and the two cases look alike). 404 for a non-member, before any name is read.

### POST /organizations/{id}/members

Caller: owner or admin. Request: `email` (required). The email must belong to an existing account that has
verified it; otherwise the answer is a bare 404, so the route does not say who has an account. The account joins
as `member` whatever the request says, and a `role` other than `member` is a 400.

```bash
curl -s -X POST "$G/organizations/$ORG/members" -H "Authorization: Bearer $TOKEN"   -H "Content-Type: application/json" -d '{"email":"ana@example.com"}'
```

201 with `{"organizationId", "accountId", "role"}` and a `Location` header. 403 `manager_required` for a member.
404 for a non-member or an unknown address. 409 `already_member`. 409 `organization_not_active` when the
organization is not `active`, a suspended one included.

### PUT /organizations/{id}/members/{idMember}

Caller: owner or admin. Request: `role` (`owner`, `admin` or `member`). Sets the member's role; repeating the call
changes nothing. Only an owner grants `owner` or changes an owner's role, so nobody promotes themselves.

```bash
curl -s -X PUT "$G/organizations/$ORG/members/$MEMBER" -H "Authorization: Bearer $TOKEN"   -H "Content-Type: application/json" -d '{"role":"admin"}'
```

200 with `{"organizationId", "accountId", "role"}`. 403 `manager_required`, 403 `owner_required`. 404 for a
non-member. 409 `last_owner` for the only owner of an open organization. 409 `organization_not_active` only when
the organization is closed: a suspended one accepts the change.

### DELETE /organizations/{id}/members/{idMember}

Caller: owner or admin removes a member; any member removes themselves (`idMember` equal to the caller), which is
leaving. Only an owner removes an owner.

```bash
curl -s -X DELETE "$G/organizations/$ORG/members/$MEMBER" -H "Authorization: Bearer $TOKEN"
```

204. 403 `manager_required`, 403 `owner_required`. 404 for a non-member. 409 `last_owner` while the organization
would be left without an owner. It works on a suspended organization.

`GET /organizations/{id}/members/{idAccount}` is not routed and answers 404: it is the lookup the services use.

## API keys

A key belongs to an organization. The secret is in the answer of creation and rotation only: only its SHA-256
is stored, and no route returns it again. An organization has at most 50 live keys.

| Key field | Meaning |
|---|---|
| `id` | The key's id, used in the paths below |
| `name` | 1 to 64 characters |
| `hint` | The last 4 characters of the key, to tell keys apart |
| `key` | The secret. Only in the answer of create and rotate |
| `createdAt`, `expiresAt`, `revokedAt`, `lastUsedAt` | ISO-8601 instants. `expiresAt` and `revokedAt` are null when the key never expires or is not revoked; `lastUsedAt` is null when the key was never used, and moves at most once a minute. The answer of create and rotate also carries `createdAt` and `expiresAt` |

### POST /organizations/{org}/api-keys

Caller: owner or admin of the organization. Request: `name` (required), `expiresAt` (optional ISO-8601 instant in
the future; absent means it never expires).

```bash
curl -s -X POST "$G/organizations/$ORG/api-keys" -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" -d '{"name":"backend"}'
```

201 with `Cache-Control: no-store` and `{"id", "name", "hint", "key", "createdAt", "expiresAt"}`; `expiresAt` is null when the key never expires. The key is sent to `/v1` as
`Authorization: Bearer <key>`; its format is in the [overview](index.md#api-key-for-v1). 400 `invalid_name`,
400 `invalid_expires_at`. 403 `manager_required` for a plain member. 409 `organization_not_active`. 409
`key_limit_reached` at 50 live keys. 404 for a non-member.

### GET /organizations/{org}/api-keys

Caller: any member. The organization's keys, oldest first, without the secret. A revoked key stays in the list with
`revokedAt` set.

```bash
curl -s "$G/organizations/$ORG/api-keys" -H "Authorization: Bearer $TOKEN"
```

200: an array of `{"id", "name", "hint", "createdAt", "expiresAt", "revokedAt", "lastUsedAt"}`. 400 `invalid_page`.

`lastUsedAt` is the last time a request with the key was checked by the gateway. The gateway checks a key against auth-service about once a minute, however many requests the key serves, so the value can be up to about a minute behind the last request and is never ahead of it. A request refused after the key was recognized (a suspended organization, no credit, the rate limit) still counts as use. A revoked key keeps its last value, and a rotated key's replacement starts at null.

### POST /organizations/{org}/api-keys/{id}/rotate

Caller: owner or admin. Issues a new key and revokes the old one in one step, so there is no moment with two live
keys or none. The new key keeps the old one's name and expiry.

```bash
curl -s -X POST "$G/organizations/$ORG/api-keys/$KEY_ID/rotate" -H "Authorization: Bearer $TOKEN"
```

201 with the same body as creation. 403 `manager_required`. 404 for an unknown key.

### DELETE /organizations/{org}/api-keys/{id}

Caller: owner or admin. Revokes the key; it is refused at the gateway at once, not after the 60 seconds the
gateway keeps a lookup.

```bash
curl -s -X DELETE "$G/organizations/$ORG/api-keys/$KEY_ID" -H "Authorization: Bearer $TOKEN"
```

204. 403 `manager_required`. 404 for a key or an organization the caller cannot see.

## Codes of these routes

| Status | `code` | Where |
|---|---|---|
| 400 | `invalid_name`, `invalid_email`, `invalid_password`, `invalid_link` | Register, verify email, password reset, change my name, change my email, confirm the new email |
| 400 | `terms_required` | Register |
| 400 | `invalid_name`, `invalid_expires_at`, `invalid_page`, `invalid_request` | API keys |
| 401 | `invalid_credentials` | Login |
| 403 | `email_not_verified` | Login |
| 403 | `wrong_password` | Change my email, create a personal token |
| 429 | `rate_limit_exceeded` | Login (10 wrong passwords for one e-mail from one address, or no turn for the password), register and password reset confirm (no turn for the password), change my email (the account's 3 requests an hour are used, the account's row is held or the account was erased in that moment, or no turn for the password), create a personal token (5 wrong passwords, or no turn for the password) |
| 400 | `invalid_name`, `invalid_scope`, `invalid_expires_in_days` | Create a personal token |
| 409 | `token_limit_reached` | Create a personal token |
| 403 | `manager_required` | API keys, Members |
| 403 | `owner_required` | Close or rename an organization, Members |
| 409 | `organization_not_active`, `key_limit_reached` | API keys |
| 409 | `already_member`, `organization_not_active` | Members |
| 409 | `organization_not_active` | Rename an organization |
| 409 | `organization_limit` | Create an organization |
| 409 | `last_owner` | Erase an account (with the list of organizations), Members |
| 503 | `cache_eviction_failed` | Close an organization: it is closed, repeat the call |

Other failures here have no `code`: a 400 for an organization name carries a `detail`
alone, and a 404 or 503 may carry no body. A 4xx from a service behind the one you called is passed on as it came.
