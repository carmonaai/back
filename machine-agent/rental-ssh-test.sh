#!/usr/bin/env bash
# rental-ssh-test.sh: the ssh server and process 1 of the rental image. It builds the image, puts stand-ins for dockerd, docker and the agent over it and runs the real
# rental-start.sh in two containers with no --privileged and no network. It needs Docker and removes what it made, also on failure.
#   bash machine-agent/rental-ssh-test.sh
set -euo pipefail
export MSYS_NO_PATHCONV=1   # Git Bash on Windows would rewrite the /paths given to docker
cd "$(dirname "$0")"

img=ms42b:check stand=ms42b:standins a=ms42b-a b=ms42b-b
key=invented-agent-key-of-this-test-0123456789
tmp=$(mktemp -d)
trap '{ docker rm -fv "$a" "$b"; docker rmi -f "$stand" "$img"; rm -rf "$tmp"; } >/dev/null 2>&1 || true' EXIT
fail() { echo "FAIL: $1"; exit 1; }

docker build -t "$img" -f Dockerfile.rental .
# sshd is wrapped, under its own name, to record the environment it is given: it writes its process title over its own /proc environ, so that says nothing.
# The stand-in agent (sleep) ends on SIGTERM, as the agent does.
docker build -t "$stand" - <<'EOF'
FROM ms42b:check
RUN printf '#!/bin/sh\nexec sleep 600\n' > /usr/bin/dockerd \
 && printf '#!/bin/sh\nexit 0\n' > /usr/bin/docker \
 && printf '#!/bin/sh\ntouch /tmp/agent-started\nexec sleep 600\n' > /machine-agent \
 && mkdir /opt/real && { mv /usr/sbin/sshd /opt/real/ || true; } \
 && printf '#!/bin/sh\nenv > /tmp/sshd.env\nexec /opt/real/sshd "$@"\n' > /usr/sbin/sshd && chmod 755 /usr/sbin/sshd
EOF
for c in "$a" "$b"; do
  docker run -d --name "$c" --network none -e AGENT_KEY="$key" "$stand" >/dev/null
done
for c in "$a" "$b"; do
  for _ in $(seq 30); do docker exec "$c" test -f /tmp/agent-started && break; sleep 1; done
  docker exec "$c" test -f /tmp/agent-started || { docker logs "$c"; fail "rental-start.sh did not reach the agent"; }
done

# a login with a key of the test, made inside the container, works: what the provider's SSH check does
ssh=(ssh -i /tmp/key -o StrictHostKeyChecking=no -o UserKnownHostsFile=/dev/null -o BatchMode=yes -o LogLevel=ERROR)
session=
if docker exec "$a" sh -c 'ssh-keygen -q -t ed25519 -N "" -f /tmp/key && cat /tmp/key.pub >> /root/.ssh/authorized_keys'; then
  for _ in 1 2 3 4 5; do session=$(docker exec "$a" "${ssh[@]}" root@127.0.0.1 env) && break; sleep 1; done   # sshd binds its port just after it returns
fi
[[ $session == *HOME=/root* ]] || fail "a root login with the test key does not work"
[[ $(docker exec "$a" stat -c %a /root/.ssh) == 700 ]] || fail "/root/.ssh is not mode 700"

# the agent key is not handed on: not to the session, not to sshd
[[ $session != *AGENT_KEY* && $session != *"$key"* ]] || fail "the environment of a session holds the agent key"
given=$(docker exec "$a" cat /tmp/sshd.env)
[[ $given == *PATH=* && $given != *AGENT_KEY* && $given != *"$key"* ]] || fail "sshd was started with the agent key in its environment"

# root by public key and nothing else
out=$(docker exec "$a" "${ssh[@]}" -o PubkeyAuthentication=no -o PreferredAuthentications=password,keyboard-interactive root@127.0.0.1 true 2>&1) && fail "a login without a key worked"
[[ $out == *"Permission denied (publickey)."* ]] || fail "sshd offers more than publickey: $out"
settings=$(docker exec "$a" /usr/sbin/sshd -T)
for s in 'permitrootlogin without-password' 'allowusers root' 'authenticationmethods publickey' 'passwordauthentication no' \
         'kbdinteractiveauthentication no' 'disableforwarding yes' 'x11forwarding no'; do
  grep -qx "$s" <<< "$settings" || fail "sshd -T does not say: $s"
done
out=$(docker exec "$a" "${ssh[@]}" -o ExitOnForwardFailure=yes -R 2222:127.0.0.1:22 root@127.0.0.1 true 2>&1) && fail "a remote forward worked"
[[ $out == *"remote port forwarding failed"* ]] || fail "the remote forward failed for another reason: $out"

# no host key in the image, in no layer of it, and each container has its own
docker save "$img" | tar -x -C "$tmp"
names=$(find "$tmp" -type f -exec sh -c 'for f; do tar -tf "$f" 2>/dev/null; done' _ {} +) || true   # the blobs that are not tars list nothing
[[ $names == *etc/ssh/sshd_config.d/00-carmona.conf* ]] || fail "the layers of the image could not be read"
[[ $names != *etc/ssh/ssh_host_* ]] || fail "a layer of the image holds an ssh host key"
hostkeys() { docker exec "$1" sh -c 'cat /etc/ssh/ssh_host_*_key.pub' | awk '{print $2}'; }
ka=$(hostkeys "$a") kb=$(hostkeys "$b")
[[ -n $ka && $ka != "$kb" ]] || fail "the two containers have the same host keys"

# process 1 is an init and not the agent: a process that lost its parent is taken away when it ends and does not stay as a zombie
[[ $(docker exec "$a" cat /proc/1/comm) == docker-init ]] || fail "process 1 is not docker-init"
orphan=$(docker exec "$a" sh -c 'sleep 1 >/dev/null 2>&1 & echo $!')
for _ in $(seq 10); do docker exec "$a" test -e "/proc/$orphan" || break; sleep 1; done
docker exec "$a" test ! -e "/proc/$orphan" || fail "an ended process that lost its parent stayed: $(docker exec "$a" cat "/proc/$orphan/stat")"

# docker stop: SIGTERM reaches the agent, and its exit code is the container's (143: ended by SIGTERM; 137: killed after the 10 s of grace)
t=$SECONDS
docker stop "$b" >/dev/null
(( SECONDS - t < 8 )) || fail "docker stop took $((SECONDS - t)) s: SIGTERM did not end the agent"
code=$(docker inspect -f '{{.State.ExitCode}}' "$b")
[[ $code == 143 ]] || fail "the container ended with $code, not with the agent's 143"

echo "  SUCCESS: the rental image takes root by public key only, gives the agent key to no session and not to sshd, forwards nothing, makes its host keys at start, and its process 1 is an init that collects ended processes and hands SIGTERM to the agent"
