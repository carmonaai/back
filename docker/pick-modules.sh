#!/usr/bin/env bash
# pick-modules.sh <base> <head>: which modules a change can affect, as JSON for the job matrix of check.yaml:
#   {"include":[{"name":"billing-service","args":"verify -pl api/billing-service -am"}],"agent":false,"stack":false}
# pick-modules.sh ci [<job>]: every module of the root pom in the jobs of ci.yaml: the same "include" list, or the Maven arguments of one
# job. deployment-service and gateway-service have a job each, inference-service one for the unit tests and two for the integration test
# classes, and every other module is dealt out to two. pick-modules-test.sh fails when a module or an integration test class of the tree is
# in no job of ci.yaml's matrix, or in two.
# A moved module selects itself, every module whose pom.xml names it and every module whose tests open a file of it; deployment-service and
# inference-service are one job for the unit tests and three for the integration test classes. A file of the site (docs/, mkdocs.yml,
# requirements.txt) selects only the modules whose tests name it. "stack" (the smoke test of the real services together) is asked for by docker/,
# .github/, a pom.xml, a src/main/resources file, a library module and a path no rule names; a plain Java change of a service does not. Run inside a checkout of <head> with the modules fetched: the poms, the tests
# and the test classes are read from the files. Cases: docker/pick-modules-test.sh.
set -euo pipefail
export LC_ALL=C
[ "${1:-}" = ci ] || [ $# = 2 ] || { echo "usage: pick-modules.sh <base> <head> | ci [<job>]" >&2; exit 2; }
cd "$(git rev-parse --show-toplevel)"

checked_out() { local m; for m; do [ -f "api/$m/pom.xml" ] || { echo "api/$m is not checked out: nothing can be picked" >&2; exit 1; }; done; }
entries=()
entry() { entries+=("{\"name\":\"$1\",\"args\":\"$2\"}"); }
joined() { local IFS=,; printf '%s' "${entries[*]:-}"; }

# sliced <module> <n>: a slow service, its unit tests in one job and its integration test classes dealt out to <n> jobs. The classes are read
# from the files (the names failsafe takes), so a new one cannot be forgotten; an abstract class is a base and not a test.
sliced() {
  local m=$1 n=$2 f c i=0 k dealt=
  local -a classes=() shard=()
  entry "$m unit" "test -pl api/$m -am"
  while IFS= read -r f; do
    c=${f##*/}
    grep -q -E "abstract +class +${c%.java}([^A-Za-z0-9_]|$)" "$f" && continue
    c=${f#api/$m/src/test/java/}; c=${c%.java}
    classes+=("${c//\//.}")
  done < <(find "api/$m/src/test/java" \( -name '*IT.java' -o -name 'IT*.java' -o -name '*ITCase.java' \) | sort)
  for c in "${classes[@]}"; do
    shard[i % n]+="${shard[i % n]:+,}$c"
    i=$((i + 1))
  done
  for ((k = 0; k < n; k++)); do
    [ -n "${shard[k]:-}" ] || continue          # an empty -Dit.test would run every class
    dealt+="${shard[k]},"
    entry "$m it $((k + 1))" "verify -pl api/$m -am -Dtest=NoUnitTest -Dsurefire.failIfNoSpecifiedTests=false -Dit.test=${shard[k]} -Dfailsafe.failIfNoSpecifiedTests=false"
  done
  [ "$(printf '%s\n' "${classes[@]}" | sort)" = "$(printf %s "$dealt" | tr , '\n' | sort)" ] ||
    { echo "$m: the jobs do not hold every integration test class exactly once" >&2; exit 1; }
}

if [ "$1" = ci ]; then
  mods=$(sed -nE 's#^[[:space:]]*<module>api/([^<]+)</module>.*#\1#p' pom.xml | sort)
  checked_out $mods
  sliced inference-service 2
  entry deployment-service "verify -pl api/deployment-service -am"
  entry gateway-service "verify -pl api/gateway-service -am"
  # every other module, dealt out to two jobs. The services first: they hold the test time, so it is spread over both.
  rest=('' ''); i=0
  for m in $(grep -e '-service$' <<< "$mods"; grep -v -e '-service$' <<< "$mods"); do
    case $m in inference-service|deployment-service|gateway-service) continue ;; esac
    rest[i % 2]+="${rest[i % 2]:+,}api/$m"; i=$((i + 1))
  done
  entry "rest 1" "verify -pl ${rest[0]} -am"
  entry "rest 2" "verify -pl ${rest[1]} -am"
  [ $# -gt 1 ] || { printf '{"include":[%s]}\n' "$(joined)"; exit 0; }
  for e in "${entries[@]}"; do
    [[ $e == "{\"name\":\"$2\","* ]] || continue
    e=${e#*'"args":"'}; echo "${e%'"}'}"; exit 0
  done
  echo "pick-modules.sh ci: no job '$2'" >&2; exit 1
fi

mods=$(sed -nE 's/^[[:space:]]*path = api\/([^[:space:]]+).*/\1/p' .gitmodules | tr -d '\r' | sort)
checked_out $mods

diff=$(git diff --raw --no-renames --no-abbrev "$1" "$2")
sel=' '; agent=false; all=false; stack=false; site=
while IFS=$'\t' read -r meta path; do
  [ -n "$path" ] || continue
  read -r om nm os ns _ <<< "${meta#:}"
  m=${path#api/}
  if [[ ($om = 160000 || $nm = 160000) && $path = api/* && -f api/$m/pom.xml ]]; then
    sel+="$m "                                   # a moved module pointer
    # a library, or a change that cannot be read, or one of a pom or of what a service is configured with: the stack too
    if [[ $m != *-service ]] || ! files=$(git -C "api/$m" diff --name-only --no-renames "$os" "$ns" 2>/dev/null) ||
      grep -qE '(^|/)pom\.xml$|(^|/)src/main/resources/' <<< "$files"; then stack=true; fi
  else
    case $path in
      docs/*|mkdocs.yml|requirements.txt) site+="../../$path"$'\n' ;;   # the site: no build reads it, a test may (below)
      machine-agent/*) agent=true ;;             # Go, a job of its own
      docker/check-*.sh) stack=true ;;           # a job of check.yaml runs them (the stack one of them); no module's build or test reads one
      # Everything else that a build or a stack reads (pom.xml, .github/**, docker/**), and every kind of path that no rule
      # above names: unknown means everything.
      *) all=true; stack=true ;;
    esac
  fi
done <<< "$diff"
# a module whose tests name a changed file of the site, as "../../<path>" (the pages that NoRealAddressesTest scans)
[ -z "$site" ] || sel+=$(printf %s "$site" | grep -rlsF -f - api/*/src/test | cut -d/ -f2 | tr '\n' ' ' || true)
! $all || sel=" $(echo $mods) "

# a selected module selects every module whose pom.xml names it, or whose tests open a file of it ("../<module>/...", which no pom says),
# and so on until nothing is added
# ponytail: only these two spellings are seen in the tests; a path built from pieces (Path.of("..", "<module>")) or a folder of pages that a
# test walks would need its own pattern
grew=1
while [ $grew = 1 ]; do
  grew=0
  for m in $mods; do
    [[ $sel == *" $m "* ]] && continue
    for d in $sel; do
      grep -rqsF -e "<artifactId>$d</artifactId>" -e "../$d/" "api/$m/pom.xml" "api/$m/src/test" && { sel+="$m "; grew=1; break; }
    done
  done
done

for m in $mods; do
  [[ $sel == *" $m "* ]] || continue
  case $m in
    deployment-service|inference-service) sliced "$m" 3 ;;     # too slow for one job: split
    *) entry "$m" "verify -pl api/$m -am" ;;
  esac
done
printf '{"include":[%s],"agent":%s,"stack":%s}\n' "$(joined)" "$agent" "$stack"
