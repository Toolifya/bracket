#!/usr/bin/env bash
# Runs the bracket loadtest target and benchmarks it with bombardier.
# Works locally and in Google Cloud Shell.
#
#   ./benchmarks/loadtest/run.sh
#
# Environment:
#   CONNECTIONS=200  DURATION=8s  ADDR=127.0.0.1:18099
#   BOMBARDIER=/path/to/bombardier
set -euo pipefail

SCRIPT_DIR=$(cd "$(dirname "$0")" && pwd)
ROOT=$(cd "$SCRIPT_DIR/../.." && pwd)
BIN="${TMPDIR:-/tmp}/bracket-loadtest"
LOG="${TMPDIR:-/tmp}/bracket-loadtest.log"
ADDR=${ADDR:-127.0.0.1:18099}
CONNECTIONS=${CONNECTIONS:-200}
DURATION=${DURATION:-8s}

cd "$ROOT"

# shellcheck source=./lib.sh
source "$SCRIPT_DIR/lib.sh"

if ! BOMBARDIER=$(find_bombardier); then
  echo "bombardier not found. Install it with:" >&2
  echo "  go install github.com/codesenberg/bombardier@latest" >&2
  exit 1
fi

echo "building loadtest target"
go build -o "$BIN" ./benchmarks/loadtest

CORES=$(nproc 2>/dev/null || echo 1)
SERVER_PREFIX=()
CLIENT_PREFIX=()
if [ "$CORES" -ge 4 ] && command -v taskset >/dev/null 2>&1; then
  HALF=$((CORES / 2))
  SERVER_PREFIX=(taskset -c "0-$((HALF - 1))")
  CLIENT_PREFIX=(taskset -c "$HALF-$((CORES - 1))")
  echo "cpu split: server 0-$((HALF - 1)), bombardier $HALF-$((CORES - 1))"
else
  echo "cpu split: shared ($CORES core(s), no taskset split)"
fi

"${SERVER_PREFIX[@]}" env ADDR="$ADDR" "$BIN" >"$LOG" 2>&1 &
SERVER_PID=$!
cleanup() {
  kill "$SERVER_PID" 2>/dev/null || true
  wait "$SERVER_PID" 2>/dev/null || true
}
trap cleanup EXIT

for _ in $(seq 1 100); do
  if curl -fsS "http://$ADDR/health" >/dev/null 2>&1; then
    break
  fi
  sleep 0.1
done
if ! curl -fsS "http://$ADDR/health" >/dev/null 2>&1; then
  echo "loadtest target did not start; log:" >&2
  cat "$LOG" >&2
  exit 1
fi

echo "bombardier: $("$BOMBARDIER" --version 2>&1 | head -1)"
echo "target: http://$ADDR  connections=$CONNECTIONS duration=$DURATION"

run() {
  local label=$1
  shift
  echo
  echo "=== $label ==="
  "${CLIENT_PREFIX[@]}" "$BOMBARDIER" "$@" \
    -c "$CONNECTIONS" -d "$DURATION" -l -p r --fasthttp
}

run "GET /health" "http://$ADDR/health"
run "GET /health + gzip" -H 'Accept-Encoding: gzip' "http://$ADDR/health"
run "GET /users/42" "http://$ADDR/users/42"
run "GET /search?q=ada&page=2" "http://$ADDR/search?q=ada&page=2"
run "GET /static/app.css" "http://$ADDR/static/app.css"
run "POST /echo" -m POST -b '{"name":"ada","email":"ada@example.com"}' \
  -H 'Content-Type: application/json' "http://$ADDR/echo"
run "GET /metrics" "http://$ADDR/metrics"
