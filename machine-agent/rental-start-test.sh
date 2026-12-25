#!/usr/bin/env bash
# rental-start-test.sh: where the rental image keeps Docker's data, with and without a volume of its own, and how the agent is started. It runs the real rental-start.sh in a
# temporary folder with stand-ins for everything it starts: no Docker, no root, no image. The Go tests run it (rental_start_test.go).
#   bash machine-agent/rental-start-test.sh
set -euo pipefail
cd "$(dirname "$0")"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
mkdir "$tmp/bin" "$tmp/libexec"
fail() { echo "FAIL: $1"; exit 1; }
stand() { printf '#!/bin/sh\n%s\n' "$2" > "$tmp/bin/$1"; chmod +x "$tmp/bin/$1"; }
stand ssh-keygen ':'
stand sshd ':'
stand dockerd 'echo "$*" > "$T/dockerd.args"'
stand docker '[ "$1" != info ] || test -s "$T/dockerd.args"'
stand mountpoint '[ "$*" = "-q /workspace" ] && [ "$MOUNTED" = yes ]'
stand ../libexec/docker-init 'echo "$*" > "$T/init.args"; shift; exec "$@"'
stand machine-agent 'echo "$AGENT_CACHE_DIR $AGENT_PULL_AT_START $AGENT_KEY" > "$T/agent.env"'
# the script's own absolute paths, moved into the temporary folder
sed -e "s#/usr/libexec/docker/#$tmp/libexec/#; s#/root/.ssh#$tmp/ssh#g; s#/run/sshd#$tmp/run#g; s#/usr/sbin/sshd#sshd#; s#/var/log/#$tmp/#g; s#/machine-agent\$#machine-agent#" \
  rental-start.sh > "$tmp/start.sh"

# the data root that is expected, with /workspace a mount of its own (yes) or not (no)
starts() {
  rm -f "$tmp/dockerd.args" "$tmp/init.args" "$tmp/agent.env"
  out=$(T=$tmp MOUNTED=$1 AGENT_KEY=invented-key PATH="$tmp/bin:$PATH" sh "$tmp/start.sh" 2>&1) || fail "mounted=$1: the script did not reach the agent: $out"
  [[ $(cat "$tmp/dockerd.args") == "--data-root $2" ]] || fail "mounted=$1: dockerd was started with '$(cat "$tmp/dockerd.args")', not --data-root $2"
  [[ $(cat "$tmp/init.args" 2>/dev/null) == "-- machine-agent" ]] || fail "mounted=$1: the agent is not started as '/usr/libexec/docker/docker-init -- /machine-agent'"
  [[ $(cat "$tmp/agent.env") == "$2/volumes/carmona-hf-cache/_data 1 invented-key" ]] || fail "mounted=$1: the agent's environment holds $(cat "$tmp/agent.env")"
  [[ $out == *"rental-start: docker keeps its data in $2"* ]] || fail "mounted=$1: no line says where docker keeps its data: $out"
}
starts yes /workspace/docker
starts no /var/lib/docker

echo "  SUCCESS: docker keeps its data on the volume when there is one, else where it always did, and the agent measures that disk and starts under docker-init"
