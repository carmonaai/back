#!/bin/sh
# The entry of the rental image: start sshd, then dockerd, wait until it answers, then become the agent. Everything the agent needs comes
# from the environment of the template (AGENT_*); this script prints no environment and holds no secret.
set -eu

# sshd first, so that a slow or broken dockerd does not delay the provider's SSH check. The host keys are new in every container,
# and the provider writes the key that may log in into /root/.ssh/authorized_keys.
mkdir -p /root/.ssh /run/sshd
chmod 700 /root/.ssh
ssh-keygen -A
env -u AGENT_KEY /usr/sbin/sshd -E /var/log/sshd.log

env -u AGENT_KEY dockerd >/var/log/dockerd.log 2>&1 &

i=0
until docker info >/dev/null 2>&1; do
  i=$((i + 1))
  if [ "$i" -ge 60 ]; then
    echo "rental-start: dockerd did not answer within 60 s" >&2
    exit 1
  fi
  sleep 1
done

# the model cache is a docker volume, so the agent's free-space check must measure the disk that holds it
docker volume create carmona-hf-cache >/dev/null
export AGENT_CACHE_DIR=/var/lib/docker/volumes/carmona-hf-cache/_data

# pull the engine image now, while the model downloads; the template allows exactly one
export AGENT_PULL_AT_START=1

exec /machine-agent
