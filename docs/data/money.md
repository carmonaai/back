# Money

Carmona sells prepaid credit, so the money model has one job: the number a customer sees must be the sum of
the events that produced it, exactly, forever. Everything here follows from that — the unit, the price table's
shape, where rounding is allowed to happen, and why the ledger refuses to be edited. Credit is spent as tokens
(billing prices a window) and as machine time (deployment-service meters it, one slice at a time).

<figure class="cmn-figure">
<div class="cmn-flow" markdown="0">
<svg viewBox="0 0 760 280" role="img" aria-labelledby="dmoney-title" aria-describedby="dmoney-desc"
     xmlns="http://www.w3.org/2000/svg">
  <title id="dmoney-title">A sealed window becoming ledger entries and a balance</title>
  <desc id="dmoney-desc">A sealed five-minute usage window goes to the billing debit job. The job reads the
  price row in effect at the window's start, prices the window once, and writes one ledger entry per
  organization, model and mode. The balance is updated in the same transaction, and when it is exhausted a
  flag is set in Valkey, so that organization's next call that would cost reais is answered 402.</desc>

  <defs>
    <marker id="dmoney-arrow" viewBox="0 0 10 10" refX="9" refY="5"
            markerWidth="6" markerHeight="6" orient="auto-start-reverse">
      <path class="cmn-arrow" d="M0 0 L10 5 L0 10 z"/>
    </marker>
  </defs>

  <!-- Hops in reading order: 1 the window, 2 the price lookup, 3-5 the entry, the balance, the flag. -->
  <g id="dmoney-hops">
    <path id="dmoney-hop1" class="cmn-link cmn-link--flow cmn-dash"
          d="M140 98 H170" marker-end="url(#dmoney-arrow)"/>
    <path id="dmoney-hop2" class="cmn-link cmn-link--quiet"
          d="M245 190 V126" marker-end="url(#dmoney-arrow)"/>
    <path id="dmoney-hop3" class="cmn-link cmn-link--flow cmn-dash"
          d="M300 98 H330" marker-end="url(#dmoney-arrow)"/>
    <path id="dmoney-hop4" class="cmn-link cmn-link--flow cmn-dash"
          d="M450 98 H480" marker-end="url(#dmoney-arrow)"/>
    <path id="dmoney-hop5" class="cmn-link cmn-link--flow cmn-dash"
          d="M590 98 H620" marker-end="url(#dmoney-arrow)"/>
  </g>

  <g class="cmn-node cmn-node--entry cmn-node--flow" id="dmoney-window"
     aria-labelledby="dmoney-window-label">
    <rect x="20" y="70" width="120" height="56" rx="10"/>
    <text id="dmoney-window-label" x="80" y="90">Sealed window</text>
    <text class="cmn-sub" x="80" y="108">5-minute sums</text>
  </g>

  <g class="cmn-node cmn-node--flow" id="dmoney-debit" aria-labelledby="dmoney-debit-label">
    <rect x="170" y="70" width="130" height="56" rx="10"/>
    <text id="dmoney-debit-label" x="235" y="90">debit job</text>
    <text class="cmn-sub" x="235" y="108">BillingService</text>
  </g>

  <g class="cmn-node cmn-node--money" id="dmoney-ledger" aria-labelledby="dmoney-ledger-label">
    <rect x="330" y="70" width="120" height="56" rx="10"/>
    <text id="dmoney-ledger-label" x="390" y="90">Ledger</text>
    <text class="cmn-sub" x="390" y="108">append-only</text>
  </g>

  <g class="cmn-node cmn-node--money" id="dmoney-balance" aria-labelledby="dmoney-balance-label">
    <rect x="480" y="70" width="110" height="56" rx="10"/>
    <text id="dmoney-balance-label" x="535" y="90">Balance</text>
    <text class="cmn-sub" x="535" y="108">same transaction</text>
  </g>

  <g class="cmn-node cmn-node--soft" id="dmoney-flag" aria-labelledby="dmoney-flag-label">
    <rect x="620" y="70" width="120" height="56" rx="10"/>
    <text id="dmoney-flag-label" x="680" y="90">no_credit</text>
    <text class="cmn-sub" x="680" y="108">Valkey → 402</text>
  </g>

  <g class="cmn-node cmn-node--soft" id="dmoney-price" aria-labelledby="dmoney-price-label">
    <rect x="170" y="190" width="150" height="56" rx="10"/>
    <text id="dmoney-price-label" x="245" y="210">Price row</text>
    <text class="cmn-sub" x="245" y="228">at the window's start</text>
  </g>

  <circle class="cmn-packet cmn-travel" r="5"
          style="offset-path: path('M140 98 H170'); --cmn-travel: 0.8s; --cmn-delay: 0s;"></circle>
  <circle class="cmn-packet cmn-travel" r="4.5"
          style="offset-path: path('M245 190 V126'); --cmn-travel: 1.1s; --cmn-delay: 0.3s;"></circle>
  <circle class="cmn-packet cmn-packet--money cmn-travel" r="5"
          style="offset-path: path('M300 98 H330'); --cmn-travel: 0.8s; --cmn-delay: 0.55s;"></circle>
  <circle class="cmn-packet cmn-packet--money cmn-travel" r="5"
          style="offset-path: path('M450 98 H480'); --cmn-travel: 0.8s; --cmn-delay: 0.85s;"></circle>
  <circle class="cmn-packet cmn-travel" r="4.5"
          style="offset-path: path('M590 98 H620'); --cmn-travel: 0.8s; --cmn-delay: 1.1s;"></circle>

  <rect class="cmn-label-plate" x="96" y="46" width="118" height="16" rx="4"/>
  <text class="cmn-label" x="155" y="58">the next window</text>
  <rect class="cmn-label-plate" x="256" y="150" width="150" height="16" rx="4"/>
  <text class="cmn-label" x="331" y="162">price at the window's start</text>
</svg>
</div>
<figcaption>Step 1 hands the debit job the next sealed window in cursor order; step 2 is the price lookup —
one row, the one in effect at the window's start, whatever rows were added after it. Steps 3 and 4 turn the
window into ledger entries and a new balance in one transaction; step 5 is the consequence: while that flag is
set, the organization's next call that would cost reais is a 402.</figcaption>
</figure>

<div class="cmn-legend">
  <span><i class="is-flow"></i> a value travelling (solid)</span>
  <span><i class="is-money"></i> money moving (dashed, gold)</span>
  <span><i class="is-async"></i> a read, or a scheduled pass (dotted)</span>
</div>

The six steps below are the token chain; machine time is [a second chain](#a-machine-hour-is-a-second-chain).

1. **Usage windows are sealed by arrival time**, and billing pulls the next one after its cursor.
2. **The job reads the price in effect at the window's start** — `Price.at`, the latest `effective_from` that
   is not after `windowStart`. A price added later never re-prices an earlier window.
3. **The window is priced once per organization, model and mode**, in exact `long` arithmetic, rounded half up
   exactly once.
4. **One ledger entry per charge is inserted, and the balance moves in the same transaction**, with the cursor
   advance. A window is billed entirely or not at all.
5. **If `balance + credit_limit ≤ 0`, the job sets `no_credit:{org}` in Valkey** — no TTL, cleared by the next
   grant or by the reconciliation. While it is set, a `/v1` call that would cost reais is answered **402**
   `insufficient_balance`. On chat, pictures, vectors, reranking and transcription the gateway leaves that answer to inference-service, which knows the model: one the
   organization registered for itself is served, and listing models is free
   ([the credit gate](../services/gateway.md#the-credit-gate-and-the-brake-that-does-not-gate)).
6. **Every 10 minutes, `reconcile()` compares each balance with the sum of its ledger** and re-syncs every
   flag. It reports; it never repairs.

## What it is

Money is an integer count of micro-BRL moved by append-only rows: one price table, one ledger, one balance per
organization, and one implementation of the arithmetic — `Price`, in the `billing` **library**, so
billing-service and usage-service cannot drift apart on it. Machine time lands in the same ledger and balance.

## The unit is a bigint, never a float

`1 BRL = 1,000,000` micro-BRL, and every amount in the `billing` schema is `BIGINT`: the three price columns,
`ledger_entry.amount`, `balance.amount` and `balance.credit_limit`. A `double` cannot hold `0.1 + 0.2` exactly,
and a money system that stores one has to decide, somewhere, which comparison is allowed to be approximate.
Rather than make that decision, storage is an integer and `Price.cost` is integer arithmetic with the overflow
checks on: the three token counts are multiplied by their prices with `multiplyExact`, added with `addExact`,
and divided by a million once. `multiplyExact` throws instead of wrapping — a token count large enough to
overflow a `long` at these prices is not a rounding question, it is a bug, and the cost is to fail loudly.
`NUMERIC` would also have been exact; it was not used because these values are integers by construction, and a
decimal type invites a scale to be chosen per column, which is the drift this design avoids.

## A price is a row with an effective-from instant

`price` is keyed `(model, mode, effective_from)` — a history, not a current-value table. Changing a price
inserts a row, and the newest row whose `effective_from` is not after the window's start is the one that
applies; `Price.at` implements that rule once, for the debit job that charges with it and the customer summary
that explains the charge. Two triggers keep the history honest: `refuse_change()` makes `price` append-only
like the ledger, and `refuse_past_price()` refuses an `INSERT` whose `effective_from` is not in the future, so
a price cannot be back-dated into a window already billed.

One rule sits ahead of the rows: `Price.at` answers a zero price for any model id that starts with `org-`, the namespace of a model
an organization registered for itself (`Price.ownModel`), whatever the history holds. That model is metered, so its tokens appear
in the usage summary with a cost of 0 (not null, which would read as "unpriced"), and it is never charged per token: the debit
writes no ledger entry for it and sets nothing aside. It is a rule and not price rows because a row can be forgotten or
superseded; the price trigger and the seeded rows are untouched ([Model](../services/model.md)). The machine it runs on
is another matter: a machine with a price is not free ([machine time](#a-machine-hour-is-a-second-chain)).

The rows the first migration seeds are **placeholders, not commercial prices**; a deployment sets its own by
inserting new rows. A model has one row set for the `sync` mode and one for `batch`, and a charge needs a row
for both its model and its mode.

## Rounding happens once, per window

`cost()` rounds half up — `floorDiv(scaled + 500_000, 1_000_000)` — and is called exactly once per
(organization, model, mode) per window, after the tokens of every API key in that window have been summed.
Rounding per event and then adding would accumulate a fraction of a micro-BRL per request, and the balance
would stop being the sum of anything anyone can reconstruct. Cached input is a subset of input, not an
addition: the formula charges `(input − cached) × input_price + cached × cached_price + output × output_price`, and the
`cached_input_tokens BETWEEN 0 AND input_tokens` check constraint keeps that subtraction from needing a guard.
What keeps the cached share high is the customer's prompt layout, which is on
[Prompt caching](../inference/prompt-caching.md).

Reasoning tokens are a subset of output in the same way. An engine counts what a model spent thinking in
`completion_tokens`, so those tokens are already inside `output_tokens` and are billed at the output price; the
usage event and the customer summary report them as `reasoningTokens` so a customer can see how much of the output
was thinking, and the formula never reads that figure. Nothing adds it to output, to a price or to the engine
reconciliation, which compares the engine's generated-token counter with `output_tokens`. A model's reasoning share
therefore changes what the customer reads, not what the customer pays.

The honest edge is the customer summary, which prices one row per (UTC hour, API key, model, mode) rather than
per window, because one row per window is far too many to add up for a month (compose's 10-second windows make
it thousands per model). Whatever the summary is grouped by (model, day, hour or API key), it is summed from
those rows. Rounding an hour-and-key row can differ from the per-window charge by under one micro-BRL, and a
price that changed inside an hour misprices that hour's earlier tokens. The ledger stays exact either way; the
summary is an explanation, not the books.

## The ledger is append-only, enforced by the database

`ledger_entry` and `price` carry `BEFORE UPDATE OR DELETE … FOR EACH ROW` and `BEFORE TRUNCATE … FOR EACH
STATEMENT` triggers calling `refuse_change()`, which raises. A correction is a new entry of type `refund` or
`adjustment`, never an edit; an entry that would leave the balance below zero is refused unless the caller
says it may (the machine-hour debit always says it may). The trigger is on the table, so it applies to a migration, a `psql` session and a
future service alike — a convention that only holds in Java is not a guarantee.

**What it does not protect.** The trigger runs for the application's own database user, which can
`ALTER TABLE … DISABLE TRIGGER`; there is one role in the prototype, so the ledger is protected against
mistakes and not against a determined operator. And a trigger cannot tell a correct entry from an incorrect
one — a wrong amount, inserted once, is append-only history forever, which is what the reconciliation is for.
`idempotency_key` is `UNIQUE` and the insert is `ON CONFLICT (idempotency_key) DO NOTHING RETURNING id`, so a
replayed key writes nothing. The four key shapes are `usage:{org}:{model}:{mode}:{windowStart}`, `grant:{org}:{key}`,
`adjust:{org}:{key}` and `machine:{org}:{lineId}:{sliceStartEpochMs}`, and they never meet. A machine-hour debit is also an
entry of type `usage`; the credit history tells it from token usage by the key prefix `machine:`.
The entry types the table allows are `grant`, `usage`, `refund`, `adjustment` and `top_up`.

## The balance moves in the same transaction

The cursor row is taken with `FOR UPDATE`, so two replicas take turns billing, and the cursor is re-read inside
that lock: an instance that lost the race sees a different value and writes nothing. The balance is updated by
an upsert — `ON CONFLICT (organization_id) DO UPDATE SET amount = balance.amount + EXCLUDED.amount` — which
takes the row lock and serialises concurrent writers, so there is no `version` column. Entries, balance updates
and the cursor move all happen in one `transaction.execute`; a window is billed entirely or not at all. The
ledger is the truth and the balance is a cache of it, which is acceptable only because the two are written
together: if the transaction rolls back, both do. A machine-hour debit is one entry and one balance move in the same way.

## Reconciliation: a balance against the sum of its ledger

`ledgerBalances()` joins `balance` to the per-organization sum of `ledger_entry` with a **`FULL OUTER JOIN`**,
and that is the load-bearing part. A `balance` row is written in the same transaction as its first ledger
entry, so entries without a balance row can only be a torn state — a stray `DELETE`, a partial restore. An
inner or `LEFT JOIN` would report nothing for exactly that case; the outer join makes it a row that reads 0
against a real ledger sum and fails the check.

`reconcile()` runs every `carmona.billing.reconcile-every` (10 minutes; compose runs the debit job every 2 s
rather than 60 s so billing is visible within seconds). It re-syncs every `no_credit` flag, logs the
organizations whose balance differs from their ledger at ERROR with ids only, and **fixes nothing** — an
automatic repair would erase the evidence of whatever produced the drift. It never reads an entry's type, so machine
hours are inside it; it cannot see a line that never reached the ledger, which the
[standing check](#a-machine-hour-line-that-will-not-advance) can. Ask on demand at
`GET /actuator/reconcile` on billing's management port (8081, never published, never routed), or run
[revenue-check.sh](https://github.com/carmonaai/back/blob/main/docker/revenue-check.sh), which calls it from
inside the compose network and exits non-zero so cron or CI can fail on drift.

## A machine hour is a second chain

deployment-service meters machine time on its own. A run that served on a machine is billed through its `loaded_model`
lines: one, plus one more for every [change of model](../services/deployment.md#the-change-of-model) that ended `done` or `rolled_back`.
A line has four money columns, `price_per_hour_micro_brl`, `slice_ms`, `billed_until` and `billed_micro_brl`; the first
three are null on an unmetered line.

- **The price** is `carmona.deployment.machines[n].price-per-hour-micro-brl`, 0 to 1,000,000,000, 0 when unset. It is
  copied onto the line when it opens; a resume takes the offer's price of that moment. A configured machine can be launched, and
  so can a rented offer, by an organization that may [rent](../operations/rented-machines.md): its price in BRL is 0, so
  no machine hour is debited, and its cost in US dollars is
  [the platform's own record](../operations/rented-machines.md#the-platforms-own-total). The reais figure that the catalog
  shows for a rented offer is its dollar price converted, for information: it is not what is debited. Every other price in
  the catalog is information only.
- **The slice** is `carmona.deployment.meter.slice` (5 minutes), also copied at open. Every `pass-every` (30 seconds) a
  pass takes 50 due lines and posts up to 12 slices of each. A slice `[start, end)` begins at `billed_until` and ends at
  `start + slice_ms`, or at `stopped_at` for the last slice of a closed line. Its amount is
  `floorDiv(price × ms + 1,800,000, 3,600,000)`: half up, once per slice, an error under half a micro-BRL. At R$10 an
  hour (an example figure) a whole slice is 833,333 micro-BRL.
- **Exactly once.** `POST /billing/machine-hours` (internal token, no gateway route) writes one entry of type `usage`,
  negative, with the reference `deployment:<deployment id>`; then one compare-and-set moves `billed_until`. After a crash
  between the two, the next pass rebuilds the same slice and key and billing writes nothing. Two workers make one row
  and one move; the loser counts `lost_race`.
- **The first miss.** When the watch misses the engine's health, the line keeps that moment in `first_miss_at` and the
  meter bills nothing past it, and the deployment's `costSoFarMicroBrl` and `servedSeconds` count the line no further. A good read clears it, and the held time is billed, and counted, then.
- **The close.** The line closes on every exit from `serving` and `switching_model` (the move of a change of model from the one to the other closes nothing) and when such a change is to stop the old engine (a new line opens when the change ends `done` or `rolled_back`), never below `billed_until`: at the first miss if no good
  read followed it, else at `now`. So a dead engine is not billed while the watch makes up its mind (ten misses 30
  seconds apart, about 5 to 6 minutes). A rented machine is not debited in reais at all, and its cost in US dollars,
  at its provider's price and billing step, does not stop when its engine dies: it runs until the machine is proven gone.
- **A price of 0.** The line moves with an amount of 0 and billing is not called: no ledger row, balance row or flag,
  and the line is never refused or stopped for credit.
- **When it fails.** Billing not reached (any status but 400 or 422): the pass stops with one WARN
  (`billing_unavailable`) and the engine keeps serving. A 400 or 422: an ERROR (`charge_refused`) and that line is
  skipped. Clocks of the service and the database more than 5 seconds apart: the pass is skipped (`clock_drift`).

## No floor under the balance

The debit allows a negative result (`enter(..., allowNegative=true)`), because a running engine cannot be refused. No
debit path checks `credit_limit`. The exhausted test (`Balance.exhausted()`: amount plus limit at most 0, so exactly 0
is exhausted; `MachineBilling.balance` reads the same sum) and the balance answer (`creditLimitMicroBrl`) are its only
readers, and nothing writes it.

One deployment therefore ends below zero by at most one slice, plus one pass, plus the stop's latency (defaults: 5
minutes, 30 seconds, the stop; about R$1 at R$10 an hour). Add billing's token-pull lag on the same balance (up to 8
minutes, `Overshoot`); add a whole outage of billing, in which the engine serves on and the catch-up posts 12 slices
per line per pass before any answer says no credit; and there is no bound across the deployments of one organization.
Not built: stopping every deployment at the first answer, and a cap on unbilled time.

## Stop at zero credit

The debit's answer carries `noCredit`. After each slice of a line with a price above 0, when it is true and the line is
open, the meter moves the line and calls `stopForNoCredit`: the deployment goes `stopping`, then `stopped`, with
`stateReason` `no_credit` ("the prepaid balance ran out"), its machine released and its name kept. A launch or resume
with a price above 0 and an exhausted balance is a 402 `insufficient_balance` ("the prepaid balance is used up"); a
balance that cannot be read is a 503 `billing_unavailable` ("the balance could not be read"), after one read and no
retry. A replay of an accepted launch is answered first. A top-up restarts nothing. A model the organization registered
for itself is never charged per token, so at zero credit its calls are still served while its deployment runs.

## A machine-hour line that will not advance

Signs: the ERROR "billing refused a slice of line ...", `charge_refused` rising and
`carmona_deployment_meter_unbilled_seconds` growing (for the line of a stopped deployment it stays flat, at what is left of
the line). A 422 means a key reused with other content: a hand-made row, or a
close below a slice already billed (clocks about 10 seconds apart). The line waits for an operator; the ledger debit is
real. In the stack's database (as in [Free a hold that is stuck](../operations/own-machine.md#free-a-hold-that-is-stuck)),
read what the ledger holds for the slice. `<start ms>` is the line's `billed_until` as epoch milliseconds, `<org>` its
deployment's organization; the negated answer is `:ledger_amount`.

```sql
SELECT amount FROM billing.ledger_entry WHERE idempotency_key = 'machine:<org>:<line>:<start ms>'
```

Then move the line past that slice. Write the values in place of the three `:` names, `:line` (the line id) and `:start`
(its `billed_until`) between single quotes:

```sql
UPDATE deployments.loaded_model
SET billed_micro_brl = billed_micro_brl + :ledger_amount,
    billed_until = LEAST(billed_until + slice_ms * INTERVAL '1 millisecond', stopped_at)
WHERE id = :line AND billed_until = :start
```

`LEAST` ignores a null `stopped_at`, so an open line moves a whole slice. If the line is closed below that slice's end,
the row bills time after the stop: refund the difference with `POST /billing/adjustments` carrying `organizationId`,
`type` `refund`, a positive `amountMicroBrl`, a `reference` (1 to 256 characters, required) and the `idempotencyKey`
`machine-fix:<line>:<start ms>`, with the internal token, from the `tools` container as in
[First call](../start/first-call.md). The job then goes on from the new `billed_until`.

The standing check, [machine-hours-check.sh](https://github.com/carmonaai/back/blob/main/docker/machine-hours-check.sh),
compares each metered line's `billed_micro_brl` with the negated sum of the ledger rows keyed
`machine:<org>:<line>:`, and checks that each slice start is on the `slice_ms` grid from `connected_at` and before
`billed_until`. If the first read finds a difference it reads again 5 seconds later, and fails only for lines that
differ both times; it names the line id and no organization, amount or key. It does not find a ledger row that has no
machine-hour line, and `revenue-check.sh` never sees a line.

## Why it is like this

**One arithmetic, in the library.** The summary a customer reads is computed by the same code that charged
them. The alternative — a second implementation, or a SQL-shaped one — is how a customer ends up able to
reproduce every number except the one on the invoice.

**A missing price is set aside, never billed at zero.** The charge goes to `unpriced_charge` with an ERROR, in the same
transaction that moves the cursor, so one unpriced model never holds every organization's billing (a price cannot be added
for a past instant, so waiting for one would wait forever); it is billed at the model's first price once a row exists.
Billing at zero and reconciling later turns a configuration mistake into revenue that has silently disappeared.

**The flag, not the balance, is what the gateway reads.** A balance read on the request path would be a
database round trip per request and would make the 402 depend on the database being up. The cost is that a
grant and a flag can disagree for a moment, which is why the customer-facing balance endpoint returns
`noCredit` next to the amount.

## What would change it

- **A shared database, or a second role.** Two roles turn "append-only by convention plus a trigger" into
  "append-only because the writer cannot do anything else".
- **A price change that must apply mid-hour.** The summary prices per UTC hour, so a change inside an hour
  misprices that hour's earlier tokens *in the summary*. Per-window pricing is the upgrade.
- **A payment rail.** Credit arrives from a staff grant (`POST /billing/grants`, type `grant` or `top_up`,
  idempotent by `idempotencyKey`, at most R$1,000,000 a call); the PSP choice is an open decision.
- **More than a hundred windows behind.** `MAX_WINDOWS_PER_RUN = 100` bounds one debit run, so a backlog
  drains over several runs rather than in one long transaction.

## Where to look

- [billing V2026.10.03.001](https://github.com/carmonaai/back/blob/main/api/billing-service/src/main/resources/db/migration/V2026.10.03.001__create_tables.sql)
  — the first tables, the seeded placeholder rows, and both triggers.
- [Price.java](https://github.com/carmonaai/back/blob/main/api/billing/src/main/java/ai/carmona/billing/Price.java)
  — the unit, `cost()`'s rounding, and `at()`, the rule both services share.
- [BillingService.java](https://github.com/carmonaai/back/blob/main/api/billing-service/src/main/java/ai/carmona/billing/BillingService.java)
  — one window, one transaction, the cursor, and `reconcile()`.
- [BillingRepository.java](https://github.com/carmonaai/back/blob/main/api/billing-service/src/main/java/ai/carmona/billing/BillingRepository.java)
  — the idempotent insert, the balance upsert and the `FULL OUTER JOIN`.
- [MeterJob.java](https://github.com/carmonaai/back/blob/main/api/deployment-service/src/main/java/ai/carmona/deployment/MeterJob.java)
  — one pass: the slices, the post, the move and the stop.
- [MeterMath.java](https://github.com/carmonaai/back/blob/main/api/deployment-service/src/main/java/ai/carmona/deployment/MeterMath.java)
  — the amount of a slice.
- [deployment V2026.12.09.001](https://github.com/carmonaai/back/blob/main/api/deployment-service/src/main/resources/db/migration/V2026.12.09.001__machine_hours.sql)
  — the four columns of the line and their checks.
