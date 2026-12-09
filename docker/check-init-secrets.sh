#!/usr/bin/env bash
# init-secrets.sh makes each secret file on its own: a file that exists is left as it is, and one that exists never keeps the other from being made.
# The script once ended at the first line it read if internal_token was there (`exit 0`), so a checkout that already had it never got model_key and
# compose then stopped on a missing secret file. This runs the script in a scratch copy of its folder: no Docker, no stack, and docker/secrets is not
# touched. INIT_SECRETS=<path> checks another copy of the script (the earlier one, to see this fail).
# CI does not run it: run it by hand when init-secrets.sh changes.
set -euo pipefail
here="$(cd "$(dirname "$0")" && pwd)"
work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT
cp "${INIT_SECRETS:-$here/init-secrets.sh}" "$work/init-secrets.sh"
secrets="$work/secrets"
names=(internal_token model_key engine_key_seed agent_key)
fail() { echo "FAIL: $1"; exit 1; }
run() { bash "$work/init-secrets.sh" > /dev/null; }
sum() { cksum < "$secrets/$1"; }

run
for n in "${names[@]}"; do [[ -f $secrets/$n ]] || fail "$n was not created"; done
(( $(wc -l < "$secrets/internal_token") == 1 )) && grep -Eq '^X-Internal-Token: [0-9a-f]{64}$' "$secrets/internal_token" || fail "internal_token is not one line 'X-Internal-Token: <64 hex>'"
for n in model_key engine_key_seed agent_key; do
  (( $(wc -l < "$secrets/$n") == 1 )) && grep -Eq '^[0-9a-f]{64}$' "$secrets/$n" || fail "$n is not one line of 64 hex characters"
done
for a in "${names[@]}"; do for b in "${names[@]}"; do
  [[ $a == "$b" || $(sum "$a") != "$(sum "$b")" ]] || fail "$a and $b are the same value"
done; done

declare -A before
for n in "${names[@]}"; do before[$n]=$(sum "$n"); done
run
for n in "${names[@]}"; do [[ $(sum "$n") == "${before[$n]}" ]] || fail "a second run changed $n"; done

# each file is made on its own while the others exist, and making it changes none of them
for gone in "${names[@]}"; do
  rm "$secrets/$gone"
  run
  [[ -s $secrets/$gone ]] || fail "$gone was not created while the other files exist"
  for n in "${names[@]}"; do
    [[ $n == "$gone" || $(sum "$n") == "${before[$n]}" ]] || fail "creating $gone changed $n"
  done
  before[$gone]=$(sum "$gone")
done

echo "  SUCCESS: init-secrets.sh makes internal_token, model_key, engine_key_seed and agent_key once each, and each on its own"
