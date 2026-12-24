#!/usr/bin/env bash
# pick-modules.sh <base> <head>: which modules a change can affect, as JSON for the job matrix of check.yaml:
#   {"include":[{"name":"billing-service","args":"verify -pl api/billing-service -am"}],"agent":false,"stack":false}
# A moved module selects itself, every module whose pom.xml names it and every module whose tests open a file of it; deployment-service and
# inference-service are one job for the unit tests and three for the integration test classes. A file of the site (docs/, mkdocs.yml,
# requirements.txt) selects only the modules whose tests name it. "stack" (the smoke test of the real services together) is asked for by docker/,
# .github/, a pom.xml, a src/main/resources file, a library module and a path no rule names; a plain Java change of a service does not. Run inside a checkout of <head> with the modules fetched: the poms, the tests
# and the test classes are read from the files. Cases: docker/pick-modules-test.sh.
set -euo pipefail
export LC_ALL=C
[ $# = 2 ] || { echo "usage: pick-modules.sh <base> <head>" >&2; exit 2; }
cd "$(git rev-parse --show-toplevel)"

mods=$(sed -nE 's/^[[:space:]]*path = api\/([^[:space:]]+).*/\1/p' .gitmodules | tr -d '\r' | sort)
for m in $mods; do [ -f "api/$m/pom.xml" ] || { echo "api/$m is not checked out: nothing can be picked" >&2; exit 1; }; done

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

entries=()
entry() { entries+=("{\"name\":\"$1\",\"args\":\"$2\"}"); }
for m in $mods; do
  [[ $sel == *" $m "* ]] || continue
  case $m in
    deployment-service|inference-service) ;;     # too slow for one job: split
    *) entry "$m" "verify -pl api/$m -am"; continue ;;
  esac
  entry "$m unit" "test -pl api/$m -am"
  # the integration test classes, dealt out to three jobs. Read from the files (the names failsafe takes), so a new class cannot
  # be forgotten; an abstract class is a base and not a test.
  classes=()
  while IFS= read -r f; do
    c=${f##*/}
    grep -q -E "abstract +class +${c%.java}([^A-Za-z0-9_]|$)" "$f" && continue
    c=${f#api/$m/src/test/java/}; c=${c%.java}
    classes+=("${c//\//.}")
  done < <(find "api/$m/src/test/java" \( -name '*IT.java' -o -name 'IT*.java' -o -name '*ITCase.java' \) | sort)
  shard=("" "" ""); i=0
  for c in "${classes[@]}"; do
    shard[i % 3]+="${shard[i % 3]:+,}$c"
    i=$((i + 1))
  done
  [ "$(printf '%s\n' "${classes[@]}" | sort)" = "$(printf '%s\n' "${shard[0]}" "${shard[1]}" "${shard[2]}" | tr , '\n' | grep . | sort)" ] ||
    { echo "$m: the jobs do not hold every integration test class exactly once" >&2; exit 1; }
  for n in 0 1 2; do
    [ -z "${shard[n]}" ] && continue            # an empty -Dit.test would run every class
    entry "$m it $((n + 1))" "verify -pl api/$m -am -Dtest=NoUnitTest -Dsurefire.failIfNoSpecifiedTests=false -Dit.test=${shard[n]} -Dfailsafe.failIfNoSpecifiedTests=false"
  done
done
( IFS=,; printf '{"include":[%s],"agent":%s,"stack":%s}\n' "${entries[*]:-}" "$agent" "$stack" )
