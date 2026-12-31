#!/usr/bin/env bash
# check-copies.sh: what two Carmona modules must spell alike is copied, not shared (a library holds a contract and no behaviour), so this check is what keeps
# the copies equal. It reads source files only: no stack, no Docker, no build. CI runs it in the job `checks` of ci.yaml, which does not wait for the build; run it from anywhere.
#   bash docker/check-copies.sh [root]      root = a checkout, or a scratch copy of api/*/src (check-copies-guards.sh), default the superproject
set -euo pipefail
cd "${1:-$(dirname "$0")/..}"
bad=0
fail() { echo "FAIL: $1"; bad=1; }

# ponytail: two ceilings, no code for them. `spelled` does not see a rename inside a file that keeps another occurrence of the literal (count the occurrences per file if
# that bites), and in the InternalToken copies the CALLEES range and the `import ai.carmona.*` lines may differ in anything (compare their shape if one drifts).

# same <label> <sed script> <file>...: each file, once the sed script has run on it, must equal the first. Fewer than two files means the submodules are not
# checked out. `cat -s` squeezes the blank line that a deleted import group leaves behind.
# A script that leaves nothing of the first file (a range whose start was renamed) would compare empty with empty, so that fails too.
same() {
  local label=$1 script=$2 first f; shift 2
  (( $# >= 2 )) || { fail "$label: found $# file, expected at least two (are the submodules checked out?)"; return 0; }
  first=$1
  [[ -n $(sed "$script" "$first" | tr -d '[:space:]') ]] || fail "$label: nothing is left of $first to compare"
  for f in "$@"; do
    cmp -s <(sed "$script" "$first" | tr -d '\015' | cat -s) <(sed "$script" "$f" | tr -d '\015' | cat -s) || fail "$label: $f differs from $first in more than it is allowed to"
  done
}

# spelled <only|has> <literal> <file>...: `only` = exactly these files of api/*/src/main hold the literal (a new reader fails until it is listed here, a
# renamed literal fails at once); `has` = these files hold it (for a word too common to sweep).
spelled() {
  local mode=$1 lit=$2 want got f; shift 2
  want=$(printf '%s\n' "$@" | sort)
  if [[ $mode == only ]]; then got=$(grep -rlF -- "$lit" api/*/src/main | sort || true)
  else got=$(for f in "$@"; do { grep -qF -- "$lit" "$f" && echo "$f" || true; }; done | sort); fi
  [[ $got == "$want" ]] || fail "$lit is in [$(echo $got)], expected [$(echo $want)]"
}

J=src/main/java/ai/carmona
GW=api/gateway-service/$J/gateway
AUTH=api/auth-service/$J/auth
INF=api/inference-service/$J/inference
BATCH=api/batch-service/$J/batch

# 1. The internal-secret guard. The eight copies differ in the imports of the callees and in the CALLEES set with the comment above it, and in nothing else.
guards=(api/*-service/$J/*/InternalToken.java)
same InternalToken '/^package /d;/^import ai\.carmona\./d;/^    \/\/ The Feign clients of this service/,/);$/d' "${guards[@]}"
for f in "${guards[@]}"; do   # a script that deleted everything would make the copies equal
  grep -q 'MessageDigest.isEqual' "$f" && grep -q 'internalTokenOnInternalCalls' "$f" || fail "InternalToken has lost the compare or the client interceptor: $f"
done
same InternalTokenTest '/^package /d' api/*-service/src/test/java/ai/carmona/*/InternalTokenTest.java
same TestInternalToken '/^package /d;/^ *\/\//d' api/*-service/src/test/java/ai/carmona/*/TestInternalToken.java
# the ninth reader (inference-service reads the file to send the header, and to ask it of the one internal route it has) spells the same header, line and fixed texts
spelled only '"X-Internal-Token"' "${guards[@]}" $INF/InternalSecret.java
spelled has '": *([0-9a-fA-F]{64})"' "${guards[@]}" $INF/InternalSecret.java
spelled has "' is missing or unreadable\"" "${guards[@]}" $INF/InternalSecret.java
spelled has "' must hold one line 'X-Internal-Token: ' and 64 hex characters\"" "${guards[@]}" $INF/InternalSecret.java
spelled only '"x-internal-token"' $GW/IdentityHeadersFilter.java

# 2. The API key: auth-service mints it, the gateway checks it.
same 'ApiKeys.checksum' '/static String checksum/,/^    }$/!d' $AUTH/ApiKeys.java $GW/ApiKeyFormat.java
same 'ApiKeys.sha256' '/static String sha256/,/^    }$/!d' $AUTH/ApiKeys.java $GW/ApiKeyFormat.java
spelled only '"0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"' $AUTH/ApiKeys.java $GW/ApiKeyFormat.java
spelled only '"cmn_[a-z]+_"' $AUTH/ApiKeys.java $GW/ApiKeyFormat.java
# the prefix auth-service mints with must be one the gateway accepts: the same value in production, a member of the list in development
pre() { sed -nE "s/^ *$2: *([a-z_,]+).*/\1/p" "api/$1/src/main/resources/$3.yaml"; }
minted=$(pre auth-service prefix application-prod) accepted=$(pre gateway-service key-prefixes application-prod)
[[ -n $minted && $minted == "$accepted" ]] || fail "carmona.keys.prefix and carmona.gateway.key-prefixes differ in application-prod.yaml"
minted=$(pre auth-service prefix application) accepted=$(pre gateway-service key-prefixes application)
[[ -n $minted && ,$accepted, == *,"$minted",* ]] || fail "carmona.keys.prefix of application.yaml is not in carmona.gateway.key-prefixes"
spelled only '"apikey:"' $AUTH/ApiKeyService.java $GW/ApiKeyAuthenticationManager.java
spelled only '"no_credit:"' api/billing-service/$J/billing/CreditFlags.java $GW/ApiKeyAuthenticationManager.java $INF/Admission.java

# 3. The identity headers: set and stripped by the gateway, read by inference-service and batch-service, sent by the batch worker, read by the controllers. gateway-held-ms (how long the gateway held the request) is set and stripped by the gateway and read by inference-service alone.
spelled only '"id-account"' $GW/IdentityHeadersFilter.java api/{account,auth,billing,deployment,organization,usage}/$J/*/*Controller.java api/mcp-service/$J/mcp/McpController.java
spelled only '"id-organization"' $GW/IdentityHeadersFilter.java $INF/Caller.java $BATCH/Caller.java $BATCH/BatchWorker.java
spelled only '"id-api-key"' $GW/IdentityHeadersFilter.java $INF/Caller.java $BATCH/Caller.java $BATCH/BatchWorker.java
spelled only '"batch-line"' $GW/IdentityHeadersFilter.java $INF/Caller.java $BATCH/BatchWorker.java
spelled has '"tier"' $GW/IdentityHeadersFilter.java $INF/Caller.java $BATCH/Caller.java $BATCH/BatchWorker.java
spelled only '"gateway-held-ms"' $GW/IdentityHeadersFilter.java $INF/ChatHandler.java

# 4. The model id: the shape, and the org- namespace of the models an organization registers for itself.
shape='[a-z0-9][a-z0-9._-]{0,62}/[a-z0-9][a-z0-9._-]{0,63}'
spelled only "$shape" api/model-service/$J/model/ModelId.java api/model-service/src/main/resources/db/migration/V2026.11.12.001__create_tables.sql $INF/ModelRoster.java
spelled only '[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}' api/model-service/$J/model/ModelId.java $INF/ModelRoster.java
spelled only '"org-"' api/billing/$J/billing/Price.java api/deployment-service/$J/deployment/Deployment.java api/model-service/$J/model/ModelId.java $INF/InferenceProperties.java api/mcp-service/$J/mcp/SpendTools.java api/usage-service/$J/usage/UsageService.java
spelled has "'org-'" api/model-service/src/main/resources/db/migration/V2026.11.12.001__create_tables.sql

# 5. The refusal codes: inference-service leaves a refusal record for these codes and usage-service stores a record only when its code is one of its own list, so a
# word in one list and not in the other is a record lost in silence. The two lists must hold the same words.
codes() { tr -d '
' < "$1" | grep -oE "Set<String> $2 = Set.of([^)]*)" | grep -oE '"[a-z_]+"' | sort || true; }
sent=$(codes $INF/RefusalRecords.java CODES)
kept=$(codes api/usage-service/$J/usage/RefusalRecord.java ERROR_CODES)
[[ -n $sent && $sent == "$kept" ]] || fail "the refusal codes differ: $INF/RefusalRecords.java (CODES) and api/usage-service/$J/usage/RefusalRecord.java (ERROR_CODES) must hold the same words"
# A usage event's two closed lists: usage-service stores NULL, without a word, for one its own copy lacks. inference-service has no Set for either. Its codes are every
# literal one that ApiError.java hands to `new ApiError(status, type, code` or `invalid(code`, whatever the type and on however many lines, but the two that no engine
# call ends in (model_not_found and request_too_large refuse a request before one); its finish reasons are the switch of Metrics.finishReason with its "other".
body() { tr -d '\015' < "$1" | sed -n "/$2/,/^    }\$/p"; }   # one method, down to its closing brace
sent=$(tr '\015\n' '  ' < $INF/ApiError.java | grep -oE '(new +ApiError\( *[^,]+, *"[a-z_]+", *|invalid\( *)"[a-z_]+"' | grep -oE '"[a-z_]+"$' | grep -vxE '"(model_not_found|request_too_large)"' | sort -u || true)
kept=$(codes api/usage-service/$J/usage/UsageEvent.java ERROR_CODES)
[[ -n $sent && $sent == "$kept" ]] || fail "the usage event's error codes differ: $INF/ApiError.java and api/usage-service/$J/usage/UsageEvent.java (ERROR_CODES) must hold the same words"
sent=$(body $INF/Metrics.java 'static String finishReason(' | grep -oE '"[a-z_]+"' | sort -u || true)
kept=$(codes api/usage-service/$J/usage/UsageEvent.java FINISH_REASONS)
[[ -n $sent && $sent == "$kept" ]] || fail "the usage event's finish reasons differ: $INF/Metrics.java (finishReason) and api/usage-service/$J/usage/UsageEvent.java (FINISH_REASONS) must hold the same words"

# 6. The golden file of the machine agent: the Go tests read the first file, the Java tests the copy in deployment-service, so the two must be equal.
same agent-contract.json '' machine-agent/testdata/agent-contract.json api/deployment-service/src/test/resources/agent-contract.json

# 7. The agent's identity: the golden vector of GET /v1/identity (the Go tests read the first file, the Java tests the copy; the proof in it was made with openssl),
# and the rental image: its workflow runs by hand only (publishing it is a decision, not a side effect of a push), every apt package of its Dockerfile is
# `name=version`, and its build sets no-cgroups = true for the NVIDIA toolkit and checks it.
same agent-identity.json '' machine-agent/testdata/agent-identity.json api/deployment-service/src/test/resources/agent-identity.json
wf=.github/workflows/agent-rental-image.yaml rf=machine-agent/Dockerfile.rental
[[ -f $wf && -f $rf ]] || fail "$wf or $rf is missing"
! grep -qE '^[[:space:]]*(push|pull_request|pull_request_target|schedule|workflow_run|release|create)[[:space:]]*:' "$wf" || fail "$wf has a trigger other than workflow_dispatch"
grep -qE '^[[:space:]]+workflow_dispatch:' "$wf" || fail "$wf has no workflow_dispatch trigger"
! grep -qE '^[[:space:]]+[a-z0-9][a-z0-9.+-]*[[:space:]]*\\?$' "$rf" || fail "$rf has an apt package without =version"
grep -qE '^[[:space:]]+[a-z0-9][a-z0-9.+-]*=[^[:space:]]+' "$rf" || fail "$rf has no pinned apt package"
grep -qE '^ && nvidia-ctk config --set nvidia-container-cli\.no-cgroups --in-place ' "$rf" && grep -qE "^ && grep -qx 'no-cgroups = true' " "$rf" || fail "$rf does not set and check no-cgroups = true"

# 8. The certificate pin (MS-43): what a client of a rented machine trusts. deployment-service (the probe, the agent calls) and inference-service (its engine client)
# each hold a copy of the pin book and of the trust manager, with the test certificates and the tests of both, and the two must stay equal: a rule in one and not in
# the other is a replica that is trusted by one service and refused by the other, or worse, trusted by neither check. The proof of the identity call is made in one
# place only (AgentIdentity; the agent that signs it is Go and has its own golden vector, section 7).
P=src/main/java/ai/carmona
TP=src/test/java/ai/carmona
for c in PinBook PinTrust; do same "$c" '/^package /d;/^import ai\.carmona\./d' api/deployment-service/$P/deployment/$c.java api/inference-service/$P/inference/$c.java; done
for c in TestCerts PinBookTest PinTrustTest; do same "$c" '/^package /d;/^import ai\.carmona\./d' api/deployment-service/$TP/deployment/$c.java api/inference-service/$TP/inference/$c.java; done
spelled only '"carmona-agent-identity-v1\n"' api/deployment-service/$P/deployment/AgentIdentity.java

# 10. The personal token's headers: set and stripped by the gateway, read by mcp-service alone.
spelled only '"id-personal-token"' $GW/IdentityHeadersFilter.java api/mcp-service/$J/mcp/McpController.java
spelled only '"mcp-scope"' $GW/IdentityHeadersFilter.java api/mcp-service/$J/mcp/McpController.java

# 11. An action of another repository is named by its full commit: whoever takes over that repository can move a tag or a branch, and these workflows hold a token
# that reads the private modules. A ./ path is an action of this checkout.
loose=$(grep -rnE '^[^#]*\buses:' .github | grep -vE 'uses: +(\./|[^ @]+@[0-9a-f]{40}([[:space:]]|$))' || true)
[[ -z $loose ]] || fail "a uses: without a full commit:"$'\n'"$loose"

# 12. One image, pinned twice: the image with the add-on is built FROM the platform's vLLM image, so both lines are moved together.
from=$(sed -nE 's/^FROM +([^[:space:]]+).*/\1/p' engine-images/vllm/Dockerfile)
pin=$(sed -nE 's/^      image: +([^[:space:]]+).*/\1/p' api/deployment-service/src/main/resources/application.yaml)
[[ -n $from && $from == "$pin" ]] || fail "two lines differ: FROM in engine-images/vllm/Dockerfile is '$from' and carmona.deployment.engine.image in api/deployment-service/src/main/resources/application.yaml is '$pin'"

(( bad == 0 )) || exit 1
echo "  SUCCESS: the copies of the internal-secret guard agree, and the key, header, Valkey and model id spellings are where they should be, and the machine agent's golden files equal their Java copies, and the rental image runs by hand only with every package pinned and no-cgroups set, and the certificate pin's book and trust manager are the same in the two services that use them, and the personal token's headers are the gateway's and mcp-service's, and every action of another repository is named by its full commit, and the image with the add-on is built on the vLLM image that deployment-service launches"
