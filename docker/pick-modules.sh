#!/usr/bin/env bash
# pick-modules.sh <base> <head>: which modules a change can affect, as JSON for the job matrix of check.yaml:
#   {"include":[{"name":"billing-service","args":"verify -pl api/billing-service -am"}],"agent":false}
# Run inside a checkout of <head> with the modules fetched: the module poms and the test classes are read from the files.
set -euo pipefail
export LC_ALL=C
[ $# = 2 ] || { echo "usage: pick-modules.sh <base> <head>" >&2; exit 2; }
cd "$(git rev-parse --show-toplevel)"

mods=$(sed -nE 's/^[[:space:]]*path = api\/([^[:space:]]+).*/\1/p' .gitmodules | tr -d '\r' | sort)
for m in $mods; do [ -f "api/$m/pom.xml" ] || { echo "api/$m is not checked out: nothing can be picked" >&2; exit 1; }; done

diff=$(git diff --raw --no-renames --no-abbrev "$1" "$2")
sel=' '; agent=false; all=false
while IFS=$'\t' read -r meta path; do
  [ -n "$path" ] || continue
  read -r om nm _ <<< "${meta#:}"
  m=${path#api/}
  if [[ ($om = 160000 || $nm = 160000) && $path = api/* && -f api/$m/pom.xml ]]; then
    sel+="$m "                                   # a moved module pointer
  else
    case $path in
      docs/*|mkdocs.yml|requirements.txt) ;;     # the site: no Maven module reads it
      machine-agent/*) agent=true ;;             # Go, a job of its own
      # Everything else that a build or a stack reads (pom.xml, .github/**, docker/**), and every kind of path that no rule
      # above names: unknown means everything.
      *) all=true ;;
    esac
  fi
done <<< "$diff"
! $all || sel=" $(echo $mods) "

# a selected module selects every module whose pom.xml names it, and so on until nothing is added
grew=1
while [ $grew = 1 ]; do
  grew=0
  for m in $mods; do
    [[ $sel == *" $m "* ]] && continue
    for d in $sel; do
      grep -q "<artifactId>$d</artifactId>" "api/$m/pom.xml" && { sel+="$m "; grew=1; break; }
    done
  done
done

entries=()
for m in $mods; do
  [[ $sel == *" $m "* ]] || continue
  entries+=("{\"name\":\"$m\",\"args\":\"verify -pl api/$m -am\"}")
done
( IFS=,; printf '{"include":[%s],"agent":%s}\n' "${entries[*]:-}" "$agent" )
