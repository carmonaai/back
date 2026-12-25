---
status: accepted
date: 2026-12-09
---

# A machine hour is debited by one guarded call that the deployment's own meter makes

## Context and problem statement

Nothing charged for machine time. A customer could launch a model on a priced machine and keep it for hours, and the only money that moved was the tokens. The `price` table has three columns, all for tokens, and no unit of time. [ADR 0012](0012-a-launch-is-a-row-that-a-pull-job-drives.md) opens a line when a deployment goes `serving` and closes it when the deployment leaves that state, so deployment-service already knows how long an engine served. The question was where the hours are priced and how they reach the ledger.

## Considered options

- **Machine windows in usage-service, priced by billing's pull.** The path that tokens take. Three services change and there are two migrations.
- **One guarded call from deployment-service to billing.** No new table or migration in billing, and one Feign client. Chosen.
- **Billing reads the lines.** Two migrations, and a new direction of calls: billing would call deployment-service.

A negative `POST /billing/adjustments` was also not used: it refuses an amount of 0, and it labels every debit an adjustment.

## Decision outcome

Chosen: the meter of deployment-service debits the ledger itself, one slice at a time, through `POST /billing/machine-hours`. The facts are on [Money](../data/money.md#a-machine-hour-is-a-second-chain); in short:

- **The line is the cursor.** It holds the price of the run, the slice length, `billed_until` and `billed_micro_brl`, all copied when it opens, so a changed setting or a resume never moves what the line is billed by.
- **One slice, one guarded call.** An entry of type `usage`, negative, under the key `machine:{org}:{lineId}:{sliceStartEpochMs}`, then one compare-and-set that moves the line. A repeat of the slice writes nothing.
- **The debit is never refused for lack of credit.** A running engine cannot be refused. The answer says `noCredit`, and the meter stops the deployment then. A launch or a resume at a price above 0 is refused when the balance is used up.
- **A price of 0 makes no call.**

### Consequences

- **No floor, and a wide bound.** A deployment ends below zero by up to one slice, one pass and the stop's latency, plus billing's token-pull lag, plus a whole outage, and nothing bounds the deployments of one organization together. [Money](../data/money.md#no-floor-under-the-balance) states the bound whole.
- **A dead engine is billed until the watch gives up**, five to six minutes, because the line closes only when the deployment leaves `serving`. No longer so since 2026-12-24: the line keeps the watch's first miss and ends there ([Money](../data/money.md#a-machine-hour-is-a-second-chain)).
- **The post and the move are two writes.** The key and the compare-and-set make a crash between them, and two workers, harmless.
- **A line that billing refuses waits for an operator.** The entry is a `usage` entry in the same ledger, so the reconciliation covers it, and a standing check compares each line with its ledger rows. The way out is on [Money](../data/money.md#a-machine-hour-line-that-will-not-advance).
- The meter has metrics and no alert rule yet.

> **Update, 2026-12-24.** The alerts [`MeterFailing`](../operations/alerts.md#meterfailing) and [`MeterLagHigh`](../operations/alerts.md#meterlaghigh) read the meter's metrics.

## More information

- [Money](../data/money.md) states the arithmetic, the bound and the runbook. [Billing](../services/billing.md) has the endpoint.
- Related: [ADR 0012](0012-a-launch-is-a-row-that-a-pull-job-drives.md), which opens and closes the line that is billed.
