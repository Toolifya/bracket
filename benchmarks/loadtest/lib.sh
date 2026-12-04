#!/usr/bin/env bash
# Shared helpers for the load-test scripts.

# find_bombardier prints the path to a bombardier binary. It checks, in order:
# $BOMBARDIER, PATH, $GOBIN, and each entry of GOPATH. GOPATH may be a
# colon-separated list (Google Cloud Shell sets it that way), so appending
# "/bin/bombardier" to the raw value is not safe.
find_bombardier() {
  if [ -n "${BOMBARDIER:-}" ] && [ -x "$BOMBARDIER" ]; then
    printf '%s\n' "$BOMBARDIER"
    return 0
  fi
  if command -v bombardier >/dev/null 2>&1; then
    command -v bombardier
    return 0
  fi
  local gobin
  gobin=$(go env GOBIN 2>/dev/null || true)
  if [ -n "$gobin" ] && [ -x "$gobin/bombardier" ]; then
    printf '%s\n' "$gobin/bombardier"
    return 0
  fi
  local gopath dir
  gopath=$(go env GOPATH 2>/dev/null || true)
  if [ -n "$gopath" ]; then
    local IFS=:
    for dir in $gopath; do
      [ -n "$dir" ] || continue
      if [ -x "$dir/bin/bombardier" ]; then
        printf '%s\n' "$dir/bin/bombardier"
        return 0
      fi
    done
  fi
  return 1
}
