# Auth

## What it is

`auth-service` owns the `auth` schema and answers exactly one question: who is this? It turns an email and a
password into a console session, issues the RS256 access token the gateway verifies, publishes the JWKS that
verification uses, and stores API keys and personal tokens in a form that is useless to whoever steals the database.

<figure class="cmn-figure">
<div class="cmn-flow" markdown="0">
<svg viewBox="0 0 760 280" role="img" aria-labelledby="auth-title" aria-describedby="auth-desc"
     xmlns="http://www.w3.org/2000/svg">
  <title id="auth-title">A console session: issued, rotated, and ended when a copy is reused</title>
  <desc id="auth-desc">A browser logs in and receives an access token plus a refresh cookie whose secret is
  stored only as a SHA-256 hash. Each refresh rotates the secret; when a copy of an older secret comes back,
  the reuse is detected and every copy of the session is ended.</desc>
  <defs>
    <marker id="auth-arrow-flow" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="6" markerHeight="6" orient="auto-start-reverse"><path class="cmn-arrow" d="M0 0 L10 5 L0 10 z"/></marker>
    <marker id="auth-arrow-accent" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="6" markerHeight="6" orient="auto-start-reverse"><path class="cmn-arrow" d="M0 0 L10 5 L0 10 z"/></marker>
  </defs>
  <!-- Hops in reading order: login, the token and the row, the rotation, the copy that returns, the end. -->
  <g id="auth-hops">
    <path id="auth-hop1" class="cmn-link cmn-link--flow cmn-dash" d="M130 68 H178" marker-end="url(#auth-arrow-flow)"/>
    <path id="auth-hop2" class="cmn-link cmn-link--flow cmn-dash" d="M328 68 H376" marker-end="url(#auth-arrow-flow)"/>
    <path id="auth-hop3" class="cmn-link cmn-link--flow cmn-dash" d="M526 68 H574" marker-end="url(#auth-arrow-flow)"/>
    <path id="auth-hop4" class="cmn-link cmn-link--flow cmn-dash" d="M253 96 V176" marker-end="url(#auth-arrow-flow)"/>
    <path id="auth-hop5" class="cmn-link cmn-link--flow cmn-dash" d="M130 252 H451 V232" marker-end="url(#auth-arrow-flow)"/>
    <path id="auth-hop6" class="cmn-link cmn-link--accent cmn-dash" d="M526 204 H574" marker-end="url(#auth-arrow-accent)"/>
  </g>
  <g class="cmn-node cmn-node--entry cmn-node--soft" id="auth-browser" aria-labelledby="auth-browser-label"><rect x="20" y="40" width="110" height="56" rx="10"/><text id="auth-browser-label" x="75" y="60">Browser</text><text class="cmn-sub" x="75" y="78">console session</text></g>
  <g class="cmn-node cmn-node--flow" id="auth-login" aria-labelledby="auth-login-label"><rect x="178" y="40" width="150" height="56" rx="10"/><text id="auth-login-label" x="253" y="60">Login</text><text class="cmn-sub" x="253" y="78">token + cookie</text></g>
  <g class="cmn-node cmn-node--flow" id="auth-session" aria-labelledby="auth-session-label"><rect x="376" y="40" width="150" height="56" rx="10"/><text id="auth-session-label" x="451" y="60">Session row</text><text class="cmn-sub" x="451" y="78">SHA-256 of the secret</text></g>
  <g class="cmn-node cmn-node--flow" id="auth-token" aria-labelledby="auth-token-label"><rect x="574" y="40" width="166" height="56" rx="10"/><text id="auth-token-label" x="657" y="60">Access token</text><text class="cmn-sub" x="657" y="78">RS256, 15 minutes</text></g>
  <g class="cmn-node cmn-node--flow" id="auth-refresh" aria-labelledby="auth-refresh-label"><rect x="178" y="176" width="150" height="56" rx="10"/><text id="auth-refresh-label" x="253" y="196">Refresh</text><text class="cmn-sub" x="253" y="214">rotates the secret</text></g>
  <g class="cmn-node cmn-node--danger" id="auth-reuse" aria-labelledby="auth-reuse-label"><rect x="376" y="176" width="150" height="56" rx="10"/><text id="auth-reuse-label" x="451" y="196">Reuse</text><text class="cmn-sub" x="451" y="214">secret used twice</text></g>
  <g class="cmn-node cmn-node--soft" id="auth-ended" aria-labelledby="auth-ended-label"><rect x="574" y="176" width="166" height="56" rx="10"/><text id="auth-ended-label" x="657" y="196">Session ended</text><text class="cmn-sub" x="657" y="214">every copy is dead</text></g>
  <g class="cmn-node cmn-node--soft" id="auth-copy" aria-labelledby="auth-copy-label"><rect x="20" y="228" width="110" height="48" rx="10"/><text id="auth-copy-label" x="75" y="245">Old copy</text><text class="cmn-sub" x="75" y="261">the same cookie</text></g>
  <circle class="cmn-packet cmn-travel" r="5" style="offset-path: path('M130 68 H178'); --cmn-travel: 1s; --cmn-delay: 0s;"></circle>
  <circle class="cmn-packet cmn-travel" r="5" style="offset-path: path('M328 68 H376'); --cmn-travel: 1s; --cmn-delay: 0.2s;"></circle>
  <circle class="cmn-packet cmn-travel" r="5" style="offset-path: path('M526 68 H574'); --cmn-travel: 1s; --cmn-delay: 0.4s;"></circle>
  <circle class="cmn-packet cmn-travel" r="5" style="offset-path: path('M253 96 V176'); --cmn-travel: 1.1s; --cmn-delay: 0.65s;"></circle>
  <circle class="cmn-packet cmn-travel" r="5" style="offset-path: path('M130 252 H451 V232'); --cmn-travel: 1.5s; --cmn-delay: 0.95s;"></circle>
  <circle class="cmn-packet cmn-packet--accent cmn-travel" r="4.5" style="offset-path: path('M526 204 H574'); --cmn-travel: 1s; --cmn-delay: 1.35s;"></circle>
  <rect class="cmn-label-plate" x="134" y="46" width="40" height="16" rx="4"/><text class="cmn-label" x="154" y="58">login</text>
  <rect class="cmn-label-plate" x="329" y="46" width="46" height="16" rx="4"/><text class="cmn-label" x="352" y="58">issues</text>
  <rect class="cmn-label-plate" x="527" y="46" width="46" height="16" rx="4"/><text class="cmn-label" x="550" y="58">token</text>
  <rect class="cmn-label-plate" x="259" y="120" width="46" height="16" rx="4"/><text class="cmn-label" x="282" y="132">refresh</text>
  <rect class="cmn-label-plate" x="228" y="256" width="124" height="16" rx="4"/><text class="cmn-label" x="290" y="268">an old copy returns</text>
</svg>
</div>
<figcaption>The browser logs in and gets two things: an access token it sends as a bearer header, and a refresh
cookie whose secret exists in the database only as a hash. Every refresh replaces that secret. When a secret
that is no longer current arrives more than 10 seconds after it was spent — which means the cookie was copied —
the session ends for whoever holds it.</figcaption>
</figure>

<div class="cmn-legend">
  <span><i class="is-flow"></i> a request travelling (solid)</span>
  <span><i class="is-accent"></i> the answer that ends the session (dashed)</span>
</div>

1. **The browser posts credentials to `POST /auth/login`.** The password check is not this service's: it is
   account-service's `POST /accounts/login`, and auth-service turns the resulting account id into a session.
2. **A session row is written.** The cookie's value is `{session id}.{secret}`; the row holds the id, the
   account, and `token_hash` — the SHA-256 of the secret, never the secret. A sign-in that had begun when the
   account's sessions were [closed](#why-it-is-like-this) deletes its row again and answers as for a wrong password.
3. **An RS256 access token comes back in the body**, valid for 15 minutes, next to a `Set-Cookie` carrying
   the refresh cookie. The response is `Cache-Control: no-store`.
4. **The browser refreshes.** `POST /auth/refresh` presents the cookie; the service issues a new secret,
   replaces `token_hash` in the row, keeps the spent hash in `previous_hash`, and answers with a new access
   token and a new cookie.
5. **The spent secret arrives again.** Within 10 seconds of the refresh that spent it, and only for the secret
   that last refresh spent, the answer is a new access token and no cookie, and the
   session stays (the service cannot tell a second tab or a reload from a copy), so the browser keeps the cookie the first refresh set. After 10 seconds the hash no longer
   matches the row's current hash or a recent previous one, so this is the only signal the platform gets that
   the cookie was duplicated.
6. **Every copy ends.** The row is deleted, so the thief's copy and the honest one are both dead, and the
   answer is 401 with an already-expired cookie.

## Wrong passwords at sign-in

`POST /auth/login` counts the tries of one e-mail from one client address. Ten are looked at; after them, until
15 minutes from the first, the answer is 429 `rate_limit_exceeded` with `Retry-After`, right password or not, and
account-service is not asked. Only that address is stopped: a count by account alone would let anyone shut the
owner out by failing on purpose.

The count is one Valkey hash per e-mail, `login:pw:{SHA-256 of the e-mail}`, with one field per address (its SHA-256).
The address is the one the gateway read, an IPv6 caller as its /64, in the `client-address` header, which the gateway
[sets on this route and strips from every client](gateway.md#why-it-is-like-this). A try is counted before the check,
so tries sent together cannot pass the limit. A right password clears the field (so does the 403 of an unverified
e-mail, which only a right password gets), a check that account-service refused with a 429 (no
[turn](account.md#passwords), so the password was never looked at), that failed with a 5xx or that did not answer gives
its try back, and a password reset clears every address of the e-mail. That clear is best effort and runs after each of the reset's two
calls to auth-service is answered, because account-service holds the reset's transaction open while it waits for the
first: if the e-mail cannot be read back from account-service or Valkey fails, the reset still succeeds and the counts
run out on their own within 15 minutes. With Valkey down, sign-in goes on without the count, as the gateway's brake
fails open. `carmona.auth.login.refused` counts the refusals and `carmona.auth.login.uncounted` the Valkey failures of
the count.

## The access token

`JwtService` signs with RS256 using a key built from `carmona.jwt.private-key` (base64 PKCS#8 DER); the
public half is derived from the private key and the key id is the JWK thumbprint. The claims are `iss`
(`ai.carmona`), `sub` (the account id), `iat` and `exp` — and nothing else. No name, no email, no roles: the
token is a bearer credential that travels through a browser, so it carries identifiers only. The token that an
exchange of a [personal token](#personal-tokens) returns also carries `jti` and `mcp`, and lasts 2 minutes.

The 15-minute lifetime is a constant in the class, not a configuration key, and it is what makes the rotation
story work: the refresh cookie is the long-lived thing, and it is opaque, rotating and revocable.

`GET /auth/jwks` publishes the public key. The gateway builds a `NimbusReactiveJwtDecoder` from
`carmona.jwt.jwks-uri` (default `http://auth:8080/auth/jwks`), pins the issuer to `ai.carmona`, and caches
the key set — so a token is verified locally and no request path calls auth-service. The property exists so an
integration test can point the decoder at a stub.

## The refresh cookie

The name is `__Host-carmona-rt`, and the prefix is load-bearing: `__Host-` cookies are only accepted with
`Secure`, `Path=/` and no `Domain`, so no subdomain can set or overwrite it. The attributes are `HttpOnly`,
`Secure`, `SameSite=Strict`, `Path=/`. `Max-Age` is 30 days at login, the remaining lifetime on each refresh,
and zero on logout, on logging out everywhere or on a rejected refresh.

Behind it, `session(id, account_id, token_hash, created_at, last_used_at, expires_at, previous_hash)`. The secret is 32
random bytes, base64url-encoded, and only its SHA-256 is stored — a database dump does not yield a usable
cookie. Two limits apply, and they answer different questions: **idle 7 days** (`last_used_at + IDLE`, so a
session nobody uses stops working) and **absolute 30 days** (`expires_at`, so a session that is used
continuously still ends).

`SessionService.refresh` compares hashes with `MessageDigest.isEqual`, then rotates with a conditional
update: `sessions.rotate(id, currentHash, newHash, now)` returns the number of rows changed, so if two
refreshes race with the same cookie exactly one wins. The rotation also writes the spent hash to `previous_hash`
in the same statement, and a cookie that matches it is honoured for `GRACE` (10 seconds, a constant next to
`IDLE`) after `last_used_at`: the loser gets an access token and no cookie, never a second live secret. A nightly
job at 03:23 deletes sessions past either limit.

Logout ends one session: `close()` deletes the session the cookie names, whether its secret is the current one or
one a refresh has since replaced. `POST /auth/logout-all` is the wide version for a signed-in
caller: it deletes every session row of the account in the access token, this one included, and every
[personal token](#personal-tokens) of that account, and needs no cookie. An
access token already issued keeps working until it expires, at most 15 minutes; only the refresh stops.
`DELETE /auth/sessions/accounts/{idAccount}` is the same delete, internal only, and it is called when the account is
erased (once) and when a password is reset (twice). It also leaves the [mark](#why-it-is-like-this) that stops a
sign-in already on its way, and clears the e-mail's
[counts of wrong sign-in passwords](#wrong-passwords-at-sign-in).

## API keys

| Operation | Endpoint | Who | Answer |
|---|---|---|---|
| create | `POST /organizations/{organization}/api-keys` | owner, admin | 201, `Location`, the secret once |
| list | `GET /organizations/{organization}/api-keys` | any member | 200, paged (`size` capped at 100) |
| rotate | `POST /organizations/{organization}/api-keys/{id}/rotate` | owner, admin | 201, the new secret once |
| revoke | `DELETE /organizations/{organization}/api-keys/{id}` | owner, admin | 204 |
| resolve | `GET /api-keys/{hash}` | the gateway, no secret | 200 with ids, status, tier, expiry; also stamps the key's `last_used_at`, at most once a minute |
| evict the cache | `DELETE /api-keys/cache/organizations/{organization}` | organization-service, internal token | 204, also when the organization has no keys |

The key format lives in `ApiKeys`: the prefix, 43 base62 characters (256 random bits), and a 6-character
base62 CRC32 of those 43. The prefix is `carmona.keys.prefix`: `cmn_test_` in development and `cmn_live_` in
production, where `application-prod.yaml` sets it, and the service refuses to start with a prefix that is not
`cmn_<word>_`. The gateway accepts the prefixes in `carmona.gateway.key-prefixes`: both in development, only
`cmn_live_` in production, so a `cmn_test_` key gets a 401 there. The two settings must name the same prefix, and
no code checks that across services. Only the SHA-256 is stored, in `secret_hash`, which is `UNIQUE` — and the last four
characters are kept as a `hint` so a customer can tell two keys apart in a list without either being
recoverable. The secret is returned exactly once, on create and on rotate, with `Cache-Control: no-store`.

The cap is `MAX_ACTIVE_KEYS = 50` per organization, counted with `countLiveByOrganizationId` — expired keys
are not live keys, they already fail the lookup, so they free their slot. Counting them would let a customer's
own expiries lock the organization at 50 with nothing left to revoke by hand.

`expires_at` is optional and `NULL` means never; a supplied value must be in the future. `create` refuses a
name outside 1–64 characters and refuses to issue a key for an organization whose `tenant(id).status()` is
not `active`.

Rotation is the operation worth reading. It is `@Transactional` and calls the full `create` path internally,
so rotation carries the same authorization, the same active-organization rule and the same cap as creation.
The new key **keeps the old key's expiry**, because rotating must not silently un-expire a key or grant a
fresh 90 days.

```mermaid
sequenceDiagram
  autonumber
  Owner->>Gateway: POST /organizations/{org}/api-keys/{id}/rotate
  Gateway->>Auth: forward, with id-account set by the gateway
  Auth->>Organization: member(org, account), then tenant(org)
  Organization-->>Auth: role owner, status active
  Auth->>Auth: revoke the old key: revoked_at, then delete apikey:{hash}
  Auth->>Auth: issue a new key with the same expiry
  Auth-->>Owner: 201 with the new secret, once, no-store
```

1. The gateway has already resolved the console session and sets `id-account` before forwarding.
2. auth-service asks organization-service for the caller's role, then for the organization's status.
3. The old key is revoked first: `revoked_at` is set and the gateway's `apikey:{hash}` entry is deleted.
4. The new key is issued through the same `create` path, keeping the old key's expiry.
5. The new secret is in that one response and nowhere else; the response is `no-store`.

Revoking deletes the gateway's cache entry directly (`apikey:{secretHash}`), and does it twice. The first delete
runs before the commit, so a Valkey failure fails closed: the exception rolls the transaction back, the key
stays live and a rotation issues nothing. The second runs after the commit, because a lookup that still read
the key as active in between would cache it again. That one cannot fail the call, since the commit is done and
a rotation's new secret exists only in the response. A revocation therefore takes effect at once, bar the two
cases listed under *What would change it*. An expiry needs no delete: it travels in the cached value, and the gateway compares it with
the clock on every request.

## Personal tokens

A personal token is what an AI client signs in with, so that it can act for the person who created it. It belongs
to the account, not to an organization. `PersonalTokenService` holds the rules.

| Operation | Endpoint | Answer |
|---|---|---|
| create | `POST /auth/personal-tokens` with `name`, `scope`, `expiresInDays` and `password` | 201, `Location`, `Cache-Control: no-store`, the token once |
| list | `GET /auth/personal-tokens` | 200, every token of the account, newest first, not paged |
| revoke | `DELETE /auth/personal-tokens/{id}` | 204, or 404 for an unknown id and for another account's |
| exchange | `POST /personal-tokens/exchange` with `hash`; the gateway calls it and holds no secret | 200 with `id`, `accountId`, `scope` and `jwt`, or 404 for an unknown, expired or missing hash |

The token is `cmn_pat_` followed by the same 49 characters as an API key, checksum included. Only its SHA-256 is
stored, with the last four characters as `hint`. `name` is 1 to 64 characters with no control character,
surrounding spaces removed. `scope` is one word, `read`, `manage` or `spend`, each including the one before.
`expiresInDays` is 1 to 365, and 30 when left out. An account has at most 10 tokens that have not expired. An
expired one frees its place and stays in the list until the nightly job deletes it.

**Creating a token takes the password.** A console session left open must not be enough to make a credential that
can live for a year. auth-service reads the account's email and asks account-service to check the password, as
at login. A wrong password is 403 `wrong_password`, never 401, which the console reads as signed out.

**Wrong passwords are braked.** The Valkey key `pat:pw:{account}` counts the attempts: 5 are looked at, the next
is 429 `rate_limit_exceeded` without looking at the password. The count ends an hour after the last attempt that
went to the check, so once braked, an hour after the fifth. A right password clears it. An attempt is counted
before the check, so attempts sent together cannot pass the limit, and it is given back, so not counted, when the
check failed with a 5xx, did not answer, or got no [turn](account.md#passwords) for the password (a 429 of
account-service, which passes through). With Valkey down no token is created.

**The exchange.** The token itself goes no further than the gateway, which sends its SHA-256 here and gets a JWT
of the account that lasts 2 minutes and carries `jti`, the personal token's id, and `mcp`, its scope. Nothing
is cached, so a revoked token stops at its next call. An exchange stamps `last_used_at`, at most once a minute,
and a stamp that fails does not fail the exchange.

**How a token ends.** On its date, when revoked, and with every session of the account: on logging out
everywhere, on a password reset and on erasure, all through `SessionService.closeAll`. Rows are deleted, never
flagged. `closeAll` is one transaction: if the tokens cannot be deleted, the sessions stay too and the call
fails. A change of email ends nothing. A nightly job at 03:31 deletes the rows that expired more than 30 days
ago. What a revoke or a sign-out does not reach is recorded in [rows 76 and 77 of the
ceilings](../reference/gaps-ceilings.md).

The refusals carry a stable `code` in the body:

| Status | Code | When |
|---|---|---|
| 400 | `invalid_name` | the name is not 1 to 64 characters, or holds a control character |
| 400 | `invalid_scope` | `scope` is not `read`, `manage` or `spend` |
| 400 | `invalid_expires_in_days` | `expiresInDays` is outside 1 to 365 |
| 403 | `wrong_password` | the password is wrong |
| 409 | `token_limit_reached` | the account already has 10 tokens that have not expired |
| 429 | `rate_limit_exceeded` | the 5 attempts are used, or the password got no [turn](account.md#passwords) within 2 s |

## Why it is like this

**Two credentials with two lifetimes.** A 15-minute bearer token cannot be revoked without a lookup on every
request, so it is made short enough that revocation does not matter. The long-lived credential is the one
that *is* revocable, and it never travels in a header a script can read.

**Reuse detection ends both copies, on purpose.** When a rotated secret comes back, the platform cannot tell
which holder is the thief. Ending the session is the only answer that is safe for the customer; the honest
user logs in again.

**The one exception is the 10 seconds after a rotation.** Two tabs, or a reload, send the same cookie together,
and the second one carries the secret the first just spent. Ending the session would sign out someone who did
nothing wrong, and a 401 with an expired cookie could erase the new cookie in the browser. Only the hash of the
new secret is stored, so no cookie can be handed back: the answer is a 15-minute access token and no
`Set-Cookie`. That has a cost, in two parts. The service cannot tell a second tab from a thief and counts nothing,
so every request that carries the spent secret inside the window gets its own 15-minute token: a thief with a copy
can ask more than once until the window closes, but no answer sets a cookie, so its last token ends within 15
minutes of the window, and the same copy used later ends the session. The second part is for a thief who rotated
first: the honest tab's early arrival no longer ends the session at once. It gets a token and keeps the spent
cookie, the thief keeps the cookie it rotated to, which still renews, and the session ends at the honest tab's next
refresh after the window, which is due when its 15-minute token runs out.

**A sign-out ends the session whichever of its secrets the cookie shows.** The person signing out may hold the
older of two copies. It gives nobody anything new: a refresh with a wrong secret already ends the session.

**A sign-in that had begun when the sessions were closed opens none.** account-service checks the password and
auth-service opens the session afterwards, so a password reset can run between the two. `DELETE
/auth/sessions/accounts/{idAccount}` first writes `session:closed:{account}` in Valkey, holding the time, for 2
minutes, and then deletes. A sign-in notes the time before it asks account-service, and after it has stored its
session it reads the mark: written at or after that time, the sign-in deletes its session and answers 401
`invalid_credentials`, as for a wrong password. Both times are Valkey's `TIME`, so the clocks of the replicas play
no part. A reset makes the call inside its transaction and again once it has committed; the second one catches a
sign-in that began after the first, while the old password was still the right one. A sign-in begun after the
reset's answer is not touched. With Valkey down no mark is written or read and sign-in goes on; the sessions are
deleted all the same.

**SHA-256 for keys and session secrets, Argon2id only for passwords.** An API key and a session secret carry
256 random bits, so there is nothing to brute-force and a slow hash would only add latency to a request-path
lookup. A password is low-entropy and gets a memory-hard hash — in [Account](account.md).

**The Feign contract carries `Cookie` as a header.** Spring's `@CookieValue` is a server-side annotation and
there is no Feign equivalent, so `AuthController.refresh` and `logout` take
`@RequestHeader("Cookie") String`. The gateway passes that cookie through on those two paths and strips it
everywhere else.

**Keys belong to the organization, not the person who created them.** An employee leaving does not take the
integration with them, and the 50-key cap is a property of the tenant.

## What would change it

- **There is no maximum API key lifetime.** The API takes what the caller asks for and `NULL` means never. A
  policy such as 90 days belongs in the console, where it can be changed without moving the API.
- **One signing key.** Rotation means publishing the old and the new in the JWKS until every token signed
  with the old one has expired — which the 15-minute TTL makes cheap, and which is not implemented.
- **The 50-key cap is counted, then enforced.** Two concurrent creates can overshoot by one; locking the
  organization row is the fix if that ever matters.
- **A revoked key can still work for up to 60 seconds in two rare cases.** The delete after the commit fails (the
  call still succeeds and logs a warning), or a lookup that read the key before the commit caches it again after
  the delete. Either way the entry lives out its 60-second TTL.
- **Two settings must agree.** The prefix auth-service mints and the prefix the gateway accepts are set in two
  places. A production stack that mints `cmn_test_` keys would hand customers keys the gateway refuses.

## Reference

### Endpoints

Public means the gateway routes it. Internal-token endpoints need the `X-Internal-Token` header and are not
routed. Open internal endpoints carry no secret, and are protected only by not being routed.

| Method and path | Kind | Answer |
|---|---|---|
| `POST /auth/login` | public, anonymous | 200 with the token and the cookie, 401 `invalid_credentials`, 403 `email_not_verified` while unverified, or 429 `rate_limit_exceeded` after [10 wrong passwords](#wrong-passwords-at-sign-in) or without a [turn](account.md#passwords) for the check |
| `POST /auth/register` | public, anonymous, **403 by default** | 202 when `registration-open` is true (400 for invalid input or a terms or privacy version that is not current, 429 `rate_limit_exceeded` without a [turn](account.md#passwords) for the password, 503 when the mail fails), else 403 `registration_closed` |
| `POST /auth/refresh` | public, the cookie | 200 with a new token and cookie (no cookie for one spent less than 10 seconds ago), or 401 |
| `POST /auth/logout` | public, the cookie | 204, cookie expired |
| `POST /auth/logout-all` | public, console session | 204, every session and personal token of the account ends, cookie expired |
| `GET /auth/whoami` | public, console session | the account's `AccountOut`, read from account-service |
| `GET /auth/jwks` | open internal | the public key set the gateway verifies tokens with |
| `GET /api-keys/{hash}` | open internal | the key's organization, status, tier and expiry; stamps `last_used_at` at most once a minute |
| `POST /personal-tokens/exchange` | open internal | a live personal token's account, scope and 2 minute JWT, by its SHA-256; stamps `last_used_at` at most once a minute |
| `DELETE /auth/sessions/accounts/{idAccount}` | internal token | every session and personal token of the account ends, and a [sign-in already on its way](#why-it-is-like-this) opens none; its e-mail's sign-in counts are then cleared, [best effort](#wrong-passwords-at-sign-in) |
| `DELETE /api-keys/cache/organizations/{organization}` | internal token | 204 |
| `POST`, `GET`, `DELETE /organizations/{organization}/api-keys...` | public, console session | the table under API keys |
| `POST`, `GET /auth/personal-tokens`, `DELETE /auth/personal-tokens/{id}` | public, console session | the table under Personal tokens |

The five `POST /auth/...` session endpoints are guarded at the gateway by `OriginFilter`: a request that sends an
`Origin` header must send a console origin (`carmona.console.origins`, from `CONSOLE_ORIGINS`), or it gets a 403.
A request with no `Origin` is not a browser and passes.

The refusals of the API-key endpoints carry a stable `code` in the body:

| Status | Code | When |
|---|---|---|
| 400 | `invalid_name` | the name is not 1 to 64 characters |
| 400 | `invalid_expires_at` | `expiresAt` is not in the future |
| 400 | `invalid_page` | `page` below 0 or `size` below 1 |
| 400 | `invalid_request` | any other malformed request |
| 403 | `manager_required` | the caller is a member but not an owner or admin |
| 404 | none | the caller is not a member, or the key is not in the organization |
| 409 | `organization_not_active` | the organization is not `active` |
| 409 | `key_limit_reached` | the organization already has 50 live keys |

### Tables

Schema `auth`, migrations `V2026.10.03.001` to `V2026.12.22.001`.

| Table | Holds | Notes |
|---|---|---|
| `api_key` | id, organization, name, 4-character hint, `secret_hash` (unique), `created_at`, `revoked_at`, `expires_at`, `last_used_at` | index on the organization; `last_used_at` is null until the first lookup |
| `session` | id, account, `token_hash`, `created_at`, `last_used_at`, `expires_at`, `previous_hash` | index on the account; `previous_hash` is null until the first refresh |
| `personal_token` | id, account, `name`, `secret_hash` (unique), 4-character hint, `scope`, `created_at`, `expires_at`, `last_used_at` | index on the account; no revoked state, a row is deleted |

### Jobs, settings and calls

| Item | Value | Where |
|---|---|---|
| session sweep | daily at 03:23, deletes sessions past the idle or the absolute limit | `SessionService` |
| idle and absolute limits | 7 and 30 days, constants | `SessionService` |
| access token life | 15 minutes, constant | `JwtService` |
| JWT of a personal-token exchange | 2 minutes, constant | `JwtService` |
| personal-token sweep | daily at 03:31, deletes rows that expired more than 30 days ago | `PersonalTokenService` |
| personal tokens | at most 10 unexpired per account; 5 password attempts, then 429 until an hour after the fifth | `PersonalTokenService` |
| wrong passwords at sign-in | 10 per e-mail and client address, then 429 until 15 minutes after the first | `LoginBrake` |
| mark of closed sessions | `session:closed:{account}` in Valkey, 2 minutes | `SessionService` |
| `carmona.jwt.private-key` | base64 PKCS#8 DER, from `JWT_PRIVATE_KEY` | `application.yaml` |
| `carmona.keys.prefix` | `cmn_test_`, and `cmn_live_` under the `prod` profile | `application.yaml`, `application-prod.yaml` |
| API-key cache at the gateway | 60 seconds, misses included | `ApiKeyAuthenticationManager` |

auth-service calls account-service (the credential check, `findById`, `create`) and organization-service
(`member`, `tenant`), each with a 1 s connect and 3 s read timeout, a circuit breaker and a bulkhead of 25. A 4xx
from them passes through (a 401 to the password check of a new personal token becomes 403 `wrong_password`), and
anything else answers a bare 503. The one exception is the e-mail read that
[clears the sign-in count](#wrong-passwords-at-sign-in): it runs after the 204, and its failure is only logged.
auth-service deletes cache entries in Valkey, counts password attempts there (sign-in and new personal tokens) and
keeps the mark of closed sessions, with a 1 s timeout. Its own meters are `carmona.auth.login.refused` and `carmona.auth.login.uncounted`; they and the
standard JVM and HTTP series are on the management port 8081.

## Where to look

- [AuthController.java](https://github.com/carmonaai/back/blob/main/api/auth/src/main/java/ai/carmona/auth/AuthController.java) — the contract, including the two raw-cookie methods.
- [JwtService.java](https://github.com/carmonaai/back/blob/main/api/auth-service/src/main/java/ai/carmona/auth/JwtService.java) — RS256, the 15-minute TTL and the JWKS.
- [SessionService.java](https://github.com/carmonaai/back/blob/main/api/auth-service/src/main/java/ai/carmona/auth/SessionService.java) — the rotation, the grace for the loser of a race, the reuse check and the idle and absolute limits; `AuthResource` builds the `Set-Cookie` from what it returns.
- [ApiKeyService.java](https://github.com/carmonaai/back/blob/main/api/auth-service/src/main/java/ai/carmona/auth/ApiKeyService.java) — the cap, the expiry rule and the transactional rotate.
- [ApiKeys.java](https://github.com/carmonaai/back/blob/main/api/auth-service/src/main/java/ai/carmona/auth/ApiKeys.java) — the key's shape, mirrored by the gateway.
- [PersonalTokenService.java](https://github.com/carmonaai/back/blob/main/api/auth-service/src/main/java/ai/carmona/auth/PersonalTokenService.java) — the limits of a personal token, the password brake and the exchange.
- [First call](../start/first-call.md) — create a key and use it, step by step.
- [API reference: sessions, accounts, organizations and keys](../api/reference-console.md) — these routes as a caller sees them.
