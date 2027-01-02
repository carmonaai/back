# Schemas

Carmona keeps one PostgreSQL 17 database and gives each service that owns state its own schema inside it. A
service reaches its schema and no other, and the migrations that create the tables travel with the service
that owns them. This page is the map of those schemas, the migration convention, and the two tables whose
shape carries a decision rather than a column list.

<figure class="cmn-figure">
<div class="cmn-flow" markdown="0">
<svg viewBox="0 0 760 280" role="img" aria-labelledby="dsch-title" aria-describedby="dsch-desc"
     xmlns="http://www.w3.org/2000/svg">
  <title id="dsch-title">A value crosses a schema boundary; a foreign key does not</title>
  <desc id="dsch-desc">Two schemas are drawn as walls, usage on the left and organizations on the right. A
  solid path carries an organization_id from usage_event across both boundaries to organization, and it
  arrives. A second, dotted path starts at the same place and stops short of the second wall, because no
  foreign key exists between the two schemas. Six further schemas are named below.</desc>

  <defs>
    <marker id="dsch-arrow" viewBox="0 0 10 10" refX="9" refY="5"
            markerWidth="6" markerHeight="6" orient="auto-start-reverse">
      <path class="cmn-arrow" d="M0 0 L10 5 L0 10 z"/>
    </marker>
  </defs>

  <!-- Hops in reading order: 1 the id crossing, 2 the constraint that is not there. -->
  <g id="dsch-hops">
    <path id="dsch-hop1" class="cmn-link cmn-link--flow cmn-dash"
          d="M234 100 H526" marker-end="url(#dsch-arrow)"/>
    <path id="dsch-hop2" class="cmn-link cmn-link--quiet" d="M234 164 H470"/>
  </g>

  <g class="cmn-node cmn-node--soft" id="dsch-usage-schema" aria-labelledby="dsch-usage-schema-label">
    <rect x="30" y="40" width="230" height="150" rx="10"/>
    <text id="dsch-usage-schema-label" x="145" y="60">usage</text>
  </g>

  <g class="cmn-node cmn-node--soft" id="dsch-org-schema" aria-labelledby="dsch-org-schema-label">
    <rect x="500" y="40" width="230" height="150" rx="10"/>
    <text id="dsch-org-schema-label" x="615" y="60">organizations</text>
  </g>

  <g class="cmn-node cmn-node--flow" id="dsch-usage-event" aria-labelledby="dsch-usage-event-label">
    <rect x="56" y="84" width="178" height="64" rx="10"/>
    <text id="dsch-usage-event-label" x="145" y="104">usage_event</text>
    <text class="cmn-sub" x="145" y="122">one row per request</text>
    <text class="cmn-sub" x="145" y="140">PK (event_id, started_at)</text>
  </g>

  <g class="cmn-node cmn-node--flow" id="dsch-organization" aria-labelledby="dsch-organization-label">
    <rect x="526" y="84" width="178" height="64" rx="10"/>
    <text id="dsch-organization-label" x="615" y="104">organization</text>
    <text class="cmn-sub" x="615" y="122">status, tier</text>
    <text class="cmn-sub" x="615" y="140">membership beside it</text>
  </g>

  <g class="cmn-node cmn-node--soft" id="dsch-rest" aria-labelledby="dsch-rest-label">
    <rect x="200" y="214" width="360" height="48" rx="10"/>
    <text id="dsch-rest-label" x="380" y="232">the other six schemas</text>
    <text class="cmn-sub" x="380" y="250">accounts · auth · billing · batch · models · deployments</text>
  </g>

  <circle class="cmn-packet cmn-travel" r="5"
          style="offset-path: path('M234 100 H526'); --cmn-travel: 1.6s; --cmn-delay: 0s;"></circle>
  <circle class="cmn-packet cmn-travel" r="4"
          style="offset-path: path('M234 164 H470'); --cmn-travel: 1.4s; --cmn-delay: 0.9s;"></circle>

  <rect class="cmn-label-plate" x="334" y="78" width="92" height="16" rx="4"/>
  <text class="cmn-label" x="380" y="90">organization_id</text>
  <rect class="cmn-label-plate" x="330" y="174" width="100" height="16" rx="4"/>
  <text class="cmn-label" x="380" y="186">no foreign key</text>
</svg>
</div>
<figcaption>The solid path is how a reference actually works here: <code>usage_event.organization_id</code> is a plain
<code>VARCHAR(36)</code> that crosses both schema boundaries and lands on <code>organizations.organization</code>, with nothing in
the database checking that the row on the right exists. The dotted path underneath is the constraint that
would have done that checking — it stops well short of the second wall.</figcaption>
</figure>

<div class="cmn-legend">
  <span><i class="is-flow"></i> a value travelling (solid)</span>
  <span><i class="is-async"></i> the constraint that is not there (dotted)</span>
</div>

1. **A finished request produces one row in `usage.usage_event`** carrying the organization it belonged to.
2. **That organization is an id, not a reference**: the column is `VARCHAR(36)` and the migration declares no
   foreign key to `organizations.organization`.
3. **The id crosses the boundary between the `usage` schema and the `organizations` schema** — a boundary that
   exists in PostgreSQL as a namespace, and in the code as a rule nothing enforces mechanically.
4. **It arrives** and resolves to a real organization, because the application wrote a real id.
5. **The dotted path is the foreign key that would have made step 4 the database's problem** — it stops at the
   boundary, because a constraint across schemas would couple two services' migration histories.
6. **The other six schemas** (`accounts`, `auth`, `billing`, `batch`, `models`, `deployments`) have the same shape: their
   own tables, their own migrations, and ids from elsewhere that nothing constrains.

## What it is

Eight schemas in one database, each created and migrated by the service that owns it. The schema name is the
service's subject (`accounts`, `organizations`, `models`, `deployments`, but `auth`, `usage`, `billing`, `batch`). Three services have no schema at all — `inference-service`, `gateway-service` and
`mcp-service` — because none owns a durable fact: inference holds slot leases and rate buckets in Valkey and usage in a stream,
the gateway holds configuration and the access log, and mcp-service holds nothing durable.

## One schema per service

| Schema | Owning service | The tables that matter |
|---|---|---|
| `accounts` | account-service | `account`, `account_token`, `terms_acceptance` |
| `auth` | auth-service | `api_key`, `session`, `personal_token` |
| `organizations` | organization-service | `organization`, `membership` |
| `models` | model-service | `model`, `model_clock` |
| `usage` | usage-service | `usage_event`, `usage_window`, `usage_seal`, `refused_request` |
| `billing` | billing-service | `price`, `ledger_entry`, `balance`, `billing_cursor`, `unpriced_charge` |
| `batch` | batch-service | `file` (metadata; the content is in an S3 bucket), `batch`, `batch_line`, `batch_hold` |
| `deployments` | deployment-service | `deployment`, `machine`, `loaded_model`, `deployment_event`, `rental_run`, `machine_speed`, `model_swap` |

`spring.flyway.schemas` in each service's `application.yaml` points at its own schema. In the five services that
use Hibernate (account, auth, deployment, model, organization) `hibernate.default_schema` does too, and
`spring.jpa.hibernate.ddl-auto` is `validate`: Hibernate checks its mapping against the migrated tables and
never writes DDL, so a mismatch fails the service at startup rather than at the first request. The three
services with plain JDBC work — usage, billing and batch — set `currentSchema` in the JDBC URL instead, so
unqualified table names work. All eight services cap every statement at 5 s with
`options=-c statement_timeout=5000` in the JDBC URL.

## Migrations are date-versioned

Files live in `src/main/resources/db/migration/` of the owning service and are named
`V<year>.<month>.<day>.<n>__<description>.sql` — `V2026.10.02.001__create_table.sql` in account-service,
`V2026.10.05.001__api_key_expiry.sql` in auth-service, `V2026.10.03.002__batch_prices.sql` in billing-service.
Eight services have a schema today. The date prefix orders migrations by the day they were written,
which survives two branches merging in either order; Flyway's own counter would not. Each service keeps its own
`flyway_schema_history` inside its own schema, so one service's migrations never see another's.

A migration is also where a one-off has to be honest about itself. `V2026.10.03.002__batch_prices.sql` inserts
batch prices starting in the past, which the future-only price trigger refuses, so it disables the trigger,
inserts and re-enables it — inside the single transaction Flyway runs the file in, so nothing else sees it off.

## usage_event is partitioned by day, and keyed for idempotence

```sql
PRIMARY KEY (event_id, started_at)
) PARTITION BY RANGE (started_at);
```

The primary key includes the partition key, and the partition key is `started_at` — fixed when the event is
created, not when it arrives. That pairing is the whole mechanism: an event resent after a retry lands in the
same daily partition and hits the same primary key, so `INSERT … ON CONFLICT DO NOTHING` makes it a no-op.
Partitioning by `received_at` would have put a resend in a different partition on a different day, where the
unique index cannot see the first copy, and the same request would be billed twice.

`PartitionJob` creates the daily partitions — yesterday to a week ahead — at startup and daily under a
PostgreSQL advisory lock, and drops anything older than **90 days**. `usage_event_default` is a `DEFAULT`
partition so an event outside every daily partition lands somewhere instead of failing the whole batch; the
job's own comment names the ceiling, which is that a badly wrong clock filling that partition makes the next
`CREATE TABLE … PARTITION OF` for that day fail. The totals the money is built from do not depend on those
partitions surviving: `usage_window` keeps the sealed 5-minute sums, so dropping a day's raw events after 90
days loses the ability to re-derive a window, not the window.

Two columns of `usage_event` describe a request without being part of its bill: `reasoning_tokens` (the part of
`output_tokens` the engine reported as reasoning) and `first_output_ms` (milliseconds from the start of a stream to
its first content, tool call or reasoning). Both are nullable `BIGINT`, with no default, no `CHECK` and no backfill:
`NULL` means "not reported", which is not 0, and rows stored before `V2026.11.12.001__reasoning_and_first_output.sql`
stay `NULL`. There is no `CHECK` because a refused event is dropped by the relay and its tokens are never billed, so the
service stores a figure that does not fit as `NULL` instead of leaving it to a constraint. `usage_window` is not
changed. The one `ALTER TABLE` on the partitioned parent adds both columns to every partition, the default one
included, and the partitions `PartitionJob` makes later get them from the parent; it takes an `ACCESS EXCLUSIVE` lock
on the parent and on each partition (about a hundred: the days from 90 back to a week ahead, and the default one), so it
queues behind any reader of the table. The 5 s `statement_timeout` of the JDBC URL would cancel that wait and stop the
service from starting, so this migration lifts it with `SET LOCAL statement_timeout = 0`, as a migration that needs
longer must.

A request record is the same row. `V2026.11.15.001__request_record.sql` adds thirteen more nullable columns to
`usage_event` the same way (the six moments in whole milliseconds from the gateway's acceptance, `streamed`, the engine's
three lengths, `http_status`, `error_code`, `finish_reason`), with no default, no `CHECK` and no backfill, under the same
`ACCESS EXCLUSIVE` lock and the same `SET LOCAL statement_timeout = 0`, and two indexes made on the parent:
`usage_event_model_started (model, started_at DESC)`, which serves a deployment's requests newest first, and
`usage_event_request (request_id)`. `CREATE INDEX` on a partitioned table blocks the inserts while it runs, short on a table
this small; the migration's own `ponytail:` comment names the upgrade (each partition's index built `CONCURRENTLY`).

`V2026.12.09.001__index_organization_started.sql` adds `usage_event_organization_started (organization_id, started_at DESC)`, made on
the parent the same way, for the read of every deployment of an organization: that read matches the model ids by prefix, which
`usage_event_model_started` cannot serve reliably under a non-C collation. No data changes.

A refusal is not in that table. `V2026.11.17.001__refused_request.sql` makes `refused_request`, keyed by
`(request_id, started_at)` and partitioned by `started_at` with a default partition, as `usage_event` is, with one index,
`refused_request_model_started (model, started_at DESC)`. It holds the request id, the organization, the API key and the model, `http_status` and `error_code` (both `NOT NULL`),
`passed_on_ms` and `understood_ms` (null when the moment was never reached), `duration_ms`, and `received_at`. It has no
`CHECK` either: the Java side leaves out a record that does not fit. `PartitionJob` makes and drops its partitions on the same
schedule, in a transaction of its own. It is a new table, so its migration lifts no timeout.

## deployments: seven tables, nothing deleted

`V2026.11.15.001__create_tables.sql` of deployment-service makes `deployment` (`UNIQUE (organization_id, name)`; the name
must match `^[a-z0-9][a-z0-9._-]{0,63}$` and the state is one of a closed set of words, a named `CHECK`),
`machine` (the computers the operator declared, `UNIQUE (deployment_id, position)`) and `loaded_model` (one line for each
connect, each launch and each change of model that ended `done` or `rolled_back`, `stopped_at` null while it serves). A deployment row is never deleted or renamed: an ended deployment keeps its
row, and because the key does not look at the state, its name stays taken. A second migration adds a partial unique index,
`loaded_model_one_open_per_deployment`, so that at most one line of a deployment is open whatever the code above does. A third
migration adds the nullable `declared_model` column to `deployment`: the Hugging Face repository the operator said the deployment will
run, for one that no engine has connected to yet (no default, and no existing row changes). The
columns that are the operator's own references (`registry_id`, `provider_machine_id`) are kept and never answered.

A deployment that a customer launched goes through more states than the operator's calls do,
and `V2026.12.08.001__rental_pipeline.sql` makes room for it without changing a row that exists. The state `CHECK` (still `deployment_state_known`) now holds twelve words (`downloading` came with `V2026.12.16.001__downloading_state.sql`, `switching_model` with `V2026.12.26.001__model_swap.sql`): `requested`, `renting`, `downloading`, `starting_engine`, `loading_model`, `checking`, `serving`, `switching_model`, `stopping`, `failed`,
`stopped` and `ended`. `wanted` (`live`, `stopped`, `ended` or `failed`) is what the job that drives a launched deployment is taking it
to, and it is null for a deployment of the operator's calls, which that job never touches: the check `deployment_pipeline_state_is_managed`
makes that a rule of the table, since the new states need a `wanted`. Next to it the row keeps `reason` (why it is not live, a fixed word of the
service), `run` (1 for the first launch, one more at every resume, 0 for an operator's deployment), `step` and `attempts` (where the job is inside the
state), `next_run_at` and `lease_until` (when the row is looked at next, and who holds it until when), `spec` (what the customer asked for, as JSON),
`kv_tokens` (the engine's KV cache, read before it serves; 0 when the engine states none, as llama.cpp, and for an image, embedding, rerank or speech to text deployment, where it is not read), and `idempotency_key` and `request_hash` (so that a launch sent twice gives back one row).
Four more named checks and a key hold the rest: `deployment_managed_has_spec` (a launched row always has its spec),
`deployment_wanted_known`, `deployment_wanted_matches_state` (a row that has landed in `stopped`, `failed` or `ended` is in the state it wanted),
`deployment_pipeline_due` (a launched row that has not landed always has a next look, so a step that forgot to set one fails at once and does not freeze the
row) and `UNIQUE (organization_id, idempotency_key)`. A partial index, `deployment_due`, serves the look for the next due row. `machine` gains `held`
(this row holds its machine now) and `price_per_hour_micro_brl` (the offer's hourly price, a `BIGINT` as every sum of money here), and the partial
unique index `machine_one_hold` lets one row hold one machine of a provider at a time.

`V2026.12.08.002__deployment_event.sql` makes `deployment_event`, what happened to a launched deployment in the order it happened: `seq` is
`GENERATED ALWAYS AS IDENTITY`, so no client names it and it rises over the table, and a customer who read up to a `seq` asks for the ones after it
(`deployment_event_by_deployment` on `(deployment_id, seq)`). A row holds the deployment, the time, the run and the state at that moment, a `code` and a
`detail` of 500 characters at most. The service writes `detail` through one class that keeps only a reason word, an id, a flag name or, for
`extended`, the new time limit in compact UTC (`20261220T150000Z`), and stores anything else as `invalid`; the one free text is the engine's own exception, for a pydantic error its line and the two after it, or else the last lines, of the log of an engine that failed before it served, with control characters and
keys removed. The table and every new column carry a `COMMENT` that says what it is for, and the tables say that they hold no personal data.

`V2026.12.09.001__machine_hours.sql` adds four columns to `loaded_model`, the machine time of a run. `price_per_hour_micro_brl` is the run's price, copied from the machine when the line opens. `slice_ms` is the length of one debit, from 10,000 to 3,600,000, copied from the setting at the same moment so that a changed setting never moves a slice already posted. `billed_until` is how far the ledger has been debited (`connected_at` at the start). `billed_micro_brl` is the sum debited so far, `NOT NULL DEFAULT 0` so that a sum over lines needs no `COALESCE`. Three of them carry a named check of their own (`loaded_model_price_not_negative`, `loaded_model_slice_in_range`, `loaded_model_billed_not_negative`; `billed_until` has none of its own), and two checks span columns: `loaded_model_meter_is_whole` (price, slice and `billed_until` are all null or all set; null means the line is not metered, which is the case for the operator's own lines and for lines older than the migration) and `loaded_model_billed_inside_the_line` (`billed_until` lies from `connected_at` to `stopped_at`, so that a close below a debit that was posted is refused by the table as well). That is five checks in all. There is no index: the table holds one row for each run, and one more for each [change of model](../services/deployment.md#the-change-of-model) that ended `done` or `rolled_back`. [Money](money.md) says what the meter does with these columns.

`V2026.12.17.001__rental.sql` makes `rental_run`, one row for each run of a deployment that rents a machine (primary key
`(deployment_id, run)`), written before the provider is called and open until the pod is proven gone (`removed_at`, which a check
refuses with no `deleted_at`). The same file adds `price_per_hour_micro_usd` to `machine`, and `activity_mark` and `activity_at` to
`deployment`. [Rented machines](../operations/rented-machines.md) says what the money total does with the rows.

`V2026.12.24.001__machine_speed.sql` makes `machine_speed`, how fast each machine rented from Lium last downloaded the model of a launch or a resume (the download of a [change of model](../services/deployment.md#the-change-of-model) records nothing): one row for each machine (`offer_id` is the key),
with no organization in it, and a newer measurement takes its place. The figure ([how it is taken](../services/catalog.md#machines)) is of a download of which 12 GiB or more arrived, however it ended, or, for a machine given back as too slow, of what had arrived until then. A row older than 30 days is not shown. The same file adds `measured_bytes_per_second` to
`deployment`, set only on a run given back as too slow.

`V2026.12.24.002__first_miss_at.sql` adds the nullable `first_miss_at` to `loaded_model`: when the watch first missed the engine's health since its last good read. The meter bills nothing past it, a good read clears it, and a line that ends while it is set ends there ([Money](money.md)).

`V2026.12.31.001__loaded_model_file.sql` adds the nullable `file` to `loaded_model`: the one file of the repository that the line's engine ran, where it ran one (a GGUF), so that two lines of one repository and revision are told apart. Lines written before it stay null. The same file rewrites the comment of `model_swap.progress_at`, which also holds the last answer of batch-service while a change waits for the open batches.

`V2026.12.27.001__answer_speed.sql` adds the nullable `answer_speed` to `deployment`, how fast its engine answered when the platform [last measured it](../services/deployment.md#a-launch), as JSON: `tokensPerSecond`, `firstTokenMs` and `measuredAt`; the `run`, `repository`, `revision` and `file` they are of; and the engine, image, card, context, slots and KV type it ran with. No address and no id of a machine or a provider. An answer shows the figures only while run and model are still the row's.

`V2026.12.30.001__rental_provider.sql` adds `provider` to `rental_run`, the provider the run's machine is rented from: `lium` for every row written before it.

## accounts: what outlives an account

`terms_acceptance` (`V2026.10.14.001`) is the evidence that a holder accepted the terms or the privacy notice: the
account id, the document (`terms` or `privacy`), its version, when and through which channel, unique on the first
three (channel `pilot_contract` for a provisioned account, `self_signup` for one that registered itself, written when its email is verified). It is append-only, enforced by two triggers rather than by convention (the same pattern as billing's
ledger), and it has no foreign key to `account` on purpose: erasing an account must not reach it. One column and two indexes of `V2026.10.15.001__retention.sql` serve the retention sweep: `account.created_at`, a partial index
for accounts never verified (`account_never_verified`), and one on the expiry of a link. The sweep erases an account whose email was never
verified after seven days, and expired links, and it never touches `terms_acceptance`. `V2026.12.09.001` adds `account.terms_version`, `privacy_version` and `terms_accepted_at`: the versions a sign-up named and when, all three set or all three `NULL` (a check). They are the pending record of an unverified account, copied to `terms_acceptance` at verification and erased with the account by the sweep; they are `NULL` for an older or a provisioned account. `V2026.12.09.002` gives `account_token` a third purpose, `change_email`, and one column, `new_email`: the address a link would move the login to. It is personal data of a person who asked, kept only as long as the link (24 hours, its use, a password reset, or the daily sweep of expired links) and erased with the account by the cascade; a check says it is set exactly for that purpose.

## billing: a charge with no price

`unpriced_charge` (`V2026.10.08.001`) holds the tokens of a window the debit job could not price, because no price row covers
the window's start for its model and mode: tokens only, no money, set aside so the billing cursor can move on, and billed once a price
exists (`billed_at` marks the settled ones; the partial index `unpriced_charge_open` covers the open ones). [Money](money.md) says what the job does with it.

## batch_line uses the row lock itself as the lease

```sql
WHERE l.status = 'pending' AND b.status = 'in_progress' AND b.expires_at > now() AND b.model <> ALL (?)
    AND NOT EXISTS (SELECT 1 FROM batch_hold h
        WHERE h.model = b.model AND h.until > now() AND b.created_at > h.created_after)
ORDER BY b.created_at, l.batch_id, l.line
LIMIT 1 FOR UPDATE OF l SKIP LOCKED
```

`BatchWorker` runs that claim inside a transaction that **stays open for the whole call to the model**. The
row lock is the lease. There is no `claimed_at`, no `worker_id`, no heartbeat and no reaper, because none of
them are needed: a `SIGKILL` mid-call closes the connection, PostgreSQL rolls the transaction back, the row is
`pending` again, and the next `SKIP LOCKED` pass finds it. A lock cannot go stale, and a lease with a timeout
can.

The two other conditions concern a [change of model](../services/batch.md#batches-wait-while-a-model-is-changed):
the first leaves out the models this instance was told are being changed, the second the batches under a hold.

Two consequences are visible elsewhere. The partial index `batch_line_pending ON batch_line (batch_id, line)
WHERE status = 'pending'` keeps the claim cheap as a batch drains, and batch-service sets
`hikari.maximum-pool-size: 10` with the comment *"each worker holds one for its whole call: keep above workers
+ 4"* — the pool size is derived from the fact that a worker is holding a connection, not from a throughput
estimate.

## What the missing foreign keys cost

Inside one schema the constraints are real: `account_token.account_id` cascades from `account`,
`membership.organization_id` references `organization`, `batch_line.batch_id` references `batch`, and `machine`,
`loaded_model`, `deployment_event`, `rental_run` and `model_swap` reference `deployment`. Across
schemas there is nothing — and in `auth` not even inside it: `api_key.organization_id`, `session.account_id` and
`personal_token.account_id` are plain strings, because each would point into another service's schema.

What that buys is that a service's migrations are its own, and that services can be split into separate
databases later by changing a URL. What it costs is that the database will happily hold an id that refers to
nothing, and no error is raised at write time. The countermeasure is in the reading code:
`BillingRepository.ledgerBalances()` is a `FULL OUTER JOIN` between `balance` and the sum of `ledger_entry`,
so an organization with ledger entries and no balance row appears as a disagreement instead of disappearing
from the check. A `LEFT JOIN` would have silently reported nothing for exactly the case worth finding.

## Why it is like this

**A schema per service, not a table prefix.** A prefix would have meant one schema and one migration history
for eight services: a migration touching a table another team owns, and a `mvn verify` that fails for a reason
unrelated to the change. The schema boundary is cheap to create and impossible to cross by accident.

**No cross-schema foreign keys.** A foreign key across schemas means the target service cannot rename or move
its table without the source service's migration, and it means a write in one service takes a lock on a row in
another. Both were rejected; the cost — an unchecked id — is mitigated where it matters rather than pretended
away.

**`started_at` as the partition key.** It was chosen for deduplication, not for query patterns, and the two are
in tension: the seal job reads by `received_at` and needs the separate `usage_event_received` index to do it.

## What would change it

- **Hosting.** Eight schemas in one local database become eight databases, or one with eight roles, when the
  platform leaves the laptop. The schema split is what makes that a connection string rather than a rewrite.
- **Raw events worth keeping past 90 days.** The retention is `RETENTION_DAYS = 90` in `PartitionJob`; a longer
  window needs storage, not a bigger number.
- **A second batch worker instance.** The claim query is already correct across instances, but each one opens
  connections for the lines it holds, and the pool sizing would have to be revisited.
- **A migration that cannot be done online.** Migrations run inside their service's own startup, so a long
  `ALTER TABLE` is a long startup. Nothing here is large enough yet for that to bite.

## Where to look

- [usage-service V2026.10.03.001](https://github.com/carmonaai/back/blob/main/api/usage-service/src/main/resources/db/migration/V2026.10.03.001__create_tables.sql)
  — the partitioned table, the default partition and the seal cursor's first value.
- [batch-service V2026.10.03.001](https://github.com/carmonaai/back/blob/main/api/batch-service/src/main/resources/db/migration/V2026.10.03.001__create_tables.sql)
  — `batch_line` and its partial index. The same file's `ponytail:` comment on content in Postgres is out of date:
`V2026.10.08.001__object_storage.sql` moved file content to the bucket.
- [BatchRepository.java](https://github.com/carmonaai/back/blob/main/api/batch-service/src/main/java/ai/carmona/batch/BatchRepository.java)
  — the claim query, and the `FOR UPDATE SKIP LOCKED` used to delete and expire pending lines safely.
- [refused_request migration](https://github.com/carmonaai/back/blob/main/api/usage-service/src/main/resources/db/migration/V2026.11.17.001__refused_request.sql)
  — the refusal records' own table, and why they are not in `usage_event`.
- [PartitionJob.java](https://github.com/carmonaai/back/blob/main/api/usage-service/src/main/java/ai/carmona/usage/PartitionJob.java)
  — the 7-days-ahead window, the advisory lock and the 90-day drop.
