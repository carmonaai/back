#!/usr/bin/env bash
# check-mcp.sh: the tools of mcp-service and the route metadata of the gateway must agree. A personal token reaches only the routes and methods whose metadata says
# `mcp:`, at the scope it names, so a tool that calls anything else is a tool that answers not_for_personal_tokens, and an entry nobody calls is a door left open.
# It compares the route literals of the module ("GET /organizations/{id}/members") with `Path=` and `mcp:` of the gateway yaml. It reads source files only:
# no stack, no Docker, no build. CI runs it in the job `checks` of ci.yaml.
#   bash docker/check-mcp.sh [root]      root = a checkout, or a fixture (check-mcp-guards.sh), default the superproject
set -euo pipefail
cd "${1:-$(dirname "$0")/..}"
bad=0
fail() { echo "FAIL: $1"; bad=1; }

MOD=api/mcp-service/src/main
GW=api/gateway-service/src/main
YAML=$GW/resources/application.yaml
[[ -d $MOD ]] || { echo "  SKIP: there is no $MOD, so there are no tools to compare"; exit 0; }
grep -rqF mcp-scope "$GW" || { echo "  SKIP: $GW holds no mcp-scope, so the gateway takes no personal token"; exit 0; }

# UNUSED: the entries of the gateway (route id, METHOD) that no tool calls, one per line with the reason. The check fails once a tool calls one: take its line out.
# check-mcp-guards.sh sets this list and the next for its fixture.
[[ -v UNUSED ]] || UNUSED='
auth GET account_get reads the account
auth-logout-all POST MCP-23
personal-tokens GET MCP-22
personal-token DELETE MCP-23
account-export GET MCP-23
account-rename PUT MCP-23
organization POST MCP-23
organization DELETE MCP-23
organization-members GET MCP-22
organization-members POST MCP-23
organization-member PUT MCP-23
organization-member DELETE MCP-23
organization-rename PUT MCP-23
api-keys GET MCP-22
api-keys POST MCP-23
api-keys DELETE MCP-23
billing-balance GET MCP-22
billing-ledger GET MCP-22
usage-summary GET MCP-22
deployments GET MCP-22
deployment-reads GET MCP-22
deployment-launch POST MCP-24
deployment-actions POST MCP-24
usage-deployment GET MCP-22
catalog GET MCP-22
catalog-offers GET MCP-22
catalog-smaller GET MCP-22
catalog-presets GET MCP-22
usage-deployment-requests GET MCP-22
'
# NOMETA: literals that need no `mcp` entry, because the gateway has no entry of their own for them, one per line: METHOD path reason. Starts empty.
[[ -v NOMETA ]] || NOMETA=''

# one line per entry and path: "METHOD path id scope", every {name} written {} and a {name:a|b} once for each word
table=$(tr -d '\r' < "$YAML" | awk '
  function add(method, p, scope,    head, tail, words, w, n, i) {
    if (match(p, /[{][a-zA-Z]+:[^{}]*[}]/)) {
      head = substr(p, 1, RSTART - 1); tail = substr(p, RSTART + RLENGTH); words = substr(p, RSTART + 1, RLENGTH - 2); sub(/^[^:]*:/, "", words)
      n = split(words, w, "|"); for (i = 1; i <= n; i++) add(method, head w[i] tail, scope)
      return
    }
    gsub(/[{][^}]*[}]/, "{}", p)
    print method, p, id, scope
  }
  function flush(    p, e, kv, n, m, i, j) {
    n = split(paths, p, ","); m = split(entries, e, ",")
    for (i = 1; i <= m; i++) { split(e[i], kv, "="); for (j = 1; j <= n; j++) add(kv[1], p[j], kv[2]) }
    paths = entries = ""
  }
  /^ *- id: /  { flush(); id = $3 }
  /^ *- Path=/ { sub(/^ *- Path=/, ""); paths = $0 }
  /^ *mcp: "/  { split($0, q, "\""); entries = q[2] }
  END          { flush() }')
# file:"METHOD path" for every route literal of the module
literals=$(grep -rHoE '"(GET|POST|PUT|DELETE|PATCH) /[^" ]*"' "$MOD" | tr -d '\r' || true)
[[ -n $table ]] || fail "nothing found: no mcp entry in $YAML"
[[ -n $literals ]] || fail "nothing found: no route literal in $MOD"
(( bad == 0 )) || exit 1

declare -A SCOPE ID CALLED
while read -r method path id scope; do SCOPE["$method $path"]=$scope ID["$method $path"]=$id; done <<< "$table"
rank() { case $1 in read) echo 1 ;; manage) echo 2 ;; spend) echo 3 ;; *) echo 4 ;; esac; }

# every literal has an entry, at a scope that the file it is in may ask for
while IFS=: read -r file lit; do
  lit=${lit#\"} lit=${lit%\"}
  key=$(sed -E 's/[{][^}]*[}]/{}/g' <<< "$lit")
  if [[ -z ${SCOPE[$key]:-} ]]; then
    [[ $'\n'$NOMETA$'\n' == *$'\n'"$lit "?* ]] || fail "\"$lit\" has no mcp entry in $YAML ($file)"
    continue
  fi
  case ${file##*/} in ManageTools.java) top=manage ;; SpendTools.java) top=spend ;; *) top=read ;; esac
  (( $(rank "${SCOPE[$key]}") <= $(rank $top) )) || fail "\"$lit\" needs ${SCOPE[$key]}, above the $top of ${file##*/}"
  CALLED["${ID[$key]} ${key%% *}"]=1
done <<< "$literals"

# every entry of the gateway is called by a tool, or is in UNUSED with a reason
held=$(awk '{ print $3, $1 }' <<< "$table" | sort -u)
while read -r id method; do
  [[ -n ${CALLED["$id $method"]:-} || $'\n'$UNUSED == *$'\n'"$id $method "?* ]] || fail "$id $method is neither called nor in UNUSED with a reason"
done <<< "$held"
# and every line of UNUSED is still true
while read -r id method _; do
  [[ -n $id ]] || continue
  { grep -qxF "$id $method" <<< "$held" && [[ -z ${CALLED["$id $method"]:-} ]]; } || fail "stale UNUSED line: $id $method (no route holds the entry, or a tool calls it)"
done <<< "$UNUSED"

(( bad == 0 )) || exit 1
echo "  SUCCESS: the $(wc -l <<< "$literals" | tr -d ' ') route literals of mcp-service and the $(wc -l <<< "$held" | tr -d ' ') mcp entries of the gateway agree"
