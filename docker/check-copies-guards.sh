#!/usr/bin/env bash
# check-copies-guards.sh shows that each guard of check-copies.sh fails when what it guards breaks, and that the one thing allowed to differ may. It copies
# api/*/src into a scratch folder, breaks one thing at a time there and runs the check on the copy: no stack, no Docker, nothing in the checkout is touched.
set -euo pipefail
here="$(cd "$(dirname "$0")" && pwd)"
work="$(mktemp -d)"
bak="$(mktemp -d)"
trap 'rm -rf "$work" "$bak"' EXIT
(cd "$here/.." && find api -path '*/src/*' -type f ! -path '*/target/*' \( -name '*.java' -o -name '*.sql' -o -name '*.yaml' \) -print0 | xargs -0 cp --parents -t "$work")
# the golden files of the machine agent and their Java copies (check-copies.sh, sections 6 and 7): one file outside api/ and one JSON inside a module each, the rental image's two files, and the Dockerfile of section 12
(cd "$here/.." && cp --parents machine-agent/testdata/agent-contract.json api/deployment-service/src/test/resources/agent-contract.json machine-agent/testdata/agent-identity.json api/deployment-service/src/test/resources/agent-identity.json machine-agent/Dockerfile.rental .github/workflows/agent-rental-image.yaml engine-images/vllm/Dockerfile "$work")
find "$work" -type f -exec sed -i 's/\r$//' {} +   # a Windows checkout may hold CRLF; sed -i here would then change every line and fool "changed nothing"
J=src/main/java/ai/carmona
T=src/test/java/ai/carmona
fail() { echo "FAIL: $1"; exit 1; }
run() { bash "$here/check-copies.sh" "$work" 2>&1 || echo "exit $?"; }   # a failing check ends its output with "exit 1": CI reads the status

[[ $(run) == *SUCCESS* ]] || fail "the check does not pass on the unbroken copy: $(run)"

# breaks <expected text of the FAIL line> <sed script> <file under the copy>...: the script must change each file, the check must fail with that text, and the
# files are put back. A backup beside the file would be one more reader of every literal, so the backups live in $bak.
breaks() {
  local expect=$1 script=$2 f out; shift 2
  for f in "$@"; do
    cp "$work/$f" "$bak/${f//\//_}"
    sed -i "$script" "$work/$f"
    cmp -s "$work/$f" "$bak/${f//\//_}" && fail "the sed script changed nothing in $f: $script"
  done
  out=$(run)
  [[ $out == *"FAIL: $expect"* && $out == *"exit 1"* ]] || fail "nothing failed with '$expect' after: $script in $*"
  for f in "$@"; do cp "$bak/${f//\//_}" "$work/$f"; done
}

# 1. The internal-secret guard: the copies, their tests, and the ninth reader.
breaks 'InternalToken: ' 's/presented.size() == 1/presented.size() >= 1/' "api/model-service/$J/model/InternalToken.java"
breaks 'InternalToken: ' 's/^\/\/ BE-24 (SEC-04)/\/\/ BE-24/' "api/account-service/$J/account/InternalToken.java"
breaks 'InternalToken: ' 's/shared library would need/shared library needs/' "api/billing-service/$J/billing/InternalToken.java"
breaks 'InternalToken has lost' 's/MessageDigest.isEqual/Arrays.equals/' "api/auth-service/$J/auth/InternalToken.java"
breaks 'InternalToken has lost' 's/internalTokenOnInternalCalls/interceptor/' "api/auth-service/$J/auth/InternalToken.java"
breaks 'InternalTokenTest: ' 's/@Test/@org.junit.jupiter.api.Test/' "api/auth-service/$T/auth/InternalTokenTest.java"
breaks 'TestInternalToken: ' 's/new byte\[32\]/new byte[31]/' "api/organization-service/$T/organization/TestInternalToken.java"
breaks '"X-Internal-Token" is in' 's/^package .*/&\nclass Reader { static final String H = "X-Internal-Token"; }/' "api/usage-service/$J/usage/UsageResource.java"
breaks '": *([0-9a-fA-F]{64})" is in' 's/\[0-9a-fA-F\]{64}/[0-9a-fA-F]{65}/' "api/inference-service/$J/inference/InternalSecret.java"
breaks "' is missing or unreadable\" is in" "s/' is missing or unreadable/' cannot be read/" "api/inference-service/$J/inference/InternalSecret.java"
breaks "' must hold one line 'X-Internal-Token: ' and 64 hex characters\" is in" 's/and 64 hex characters/and 65 hex characters/' "api/account-service/$J/account/InternalToken.java"
breaks '"x-internal-token" is in' 's/"x-internal-token"/"x-internal-tokens"/' "api/gateway-service/$J/gateway/IdentityHeadersFilter.java"

# 2. The API key: auth-service mints it, the gateway checks it.
breaks '"apikey:" is in' 's/"apikey:"/"apikeys:"/' "api/gateway-service/$J/gateway/ApiKeyAuthenticationManager.java"
breaks '"no_credit:" is in' 's/^package .*/&\nclass Reader { static final String P = "no_credit:"; }/' "api/usage-service/$J/usage/UsageResource.java"
breaks 'ApiKeys.checksum' 's/value % 62/value % 61/' "api/gateway-service/$J/gateway/ApiKeyFormat.java"
breaks 'ApiKeys.sha256' 's/"SHA-256"/"SHA-512"/' "api/gateway-service/$J/gateway/ApiKeyFormat.java"
breaks 'ApiKeys.checksum: nothing is left' 's/static String checksum/static String crc/' "api/auth-service/$J/auth/ApiKeys.java" "api/gateway-service/$J/gateway/ApiKeyFormat.java"
breaks 'ApiKeys.sha256: nothing is left' 's/static String sha256/static String digest/' "api/auth-service/$J/auth/ApiKeys.java" "api/gateway-service/$J/gateway/ApiKeyFormat.java"
breaks '"0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz" is in' 's/ABCDEFGHIJ/ABCDEFGHIK/' "api/gateway-service/$J/gateway/ApiKeyFormat.java"
breaks '"cmn_[a-z]+_" is in' 's/cmn_\[a-z\]+_/cmn_[a-z0-9]+_/' "api/auth-service/$J/auth/ApiKeys.java"
breaks 'carmona.keys.prefix and carmona.gateway.key-prefixes differ' 's/key-prefixes: cmn_live_/key-prefixes: cmn_live_,cmn_test_/' "api/gateway-service/src/main/resources/application-prod.yaml"
breaks 'carmona.keys.prefix and carmona.gateway.key-prefixes differ' 's/key-prefixes:/key-prefix-x:/;s/^\( *\)prefix:/\1prefix-x:/' "api/gateway-service/src/main/resources/application-prod.yaml" "api/auth-service/src/main/resources/application-prod.yaml"
breaks 'carmona.keys.prefix of application.yaml is not' 's/prefix: cmn_test_/prefix: cmn_dev_/' "api/auth-service/src/main/resources/application.yaml"
breaks 'carmona.keys.prefix of application.yaml is not' 's/key-prefixes:/key-prefix-x:/;s/^\( *\)prefix:/\1prefix-x:/' "api/gateway-service/src/main/resources/application.yaml" "api/auth-service/src/main/resources/application.yaml"

# 3. The identity headers.
breaks '"id-account" is in' 's/"id-account"/"id-accounts"/g' "api/usage/$J/usage/UsageController.java"
breaks '"id-organization" is in' 's/"id-organization"/"id-organisation"/g' "api/batch-service/$J/batch/Caller.java"
breaks '"id-api-key" is in' 's/"id-api-key"/"id-api-keys"/g' "api/gateway-service/$J/gateway/IdentityHeadersFilter.java"
breaks '"batch-line" is in' 's/"batch-line"/"batch-lines"/g' "api/inference-service/$J/inference/Caller.java"
breaks '"tier" is in' 's/"tier"/"tiers"/g' "api/batch-service/$J/batch/Caller.java"
breaks '"gateway-held-ms" is in' 's/^package .*/&\nclass Reader { static final String H = "gateway-held-ms"; }/' "api/usage-service/$J/usage/UsageResource.java"

# 4. The model id.
breaks '[a-z0-9][a-z0-9._-]{0,62}/' 's/{0,63}/{0,64}/' "api/inference-service/$J/inference/ModelRoster.java"
breaks '[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12} is in' 's/-\[0-9a-f\]{12}/-[0-9a-f]{13}/' "api/inference-service/$J/inference/ModelRoster.java"
breaks '"org-" is in' 's/"org-"/"org_"/' "api/billing/$J/billing/Price.java"
breaks '"org-" is in' 's/"org-"/"org_"/' "api/mcp-service/$J/mcp/SpendTools.java"
breaks "'org-' is in" "s/'org-'/'org_'/g" "api/model-service/src/main/resources/db/migration/V2026.11.12.001__create_tables.sql"

# 5. The refusal codes: a word that leaves one list, and a word that changes in the other.
breaks 'the refusal codes differ' 's/"model_busy", //' "api/usage-service/$J/usage/RefusalRecord.java"
breaks 'the refusal codes differ' 's/"nesting_too_deep"/"nesting_too_deeper"/' "api/inference-service/$J/inference/RefusalRecords.java"

# 5b. A usage event's error codes and finish reasons: a word that leaves usage-service's list, and one that changes in inference-service.
breaks "the usage event's error codes differ" 's/"engine_timeout", //' "api/usage-service/$J/usage/UsageEvent.java"
breaks "the usage event's error codes differ" 's/"engine_timeout"/"engine_timed_out"/' "api/inference-service/$J/inference/ApiError.java"
breaks "the usage event's error codes differ" 's/invalid("context_length_exceeded"/invalid("context_too_long"/' "api/inference-service/$J/inference/ApiError.java"
# a new code in a type that does not end in _error, and one whose type and code stand on two lines
breaks "the usage event's error codes differ" 's/static ApiError engineError() {/static ApiError spent() { return new ApiError(HttpStatus.PAYMENT_REQUIRED, "insufficient_quota", "quota_spent", "x"); }\n    &/' "api/inference-service/$J/inference/ApiError.java"
breaks "the usage event's error codes differ" 's/static ApiError engineError() {/static ApiError split() { return new ApiError(HttpStatus.BAD_GATEWAY, "api_error",\n        "split_code", "x"); }\n    &/' "api/inference-service/$J/inference/ApiError.java"
breaks "the usage event's finish reasons differ" 's/"content_filter", "other"/"content_filter"/' "api/usage-service/$J/usage/UsageEvent.java"
breaks "the usage event's finish reasons differ" 's/case "stop", "length"/case "stop", "max_length"/' "api/inference-service/$J/inference/Metrics.java"

# 6. The golden file of the machine agent: the Go tests read the first file, the Java tests the second, and the two must be equal.
breaks 'agent-contract.json: ' 's/golden-file-placeholder/golden-file-placeholdex/' "api/deployment-service/src/test/resources/agent-contract.json"
breaks 'agent-contract.json: ' 's/golden-file-placeholder/golden-file-placeholdex/' "machine-agent/testdata/agent-contract.json"

# 7. The agent's identity vector, and the rental image: a push trigger in the workflow, a package without a version, the toolkit setting or its check gone.
breaks 'agent-identity.json: ' 's/placeholder-agent-key/placeholder-agent-kex/' "api/deployment-service/src/test/resources/agent-identity.json"
breaks 'agent-identity.json: ' 's/placeholder-agent-key/placeholder-agent-kex/' "machine-agent/testdata/agent-identity.json"
breaks '.github/workflows/agent-rental-image.yaml has a trigger other than' 's/^on:/on:\n  push:\n    branches: [main]/' ".github/workflows/agent-rental-image.yaml"
breaks '.github/workflows/agent-rental-image.yaml has no workflow_dispatch' 's/^  workflow_dispatch:/  workflow_call:/' ".github/workflows/agent-rental-image.yaml"
breaks 'machine-agent/Dockerfile.rental has an apt package without' 's/^\(    nvidia-container-toolkit\)=[^ ]* /\1 /' "machine-agent/Dockerfile.rental"
breaks 'machine-agent/Dockerfile.rental has no pinned apt package' 's/^\(    [a-z0-9.-]*\)=[^ ]*/\1/' "machine-agent/Dockerfile.rental"
breaks 'machine-agent/Dockerfile.rental does not set and check no-cgroups' '/nvidia-container-cli\.no-cgroups/d' "machine-agent/Dockerfile.rental"
breaks 'machine-agent/Dockerfile.rental does not set and check no-cgroups' "/grep -qx 'no-cgroups = true'/d" "machine-agent/Dockerfile.rental"
# 8. The certificate pin: a rule changed in one copy of the book, the trust manager, the test certificates or their tests, and the identity message spelled in a second reader.
breaks 'PinBook: ' 's/MISS_NANOS = 30_000_000_000L/MISS_NANOS = 60_000_000_000L/' "api/inference-service/$J/inference/PinBook.java"
breaks 'PinTrust: ' 's/MessageDigest.isEqual/Arrays.equals/' "api/deployment-service/$J/deployment/PinTrust.java"
breaks 'PinTrust: ' 's/"TLSv1.3"/"TLSv1.2"/' "api/inference-service/$J/inference/PinTrust.java"
breaks 'TestCerts: ' 's/HOST = "127.0.0.1"/HOST = "127.0.0.2"/' "api/inference-service/$T/inference/TestCerts.java"
breaks 'PinBookTest: ' 's/@Test/@org.junit.jupiter.api.Test/' "api/deployment-service/$T/deployment/PinBookTest.java"
breaks 'PinTrustTest: ' 's/@Test/@org.junit.jupiter.api.Test/' "api/inference-service/$T/inference/PinTrustTest.java"
breaks '"carmona-agent-identity-v1\n" is in' 's/^package .*/&\nclass Reader { static final String M = "carmona-agent-identity-v1\\n"; }/' "api/inference-service/$J/inference/PinWatcher.java"
breaks '"carmona-agent-identity-v1\n" is in' 's/carmona-agent-identity-v1/carmona-agent-identity-v2/' "api/deployment-service/$J/deployment/AgentIdentity.java"

# 10. The personal token's headers: set and stripped by the gateway, read by mcp-service alone.
breaks '"id-personal-token" is in' 's/"id-personal-token"/"id-personal-tokens"/' "api/mcp-service/$J/mcp/McpController.java"
breaks '"id-personal-token" is in' 's/^package .*/&\nclass Reader { static final String H = "id-personal-token"; }/' "api/usage-service/$J/usage/UsageResource.java"
breaks '"mcp-scope" is in' 's/"mcp-scope"/"mcp-scopes"/g' "api/gateway-service/$J/gateway/IdentityHeadersFilter.java"
breaks '"mcp-scope" is in' 's/"mcp-scope"/"mcp-scopes"/g' "api/mcp-service/$J/mcp/McpController.java"

# 11. An action named by a tag again.
breaks 'a uses: without a full commit' 's/actions\/checkout@[0-9a-f]\{40\}/actions\/checkout@v7/' ".github/workflows/agent-rental-image.yaml"

# 12. The two pins of one image.
breaks 'two lines differ: FROM in engine-images/vllm/Dockerfile' 's/^FROM .*/&0/' "engine-images/vllm/Dockerfile"

# the one thing that may differ: the callees
f="$work/api/account-service/$J/account/InternalToken.java"
cp "$f" "$bak/callees"
sed -i 's/Set.of(AuthController.class, OrganizationController.class)/Set.of(AuthController.class)/' "$f"
cmp -s "$f" "$bak/callees" && fail "the sed script changed nothing in the CALLEES set of account-service's InternalToken"
[[ $(run) == *SUCCESS* ]] || fail "a different CALLEES set made the check fail: $(run)"

# no submodules, no check: a checkout without the modules must not pass for lack of copies to compare
rm -f "$work"/api/*-service/$J/*/InternalToken.java
[[ $(run) == *"are the submodules checked out"* ]] || fail "an empty checkout did not fail the check"

echo "  SUCCESS: every guard of check-copies.sh fails on the break it exists for, and a different CALLEES set passes"
