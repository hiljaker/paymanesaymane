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

for tool in go pnpm curl lsof; do
  if ! command -v "$tool" >/dev/null 2>&1; then
    echo "dev: $tool tidak ditemukan di PATH." >&2
    exit 1
  fi
done

API_PORT_BASE="${API_PORT:-${PORT:-8080}}"
WEB_PORT_BASE="${WEB_PORT:-3000}"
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
  lsof -nP -iTCP:"$1" -sTCP:LISTEN >/dev/null 2>&1
}

pick_port() {
  _start=$1
  _exclude=${2:-}
  _port=$_start
  _limit=$((_start + 50))
  while [ "$_port" -lt "$_limit" ]; do
    if [ "$_port" != "$_exclude" ] && ! port_busy "$_port"; then
      printf '%s\n' "$_port"
      return 0
    fi
    _port=$((_port + 1))
  done
  return 1
}

if ! API_PORT="$(pick_port "$API_PORT_BASE")"; then
  echo "dev: tidak ada port API kosong mulai dari $API_PORT_BASE." >&2
  exit 1
fi
if ! WEB_PORT="$(pick_port "$WEB_PORT_BASE" "$API_PORT")"; then
  echo "dev: tidak ada port web kosong mulai dari $WEB_PORT_BASE." >&2
  exit 1
fi

if [ "$API_PORT" != "$API_PORT_BASE" ]; then
  echo "dev: port API $API_PORT_BASE terpakai, memakai $API_PORT." >&2
fi
if [ "$WEB_PORT" != "$WEB_PORT_BASE" ]; then
  echo "dev: port web $WEB_PORT_BASE terpakai, memakai $WEB_PORT." >&2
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
PORT="$API_PORT" \
APP_BASE_URL="http://localhost:${WEB_PORT}" \
ALLOWED_ORIGINS="${ALLOWED_ORIGINS:-},http://localhost:${WEB_PORT}" \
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
(cd "$ROOT/web" && export NEXT_PUBLIC_API_URL="http://localhost:${API_PORT}" && exec ./node_modules/.bin/next dev -p "$WEB_PORT") &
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
