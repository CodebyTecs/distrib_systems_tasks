#!/usr/bin/env sh
set -eu

URL="${REST_URL:-http://127.0.0.1:8130/shipments/}"

for concurrency in 1 10 100 200 500; do
  requests=1000
  if [ "$concurrency" -ge 200 ]; then
    requests=2000
  fi
  ab -n "$requests" -c "$concurrency" "$URL"
done
