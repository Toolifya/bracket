#!/usr/bin/env bash
# One-shot Google Cloud Shell bootstrap for the bracket load test.
#
#   tar -xzf bracket-cloudshell.tar.gz -C ~/bracket
#   cd ~/bracket
#   ./benchmarks/loadtest/cloudshell.sh
#
# Environment:
#   CONNECTIONS=50  DURATION=5s  (Cloud Shell has few vCPUs; keep these small)
#   BOMBARDIER=/path/to/bombardier
set -euo pipefail

SCRIPT_DIR=$(cd "$(dirname "$0")" && pwd)
ROOT=$(cd "$SCRIPT_DIR/../.." && pwd)
cd "$ROOT"

# Let Go download the toolchain required by go.mod when Cloud Shell ships an
# older Go release.
export GOTOOLCHAIN=auto

if ! command -v go >/dev/null 2>&1; then
  echo "go not found; install Go 1.24+ first" >&2
  exit 1
fi
echo "go: $(go version)"

# shellcheck source=./lib.sh
source "$SCRIPT_DIR/lib.sh"

if ! BOMBARDIER=$(find_bombardier); then
  echo "installing bombardier (external benchmark tool; not a project dependency)"
  if [ -z "${GOBIN:-}" ]; then
    GOBIN="$HOME/.local/bin"
  fi
  case "$GOBIN" in
    /*) ;;
    *) GOBIN="$PWD/$GOBIN" ;;
  esac
  mkdir -p "$GOBIN"
  export GOBIN
  go install github.com/codesenberg/bombardier@latest
  BOMBARDIER="$GOBIN/bombardier"
fi
export BOMBARDIER

CONNECTIONS=${CONNECTIONS:-50}
DURATION=${DURATION:-5s}
export CONNECTIONS DURATION

echo "bombardier: $("$BOMBARDIER" --version 2>&1 | head -1)"
echo "cloud shell profile: $(nproc) vCPU, $(go env GOOS)/$(go env GOARCH)"
echo

./benchmarks/loadtest/run.sh | tee benchmarks/loadtest/results.txt

echo
echo "results saved to benchmarks/loadtest/results.txt"
