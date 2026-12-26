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

# unit tests of the gateway and usage services open a file of inference-service, which no pom says
fixture; mod inference-service; mod usage-service; git add .gitmodules; git commit -qm more; BASE=$(git rev-parse HEAD)
mkdir -p api/inference-service/src/test/java
for m in gateway-service usage-service; do
  mkdir -p "api/$m/src/test/java"
  echo 'new FileSystemResource("../inference-service/src/main/resources/application.yaml")' > "api/$m/src/test/java/ReadsTest.java"
done
move inference-service; out=$(pick)
check "a module whose files other tests read: those modules too" "gateway-service;inference-service unit;usage-service" "$(names "$out")"

ALL="account;auth;auth-service;billing;billing-service;gateway-service"
fixture; put docs/a/b.md; put mkdocs.yml; put requirements.txt; out=$(pick)
check "docs only: no module" "" "$(names "$out")"
check "docs only: no agent job" false "$(agent "$out")"

paged() { # a new fixture with two pages in BASE; a test of billing opens the first one
  fixture; put docs/ops/a.md; put docs/ops/b.md; git commit -qm pages; BASE=$(git rev-parse HEAD)
  mkdir -p api/billing/src/test/java
  echo 'Path.of("../../docs/ops/a.md")' > api/billing/src/test/java/PagesTest.java
}
paged; echo y > docs/ops/a.md; git add docs; out=$(pick)
check "a changed page that a test names: that module and its users" "billing;billing-service" "$(names "$out")"
paged; git rm -q docs/ops/a.md; out=$(pick)
check "a deleted page that a test names: the same" "billing;billing-service" "$(names "$out")"
paged; git mv docs/ops/a.md docs/ops/c.md; out=$(pick)
check "a renamed page that a test names: the same" "billing;billing-service" "$(names "$out")"
paged; echo y > docs/ops/b.md; git add docs; out=$(pick)
check "a page that no test names: no module" "" "$(names "$out")"

# a test that opens a page spells it from its module, "../../<path>"; the bare name in a message or a link is not a read of it
paged; mkdir -p api/account/src/test/java; echo 'String help = "see docs/ops/b.md";' > api/account/src/test/java/HelpTest.java
echo y > docs/ops/b.md; git add docs; out=$(pick)
check "a page whose name a test only mentions: no module" "" "$(names "$out")"

fixture; put machine-agent/x.go; out=$(pick)
check "agent only: no module" "" "$(names "$out")"
check "agent only: the agent job" true "$(agent "$out")"

fixture; put docker/compose.yaml; out=$(pick)
check "a docker/ file: every module" "$ALL" "$(names "$out")"

fixture; put docker/check-docs.sh; put docker/check-copies-guards.sh; out=$(pick)
check "only the check scripts of docker/: no module" "" "$(names "$out")"
fixture; put docker/check-docs.sh; put docker/smoke.sh; out=$(pick)
check "a check script beside another docker/ file: every module" "$ALL" "$(names "$out")"

fixture; put newthing/x; out=$(pick)
check "a path no rule names: every module" "$ALL" "$(names "$out")"

split() { # split <module> <class path under src/test/java>...: a new fixture with that slow module and these files
  local m=$1 f; shift
  fixture; mod "$m"; git add .gitmodules; git commit -qm split; BASE=$(git rev-parse HEAD)
  for f; do
    mkdir -p "api/$m/src/test/java/$(dirname "$f")"
    case $f in *Base*) echo "public abstract class $(basename "$f") {}" ;; *) echo "class $(basename "$f") {}" ;; esac > "api/$m/src/test/java/$f.java"
  done
  move "$m"
}
listed() { grep -o -e '-Dit.test=[^ "]*' <<< "$1" | cut -d= -f2 | tr ',' '\n' | sort | paste -sd';' -; }

split deployment-service a/AIT a/BIT a/CIT a/DIT b/EIT b/FIT b/GIT a/BaseIT a/FooTest a/Helper; out=$(pick)
check "a slow service: one job for the unit tests, three for the integration tests" \
  "deployment-service unit;deployment-service it 1;deployment-service it 2;deployment-service it 3" "$(names "$out")"
check "the unit job runs no integration test" "test -pl api/deployment-service -am" "$(args "$out" "deployment-service unit")"
check "an integration job runs no unit test" \
  "verify -pl api/deployment-service -am -Dtest=NoUnitTest -Dsurefire.failIfNoSpecifiedTests=false -Dit.test=a.AIT,a.DIT,b.GIT -Dfailsafe.failIfNoSpecifiedTests=false" \
  "$(args "$out" "deployment-service it 1")"
check "every integration class exactly once, no base class" "a.AIT;a.BIT;a.CIT;a.DIT;b.EIT;b.FIT;b.GIT" "$(listed "$out")"

split inference-service a/AIT a/BIT; out=$(pick)
check "fewer classes than jobs: no job with an empty list (it would run them all)" \
  "inference-service unit;inference-service it 1;inference-service it 2" "$(names "$out")"

# the stack job (the smoke test against the real services): docker/, a pom.xml, a src/main/resources file or a library module
stack() { grep -o '"stack":[a-z]*' <<< "$1" | cut -d: -f2; }
inner() { # inner <module> <file>...: the module is a repository of its own; BASE points at its first commit, the change moves it to one with these files
  local m=$1 f g=(git -C "api/$1" -c user.email=t@t -c user.name=t -c core.autocrlf=false); shift
  git -C "api/$m" init -q; "${g[@]}" add pom.xml; "${g[@]}" commit -qm one
  git update-index --cacheinfo "160000,$("${g[@]}" rev-parse HEAD),api/$m"; git commit -qm one; BASE=$(git rev-parse HEAD)
  for f; do mkdir -p "api/$m/$(dirname "$f")"; echo y >> "api/$m/$f"; "${g[@]}" add "$f"; done
  "${g[@]}" commit -qm two; git update-index --cacheinfo "160000,$("${g[@]}" rev-parse HEAD),api/$m"
}
fixture; inner billing-service src/main/java/A.java src/test/resources/x.yaml; out=$(pick)
check "plain Java and test files of a service: no stack" "billing-service|false" "$(names "$out")|$(stack "$out")"
fixture; inner billing-service src/main/resources/application.yaml; out=$(pick)
check "a src/main/resources file of a module: the stack" true "$(stack "$out")"
fixture; inner billing-service pom.xml; out=$(pick)
check "the pom.xml of a module: the stack" true "$(stack "$out")"
fixture; inner billing src/main/java/A.java; out=$(pick)
check "a library module: the stack" true "$(stack "$out")"
fixture; move billing-service; out=$(pick)
check "a module whose change cannot be read: the stack" true "$(stack "$out")"
fixture; put pom.xml; out=$(pick)
check "the root pom.xml: the stack" true "$(stack "$out")"
fixture; put docker/compose.yaml; out=$(pick)
check "a docker/ file: the stack" true "$(stack "$out")"
fixture; put docker/check-sim-disconnect.sh; out=$(pick)
check "a check script of docker/: the stack, which runs one of them" true "$(stack "$out")"
fixture; put docs/a/b.md; put machine-agent/x.go; out=$(pick)
check "docs and agent only: no stack" false "$(stack "$out")"

# the script's own guard: a copy that deals wrongly must refuse to answer
split deployment-service a/AIT a/BIT a/CIT a/DIT
sed 's|i % n|i % (n + 1)|g' "$S" > "$T/broken.sh"; git commit -qm change; err=$(bash "$T/broken.sh" "$BASE" HEAD 2>&1 >/dev/null)
check "a class left out of the jobs: the script fails" "1|yes" "$?|$(grep -q 'exactly once' <<< "$err" && echo yes)"

fixture; rm api/billing/pom.xml; move gateway-service; pick > /dev/null 2>&1
check "a module that is not checked out: refused" 1 $?

# ---- ci: every module of the root pom and every integration test class of it is in exactly one job of ci.yaml

# falls_out <script>: for the superproject in $PWD, prints every module of the root pom and every integration test class that is not in
# exactly one of the jobs that the matrix of ci.yaml lists, and fails then. A library that -am builds again does not count.
falls_out() {
  local a c f m pl job jobs
  : > "$T/ran"; : > "$T/there"
  IFS=, read -r -a jobs <<< "$(sed -nE 's/^[[:space:]]*job: \[(.*)\]\r?$/\1/p' .github/workflows/ci.yaml)"
  for job in "${jobs[@]}"; do
    a=$(bash "$1" ci "${job# }" 2>&1) || { echo "$a"; return 1; }
    pl=${a#*-pl }; pl=${pl%% *}
    for m in ${pl//,/ }; do
      [[ $a == *-Dtest=NoUnitTest* ]] || echo "$m unit"
      [[ $a != verify\ * || $a == *-Dit.test=* ]] || echo "$m all"      # only verify runs integration tests
    done >> "$T/ran"
    if [[ $a == *-Dit.test=* ]]; then c=${a#*-Dit.test=}; c=${c%% *}; for c in ${c//,/ }; do echo "$pl $c"; done >> "$T/ran"; fi
  done
  for m in $(sed -nE 's#.*<module>([^<]+)</module>.*#\1#p' pom.xml); do
    [ -f "$m/pom.xml" ] || { echo "$m is not checked out"; return 1; }
    echo "$m unit" >> "$T/there"
    [ -d "$m/src/test/java" ] || continue
    while IFS= read -r f; do
      c=${f##*/}
      [[ $(< "$f") =~ abstract[[:space:]]+class[[:space:]]+${c%.java}([^A-Za-z0-9_]|$) ]] && continue
      c=${f#"$m/src/test/java/"}; c=${c%.java}
      echo "$m ${c//\//.}" >> "$T/there"
    done < <(find "$m/src/test/java" \( -name '*IT.java' -o -name 'IT*.java' -o -name '*ITCase.java' \))
  done
  awk 'FILENAME == ARGV[1] { ran[$0]++; next }
       { n = ran[$0] + 0; if ($2 != "unit") n += ran[$1 " all"]
         if (n != 1) { print $1 ": " ($2 == "unit" ? "its unit tests are" : $2 " is") " in " n " jobs"; bad = 1 } }
       END { exit bad }' "$T/ran" "$T/there"
}
seen() { falls_out "$2" | grep -q -x -F "$1" && echo yes; }

ci_fixture() { # a new superproject as ci.yaml sees it: a root pom, the list of its jobs and integration test classes
  fixture
  local m f
  for m in account-service deployment-service inference-service; do mod "$m"; done
  { echo "<project><modules>"; sed -n 's|.*path = \(.*\)|<module>\1</module>|p' .gitmodules; echo "</modules></project>"; } > pom.xml
  mkdir -p .github/workflows
  echo "        job: [inference-service unit, inference-service it 1, inference-service it 2, deployment-service, gateway-service, rest 1, rest 2]" > .github/workflows/ci.yaml
  for f in inference-service/a/AIT inference-service/a/BIT inference-service/a/CIT deployment-service/a/DIT account-service/a/EIT; do
    m=${f%%/*}; f=api/$m/src/test/java/${f#*/}; mkdir -p "$(dirname "$f")"; echo "class $(basename "$f") {}" > "$f.java"
  done
}

ci_fixture; out=$(bash "$S" ci)
check "ci: its jobs" "inference-service unit;inference-service it 1;inference-service it 2;deployment-service;gateway-service;rest 1;rest 2" "$(names "$out")"
check "ci: the Maven arguments of one job" \
  "verify -pl api/inference-service -am -Dtest=NoUnitTest -Dsurefire.failIfNoSpecifiedTests=false -Dit.test=a.AIT,a.CIT -Dfailsafe.failIfNoSpecifiedTests=false" \
  "$(bash "$S" ci "inference-service it 1")"
check "ci: the other modules dealt out to two jobs, the services first" \
  "verify -pl api/account-service,api/billing-service,api/auth -am|verify -pl api/auth-service,api/account,api/billing -am" \
  "$(bash "$S" ci "rest 1")|$(bash "$S" ci "rest 2")"
bash "$S" ci nothing > /dev/null 2>&1; check "ci: a job it does not have: refused" 1 $?
check "ci: nothing falls out" "" "$(falls_out "$S")"
sed 's#^    classes+=#    [[ $c == */BIT ]] || classes+=#' "$S" > "$T/noclass.sh"
check "a class left out of the lists is seen" yes "$(seen "api/inference-service: a.BIT is in 0 jobs" "$T/noclass.sh")"
sed 's#case $m in inference-service#case $m in billing|inference-service#' "$S" > "$T/nomodule.sh"
check "a module left out of the jobs is seen" yes "$(seen "api/billing: its unit tests are in 0 jobs" "$T/nomodule.sh")"
sed -i 's/rest 1, rest 2/rest 1, rest 2, inference-service it 1/' .github/workflows/ci.yaml
check "a class in two jobs is seen" yes "$(seen "api/inference-service: a.AIT is in 2 jobs" "$S")"
ci_fixture; sed -i 's/, rest 2\]/]/' .github/workflows/ci.yaml
check "a job gone from ci.yaml's list is seen" yes "$(seen "api/auth-service: its unit tests are in 0 jobs" "$S")"
ci_fixture; mkdir -p tools/x; echo '<project/>' > tools/x/pom.xml; sed -i 's|</modules>|<module>tools/x</module>\n</modules>|' pom.xml
check "a module of the root pom outside api/ is seen" yes "$(seen "tools/x: its unit tests are in 0 jobs" "$S")"

cd "$(dirname "$S")/.." || exit 1
check "this tree: every module and integration test class in exactly one job of ci.yaml" "" "$(falls_out "$S")"

[ $bad = 0 ] && echo "pick-modules: all cases passed"
exit $bad
