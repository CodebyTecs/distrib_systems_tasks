#!/usr/bin/env sh
set -eu

TARGET="${GRPC_TARGET:-localhost:50051}"
PROTO="${PROTO:-../week-08/app/proto/service.proto}"
CALL="${CALL:-sessions.v1.SessionsService.CreateSession}"

for concurrency in 1 10 100; do
  ghz --insecure \
    --proto "$PROTO" \
    --call "$CALL" \
    --total 1000 \
    --concurrency "$concurrency" \
    -d '{"ip":"127.0.0.1"}' \
    "$TARGET"
done
