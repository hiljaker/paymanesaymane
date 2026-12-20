#!/bin/sh
set -eu

ROOT=$(cd "$(dirname "$0")/.." && pwd)
cd "$ROOT"

if [ -f .env ]; then
  set -a
  # shellcheck disable=SC1091
  . ./.env
  set +a
fi

: "${ENV:=development}"
export ENV
E2E_PORT="${E2E_PORT:-18080}"
BIN="${TMPDIR:-/tmp}/pmsm-e2e-api-$$"
LOG="${TMPDIR:-/tmp}/pmsm-e2e-api-$$.log"

cleanup() {
  if [ -n "${PID:-}" ]; then
    kill "$PID" 2>/dev/null || true
    wait "$PID" 2>/dev/null || true
  fi
  rm -f "$BIN" "$LOG"
}
trap cleanup EXIT INT TERM

(cd api && go build -o "$BIN" ./cmd/api)

PORT="$E2E_PORT" AUTO_MIGRATE=true "$BIN" >"$LOG" 2>&1 &
PID=$!

ready=0
for _ in $(seq 1 60); do
  if curl -fsS "http://localhost:${E2E_PORT}/readyz" >/dev/null 2>&1; then
    ready=1
    break
  fi
  sleep 0.5
done
if [ "$ready" -ne 1 ]; then
  echo "API E2E tidak siap; log server:" >&2
  cat "$LOG" >&2
  exit 1
fi

(
  cd api
  E2E_BASE_URL="http://localhost:${E2E_PORT}" go test -tags=e2e -count=1 -v ./internal/e2e
)
