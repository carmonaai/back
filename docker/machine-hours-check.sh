#!/usr/bin/env bash
# The machine hours, on demand: checks that what the meter says it billed is what the ledger holds, per line. revenue-check.sh compares each balance with the
# sum of its ledger and never sees a line, so a debit the meter never made, a line that cannot move and a hand-made ledger row all keep it green. Two
# properties, over every metered line of deployment-service (loaded_model with a billed_until), against the ledger rows whose key starts
# machine:<organization>:<line id>: (billing writes one for each slice the meter posts):
#   1. the line's billed_micro_brl is the negated sum of those rows (both are 0 for a line at price 0);
#   2. every slice start in those keys is the line's connected_at plus a whole number of its slice_ms, and lies before its billed_until, so two slices of
#      one line never overlap in time.
# One SQL statement through psql in the db container (one database, the schemas billing and deployments). A post whose move of the line has not run yet
# shows as a difference for a moment, so it reads twice, 5 s apart (as long as the read timeout of the meter's call to billing, 5 s; the post and the move are normally a few ms apart), and fails only on a line that differs both times.
# Exits non-zero when one does; stderr gets one line for each, with the line id and nothing else: no organization, no amount, no key.
# Run after: docker compose up -d --build --wait (and after the meter has had a pass: the smoke runs it after its section "machine hours").
# It talks to the compose project carmona (the name in compose.yaml). For a stack started under another project name, set COMPOSE_PROJECT_NAME to it first.
set -euo pipefail
DC=(docker compose -f "$(dirname "$0")/compose.yaml")

# The ledger is read once, not once for each line: the organization and the line id are the 2nd and 3rd parts of the key, the slice start its last part.
read -r -d '' differing <<'SQL' || true
WITH metered AS (
  SELECT l.id, d.organization_id AS org, l.connected_at, l.billed_until, l.slice_ms, l.billed_micro_brl
  FROM deployments.loaded_model l JOIN deployments.deployment d ON d.id = l.deployment_id
  WHERE l.billed_until IS NOT NULL
), posted AS (
  SELECT split_part(e.idempotency_key, ':', 2) AS org, split_part(e.idempotency_key, ':', 3) AS line,
         substring(e.idempotency_key FROM ':([0-9]+)$')::bigint AS start_ms, e.amount
  FROM billing.ledger_entry e
  WHERE starts_with(e.idempotency_key, 'machine:')
), sums AS (
  SELECT org, line, -sum(amount) AS debited FROM posted GROUP BY org, line
)
SELECT m.id FROM metered m LEFT JOIN sums s ON s.org = m.org AND s.line = m.id
WHERE m.billed_micro_brl <> COALESCE(s.debited, 0)
UNION
SELECT m.id FROM metered m JOIN posted p ON p.org = m.org AND p.line = m.id
WHERE p.start_ms IS NULL
   OR p.start_ms < floor(extract(epoch FROM m.connected_at) * 1000)::bigint
   OR (p.start_ms - floor(extract(epoch FROM m.connected_at) * 1000)::bigint) % m.slice_ms <> 0
   OR p.start_ms >= extract(epoch FROM m.billed_until) * 1000
ORDER BY 1
SQL

sql() { MSYS_NO_PATHCONV=1 "${DC[@]}" exec -T db sh -c 'psql -U "$POSTGRES_USER" -d "$POSTGRES_DB" -tA -c "$1"' sh "$1" | tr -d '\r'; }

lines=$(sql "SELECT count(*) FROM deployments.loaded_model WHERE billed_until IS NOT NULL") || { echo "FAIL the database could not be read" >&2; exit 1; }
first=$(sql "$differing") || { echo "FAIL the database could not be read" >&2; exit 1; }
both=""
if [[ -n $first ]]; then
  sleep 5
  second=$(sql "$differing") || { echo "FAIL the database could not be read" >&2; exit 1; }
  both=$(comm -12 <(sort <<<"$first") <(sort <<<"$second"))
fi

if [[ -n $both ]]; then
  while read -r line; do echo "FAIL line $line differs from the ledger (its sum or a slice start)" >&2; done <<<"$both"
  echo "FAIL $(wc -l <<<"$both" | tr -d ' ') of $lines machine-hour line(s) differ from the ledger" >&2
  exit 1
fi
echo "ok   the machine hours agree with the ledger: $lines metered line(s) checked, each equal to its slices"
