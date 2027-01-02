#!/usr/bin/env bash
# check-docs-guards.sh shows that each check of check-docs.sh fails on the break it exists for, and that what is allowed to differ may. It copies the repository
# (without .git) and the modules into a scratch folder, breaks one thing at a time there and runs the check on the copy: no stack, no Docker, nothing in the checkout is touched.
#   API_DIR=<modules folder> bash docker/check-docs-guards.sh      the modules are needed (default: api in the checkout)
set -euo pipefail
here="$(cd "$(dirname "$0")" && pwd)"
root="$here/.."
mods="${API_DIR:-$root/api}"
work="$(mktemp -d)"
bak="$(mktemp -d)"
trap 'rm -rf "$work" "$bak"' EXIT
fail() { echo "FAIL: $1"; exit 1; }
[[ -f $mods/gateway-service/pom.xml ]] || fail "the modules are not checked out in $mods: this script breaks module files too (set API_DIR)"
tar -C "$root" --exclude=./.git --exclude=./api --exclude=./bench --exclude=./site --exclude=./target -cf - . | tar -C "$work" -xf -
mkdir "$work/api"
tar -C "$mods" --exclude=target --exclude=.git -cf - . | tar -C "$work/api" -xf -
find "$work/docs" "$work/docker" "$work/api" "$work/mkdocs.yml" "$work/.gitmodules" -type f \( -name '*.md' -o -name '*.yaml' -o -name '*.yml' -o -name '*.java' -o -name .gitmodules \) -exec sed -i 's/\r$//' {} +   # a Windows checkout may hold CRLF; sed -i would then change every line and fool "changed nothing"
G=api/gateway-service/src/main/resources
run() { API_DIR="$work/api" bash "$here/check-docs.sh" "$work" 2>&1 || echo "exit $?"; }   # a failing check ends its output with "exit 1": CI reads the status

[[ $(run) == *SUCCESS* ]] || fail "the check does not pass on the unbroken copy: $(run)"

# breaks <expected text of the FAIL line> <sed script> <file under the copy>...: the script must change each file, the check must fail with that text, and the
# files are put back. The backups live in $bak, away from the files the check reads.
breaks() {
  local expect=$1 script=$2 f out; shift 2
  for f in "$@"; do
    cp "$work/$f" "$bak/${f//\//_}"
    sed -i "$script" "$work/$f"
    cmp -s "$work/$f" "$bak/${f//\//_}" && fail "the sed script changed nothing in $f: $script"
  done
  out=$(run)
  [[ $out == *"FAIL: "*"$expect"* && $out == *"exit 1"* ]] || fail "nothing failed with '$expect' after: $script in $*"
  for f in "$@"; do cp "$bak/${f//\//_}" "$work/$f"; done
}

# a. The links into this repository.
breaks 'docker/no-such-file.sh' '$a [x](https://github.com/carmonaai/back/blob/main/docker/no-such-file.sh)' docs/index.md
breaks 'docs/no-such-folder' '$a [x](https://github.com/carmonaai/back/tree/main/docs/no-such-folder/)' docs/index.md
breaks 'api/gateway-service/src/main/java/Nope.java' '$a [x](https://github.com/carmonaai/back/blob/main/api/gateway-service/src/main/java/Nope.java#L3-L9)' docs/index.md
# a link to another repository, or to a module that is not checked out, is not this check's business
cp "$work/docs/index.md" "$bak/index.md"
echo '[x](https://github.com/carmonaai/gateway-service/blob/main/no/such/file.java) [y](https://github.com/carmonaai/back/blob/main/api/gateway-service/src/main/java/Nope.java) [z](https://github.com/carmonaai/back/tree/main/)' >> "$work/docs/index.md"
[[ $(run) == *"FAIL: "*"Nope.java"* ]] || fail "a link into a module that is checked out was not checked"
[[ $(run) != *"FAIL: "*"no/such/file.java"* ]] || fail "a link into another repository was checked"
[[ $(run) != *"bad array subscript"* ]] || fail "a link to the root of the repository broke the check"
cp "$bak/index.md" "$work/docs/index.md"

# b. The alert rules and the alerts page.
breaks 'ModelListStale' '/^| \[`ModelListStale`\]/d' docs/operations/alerts.md
breaks 'PayingTierRefusalz' 's/^\( *- alert: \)PayingTierRefusals/\1PayingTierRefusalz/' docker/prometheus/rules.yml
breaks 'NoSuchAlert' 's/^| \[`ServiceDown`\]/| [`NoSuchAlert`](#nosuchalert) | `availability` | x | 1m | info |\n&/' docs/operations/alerts.md

# c. The counts: a number on a page, and a number in the code.
breaks 'defines 21 services' 's/defines twenty-one services/defines twenty services/' docs/architecture/topology.md
breaks 'alerts.md does not say "11 groups"' 's/eleven groups/twelve groups/' docs/operations/alerts.md
breaks '"30 alert rules"' 's/30 alert rules/29 alert rules/' docs/operations/alerts.md
breaks '18 Maven modules' 's/18 Maven modules/17 Maven modules/' docs/operations/ci.md
breaks '11 Spring Boot services' 's/eleven Spring Boot services/ten Spring Boot services/I' docs/index.md
breaks '7 shared libraries' 's/seven shared libraries/eight shared libraries/' docs/index.md
breaks '31 alert rules' 's/^\( *- alert: ServiceDown\)/      - alert: ExtraAlert\n        expr: up == 0\n\1/' docker/prometheus/rules.yml
breaks '19 Maven modules' '$a [submodule "api/extra-service"]\n\tpath = api/extra-service\n\turl = https://github.com/carmonaai/extra-service.git' .gitmodules
breaks '20 git submodules' '$a [submodule "extra"]\n\tpath = extra\n\turl = https://github.com/carmonaai/extra.git' .gitmodules
breaks '22 services' 's/^  tools:/  extra-one:\n    image: x\n&/' docker/compose.yaml
# a count phrase wrapped over a line break inside an indented block says the same
cp "$work/docs/operations/ci.md" "$bak/ci.md"
sed -i 's/ 18 Maven modules/ 18\n   Maven modules/' "$work/docs/operations/ci.md"
cmp -s "$work/docs/operations/ci.md" "$bak/ci.md" && fail "the sed script wrapped nothing in docs/operations/ci.md"
[[ $(run) == *SUCCESS* ]] || fail "a count wrapped over an indented line break failed: $(run)"
cp "$bak/ci.md" "$work/docs/operations/ci.md"

# d. The known values, read from the code and required on the page that states them.
breaks 'prod `cmn_live_`' 's/prod `cmn_live_`/prod `cmn_prod_`/' docs/operations/configuration.md
breaks 'prod `cmn_live2_`' 's/key-prefixes: cmn_live_/key-prefixes: cmn_live2_/' $G/application-prod.yaml
breaks 'cmn_live_,cmn_x_`' 's/key-prefixes: cmn_test_,cmn_live_/key-prefixes: cmn_test_,cmn_live_,cmn_x_/' $G/application.yaml
breaks 'carmona.keys.prefix' 's/`cmn_test_`; prod/`cmn_dev_`; prod/' docs/operations/configuration.md
breaks '`14d`' 's/file-retention: 7d/file-retention: 14d/' api/batch-service/src/main/resources/application.yaml
breaks '`8MB`' 's/max-size: 4MB/max-size: 8MB/' $G/application.yaml
breaks '`32MB`' 's/`32MB`/`64MB`/' docs/operations/configuration.md
breaks 'tiers.standard' 's/requests-per-minute: 300,/requests-per-minute: 400,/' api/inference-service/src/main/resources/application.yaml
breaks 'tiers.enterprise' 's/16 in flight/8 in flight/' docs/operations/configuration-inference.md
breaks 'has no row for the replica key pin' '/^| `pin` |/d' docs/services/inference-configuration.md docs/operations/configuration-inference.md
breaks '"only 23 error codes qualify"' 's/CODES = Set.of(/CODES = Set.of("one_more_code", /' api/inference-service/src/main/java/ai/carmona/inference/RefusalRecords.java
# a value written with a thousands comma or a space before its unit says the same
sed -i 's/3000 requests/3,000 requests/' "$work/docs/operations/configuration-inference.md"
sed -i 's/burst 6000/burst 6,000/; s/`4MB` | Largest/`4 MB` | Largest/' "$work/docs/operations/configuration.md"
[[ $(run) == *SUCCESS* ]] || fail "3,000 or 6,000 or 4 MB failed for its form: $(run)"
sed -i 's/3,000 requests/3000 requests/' "$work/docs/operations/configuration-inference.md"
sed -i 's/burst 6,000/burst 6000/; s/`4 MB` | Largest/`4MB` | Largest/' "$work/docs/operations/configuration.md"
breaks 'requests in flight, and your organization'\''s 65 calls at once' 's/organization-share: 64/organization-share: 65/' $G/application.yaml
breaks 'Retry-After: 6' 's/DEFAULT_RETRY_SECONDS = 5;/DEFAULT_RETRY_SECONDS = 6;/' api/gateway-service/src/main/java/ai/carmona/gateway/OpenAiErrors.java
breaks 'Retry-After: 31' 's/UPSTREAM_RETRY_SECONDS = 30;/UPSTREAM_RETRY_SECONDS = 31;/' api/gateway-service/src/main/java/ai/carmona/gateway/OpenAiErrors.java
breaks 'Retry-After: 2' 's/CAPACITY_RETRY_SECONDS = 1;/CAPACITY_RETRY_SECONDS = 2;/' api/gateway-service/src/main/java/ai/carmona/gateway/OpenAiErrors.java
breaks 'does not say that continuous_usage_stats goes to a vLLM engine only' 's/to a vLLM engine only, `continuous_usage_stats`/to every engine, `continuous_usage_stats`/' docs/inference/index.md
breaks 'no longer sets continuous_usage_stats only inside' 's/if (vllmFields) {/if (true) {/' api/inference-service/src/main/java/ai/carmona/inference/ChatRequest.java
breaks 'rate-limit.key' 's/burst: 6000/burst: 7000/' $G/application.yaml
breaks 'rate-limit.anonymous' 's/per-second: 1$/per-second: 2/' $G/application.yaml
breaks 'rate-limit.token' 's/burst: 30\b/burst: 31/' $G/application.yaml

# e. The nav.
echo '# a page nobody linked' > "$work/docs/orphan.md"
out=$(run); [[ $out == *"FAIL: "*"docs/orphan.md"* && $out == *"exit 1"* ]] || fail "a page outside the nav did not fail: $out"
rm "$work/docs/orphan.md"
echo '# internals are not in the nav on purpose' > "$work/docs/internals/orphan.md"
[[ $(run) == *SUCCESS* ]] || fail "a page of docs/internals failed for not being in the nav: $(run)"
rm "$work/docs/internals/orphan.md"
breaks 'docs/operations/alerts.md' '/operations\/alerts\.md$/d' mkdocs.yml
breaks 'nav:' '$a nav:' mkdocs.yml
breaks '2 nav: keys' 's/^nav:$/nav:\rnav:/' mkdocs.yml   # a lone CR ends a line for yaml too: the old nav of a bad merge

# f. The image of the machine agent: the name in the workflow, the name and the verify flags on the runbook.
breaks 'machine-agent-x@sha256:<digest>' 's#/machine-agent"#/machine-agent-x"#' .github/workflows/agent-image.yaml
breaks 'cannot read the image name' 's/^\( *\)IMAGE=/\1IMG=/' .github/workflows/agent-image.yaml
breaks 'does not pull ghcr.io/carmonaai/machine-agent@sha256:<digest>' 's/machine-agent@sha256:<digest>/machine-agent@sha256:<hash>/g' docs/operations/own-machine.md
breaks 'does not verify with --repo carmonaai/back' 's/--repo carmonaai\/back/--repo carmonaai\/front/' docs/operations/own-machine.md
breaks 'does not verify with --repo carmonaai/back' 's/workflows\/agent-image.yaml/workflows\/other.yaml/' docs/operations/own-machine.md

# no modules, no module checks, and a line that says so: a run that cannot read the code must not look like one that did
rm -rf "$work/api" && mkdir "$work/api"
out=$(run)
[[ $out == *SUCCESS* && $out == *"modules not checked out: the checks that read module code are skipped"* ]] || fail "a checkout without the modules did not say so, or failed: $out"
sed -i '$a [x](https://github.com/carmonaai/back/blob/main/api/gateway-service/src/main/java/Nope.java)' "$work/docs/index.md"
[[ $(run) == *SUCCESS* ]] || fail "a link into a module that is not checked out failed the reduced run: $(run)"

echo "  SUCCESS: every check of check-docs.sh fails on the break it exists for, a link to another repository or into a missing module and a page of docs/internals pass, and a run without the modules says so"
