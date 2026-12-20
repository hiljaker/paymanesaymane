#!/bin/sh
set -eu
ROOT=$(cd "$(dirname "$0")/.." && pwd)
cd "$ROOT/web"
if [ -z "${E2E_WEB_URL:-}" ]; then
  export E2E_WEB_URL="http://localhost:3000"
fi
pnpm exec playwright test "$@"
