#!/usr/bin/env bash
# check-mcp-guards.sh shows that each check of check-mcp.sh fails on the break it exists for. It builds a small fixture root of its own (a gateway yaml, a header
# filter, three tool files) and never reads the real tree: no stack, no Docker, nothing in the checkout is touched.
set -euo pipefail
here="$(cd "$(dirname "$0")" && pwd)"
work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT
T="$work/api/mcp-service/src/main/java/ai/carmona/mcp"
GW="$work/api/gateway-service/src/main"
Y="$GW/resources/application.yaml"
fail() { echo "FAIL: $1"; exit 1; }

# the two lists of the fixture, in place of those of the real gateway
export UNUSED='spare GET nothing calls it yet'
export NOMETA='POST /v1/chat/completions takes an API key, not a personal token'

fixture() {
  rm -rf "$work/api"
  mkdir -p "$T" "$GW/resources"
  echo 'headers.set("mcp-scope", scope);' > "$GW/Filter.java"
  cat > "$Y" <<'EOF'
          routes:
            - id: things
              predicates:
                - Path=/things,/things/{id}
                - Method=GET,POST
              metadata:
                mcp: "GET=read,POST=manage"
            - id: thing-verbs
              predicates:
                - Path=/orgs/{organization}/things/{name}/{action:stop|end}
              metadata:
                mcp: "POST=spend"
            - id: closed
              predicates:
                - Path=/closed
              metadata:
                connect-timeout: 1000
            - id: spare
              predicates:
                - Path=/spare
              metadata:
                mcp: "GET=read"
EOF
  echo '"GET /things" "GET /things/{thing}"' > "$T/ReadTools.java"
  echo '"POST /things"' > "$T/ManageTools.java"
  echo '"POST /orgs/{o}/things/{n}/stop" "POST /orgs/{o}/things/{n}/end" "POST /v1/chat/completions"' > "$T/SpendTools.java"
}
run() { bash "$here/check-mcp.sh" "$work" 2>&1 || echo "exit $?"; }   # a failing check ends its output with "exit 1": CI reads the status
# passes <text the output holds> <what>
passes() { local out; out=$(run); [[ $out == *"$1"* && $out != *"exit "* ]] || fail "$2: $out"; }
# breaks <expected text of the FAIL line> <what was broken>: the check must fail with that text; the fixture is then built again
breaks() { local out; out=$(run); [[ $out == *"FAIL: "*"$1"* && $out == *"exit 1"* ]] || fail "nothing failed with '$1' after $2: $out"; fixture; }

fixture
passes SUCCESS "the check does not pass on the unbroken fixture"

# 1. a literal whose route has no mcp entry for its method
echo '"DELETE /things/{id}"' >> "$T/ReadTools.java"
breaks '"DELETE /things/{id}" has no mcp entry' "a method the route does not name"
echo '"GET /closed"' >> "$T/ReadTools.java"
breaks '"GET /closed" has no mcp entry' "a literal on a route without metadata"
echo '"POST /orgs/{o}/things/{n}/start"' >> "$T/SpendTools.java"
breaks '/start" has no mcp entry' "a word that the path does not list"
NOMETA= breaks '"POST /v1/chat/completions" has no mcp entry' "a literal that NOMETA no longer names"
echo '"DELETE " + "/things/{id}"' >> "$T/ReadTools.java"
breaks 'route literal split after its verb' "a literal split right after the verb"

# 2. an entry scope above the file's
echo '"POST /things"' >> "$T/ReadTools.java"
breaks 'needs manage, above the read of ReadTools.java' "a manage route in the read file"
echo '"POST /orgs/{o}/things/{n}/stop"' >> "$T/ManageTools.java"
breaks 'needs spend, above the manage of ManageTools.java' "a spend route in the manage file"
echo '"POST /things"' > "$T/OtherTools.java"
breaks 'above the read of OtherTools.java' "a manage route in a file that is neither of the two"

# 3. an entry that no tool calls and UNUSED does not name, or names without a reason
UNUSED= breaks 'spare GET is neither called nor in UNUSED' "an entry nobody calls"
UNUSED='spare GET' breaks 'spare GET is neither called nor in UNUSED' "a line without a reason"

# 4. a stale line of UNUSED
UNUSED=$'spare GET later\ngone GET later' breaks 'stale UNUSED line: gone GET' "a line for a route that is not there"
UNUSED=$'spare GET later\nthings GET later' breaks 'stale UNUSED line: things GET' "a line for an entry a tool calls"
UNUSED=$'spare GET later\nspare GET again' breaks 'UNUSED names twice: spare GET' "a line written twice"

# 5. nothing found
rm "$T"/*.java
echo 'class ReadTools {}' > "$T/ReadTools.java"
breaks 'nothing found: no route literal' "tools without a literal"
sed -i '/mcp: "/d' "$Y"
breaks 'nothing found: no mcp entry' "a gateway without metadata"

# what is not this check's business: a gateway that takes no personal token yet, a checkout without the module
rm "$GW/Filter.java"
passes 'SKIP: ' "a gateway without mcp-scope did not skip"
fixture
rm -rf "$work/api/mcp-service"
passes 'SKIP: ' "a checkout without mcp-service did not skip"

echo "  SUCCESS: every check of check-mcp.sh fails on the break it exists for, and it skips with no personal tokens or no module"
