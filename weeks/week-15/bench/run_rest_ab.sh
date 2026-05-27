#!/usr/bin/env sh
set -eu

URL="${REST_URL:-http://localhost:8247/api/sessions}"
PAYLOAD="${PAYLOAD:-bench/rest_payload.json}"

for concurrency in 1 10 100; do
  ab -n 1000 -c "$concurrency" -p "$PAYLOAD" -T "application/json" "$URL"
done
