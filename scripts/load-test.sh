#!/bin/sh
set -eu
ROOT=$(cd "$(dirname "$0")/.." && pwd)
cd "$ROOT/api"
exec go run ./cmd/loadtest "$@"
