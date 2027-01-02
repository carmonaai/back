#!/usr/bin/env bash
# check-docs.sh: the documentation says numbers and names that the code owns, and they drift. Each check here reads a value from the CODE (a yaml file, a Java constant,
# .gitmodules, the compose file, the rules) and looks for it in the DOCS, never the other way round. It reads files only: no stack, no Docker, no build. CI runs it in
# ci.yaml (modules checked out) and in docs.yaml (they are not: the checks that read module code are skipped, and it says so). Run it from anywhere.
#   [API_DIR=<modules folder>] bash docker/check-docs.sh [root]      root = a checkout, or a scratch copy (check-docs-guards.sh), default the superproject
#                                                                    API_DIR = where the modules are, default api under the root
set -euo pipefail
cd "${1:-$(dirname "$0")/..}"
API_DIR=${API_DIR:-api}
bad=0
fail() { echo "FAIL: $1"; bad=1; }
ok() { echo "  ok: $1"; }

# ponytail: two ceilings. A count is looked for as "<n> <noun>" (digits or words) anywhere on the page, so a page that says it twice and gets one wrong passes; and a value is
# looked for on the one row of its table, so a value moved to another row fails and has to be moved here too. Both fail loudly, never silently, and are cheap to move.

# modules: every api/ module of .gitmodules has its pom.xml. Fewer, and every check that reads module code is skipped, once, in one line.
mods=$(sed -nE 's/^[[:space:]]*path = api\/([^[:space:]]+).*/\1/p' .gitmodules | tr -d '\r')
MODS=1
for m in $mods; do [[ -f $API_DIR/$m/pom.xml ]] || MODS=0; done
(( MODS )) || echo "modules not checked out: the checks that read module code are skipped"

# words <n>: 0 to 59 in English, for a page that says "seventeen" and not "17"; from 60 up it gives the digits, so only the digits are looked for
W=(zero one two three four five six seven eight nine ten eleven twelve thirteen fourteen fifteen sixteen seventeen eighteen nineteen)
T=(. . twenty thirty forty fifty)
words() { local n=$1; if (( n >= 60 )); then echo "$n"; elif (( n < 20 )); then echo "${W[n]}"; elif (( n % 10 )); then echo "${T[n/10]}-${W[n%10]}"; else echo "${T[n/10]}"; fi; }

# said <page> <n> <noun> [before]: the page holds "<before><n> <noun>", the number in digits or in words, whatever case, over a line break, an indent or not
said() {
  local page=$1 n=$2 noun=$3 before=${4:-}
  tr -s '[:space:]' ' ' < "$page" | grep -qiE "(^|[^a-z0-9-])$before($n|$(words "$n")) $noun" || fail "$page does not say \"$before$n $noun\" (the code has $n)"
}

# row <page> <regex> <literal>...: the first line of the page that matches the regex (the row of a table) holds every literal
row() {
  local page=$1 re=$2 line lit lab; shift 2
  lab=${re//\\/}; lab=${lab#^}   # the regex without its backslashes and its anchor, to be read
  line=$(tr -d '\r' < "$page" | grep -E -- "$re" | head -1 || true)
  [[ -n $line ]] || { fail "$page has no line that matches $re"; return 0; }
  line=$(sed -E ':a;s/([0-9]),([0-9])/\1\2/;ta;s/([0-9]) (MB|GB|KB)/\1\2/g' <<< "$line")   # 3,000 and 4 MB say what 3000 and 4MB say
  for lit in "$@"; do [[ $line == *"$lit"* ]] || fail "$page: the line of $lab does not hold $lit"; done
}

# yget <yaml> <key>: the first "key: value" of a yaml file, with its comment and quotes taken off
yget() { sed -nE "s/^ *$2: *([^ #]+).*/\1/;T;p;q" "$1" | tr -d '\r"'; }
# jget <java> <constant>: the number a Java constant is set to
jget() { sed -nE "s/.* $2 = ([0-9]+);.*/\1/;T;p;q" "$1" | tr -d '\r'; }
# rl <yaml> <block> <field>: a field of a block of the gateway's rate-limit
rl() { awk -v blk="$2:" -v fld="$3:" '/^ *rate-limit:/{r=1;next} r&&$1==blk{k=1;next} r&&k&&$1==fld{print $2;exit} r&&k&&/^ *[a-z-]+:$/{k=0}' "$1" | tr -d '\r'; }
# need <what> <value>...: a value that could not be read is a break of the check, not a pass
need() { local what=$1 v; shift; for v in "$@"; do [[ -n $v ]] || { fail "cannot read $what: the line it is read from has moved"; return 1; }; done; }

# a. Every link of the pages into this repository (blob/main or tree/main) points at a path of the checkout.
check_links() {
  local repo stop re line f ln url p m rest target skip sm n=0 skipped=0; local -A seen=()
  repo=$(sed -nE 's#^repo_url: *https://github.com/([^ ]+).*#\1#p' mkdocs.yml | tr -d '\r')
  need "repo_url of mkdocs.yml" "$repo" || return 0
  stop="[:space:])\"'\`<>#?"
  re="https://github.com/$repo/(blob|tree)/main/[^]$stop]*"
  while IFS= read -r line; do
    IFS=: read -r f ln url <<< "$line"
    p=${url#*/main/}
    p=$(sed -E 's#[.,;:/]+$##' <<< "$p")
    [[ -n $p ]] || continue   # a link to the root of the repository
    [[ -n ${seen[$p]:-} ]] && continue
    seen[$p]=1
    target=$p
    if [[ $p =~ ^api/([^/]+)(/.*)?$ ]]; then   # a module: read where API_DIR says, and only when it is checked out
      m=${BASH_REMATCH[1]} rest=${BASH_REMATCH[2]}
      [[ -f $API_DIR/$m/pom.xml ]] || { skipped=$((skipped + 1)); continue; }
      target=$API_DIR/$m$rest
    else   # another submodule (bench) that is not checked out: nothing to look at
      skip=0
      for sm in $(sed -nE 's/^[[:space:]]*path = ([^[:space:]]+).*/\1/p' .gitmodules | tr -d '\r' | grep -v '^api/'); do
        if [[ $p == "$sm" || $p == "$sm"/* ]] && [[ -z $(ls -A "$sm" 2>/dev/null) ]]; then skip=1; fi
      done
      if (( skip )); then skipped=$((skipped + 1)); continue; fi
    fi
    n=$((n + 1))
    [[ -e $target ]] || fail "$f:$ln links to $p, which is not in the checkout"
  done < <(grep -rnoE --include='*.md' -- "$re" docs | tr -d '\r')
  ok "links: $n paths of this repository found, $skipped into a module or submodule that is not checked out"
}

# b. The alert rules: every name in the rules file is a row (and a heading) of the alerts page, and every row names a rule.
check_alerts() {
  local page=docs/operations/alerts.md code on a
  code=$(sed -nE 's/^ *- alert: *([A-Za-z0-9_]+).*/\1/p' docker/prometheus/rules.yml | tr -d '\r' | sort)
  on=$(tr -d '\r' < $page | sed -nE 's/^\| \[`([A-Za-z0-9_]+)`\].*/\1/p' | sort)
  need "the alert names of docker/prometheus/rules.yml" "$code" || return 0
  for a in $(comm -23 <(echo "$code") <(echo "$on")); do fail "$a is in docker/prometheus/rules.yml and not in the table of $page"; done
  for a in $(comm -13 <(echo "$code") <(echo "$on")); do fail "$page names $a, which is not in docker/prometheus/rules.yml"; done
  for a in $code; do tr -d '\r' < $page | grep -qx "### $a" || fail "$page has no heading '### $a'"; done
  ok "alerts: $(echo "$code" | wc -l | tr -d ' ') rules and the page agree"
}

# c. The counts, each from one place.
check_counts() {
  local all api svc lib alerts groups records compose
  all=$(grep -cE '^[[:space:]]*path = ' .gitmodules || true)
  api=$(grep -cE '^[[:space:]]*path = api/' .gitmodules || true)
  svc=$(grep -cE '^[[:space:]]*path = api/[a-z-]+-service[[:space:]]*$' .gitmodules || true)
  lib=$((api - svc))
  alerts=$(grep -cE '^ *- alert: ' docker/prometheus/rules.yml || true)
  groups=$(grep -cE '^  - name: ' docker/prometheus/rules.yml || true)
  records=$(grep -cE '^ *- record: ' docker/prometheus/rules.yml || true)
  compose=$(awk '/^services:/{s=1;next} /^[a-z]/{s=0} s&&/^  [a-z0-9_-]+:/{n++} END{print n+0}' docker/compose.yaml)
  need "a count" "$all" "$api" "$svc" "$alerts" "$groups" "$records" "$compose" || return 0
  said docs/architecture/boundaries.md "$api" "modules under"
  said docs/operations/ci.md "$api" "Maven modules"
  said docs/operations/ci.md "$all" "git submodules" "holds "
  said docs/operations/index.md "$api" "modules" "all "
  said docs/internals/fact-sheet.md "$api" "git submodules under"
  said docs/index.md "$svc" "Spring Boot services"
  said docs/architecture/index.md "$svc" "Spring Boot services"
  said docs/architecture/topology.md "$svc" "Spring Boot services"
  said docs/index.md "$lib" "shared libraries"
  said docs/architecture/topology.md "$compose" "services" "defines "
  said docs/operations/alerts.md "$alerts" "alert rules"
  said docs/operations/alerts.md "$groups" "groups"
  said docs/operations/alerts.md "$records" "recording rules"
  said docs/operations/index.md "$alerts" "alert rules"
  said docs/operations/observability.md "$alerts" "alerts"
  said docs/reference/status.md "$alerts" "alert rules"
  said docs/internals/fact-sheet.md "$alerts" "alert rules"
  ok "counts: $api modules ($svc services, $lib libraries) and $all submodules, $compose compose services, $alerts alerts and $records recording rules in $groups groups"
}

# d. The values that were wrong before, read from the code and required on the page that states them.
check_values() {
  local R=$API_DIR/gateway-service/src/main/resources J=$API_DIR/gateway-service/src/main/java/ai/carmona/gateway I=$API_DIR/inference-service/src/main/resources
  local cfg=docs/operations/configuration.md err=docs/services/gateway-errors.md v w t b p rpm fl d u c
  # the API key prefixes: the gateway accepts them, auth-service mints one
  v=$(yget $R/application-prod.yaml key-prefixes); w=$(yget $R/application.yaml key-prefixes)
  need "carmona.gateway.key-prefixes" "$v" "$w" && row $cfg '^\| `carmona\.gateway\.key-prefixes`' "\`$w\`" "prod \`$v\`"
  v=$(yget $API_DIR/auth-service/src/main/resources/application.yaml prefix); w=$(yget $API_DIR/auth-service/src/main/resources/application-prod.yaml prefix)
  need "carmona.keys.prefix" "$v" "$w" && row $cfg '^\| `carmona\.keys\.prefix`' "\`$v\`" "prod \`$w\`"
  # the batch file retention
  v=$(yget $API_DIR/batch-service/src/main/resources/application.yaml file-retention)
  need "carmona.batch.file-retention" "$v" && row $cfg '^\| `carmona\.batch\.file-retention`' "\`$v\`"
  # the request body caps of the gateway
  v=$(yget $R/application.yaml max-size); w=$(yget $R/application.yaml chat-max-size)
  if need "request-body.max-size" "$v" "$w"; then
    row $cfg '^\| `carmona\.gateway\.request-body\.max-size`' "\`$v\`"
    row $cfg '^\| `carmona\.gateway\.request-body\.chat-max-size`' "\`$w\`"
  fi
  # the flood brake of the gateway
  for t in key account anonymous token; do
    b=$(rl $R/application.yaml $t burst); p=$(rl $R/application.yaml $t per-second)
    need "carmona.gateway.rate-limit.$t" "$b" "$p" && row $cfg "^\\| \`carmona\\.gateway\\.rate-limit\\.$t\`" "burst $b, $p per second"
  done
  # one organization's calls at once on the inference route bound a model of its own too: both rate-limit sentences of the API page say so
  v=$(yget $R/application.yaml organization-share)
  if need "the organization-share of the inference route" "$v"; then
    said docs/api/index.md "$v" "calls at once" "the flood brake above, your organization's "
    said docs/api/index.md "$v" "calls at once" "requests in flight, and your organization's "
  fi
  # the requests per minute and the calls in flight of each tier
  for t in trial standard enterprise; do
    rpm=$(sed -nE "s/^ *$t: *\{.*requests-per-minute: *([0-9]+).*/\1/;T;p;q" $I/application.yaml | tr -d '\r')
    fl=$(sed -nE "s/^ *$t: *\{.*max-in-flight: *([0-9]+).*/\1/;T;p;q" $I/application.yaml | tr -d '\r')
    need "carmona.inference.tiers.$t" "$rpm" "$fl" && row docs/operations/configuration-inference.md "^\\| \`tiers\\.$t\`" "$rpm requests" "$fl in flight"
  done
  # the Retry-After of the gateway's refusals
  d=$(jget $J/OpenAiErrors.java DEFAULT_RETRY_SECONDS); u=$(jget $J/OpenAiErrors.java UPSTREAM_RETRY_SECONDS); c=$(jget $J/OpenAiErrors.java CAPACITY_RETRY_SECONDS)
  need "the retry seconds of OpenAiErrors.java" "$d" "$u" "$c" || return 0
  row $err '^\| [0-9]+ \| .*`service_unavailable`' "Retry-After: $d\` for the lookup, $u for a route"
  row $err '^\| [0-9]+ \| .*`inference_unavailable`' "Retry-After: $u\`"
  row $err '^\| [0-9]+ \| .*`gateway_busy`' "Retry-After: $c\`" "Retry-After-Ms: $((c * 1000))\`"
  # the usage option only a vLLM engine knows: the code sets it inside the vllmFields branch, and the pages that name it say vLLM only
  c=$(grep -B1 -F "\"continuous_usage_stats\"" $API_DIR/inference-service/src/main/java/ai/carmona/inference/ChatRequest.java | tr -d "\r" | tr -s "[:space:]" " ")
  [[ $c == *"if (vllmFields)"* ]] || fail "ChatRequest.java no longer sets continuous_usage_stats only inside if (vllmFields): the pages say it is vLLM only"
  for p in docs/inference/index.md docs/services/inference.md; do
    tr -s "[:space:]" " " < $p | grep -qE "vLLM engine( only)?,? \`continuous_usage_stats\`|\`continuous_usage_stats\` is vLLM" || fail "$p does not say that continuous_usage_stats goes to a vLLM engine only"
  done
  # the replica key `pin`: the properties record binds it, so both pages that list the replica keys must name it
  grep -qF "String pin" $API_DIR/inference-service/src/main/java/ai/carmona/inference/InferenceProperties.java || fail "InferenceProperties.Replica no longer has a pin: the replica pages say it does"
  for p in docs/services/inference-configuration.md docs/operations/configuration-inference.md; do
    grep -qE "^\| \`pin\` \|" $p || fail "$p has no row for the replica key pin"
  done
  # how many error codes get a refusal record, counted in the set inference-service holds
  v=$(tr -d '\r\n' < $API_DIR/inference-service/src/main/java/ai/carmona/inference/RefusalRecords.java | grep -oE 'Set<String> CODES = Set\.of\([^)]*\)' | grep -oE '"[a-z_]+"' | wc -l || true)
  said docs/reference/not-built.md "$v" "error codes qualify" "only "
  ok "values: key prefixes, batch retention, body caps, rate limits, tiers and Retry-After read from the code and found on their pages"
}

# e. The nav of mkdocs.yml: one nav key (mkdocs --strict reads the rest), and every page of docs/ except docs/internals/ in it.
check_nav() {
  local f rel nav n=0
  nav=$(tr '\r' '\n' < mkdocs.yml)   # a lone CR ends a line for yaml too
  (( $(grep -c '^nav:' <<< "$nav") == 1 )) || fail "mkdocs.yml has $(grep -c '^nav:' <<< "$nav") nav: keys, expected one"
  while IFS= read -r f; do
    rel=${f#docs/}; n=$((n + 1))
    grep -qE "[ :]${rel//./\\.}\$" <<< "$nav" || fail "$f is not in the nav of mkdocs.yml"
  done < <(find docs -name '*.md' ! -path 'docs/internals/*' | sort)
  ok "nav: $n pages outside docs/internals, each in mkdocs.yml"
}

# f. The image of the machine agent: the name the workflow pushes, and the repository and workflow that attest it, are the ones the runbook pulls and verifies.
check_agent_image() {
  local wf=.github/workflows/agent-image.yaml page=docs/operations/own-machine.md repo name
  repo=$(sed -nE 's#^repo_url: *https://github.com/([^ ]+).*#\1#p' mkdocs.yml | tr -d '\r')
  name=$(sed -nE 's#^ *IMAGE="ghcr\.io/\$\{GITHUB_REPOSITORY_OWNER,,\}/([a-z0-9-]+)".*#\1#;T;p;q' $wf | tr -d '\r')
  need "the image name of $wf" "$repo" "$name" || return 0
  grep -qF "ghcr.io/${repo%%/*}/$name@sha256:<digest>" $page || fail "$page does not pull ghcr.io/${repo%%/*}/$name@sha256:<digest>, the image $wf pushes"
  grep -qF -- "--repo $repo" $page && grep -qF -- "--signer-workflow $repo/$wf" $page || fail "$page does not verify with --repo $repo and --signer-workflow $repo/$wf"
  ok "agent image: ghcr.io/${repo%%/*}/$name is pulled and verified on $page as $wf pushes it"
}

check_links
check_alerts
check_counts
if (( MODS )); then check_values; fi
check_nav
check_agent_image

(( bad == 0 )) || exit 1
if (( MODS )); then echo "  SUCCESS: the links, the alerts, the counts, the known values, the nav and the agent image of the documentation agree with the code"
else echo "  SUCCESS (reduced run, the modules are not checked out): the links outside the modules, the alerts, the counts, the nav and the agent image agree with the code"; fi
