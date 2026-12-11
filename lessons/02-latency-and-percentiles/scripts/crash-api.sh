#!/bin/sh
# Simulates a crash of the API: the process dies at once, with no warning
# and no graceful shutdown (signal 9, SIGKILL).
#
# Why not "docker compose kill api"? Docker treats that as a stop that a
# person asked for, so it does not apply the restart policy. A real crash
# comes from inside the machine. This script does the same: a helper
# container that can see the processes of the Docker host kills the API
# process by its process id.
set -eu

container="shortener-02-api-1"
pid="$(docker inspect --format '{{.State.Pid}}' "$container")"

if [ "$pid" = "0" ]; then
    echo "the API container is not running" >&2
    exit 1
fi

docker run --rm --pid host alpine:3 kill -9 "$pid"
echo "killed the API process (pid $pid on the Docker host)"
