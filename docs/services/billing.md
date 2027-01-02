# Billing

## What it is

`billing-service` owns the `billing` schema and turns a sealed usage window into money, and debits the machine hours
deployment-service meters. It holds the price
list, an append-only ledger, a running balance per organization, and the one flag the gateway reads before it
lets an organization spend anything.

<figure class="cmn-figure">
<div class="cmn-flow" markdown="0">
<svg viewBox="0 0 760 280" role="img" aria-labelledby="bill-title" aria-describedby="bill-desc"
     xmlns="http://www.w3.org/2000/svg">
  <title id="bill-title">A sealed window priced into ledger entries, a balance, and the credit flag</title>
  <desc id="bill-desc">Billing pulls the next sealed usage window, prices it with the row in effect at the
  window's start, writes one ledger entry per organization, model and mode, adds the total to the balance in
  the same transaction, and sets the no_credit flag when the balance is used up. A reconciliation compares
  every balance with the sum of its ledger.</desc>
  <defs>
    <marker id="bill-arrow-flow" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="6" markerHeight="6" orient="auto-start-reverse"><path class="cmn-arrow" d="M0 0 L10 5 L0 10 z"/></marker>
    <marker id="bill-arrow-money" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="6" markerHeight="6" orient="auto-start-reverse"><path class="cmn-arrow" d="M0 0 L10 5 L0 10 z"/></marker>
  </defs>
  <!-- Hops in reading order: the window pulled, priced, written, summed, then the flag and the check. -->
  <g id="bill-hops">
    <path id="bill-hop1" class="cmn-link cmn-link--flow cmn-dash" d="M158 68 H204" marker-end="url(#bill-arrow-flow)"/>
    <path id="bill-hop2" class="cmn-link cmn-link--money cmn-dash" d="M340 68 H386" marker-end="url(#bill-arrow-money)"/>
    <path id="bill-hop3" class="cmn-link cmn-link--money cmn-dash" d="M522 68 H572" marker-end="url(#bill-arrow-money)"/>
    <path id="bill-hop4" class="cmn-link cmn-link--flow cmn-dash" d="M640 96 V130 H100 V176" marker-end="url(#bill-arrow-flow)"/>
    <path id="bill-hop5" class="cmn-link cmn-link--flow cmn-dash" d="M454 96 V176" marker-end="url(#bill-arrow-flow)"/>
  </g>
  <g class="cmn-node cmn-node--entry cmn-node--flow" id="bill-window" aria-labelledby="bill-window-label"><rect x="20" y="40" width="138" height="56" rx="10"/><text id="bill-window-label" x="89" y="60">Sealed window</text><text class="cmn-sub" x="89" y="78">usage-service</text></g>
  <g class="cmn-node cmn-node--flow" id="bill-prices" aria-labelledby="bill-prices-label"><rect x="204" y="40" width="136" height="56" rx="10"/><text id="bill-prices-label" x="272" y="60">Prices</text><text class="cmn-sub" x="272" y="78">at the window's start</text></g>
  <g class="cmn-node cmn-node--money" id="bill-ledger" aria-labelledby="bill-ledger-label"><rect x="386" y="40" width="136" height="56" rx="10"/><text id="bill-ledger-label" x="454" y="60">Ledger</text><text class="cmn-sub" x="454" y="78">append-only</text></g>
  <g class="cmn-node cmn-node--money" id="bill-balance" aria-labelledby="bill-balance-label"><rect x="572" y="40" width="136" height="56" rx="10"/><text id="bill-balance-label" x="640" y="60">Balance</text><text class="cmn-sub" x="640" y="78">one transaction</text></g>
  <g class="cmn-node cmn-node--soft" id="bill-flag" aria-labelledby="bill-flag-label"><rect x="20" y="176" width="160" height="56" rx="10"/><text id="bill-flag-label" x="100" y="196">no_credit flag</text><text class="cmn-sub" x="100" y="214">read by the gateway</text></g>
  <g class="cmn-node cmn-node--flow" id="bill-reconcile" aria-labelledby="bill-reconcile-label"><rect x="386" y="176" width="136" height="56" rx="10"/><text id="bill-reconcile-label" x="454" y="196">Reconcile</text><text class="cmn-sub" x="454" y="214">FULL OUTER JOIN</text></g>
  <circle class="cmn-packet cmn-travel" r="5" style="offset-path: path('M158 68 H204'); --cmn-travel: 0.9s; --cmn-delay: 0s;"></circle>
  <circle class="cmn-packet cmn-packet--money cmn-travel" r="4.5" style="offset-path: path('M340 68 H386'); --cmn-travel: 0.9s; --cmn-delay: 0.25s;"></circle>
  <circle class="cmn-packet cmn-packet--money cmn-travel" r="4.5" style="offset-path: path('M522 68 H572'); --cmn-travel: 0.9s; --cmn-delay: 0.5s;"></circle>
  <circle class="cmn-packet cmn-travel" r="4.5" style="offset-path: path('M640 96 V130 H100 V176'); --cmn-travel: 1.4s; --cmn-delay: 0.85s;"></circle>
  <circle class="cmn-packet cmn-travel" r="4.5" style="offset-path: path('M454 96 V176'); --cmn-travel: 0.9s; --cmn-delay: 1.15s;"></circle>
  <rect class="cmn-label-plate" x="160" y="46" width="42" height="16" rx="4"/><text class="cmn-label" x="181" y="58">priced</text>
  <rect class="cmn-label-plate" x="342" y="46" width="42" height="16" rx="4"/><text class="cmn-label" x="363" y="58">written</text>
  <rect class="cmn-label-plate" x="526" y="46" width="42" height="16" rx="4"/><text class="cmn-label" x="547" y="58">summed</text>
  <rect class="cmn-label-plate" x="313" y="136" width="64" height="16" rx="4"/><text class="cmn-label" x="345" y="148">exhausted</text>
  <rect class="cmn-label-plate" x="460" y="136" width="70" height="16" rx="4"/><text class="cmn-label" x="495" y="148">compared</text>
</svg>
</div>
<figcaption>A sealed window is pulled by a cursor and priced with the price row in effect at the window's
start. One ledger entry is written per organization, model and mode, and the balance moves with them in the
same transaction — after which the credit flag is re-synced. Separately, a reconciliation compares every
balance with the sum of its ledger and never repairs one.</figcaption>
</figure>

<div class="cmn-legend">
  <span><i class="is-flow"></i> the window travelling, and the check (solid)</span>
  <span><i class="is-money"></i> money: entries written and the balance moved (dashed, gold)</span>
</div>

1. **Billing pulls the next sealed window.** It asks usage-service for everything starting after its cursor, so
   windows are billed in order and each one once.
2. **The window is priced**, with the price row in effect at the window's *start* — a later price change cannot
   move an old bill.
3. **One ledger entry per (organization, model, mode) is written**, under an idempotency key that contains the
   window's start, so a re-run writes nothing.
4. **The balance is updated in the same transaction as those entries**, and the cursor moves with them: a
   window is billed entirely or not at all.
5. **The flag follows the balance.** When `amount + credit_limit ≤ 0`, `no_credit:{organization}` is set, and
   the next `/v1` call that would cost reais is answered 402.
6. **A reconciliation compares every balance with the sum of its ledger** and re-syncs every flag. It reports;
   it does not repair.

## Prices

```sql
CREATE TABLE price (
    model VARCHAR(128) NOT NULL, mode VARCHAR(8) NOT NULL CHECK (mode IN ('sync', 'batch')),
    effective_from TIMESTAMPTZ NOT NULL, PRIMARY KEY (model, mode, effective_from),
    input_per_million        BIGINT NOT NULL CHECK (input_per_million >= 0),
    cached_input_per_million BIGINT NOT NULL CHECK (cached_input_per_million >= 0),
    output_per_million       BIGINT NOT NULL CHECK (output_per_million >= 0));
```

Amounts are micro-BRL per million tokens (`1 BRL = 1,000,000`). The first two migrations seed prototype rows for
the two models of the launch catalogue, sync and batch; they are placeholders, not commercial values, and this
page does not state them. The history is read at `GET /billing/prices`, which any service may call.

The arithmetic lives in the **library**, as `Price`, because both sides of the money need it: billing-service
bills a window with it, and usage-service explains the charge to the customer with it. `Price.cost` is exact
`long` arithmetic — `Math.addExact` and `Math.multiplyExact`, so overflow throws rather than wrapping —
rounded half up exactly once, and `Price.at` picks the latest `effective_from` that is not after the instant
asked about.

One rule sits ahead of the rows. `Price.at` answers a zero price, `effective_from` the epoch, for any model id that starts with
`org-` (`Price.ownModel`, the namespace of a model an organization registered for itself; the rule is owned by `ModelId` in
[model-service](model.md)), whatever the history holds: an organization's own model is metered and never charged per token. It is
a rule and not rows because a row can be forgotten or superseded, and a rule needs no endpoint and no migration. The debit job and
the customer's summary both pick their price through `Price.at`, so both see the zero.

Three triggers guard the table. `price_append_only` refuses `UPDATE` and `DELETE`, and `price_no_truncate` refuses `TRUNCATE`. The third,
`price_starts_in_the_future`, refuses an insert whose `effective_from` is not in the future, so a price can
never be back-dated onto a window already billed. The batch seed turns that trigger off for its own insert and
back on, inside the migration's transaction.

## The ledger

```sql
CREATE TABLE ledger_entry (
    id UUID PRIMARY KEY, organization_id VARCHAR(36) NOT NULL,
    amount BIGINT NOT NULL CHECK (amount <> 0),
    type VARCHAR(16) NOT NULL CHECK (type IN ('grant', 'usage', 'refund', 'adjustment', 'top_up')),
    reference VARCHAR(256) NOT NULL, idempotency_key VARCHAR(256) NOT NULL UNIQUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now());
```

**Append-only is enforced by the database, not by convention.** A `refuse_change()` trigger raises on `UPDATE`,
`DELETE` and `TRUNCATE` for `ledger_entry` and for `price`, so no code path — not a bug, not a migration, not a
psql session — can rewrite history. A correction is a new entry of type `adjustment` or `refund`.

Every write goes through `insertEntry`, which is one statement:

```sql
INSERT INTO ledger_entry (...) VALUES (...)
ON CONFLICT (idempotency_key) DO NOTHING RETURNING id
```

An empty result means the key was already used, so nothing was written and the caller must not move the
balance. The keys make replays harmless: usage entries use
`usage:{organizationId}:{model}:{mode}:{windowStart}`, grants use `grant:{organizationId}:{idempotencyKey}`, adjustments use
`adjust:{organizationId}:{idempotencyKey}` and machine hours use `machine:{organizationId}:{idempotencyKey}`.
`amount <> 0` is a constraint because a zero entry is a bug, not a fact — and `costs(...)` skips a zero cost
before it gets that far.

## Billing one window

`BillingJobs.debit` runs every `carmona.billing.debit-every` (60 s) and calls `BillingService.debit()`, which
bills at most `MAX_WINDOWS_PER_RUN = 100` windows per run. For each window, `debitNextWindow()`:

1. reads the cursor — the last billed `window_start` — and asks usage-service for the rows of the first sealed
   window after it, stopping if there are none;
2. sums the tokens per `(organization, model, mode)` **across API keys**, so one organization's window becomes
   one entry per model and mode rather than one per key;
3. looks up `priceAt(model, mode, windowStart)` for each. A charge with no price is not billed, and not billed at zero: it is
   set aside in `unpriced_charge` with an ERROR, in the same transaction, and the cursor moves on. A cost of zero, an
   organization's own model included, writes no ledger entry;
4. opens a transaction, re-reads the cursor `FOR UPDATE` and abandons the window if another instance already
   billed it, then writes every entry, updates every touched balance, and moves the cursor;
5. re-syncs the credit flag for every balance it touched, after the commit.

The consequence of step 3 is the rule worth remembering: **a charge with no price is set aside, never billed at zero,
and never holds the cursor.** One unpriced model must not hold every organization's billing, and a price cannot be added
for a past instant, so waiting for one would wait forever. The ERROR is the signal to add a price: once a row exists for
the model and mode, `billUnpriced` bills what was set aside at the model's first price. Any other failure of the job is a
WARN, and the next run picks up from the same cursor.

Step 4's balance update is a single upsert — `INSERT ... ON CONFLICT (organization_id) DO UPDATE SET
amount = balance.amount + EXCLUDED.amount` — which creates the row at zero on the first movement and takes the
row lock that serialises concurrent writers. Because the entry, the balance and the cursor are in one
transaction, a window is billed entirely or not at all, and a rerun after a crash changes nothing.

## The flag, and the 402

`CreditFlags.sync(balance)` writes `no_credit:{organizationId}` when the balance is exhausted and deletes it
when it is not. `Balance.exhausted()` is `amount + credit_limit <= 0`; `credit_limit` defaults to 0, so a
prepaid organization is out of credit at exactly zero.

The key has **no TTL**, and that is the point: it is state, not a cache. Its whole purpose is to keep the money
decision off the request path — the gateway reads one Valkey key after resolving an API key, and this service
is not called at all. The gateway turns its presence into 402 with OpenAI's `insufficient_quota` type and the
code `insufficient_balance`: deliberate rather than a retryable 429, because retrying cannot add credit. On the chat,
picture, vector, reranking, transcription and model paths it passes the fact to inference-service instead, which refuses a public model
and serves the organization's own ([the credit gate](gateway.md#the-credit-gate-and-the-brake-that-does-not-gate)). The
flag and the balance can disagree until the reconciliation re-syncs it, and `BalanceOut.noCredit` reports the
flag, not what the arithmetic says. Where two writers of one organization race, `CreditFlags.converge`
re-reads the balance after each write and writes again if the balance no longer says what it wrote, up to five rounds,
so the flag ends up saying what the balance says; the reconciliation re-syncs anything past that. The machine-hours debit
re-syncs the flag too, and its answer carries `noCredit`, which stops a deployment ([Money](../data/money.md#stop-at-zero-credit)).

## Grants, adjustments and opening a balance

None of these is routed by the gateway, and each needs the internal token.

`POST /billing/grants` takes `GrantIn(organizationId, amountMicroBrl, reason, idempotencyKey, type, reference)`
with the amount between 1 and 1,000,000,000,000 micro-BRL. The `type` is `grant` (free credit, the default) or
`top_up` (money received). The `reference` is what the entry points at, at most 256 characters, and falls back to
`reason`. It writes one entry and moves the balance in one transaction. A replay with the same amount, type and
reference returns the balance without a second entry. The same key with another amount, type or reference is
refused with **422 `idempotency_conflict`** and the ledger unchanged, so the caller sees that its credit did not
land. A reference never holds a payer's name, because the ledger is append-only and a name could not be erased.
The reference of a top-up is shown to the members of the organization: write only the Pix id and the operator tag.

`POST /billing/adjustments` writes one signed entry of type `adjustment` or `refund`: positive credits, negative
debits, never 0, at most 10^12 in size. It has the same replay and 422 rules, with the key scoped as
`adjust:{organizationId}:{idempotencyKey}`. An entry that would take the balance below zero is refused with
**409 `balance_would_be_negative`**, nothing written, unless the request says `allowNegative`.

`POST /billing/organizations/{id}/open` gives a new organization its zero balance row and raises its `no_credit`
flag, so until a grant arrives a `/v1` call that would cost reais is a 402. It is safe to repeat: an organization that has a
balance keeps it and only has its flag re-synced. organization-service calls it after creating an organization,
and the reconciliation pass calls it for every organization that has none. There is no payment rail behind any
of this.

`POST /billing/machine-hours` takes `MachineHourIn(organizationId, amountMicroBrl, reference, idempotencyKey)` and debits
the balance for machine time; deployment-service calls it, one slice at a time. The amount is 0 to 1,000,000,000,000 (a
negative amount is a 400; 0 writes no ledger entry, it opens a zero balance if there is none and re-syncs the flag), the
reference 1 to 256 characters and the key 1 to 200. Any other amount writes one entry
of type `usage`, negative, under the key `machine:{organizationId}:{idempotencyKey}`. A replay is a 200; the same key with
other content is a 422 `idempotency_conflict`. It is never refused for lack of credit, so the balance may end below zero.
See [Money](../data/money.md#a-machine-hour-is-a-second-chain).

## Reconciliation

```sql
FROM balance b
FULL OUTER JOIN (SELECT organization_id, sum(amount) AS total FROM ledger_entry GROUP BY organization_id) l
    ON l.organization_id = b.organization_id
```

The `FULL OUTER JOIN` is the load-bearing part of that query, not a stylistic choice. A balance row is written
in the same transaction as its first ledger entry, so "ledger entries but no balance row" is a torn state — a
stray `DELETE`, a partial restore. An inner join would make exactly that case invisible; the outer join returns
it as a balance of 0 against its real ledger sum, which fails the check, and the flag sync that follows stops
spending for it instead of quietly allowing it.

`reconcile()` reads every row of that join, re-syncs every flag, and logs an ERROR naming each organization
whose balance differs from its ledger. It **never repairs a balance** — an automatic correction would hide the
bug that caused the drift. It runs every `carmona.billing.reconcile-every` (10 minutes) and on demand at
`GET /actuator/reconcile`, on the management port (8081) only and never routed: it returns the counts plus up
to `MAX_CHECKS = 100` rows, drifted first. `docker/revenue-check.sh` runs the same comparison and exits
non-zero when the books disagree, which is what makes this a check rather than a dashboard.
`docker/machine-hours-check.sh` compares each machine-hour line of deployment-service with its ledger rows
([Money](../data/money.md#a-machine-hour-line-that-will-not-advance)).

## Metrics

billing-service publishes two gauges, refreshed every `carmona.billing.gauge-every` (10 s). Neither has tags: they
count organizations and never name one.

| Gauge | Reads | Absent when |
|---|---|---|
| `carmona_billing_debit_lag_seconds` | seconds since the end of the oldest sealed window not yet billed; 0 when none waits | the cursor or the clock cannot be read, or usage-service does not answer |
| `carmona_billing_no_credit_organizations` | the number of `no_credit:*` keys in Valkey, so the customers whose paid calls are answered 402 | Valkey does not answer |

A series that cannot be computed is absent, never 0, because a 0 says healthy about a check that never ran. The
lag is measured on the oldest window, so it keeps growing if the debit stops while newer windows keep sealing.
Healthy, it reads 0, or up to the grace plus the seal and debit intervals.

## Why it is like this

**Append-only by trigger rather than by convention.** A rule that lives in a document is a rule a future
migration can break by accident. A trigger cannot be forgotten, and its cost is named below.

**Prices are history, not configuration.** Pricing a window at the row in effect at its start is what makes a
price change safe: yesterday's bill does not move, and a back-dated price is refused outright.

**One window, one transaction.** Entries, balances and the cursor move together, so the ledger and the balance
cannot disagree because of a crash between them — the drift the reconciliation exists to catch. And the money
decision lives in Valkey, because a balance check on the request path would put this service in front of every
token generated.

## The credit history

`GET /billing/organizations/{id}/ledger` reads the ledger of one organization for any member, after the same membership check as the balance. One SQL statement, so one snapshot: it takes the balance row, subtracts the entries written at or after the snapshot instant, and from there gives every entry of the range the balance just after it (a window sum over the newer entries). Token usage is summed per UTC day and machine hours per UTC day and deployment; every other entry is its own row. The kind is read from the type and the key prefix `machine:`, never from the reference, which is staff text. The id, the key and the reference of a grant, an adjustment, a refund or a usage entry are not answered; only a top-up shows its reference. The route has no row cap: the 90 days bound the range and the statement timeout of 5 seconds cuts the rest (503 `read_timeout`), and the cost of a long range on a large ledger has not been measured. The fields are in the [API reference](../api/reference-usage.md#get-billingorganizationsidledger).

## What would change it

- **The append-only triggers hold for one database role.** Anything connecting as the owner can drop them;
  separate roles per service, with no `UPDATE`/`DELETE` grant on these tables, are what makes it real.
- **There is no payment rail.** Credit arrives through a staff grant; a customer topping up needs a provider, a
  webhook and a reconciliation against it.
- **A run bills at most 100 windows**, which is ample at five-minute windows and would not be at one-second
  windows and a backlog, and **the flag can be stale by up to one reconciliation period** if a balance is
  changed by something other than the two paths that call `sync`.

## Reference

### Endpoints

| Method and path | Kind | Answer |
|---|---|---|
| `GET /billing/organizations/{id}/balance` | public, console session | `BalanceOut` for a member; 404 for anyone else |
| `GET /billing/organizations/{id}/ledger` | public, console session | `LedgerPageOut` for a member (the credit history, newest first); 404 for anyone else; 400; 503 `read_timeout` |
| `GET /billing/prices` | open internal, usage-service | the whole price history, oldest first |
| `POST /billing/grants` | internal token | the balance; 400, 422 `idempotency_conflict` |
| `POST /billing/adjustments` | internal token | the balance; 400, 409 `balance_would_be_negative`, 422 |
| `POST /billing/organizations/{id}/open` | internal token | the balance |
| `POST /billing/machine-hours` | internal token | the balance; 400, 422 `idempotency_conflict` |
| `GET /actuator/reconcile` | management port 8081 only | counts and up to 100 rows, drifted first |

### Tables

Schema `billing`, migrations `V2026.10.03.001`, `.002`, `V2026.10.08.001` and `V2026.12.09.001`.

| Table | Holds | Notes |
|---|---|---|
| `price` | model, mode, `effective_from`, three per-million prices | append-only; refuses a start in the past |
| `ledger_entry` | id, organization, signed amount, type, reference, unique idempotency key | append-only; types `grant`, `usage`, `refund`, `adjustment`, `top_up`; an index on organization, time and id serves the credit history |
| `balance` | one row per organization: amount, credit limit | moved in the same transaction as its entries |
| `billing_cursor` | the last billed window start | |
| `unpriced_charge` | a charge with no price: organization, model, mode, window, three token counts, `billed_at` | partial index on the unbilled rows |

### Jobs and settings

| Setting | Default | What it does |
|---|---|---|
| `carmona.billing.debit-every` | 60s | pull and bill the next sealed windows, at most 100 per run |
| `carmona.billing.reconcile-every` | 10m | re-sync every flag, check balance against ledger |
| `carmona.billing.gauge-every` | 10s | refresh the two gauges |
| `carmona.internal.token-file` | `/run/secrets/internal_token` | the secret of the internal endpoints; no start without it |

billing-service calls usage-service (`nextWindow` for the sealed windows, `nextWindowEnd` for the lag gauge) and organization-service (`member` for the
balance read, `ids` for the reconciliation), and writes the `no_credit:{organization}` flag in Valkey. Its
clients have a circuit breaker and a bulkhead of 25, and a 4xx from them is an answer, not a failure. deployment-service
calls billing-service.

## Where to look

- [create_tables.sql](https://github.com/carmonaai/back/blob/main/api/billing-service/src/main/resources/db/migration/V2026.10.03.001__create_tables.sql) — prices, the ledger, the balance and the triggers.
- [BillingService.java](https://github.com/carmonaai/back/blob/main/api/billing-service/src/main/java/ai/carmona/billing/BillingService.java) — one window, one transaction, and the missing-price stop.
- [BillingRepository.java](https://github.com/carmonaai/back/blob/main/api/billing-service/src/main/java/ai/carmona/billing/BillingRepository.java) — the idempotent insert, the balance upsert and the outer join.
- [CreditFlags.java](https://github.com/carmonaai/back/blob/main/api/billing-service/src/main/java/ai/carmona/billing/CreditFlags.java) — the flag the gateway reads.
- [API reference: balance, usage and deployments](../api/reference-usage.md#get-billingorganizationsidbalance) — the balance read as a caller sees it.
- [Alerts: is the money right](../operations/alerts.md#is-the-money-right) — the rules on the ledger and the credit flags.
- [Price.java](https://github.com/carmonaai/back/blob/main/api/billing/src/main/java/ai/carmona/billing/Price.java) — the one arithmetic both sides of the money use.
