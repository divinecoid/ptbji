#!/usr/bin/env bash
# Starts everything for local development: PostgreSQL (project-local cluster),
# the MOCK vision service, the backend and the web dev server.
# Stop with Ctrl+C. Delete deploy/.local and data/ to start from scratch.
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
LOCAL="$ROOT/deploy/.local"
PGDATA="$LOCAL/pgdata"
SOCK="$LOCAL/sock"
ENVFILE="$ROOT/deploy/.env"

mkdir -p "$SOCK" "$LOCAL/bin" "$ROOT/data"
chmod 700 "$SOCK"

for tool in go python3 npm initdb pg_ctl psql createdb openssl; do
  command -v "$tool" >/dev/null || { echo "Perlu '$tool' di PATH" >&2; exit 1; }
done
[ -d "$ROOT/web/node_modules" ] || { echo "Jalankan dulu: (cd web && npm install)" >&2; exit 1; }

# Random supervisor PIN, generated once and kept out of version control.
if [ ! -f "$ENVFILE" ]; then
  pin() { printf '%06d' $((0x$(openssl rand -hex 4) % 1000000)); }
  (umask 077; printf 'SUPERVISOR_PIN=%s\n' "$(pin)" >"$ENVFILE")
  echo "PIN supervisor dibuat di deploy/.env"
fi
set -a; source "$ENVFILE"; set +a

# Database listens on a private Unix socket only, not on the network.
[ -f "$PGDATA/PG_VERSION" ] || initdb -D "$PGDATA" -U ptbji --auth=trust -E UTF8 --locale=C >/dev/null
STARTED_PG=0
if ! pg_ctl -D "$PGDATA" status >/dev/null 2>&1; then
  # LC_ALL=C: on macOS postgres fails to start without a valid locale.
  LC_ALL=C pg_ctl -D "$PGDATA" -l "$LOCAL/postgres.log" -w \
    -o "-p 5433 -c listen_addresses='' -c unix_socket_directories='$SOCK'" start >/dev/null
  STARTED_PG=1
fi

PIDS=()
cleanup() {
  trap - EXIT INT TERM
  for p in "${PIDS[@]:-}"; do [ -n "$p" ] && kill "$p" 2>/dev/null || true; done
  [ "$STARTED_PG" = 1 ] && pg_ctl -D "$PGDATA" -m fast stop >/dev/null 2>&1 || true
}
trap cleanup EXIT INT TERM

psql -h "$SOCK" -p 5433 -U ptbji -d postgres -tAc "SELECT 1 FROM pg_database WHERE datname='ptbji'" | grep -q 1 ||
  createdb -h "$SOCK" -p 5433 -U ptbji ptbji

export DATABASE_URL="host=$SOCK port=5433 user=ptbji dbname=ptbji"
export DATA_DIR="$ROOT/data"
export PHOTO_DIR="$ROOT/foto"
export VISION_URL="http://127.0.0.1:8090"
export SEED_DEMO="${SEED_DEMO:-1}"
# Demo-sized training requirements. Production defaults are 200 / 50 / 2.
export MIN_TRAIN_IMAGES="${MIN_TRAIN_IMAGES:-10}"
export MIN_TEST_IMAGES="${MIN_TEST_IMAGES:-5}"
export MIN_TRAIN_SESSIONS="${MIN_TRAIN_SESSIONS:-1}"

(cd "$ROOT/backend" && go build -o "$LOCAL/bin/server" ./cmd/server)

python3 "$ROOT/vision/mock_service.py" & PIDS+=($!)
(cd "$ROOT/backend" && exec "$LOCAL/bin/server") & PIDS+=($!)
(cd "$ROOT/web" && exec ./node_modules/.bin/vite) & PIDS+=($!)

# Exit as soon as any service stops (macOS bash 3.2 has no 'wait -n').
while true; do
  for p in "${PIDS[@]}"; do
    kill -0 "$p" 2>/dev/null || { echo "Salah satu service berhenti" >&2; exit 1; }
  done
  sleep 1
done
