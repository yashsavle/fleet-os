#!/bin/sh
set -eu

image="${1:?usage: docker-pull-retry.sh IMAGE [MAX_ATTEMPTS]}"
max_attempts="${2:-3}"
attempt=1

while ! docker pull "$image"; do
  if [ "$attempt" -ge "$max_attempts" ]; then
    echo "Failed to pull $image after $max_attempts attempts." >&2
    exit 1
  fi

  attempt=$((attempt + 1))
  echo "Registry pull failed; retrying $image (attempt $attempt/$max_attempts)." >&2
  sleep 5
done
