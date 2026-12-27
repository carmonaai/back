# Account

## What it is

`account-service` owns the `accounts` schema and holds the person: a name, a verified email address, an
Argon2id password hash, the single-use links mailed to that address, and the LGPD export and erasure that go
with them. It holds nothing about usage or money — those belong to organizations, and they carry ids.

<figure class="cmn-figure">
<div class="cmn-flow" markdown="0">
<svg viewBox="0 0 760 280" role="img" aria-labelledby="acct-title" aria-describedby="acct-desc"
     xmlns="http://www.w3.org/2000/svg">
  <title id="acct-title">The order of an account erasure, and the one thing that stops it</title>
  <desc id="acct-desc">An erasure request removes the account's memberships first, then its console
  sessions and personal tokens, then the account row with its tokens. Organization-service refuses the first step with 409 when
  the account is the only owner of an organization that is not closed.</desc>
  <defs>
    <marker id="acct-arrow-flow" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="6" markerHeight="6" orient="auto-start-reverse"><path class="cmn-arrow" d="M0 0 L10 5 L0 10 z"/></marker>
    <marker id="acct-arrow-accent" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="6" markerHeight="6" orient="auto-start-reverse"><path class="cmn-arrow" d="M0 0 L10 5 L0 10 z"/></marker>
  </defs>
  <!-- Hops in reading order: the three deletions, then the refusal branch, then the end. -->
  <g id="acct-hops">
    <path id="acct-hop1" class="cmn-link cmn-link--flow cmn-dash" d="M140 68 H188" marker-end="url(#acct-arrow-flow)"/>
    <path id="acct-hop2" class="cmn-link cmn-link--flow cmn-dash" d="M338 68 H386" marker-end="url(#acct-arrow-flow)"/>
    <path id="acct-hop3" class="cmn-link cmn-link--flow cmn-dash" d="M536 68 H584" marker-end="url(#acct-arrow-flow)"/>
    <path id="acct-hop4" class="cmn-link cmn-link--accent cmn-dash" d="M263 96 V176" marker-end="url(#acct-arrow-accent)"/>
    <path id="acct-hop5" class="cmn-link cmn-link--flow cmn-dash" d="M662 96 V176" marker-end="url(#acct-arrow-flow)"/>
  </g>
  <g class="cmn-node cmn-node--entry cmn-node--soft" id="acct-request" aria-labelledby="acct-request-label"><rect x="20" y="40" width="120" height="56" rx="10"/><text id="acct-request-label" x="80" y="60">Erasure</text><text class="cmn-sub" x="80" y="78">DELETE /accounts/{id}</text></g>
  <g class="cmn-node cmn-node--flow" id="acct-memberships" aria-labelledby="acct-memberships-label"><rect x="188" y="40" width="150" height="56" rx="10"/><text id="acct-memberships-label" x="263" y="60">Memberships</text><text class="cmn-sub" x="263" y="78">organization-service</text></g>
  <g class="cmn-node cmn-node--flow" id="acct-sessions" aria-labelledby="acct-sessions-label"><rect x="386" y="40" width="150" height="56" rx="10"/><text id="acct-sessions-label" x="461" y="60">Sessions</text><text class="cmn-sub" x="461" y="78">auth-service</text></g>
  <g class="cmn-node cmn-node--flow" id="acct-row" aria-labelledby="acct-row-label"><rect x="584" y="40" width="156" height="56" rx="10"/><text id="acct-row-label" x="662" y="60">Account</text><text class="cmn-sub" x="662" y="78">row, tokens cascade</text></g>
  <g class="cmn-node cmn-node--danger" id="acct-refused" aria-labelledby="acct-refused-label"><rect x="188" y="176" width="150" height="56" rx="10"/><text id="acct-refused-label" x="263" y="196">Refused 409</text><text class="cmn-sub" x="263" y="214">sole owner, not closed</text></g>
  <g class="cmn-node cmn-node--soft" id="acct-complete" aria-labelledby="acct-complete-label"><rect x="584" y="176" width="156" height="56" rx="10"/><text id="acct-complete-label" x="662" y="196">Erasure complete</text><text class="cmn-sub" x="662" y="214">204, and the account is gone</text></g>
  <circle class="cmn-packet cmn-travel" r="5" style="offset-path: path('M140 68 H188'); --cmn-travel: 1.1s; --cmn-delay: 0s;"></circle>
  <circle class="cmn-packet cmn-travel" r="5" style="offset-path: path('M338 68 H386'); --cmn-travel: 1.1s; --cmn-delay: 0.3s;"></circle>
  <circle class="cmn-packet cmn-travel" r="5" style="offset-path: path('M536 68 H584'); --cmn-travel: 1.1s; --cmn-delay: 0.6s;"></circle>
  <circle class="cmn-packet cmn-packet--accent cmn-travel" r="4.5" style="offset-path: path('M263 96 V176'); --cmn-travel: 1.1s; --cmn-delay: 0.9s;"></circle>
  <circle class="cmn-packet cmn-travel" r="4.5" style="offset-path: path('M662 96 V176'); --cmn-travel: 1.1s; --cmn-delay: 1.2s;"></circle>
  <rect class="cmn-label-plate" x="144" y="46" width="40" height="16" rx="4"/><text class="cmn-label" x="164" y="58">first</text>
  <rect class="cmn-label-plate" x="342" y="46" width="38" height="16" rx="4"/><text class="cmn-label" x="361" y="58">then</text>
  <rect class="cmn-label-plate" x="540" y="46" width="38" height="16" rx="4"/><text class="cmn-label" x="559" y="58">then</text>
  <rect class="cmn-label-plate" x="269" y="120" width="38" height="16" rx="4"/><text class="cmn-label" x="288" y="132">unless</text>
  <rect class="cmn-label-plate" x="668" y="120" width="38" height="16" rx="4"/><text class="cmn-label" x="687" y="132">then</text>
</svg>
</div>
<figcaption>An erasure walks three steps in a fixed order. Memberships go first because organization-service
is the only party that can refuse the request — it answers 409 while the account is the sole owner of an
organization that is not closed, and nothing else is deleted. Only when all three steps have succeeded is the
account gone.</figcaption>
</figure>

<div class="cmn-legend">
  <span><i class="is-flow"></i> a step that deletes something (solid)</span>
  <span><i class="is-accent"></i> the refusal written in answer (dashed)</span>
</div>

1. **`DELETE /accounts/{id}` arrives.** The service refuses it with 403 unless `id-account`, set by the
   gateway from the console session, equals the id in the path.
2. **Memberships are removed first**, by calling organization-service's internal
   `DELETE /organizations/members/{idAccount}`.
3. **Sessions are removed next**, through auth-service's internal
   `DELETE /auth/sessions/accounts/{idAccount}`, which deletes the account's
   [personal tokens](auth.md#personal-tokens) too, so neither outlives its account.
4. **The account row goes last**, and the answer is 204. Its verification and reset tokens are deleted with it
   by `ON DELETE CASCADE`, so no mailed link survives the account it was for.
5. **If step 2 is refused, nothing happens.** organization-service answers 409, account-service passes that
   status and body through unchanged, the list of organizations included, and the account stays — which is the
   honest answer, because deleting it would leave an organization with no owner at all.

## Opening an account

!!! warning "Public sign-up is closed by default"
    `POST /auth/register` answers **403** with the code `registration_closed` unless the gateway runs with
    `carmona.gateway.registration-open=true` (environment `CARMONA_GATEWAY_REGISTRATIONOPEN`, default `false`).
    The gateway answers it itself, so account-service is not called and no mail goes out. Accounts are opened by
    the operator through `POST /accounts/provision`, described below.

When registration is open, `POST /auth/register` **answers 202 whether the email is new, already
registered, or being registered twice at the same instant**. That is enumeration resistance: the endpoint cannot
be used to ask whether an address has an account. It answers 400, with a `code` per rule (`invalid_name`, `invalid_email`, `invalid_password`), for an invalid name,
email or password, 400 `terms_required` when the request does not name the current versions of the terms of use and
the privacy notice (`termsVersion` and `privacyVersion`, see below), 429 `rate_limit_exceeded` when the password got no [turn](#passwords), the same for a known and an unknown address, and a bare 503 when the mail fails (nothing is saved) or when auth-service gets no answer from this service in time (3 seconds), which does not undo a sign-up that is still running. A client repeats the call after a 503: it is safe and answers 202.

Behind it, the two cases are genuinely different, and `POST /accounts` shows it:

| Case | What happens | Status |
|---|---|---|
| invalid name, email or password | nothing is saved | 400, with a `code` per rule |
| terms or privacy version not current | nothing is saved, no mail; checked before the email is looked up, so a known email gets it too | 400 `terms_required` |
| new email | the account is saved and a verification email is sent in the same transaction | 201, `Location: /accounts/{id}` |
| known email | the owner is sent a "you already have an account" email instead | 202 |
| no [turn](#passwords) for the password within 2 s | nothing is saved, no mail; checked before the email is looked up, so a known email gets it too | 429 `rate_limit_exceeded` |
| two at once | the loser hits the unique constraint and answers like a known email | 202 |
| the mail server is down | `MailException` rolls the whole thing back | 503 |

`POST /accounts` is not routed by the gateway and needs the internal token: only auth-service calls it. The public 202 comes from
`AuthResource.register`, which returns `accepted()` whichever of the first three happened and passes a 400 through. The input rules
are small and explicit: the name is 1–256 characters after stripping, the email is normalised to lower case
and must match `^[^@\s]+@[^@\s]+\.[^@\s]+$` within 256 characters, and the password is 8–128 characters.

### The versions named at sign-up

The request carries `termsVersion` and `privacyVersion`. After `strip()` each must equal the current label, exactly:
`carmona.account.terms-version` and `carmona.account.privacy-version`, both `placeholder-1` until the real texts exist (a
label of letters, digits, dot, underscore or hyphen, 1 to 64 characters, checked at start). Anything else, missing or blank
included, is a 400 `terms_required`. The two labels and the server's moment (never a value from the request) are stored on the
`account` row in the same transaction. They are a pending record: when the email is verified, by the link or by a reset
that verifies it, they are copied to `terms_acceptance` as two rows with the channel `self_signup` and the moment of sign-up,
once. An account that is never verified is erased by the sweep with its columns and leaves no acceptance. The columns are
`NULL` for an account opened before this and for a provisioned one, whose evidence stays in `terms_acceptance` as before.

### Provisioning, the way accounts are opened now

`POST /accounts/provision` is for the operator. It takes a name, an email, the two document versions the
customer accepted, when they accepted, and the channel, and it opens a **verified** account with no email sent
and no usable password: the hash is Argon2id of 32 random bytes nobody sees. The customer sets a real password
through the reset link. The same email again returns the same account id and doubles nothing. An account that
somebody registered and never verified is taken over: it becomes verified, and the operator's name and the
unusable password replace theirs.

The acceptance is written in the same transaction, one row for `terms` and one for `privacy`, and only the
channel `pilot_contract` is accepted. A request is refused with a fixed 400 when the name or email is invalid,
a version is not 1 to 64 characters of letters, digits, dot, underscore and hyphen, `acceptedAt` is before
2025-01-01 or more than five minutes ahead, or the channel is anything else. The answer never says which.

`POST /accounts/lookup` answers the id of the account that owns a **verified** email, and 404 for an unknown
and an unverified email alike. It is a POST so the address travels in the body and not in a URL that access
logs keep. organization-service uses it to add a member by email.

`POST /accounts/lookup-many` answers the id, name and email of up to 100 accounts in one call, for the member list of
organization-service. The ids travel in the body (`{"ids": [...]}`); an id that has no account is left out, a repeated id
comes once, and the order is not promised. No ids is an empty list, and more than 100 is a 400 with the generic fixed text. It
answers for verified and unverified accounts alike and never carries a password hash. It is internal-token only and not routed.

## Passwords

`Argon2PasswordEncoder` is constructed as `(16, 32, 1, 19 * 1024, 2)` — a 16-byte salt, a 32-byte hash,
parallelism 1, 19 MiB of memory and 2 iterations. That is the OWASP minimum for Argon2id, and the code says so
where it is written.

**Password checks take turns.** A run holds 19 MiB, so at most 4 run at once (4 x 19 MiB = 76 MiB), whether for a
sign-in, a sign-up, the confirm of a reset, an e-mail change or the operator's provision. A caller waits up to 2 s for
a turn; without one the answer is 429 `rate_limit_exceeded` ("too many attempts, try again later") and the password
was never looked at. It is a 429 and not a 503 because auth-service's breaker counts a 5xx as a failure and would
close sign-in for everybody, while a 4xx is an answer. auth-service waits 3 s for account-service, so the wait stays
under that. A reset refused this way rolls back and its link still works. An e-mail change refused this way has used
one of its 3 places of the hour. Sign-up, the confirm of a reset and provision wait inside their transaction, so they
hold a database connection while they wait.

Two details make the login path uninformative in the other direction too:

- **An unknown email costs the same as a known one.** The service hashes against a `DUMMY_HASH` of
  `"carmona-timing-dummy"` when the lookup misses, and that run takes its turn like any other, so neither the
  response time nor a 429 reveals whether the address exists. Sign-up hashes the password before it looks the
  address up, for the same reason.
- **Only a correct password learns that the email is unverified.** `POST /accounts/login` answers 401 `invalid_credentials`
  ("wrong email or password", the same bytes for a wrong password and an unknown email) for a
  wrong password, and 403 with "verify your email first: follow the link we sent" and the code
  `email_not_verified` for a right password on an unverified account. The code lets the console offer a new link
  without matching the sentence.

The hash never leaves the service: `AccountOut` is `(id, name, email)`, and no `Out` record in the library has
a field for it.

## The three links

`AccountTokens` issues 32 random bytes, base64url-encoded, and stores only the SHA-256:

```sql
CREATE TABLE account_token (
    token_hash VARCHAR(64) PRIMARY KEY,
    account_id VARCHAR(36) NOT NULL REFERENCES account (id) ON DELETE CASCADE,
    purpose    VARCHAR(16) NOT NULL CHECK (purpose IN ('verify_email', 'reset_password', 'change_email')),
    expires_at TIMESTAMPTZ NOT NULL,
    new_email  VARCHAR(256)   -- only for change_email (CHECK: set exactly then); created_at, added later, is not shown
);
```

| Link | Purpose | Lives for | Endpoint |
|---|---|---|---|
| verify the email | `verify_email` | 24 h (`VERIFY_FOR`) | `POST /accounts/verify-email` |
| reset the password | `reset_password` | 1 h (`RESET_FOR`) | `POST /accounts/password-reset/confirm` |
| move the login to a new address | `change_email` | 24 h (`CHANGE_FOR`) | `POST /accounts/confirm-email` |

The lifetimes are constants in `AccountService`, not configuration keys. Single use is not a flag: spending
the token and reading it are the same statement.

```sql
DELETE FROM accounts.account_token WHERE token_hash = ? AND purpose = ?
RETURNING CASE WHEN expires_at > now() THEN account_id END
```

So the token is consumed whatever happens next — a wrong purpose, an expired token and a guessed token all
leave the table unchanged and return nothing. Asking for a reset answers 202 whether the address exists or
not, and only a known one gets mail.

**A reset is throttled per account.** An account may hold at most 3 unspent reset links issued within the last hour
(`MAX_RESETS` and `RESET_WINDOW` in `AccountService`). A fourth request still answers 202 and mails nothing. A
completed reset ends every reset link of the account, so all three places are free again. Requests for one account are
serialized by a row lock on the account, so a burst cannot get past the limit; a request that cannot get the lock
quickly also answers 202 and mails nothing. The link is issued in its own short transaction and mailed after the
answer, on a virtual thread, so a slow SMTP server holds neither the row nor the caller, and its speed or failure
shows to nobody: a failed send takes the link back, the log names the class of the failure alone, and the answer was
202 already. The row lock can make a request wait while an e-mail change moves the login, so the address is read once
more before the mail goes: if the account no longer has it, the link is taken back, nothing is mailed, and the answer
is the same 202. It is sent once the link is issued, where one is due, and before any mail, and it is the same for
every address. The per-IP bucket at the gateway comes on top of this.

**A verification link can be asked for again.** `POST /accounts/verify-email/resend` answers 202 for every
address, and mails a new link (24 h) only when the address has an account whose email is not verified yet. It
uses the same two numbers as the reset, counting its own links apart: an account holds at most 3 unspent
verification links issued within the last hour, and the one mailed at sign-up is among them, so the sign-up and two
resends fill the hour. The link is issued as the reset's is, under the row lock, and a request that cannot get the
lock quickly mails nothing. The 202 is sent once the link is issued, where one is due, and the mail goes after it, as
the reset's does. Links already mailed
stay valid. The gateway closes only
`POST /auth/register` with the sign-up, so the resend stays open.

**Changing the e-mail uses the third link.** `POST /accounts/{id}/email-change` (signed in, own id, body
`{email, password}`) takes a place of the same throttle first (3 per hour, `change_email` counted apart), whatever the
address is, and the new address is stored with the link in `new_email`. No place left, or the account row held by
another request or erased while this one waited for it: 429 `rate_limit_exceeded`, said to the signed-in caller only (and so is a password
check that got no [turn](#passwords); its place stays used). Then the password is checked against
the stored hash, read after that place was taken (a reset that held the account meanwhile has replaced it): a wrong or
missing one is 403 `wrong_password` and its place stays used, so guesses are capped at 3 an hour per account. A right
password answers 202 with an empty body in every case that follows, and only an address no account holds (verified or
not) is mailed: after the answer, on a virtual thread, a notice to the old address (the new one masked,
`a***@example.com`) and then the link to the new one (`{console}/confirm-email?token=`); a failed send takes the link
back and logs the class only. The address, the token and the password are never logged. `POST /accounts/confirm-email`
spends the link and runs `UPDATE account SET email = :new WHERE id = :id` in one transaction, deletes the account's
other `change_email` links and its reset links (those went to the old address), and ends no session (owner decision
5): the old address stops working for login at that moment, not before. An address taken in the meantime meets the
unique key and answers 400 `invalid_link`. A password reset also deletes the pending `change_email` links, so a
thief's change dies with the reset.

A successful reset does two extra things inside the same transaction: it marks the email as verified, since receiving
the link proves the mailbox, and it calls `closeSessions` on auth-service, so every console session and every personal
token ends. If that call fails, the transaction rolls back and the link still works. The account's other reset links
are deleted in the same transaction. Once it has committed, and before the 204, account-service calls `closeSessions`
a second time, for a [sign-in that was on its way](auth.md#why-it-is-like-this); if that call fails the reset stays
done and one warning names the class of the failure.

Mail goes out over SMTP: `MAIL_HOST`, `MAIL_PORT` defaulting to 1025 (Mailpit in compose), a 2 s connect and
3 s read/write timeout, from `carmona.mail.from`. The bodies are plain text and the links point at
`carmona.console.url` (default `http://localhost:3000`), because the console is what posts the token back to
the service. Addresses and tokens are never logged.

## Export

`GET /accounts/{id}/export`, self only, answers `AccountExportOut(account, organizations, acceptances,
personalTokens, exportedAt)` where each membership is `(id, name, status, tier, role)`, each acceptance is
`(document, version, acceptedAt, channel)` and each personal token is `(name, scope, hint, createdAt, expiresAt,
lastUsedAt)` — LGPD art. 18 access and portability. The organizations are read from organization-service's
`findMine` and the acceptances from the table, each one page of `EXPORT_PAGE` = 100 at a time. The personal
tokens come from auth-service in one call, expired ones included until it deletes them, and never carry the
token or its hash. If either service does not answer, the export fails.

What the export does *not* contain is the point: no prompts, no answers, no per-request usage. The platform
never stored them. Usage and billing rows belong to organizations and carry ids and counts.

## Why it is like this

**Erasure is three steps and no transaction.** Each step is idempotent, so a retry after a partial failure
finishes the job; wrapping three calls to two other services in one transaction would hold locks across the
network and still not make them atomic. The order is chosen so the step that can refuse runs first, while
nothing has been destroyed yet.

**Memberships before the account, and 409 rather than a cascade.** An organization with no owner is a tenant
nobody can administer, so the service refuses instead of orphaning it. Closing the organization is a
deliberate act by its owner, and the message says so.

**202 for a known email instead of 409.** "This address is taken" is exactly the answer an attacker wants. The
customer who forgot they had signed up gets an email telling them so, which is more useful than an error and
reveals nothing to anyone else.

**An email failure rolls the registration back.** An account whose owner never received the verification link
is an account nobody can log into; leaving it behind would also occupy the address.

## What would change it

- **Reset mail is limited per account and per IP, not per mailbox as a whole.** Three unused links issued in an
  hour per account is the cap (a used link frees its place), and the gateway's anonymous bucket is 1 request per
  second per client IP. Accounts whose addresses deliver to one mailbox are counted one by one.
- **Acceptance evidence is the operator's word.** `acceptedAt` is stated by the caller and the service keeps no
  `recorded_at` beside it. The rows are append-only by trigger, which does not defend against the database owner.
- **Both link lifetimes are constants**, so changing them is a code change and a redeploy of this service.
- **The export reads organizations a page at a time.** At the 100-per-page cap that is a call per hundred
  memberships, which is fine at today's sizes and would not be at a large one.
- **Mail is plain text over SMTP with a two-second connect timeout.** A provider that is slow to accept a
  connection makes registration answer 503 rather than delay it.
- **Reset, resend and e-mail change mails have no queue.** They are sent on a virtual thread after the answer, so a
  send still running when the service stops is lost, and its link stays unspent until it expires; the person asks
  again. A table of mails to send
  would keep it.

## Reference

### Endpoints

Public means the gateway routes it. Internal-token endpoints need the `X-Internal-Token` header, and the
gateway does not route them.

| Method and path | Who calls it | Answer |
|---|---|---|
| `POST /accounts/verify-email` | public, no login | 204, or 400 `invalid_link` for an unknown, used or expired token |
| `POST /accounts/verify-email/resend` | public, no login | 202 for every address |
| `POST /accounts/confirm-email` | public, no login | 204, or 400 `invalid_link` for a bad, used or expired link or an address taken meanwhile |
| `POST /accounts/password-reset` | public, no login | 202 for every address |
| `POST /accounts/password-reset/confirm` | public, no login | 204, 400 `invalid_password` or `invalid_link`, or 429 `rate_limit_exceeded` |
| `GET /accounts/{id}` | public, console session, self only | 200, or 403 for another id |
| `PUT /accounts/{id}` | public, console session, self only | 200 with the new name, 400 `invalid_name`, or 403 for another id |
| `POST /accounts/{id}/email-change` | public, console session, self only | 202 (link mailed, address taken or own: same bytes), 400 `invalid_email`, 403 `wrong_password` or for another id, 429 `rate_limit_exceeded` |
| `GET /accounts/{id}/export` | public, console session, self only | 200 with the export |
| `DELETE /accounts/{id}` | public, console session, self only | 204, or the 409 of organization-service |
| `POST /accounts/login` | internal token, auth-service | 200, 401 `invalid_credentials` for a wrong password or unknown email, 403 `email_not_verified` while unverified, 429 `rate_limit_exceeded` |
| `POST /accounts/provision` | internal token, the operator | 200 with the id, 400 for a refused request, 429 `rate_limit_exceeded` |
| `POST /accounts/lookup` | internal token, organization-service | 200 with the id, 404 |
| `POST /accounts/lookup-many` | internal token, organization-service | 200 with the id, name and email of the known ids, 400 over 100 ids |
| `GET /accounts` | internal token, nobody calls it | a page of accounts, size capped at 100 |
| `POST /accounts` | internal token, auth-service | 201, 202, 400 for invalid input or a version that is not current, 429 `rate_limit_exceeded`, or 503 when mail fails |

An internal-token endpoint answers 401 without the header, before the body is read. The public reaches
registration only through `POST /auth/register`, which the gateway's registration filter refuses while
registration is closed.

### Tables

Schema `accounts`, migrations `V2026.10.02.001` to `V2026.12.09.002`.

| Table | Holds | Notes |
|---|---|---|
| `account` | id, name, unique email, Argon2id hash, `email_verified_at`, `created_at`, and the pending sign-up record `terms_version`, `privacy_version`, `terms_accepted_at` (all three or none) | partial index `account_never_verified` on `created_at` where unverified |
| `account_token` | SHA-256 of the link, account, purpose, `expires_at`, `created_at`, and for a `change_email` link the new address in `new_email` (personal data: gone with the link or the account) | cascades with the account; index on `expires_at` |
| `terms_acceptance` | account id, document (`terms` or `privacy`), version, `accepted_at`, channel (`pilot_contract` or `self_signup`) | append-only by trigger; no foreign key, so erasure of the account leaves it |

### The retention sweep

`AccountRetention` runs daily at 03:41 and erases accounts that never verified their email within 7 days,
and links past their expiry. That is LGPD art. 15 and 16: the data goes when its purpose ends. Each batch is one
`DELETE` over rows locked with `FOR UPDATE SKIP LOCKED`, so replicas running the same minute take different
rows. A run deletes at most `sweep-batch-size` times `sweep-max-batches` rows of each kind and logs one line
when it deleted anything. The pending sign-up record is columns of the account row, so it goes with the account. Acceptances are not swept: they are kept as evidence on purpose, and a self-signup acceptance exists only for a verified account.

| Setting | Default | Limit |
|---|---|---|
| `carmona.account.unverified-retention` | `7d` | at least 24 h, the life of the verification link |
| `carmona.account.sweep-batch-size` | 500 | 1 to 1000 |
| `carmona.account.sweep-max-batches` | 20 | 1 to 100 |
| `carmona.account.sweep-cron` | `0 41 3 * * *` | `-` switches the schedule off |

A value outside its limit stops the service at start.

### Mail in production

With the profile `prod`, `MailGuard` stops the start if `CONSOLE_URL` or `CARMONA_MAIL_FROM` names localhost,
a `.local` host or a loopback address, or if `SPRING_MAIL_HOST`, `SPRING_MAIL_USERNAME` or
`SPRING_MAIL_PASSWORD` is blank. The message names the setting and never its value. The prod profile also
requires STARTTLS. Without it a stack could send reset links that point at `localhost`.

### Calls out, metrics and health

- **organization-service**: `findMine` for the export, `removeMember` for the erasure.
- **auth-service**: `closeSessions`, once for the erasure and twice for a password reset; `findPersonalTokens`, for the
  export.
- Both clients have a 1 s connect and 3 s read timeout, a circuit breaker, and a bulkhead of 25 calls.
  A 4xx from them is an answer and does not open the breaker.
- account-service's own meter is `carmona.account.mail.failed`, by `kind`: the mails the mail server did not take and,
  under `reset`, those not sent because the address could not be read again. It and the standard JVM and HTTP series are
  on port 8081, which is never published or routed. Health is at `/actuator/health` there.

## Where to look

- [AccountController.java](https://github.com/carmonaai/back/blob/main/api/account/src/main/java/ai/carmona/account/AccountController.java) — the contract, including the public and internal endpoints.
- [PasswordHashing.java](https://github.com/carmonaai/back/blob/main/api/account-service/src/main/java/ai/carmona/account/PasswordHashing.java) — Argon2id, the dummy hash and the turns.
- [AccountService.java](https://github.com/carmonaai/back/blob/main/api/account-service/src/main/java/ai/carmona/account/AccountService.java) — the erasure order.
- [AccountTokens.java](https://github.com/carmonaai/back/blob/main/api/account-service/src/main/java/ai/carmona/account/AccountTokens.java) — issue and spend, in one statement.
- [Mailer.java](https://github.com/carmonaai/back/blob/main/api/account-service/src/main/java/ai/carmona/account/Mailer.java) — the three emails and the console links.
- [email_flows.sql](https://github.com/carmonaai/back/blob/main/api/account-service/src/main/resources/db/migration/V2026.10.03.001__email_flows.sql) — the token table and the verified column.
- [First call](../start/first-call.md) — register, verify, create a key and call the API, step by step.
- [API reference: sessions, accounts, organizations and keys](../api/reference-console.md) — these routes as a caller sees them.
