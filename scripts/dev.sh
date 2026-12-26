#!/bin/sh
set -eu

ROOT=$(cd "$(dirname "$0")/.." && pwd)
cd "$ROOT"

if [ ! -f .env ]; then
  echo "dev: .env belum ada. Jalankan: cp .env.example .env lalu isi SESSION_SECRET." >&2
  exit 1
fi

set -a
# shellcheck disable=SC1091
. ./.env
set +a

DOCKER_BIN="${DOCKER:-}"
if [ -z "$DOCKER_BIN" ]; then
  if command -v docker >/dev/null 2>&1; then
    DOCKER_BIN=$(command -v docker)
  elif [ -x /Applications/Docker.app/Contents/Resources/bin/docker ]; then
    DOCKER_BIN=/Applications/Docker.app/Contents/Resources/bin/docker
  fi
fi
if [ -z "$DOCKER_BIN" ]; then
  echo "dev: docker tidak ditemukan." >&2
  exit 1
fi
export DOCKER="$DOCKER_BIN"

for tool in go pnpm curl; do
  if ! command -v "$tool" >/dev/null 2>&1; then
    echo "dev: $tool tidak ditemukan di PATH." >&2
    exit 1
  fi
done

API_PORT="${PORT:-8080}"
WEB_PORT=3000
API_BIN="${TMPDIR:-/tmp}/pmsm-api-dev-$$"
API_PID=""
WEB_PID=""

cleanup() {
  status=$?
  trap - EXIT INT TERM
  if [ -n "$API_PID" ]; then
    kill "$API_PID" 2>/dev/null || true
  fi
  if [ -n "$WEB_PID" ]; then
    kill "$WEB_PID" 2>/dev/null || true
  fi
  if [ -n "$API_PID" ]; then
    wait "$API_PID" 2>/dev/null || true
  fi
  if [ -n "$WEB_PID" ]; then
    wait "$WEB_PID" 2>/dev/null || true
  fi
  rm -f "$API_BIN"
  exit "$status"
}
trap cleanup EXIT INT TERM

port_busy() {
  command -v lsof >/dev/null 2>&1 && lsof -nP -iTCP:"$1" -sTCP:LISTEN >/dev/null 2>&1
}

if port_busy "$API_PORT"; then
  echo "dev: port $API_PORT sudah dipakai. Matikan proses tersebut terlebih dahulu." >&2
  exit 1
fi
if port_busy "$WEB_PORT"; then
  echo "dev: port $WEB_PORT sudah dipakai. Matikan proses tersebut terlebih dahulu." >&2
  exit 1
fi

echo "==> Database"
make db-up

echo "==> Migrasi"
make migrate-up

if [ "${SEED:-0}" = "1" ]; then
  echo "==> Seed data demo"
  make seed
fi

if [ ! -x "$ROOT/web/node_modules/.bin/next" ]; then
  echo "==> Install dependency web"
  (cd "$ROOT/web" && pnpm install --frozen-lockfile)
fi

echo "==> Build API"
(cd "$ROOT/api" && go build -o "$API_BIN" ./cmd/api)

echo "==> Start API http://localhost:${API_PORT}"
"$API_BIN" &
API_PID=$!

ready=0
i=0
while [ "$i" -lt 60 ]; do
  if ! kill -0 "$API_PID" 2>/dev/null; then
    echo "dev: API berhenti sebelum siap." >&2
    exit 1
  fi
  if curl -fsS --max-time 1 "http://localhost:${API_PORT}/readyz" >/dev/null 2>&1; then
    ready=1
    break
  fi
  i=$((i + 1))
  sleep 0.5
done
if [ "$ready" -ne 1 ]; then
  echo "dev: API tidak siap dalam 30 detik." >&2
  exit 1
fi

echo "==> Start web http://localhost:${WEB_PORT}"
(cd "$ROOT/web" && exec ./node_modules/.bin/next dev -p "$WEB_PORT") &
WEB_PID=$!

echo "Aplikasi berjalan: API http://localhost:${API_PORT} | Web http://localhost:${WEB_PORT}"
echo "Tekan Ctrl+C untuk menghentikan API dan web (container database tetap hidup)."

while kill -0 "$API_PID" 2>/dev/null && kill -0 "$WEB_PID" 2>/dev/null; do
  sleep 1
done

if ! kill -0 "$API_PID" 2>/dev/null; then
  echo "dev: API berhenti; menghentikan web." >&2
else
  echo "dev: web berhenti; menghentikan API." >&2
fi
exit 1
