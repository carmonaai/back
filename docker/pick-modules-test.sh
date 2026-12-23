#!/usr/bin/env bash
# pick-modules-test.sh: the cases of pick-modules.sh on a throwaway superproject (gitlinks and poms, no real module). CI runs it in the job `checks`.
set -u
export LC_ALL=C
S=$(cd "$(dirname "$0")" && pwd)/pick-modules.sh
T=$(mktemp -d); trap 'cd /; rm -rf "$T"' EXIT
bad=0

check() { if [ "$2" = "$3" ]; then echo "ok   $1"; else echo "FAIL $1: expected [$2], got [$3]"; bad=1; fi; }
names() { grep -o '"name":"[^"]*"' <<< "$1" | cut -d'"' -f4 | paste -sd';' -; }
agent() { grep -o '"agent":[a-z]*' <<< "$1" | cut -d: -f2; }
args() { grep -o "\"name\":\"$2\",\"args\":\"[^\"]*\"" <<< "$1" | cut -d'"' -f8; }

OLD=1111111111111111111111111111111111111111
NEW=2222222222222222222222222222222222222222
mod() { # mod <name> <library it names>...
  local n=$1 d; shift
  mkdir -p "api/$n"
  { echo "<project><artifactId>$n</artifactId>"; for d; do echo "<dependency><groupId>ai.carmona</groupId><artifactId>$d</artifactId></dependency>"; done; echo "</project>"; } > "api/$n/pom.xml"
  printf '[submodule "api/%s"]\n\tpath = api/%s\n\turl = x\n' "$n" "$n" >> .gitmodules
  git update-index --add --cacheinfo "160000,$OLD,api/$n"
}
fixture() { # a new superproject, committed; BASE is that commit
  cd "$T" && F=$(mktemp -d "$T/XXXXXX") && cd "$F" && git init -q . || exit 1
  git config user.email t@t; git config user.name t; git config core.autocrlf false
  mod account; mod auth account; mod auth-service auth; mod billing; mod billing-service billing; mod gateway-service
  git add .gitmodules; git commit -qm base; BASE=$(git rev-parse HEAD)
}
move() { git update-index --cacheinfo "160000,$NEW,api/$1"; }
put() { mkdir -p "$(dirname "$1")"; echo x > "$1"; git add "$1"; }
pick() { git commit -qm change && bash "$S" "$BASE" HEAD; }

fixture; move billing-service; out=$(pick)
check "one service: only it" billing-service "$(names "$out")"
check "one service: its Maven arguments" "verify -pl api/billing-service -am" "$(args "$out" billing-service)"
check "one service: no agent job" false "$(agent "$out")"

fixture; move billing; out=$(pick)
check "a library: it and the modules that name it" "billing;billing-service" "$(names "$out")"

fixture; move account; out=$(pick)
check "a library: the modules that name its dependents too" "account;auth;auth-service" "$(names "$out")"

fixture; move billing-service; move gateway-service; out=$(pick)
check "two modules: both" "billing-service;gateway-service" "$(names "$out")"

ALL="account;auth;auth-service;billing;billing-service;gateway-service"
fixture; put docs/a/b.md; put mkdocs.yml; put requirements.txt; out=$(pick)
check "docs only: no module" "" "$(names "$out")"
check "docs only: no agent job" false "$(agent "$out")"

fixture; put machine-agent/x.go; out=$(pick)
check "agent only: no module" "" "$(names "$out")"
check "agent only: the agent job" true "$(agent "$out")"

fixture; put docker/compose.yaml; out=$(pick)
check "a docker/ file: every module" "$ALL" "$(names "$out")"

fixture; put newthing/x; out=$(pick)
check "a path no rule names: every module" "$ALL" "$(names "$out")"

fixture; rm api/billing/pom.xml; move gateway-service; pick > /dev/null 2>&1
check "a module that is not checked out: refused" 1 $?

[ $bad = 0 ] && echo "pick-modules: all cases passed"
exit $bad
