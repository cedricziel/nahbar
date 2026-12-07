#!/usr/bin/env bash
# Usage: verify.sh [--web] [--unit] [--stories] [--keep]
#   Starts a throwaway Postgres + API outside the working tree, then runs
#   readyz, a login smoke, the security suite and the e2e suite against it.
#   --web   also build the Flutter web app against that API and serve it
#   --unit  also run `go test ./...` against the throwaway database
#   --stories also run the Flutter UI stories in headless Chrome (needs chromedriver)
#   --keep  leave the instance running until Enter is pressed (for manual checks)
set -euo pipefail

WEB=0 UNIT=0 STORIES=0 KEEP=0
for arg in "$@"; do
  case "$arg" in
    --web) WEB=1 ;;
    --unit) UNIT=1 ;;
    --stories) STORIES=1 ;;
    --keep) KEEP=1 ;;
    *) echo "usage: $0 [--web] [--unit] [--stories] [--keep]" >&2; exit 2 ;;
  esac
done

for tool in initdb pg_ctl createdb go curl python3; do
  command -v "$tool" >/dev/null || { echo "verify: missing $tool" >&2; exit 2; }
done
[ "$WEB$STORIES" = 00 ] || command -v flutter >/dev/null || { echo "verify: missing flutter" >&2; exit 2; }
CHROMEDRIVER=${CHROMEDRIVER:-$(command -v chromedriver || true)}
[ "$STORIES" = 0 ] || [ -x "$CHROMEDRIVER" ] || { echo "verify: missing chromedriver (set CHROMEDRIVER)" >&2; exit 2; }

REPO=$(git -C "$(dirname "$0")" rev-parse --show-toplevel)
API_DIR="$REPO/apps/api"
TMP_ROOT=${TMPDIR:-/tmp}
WORK=$(mktemp -d "${TMP_ROOT%/}/matthias-verify.XXXXXX")
PGDATA="$WORK/pgdata"
API_PID="" WEB_PID="" DRIVER_PID=""

cleanup() {
  local status=$?
  set +e
  [ -n "$DRIVER_PID" ] && kill "$DRIVER_PID" 2>/dev/null && wait "$DRIVER_PID" 2>/dev/null
  [ -n "$WEB_PID" ] && kill "$WEB_PID" 2>/dev/null && wait "$WEB_PID" 2>/dev/null
  [ -n "$API_PID" ] && kill "$API_PID" 2>/dev/null && wait "$API_PID" 2>/dev/null
  [ -f "$PGDATA/postmaster.pid" ] && pg_ctl -D "$PGDATA" -m fast -w stop >/dev/null
  if [ "$status" != 0 ] && [ -f "$WORK/api.log" ]; then
    echo "--- last API log lines ---" >&2
    tail -n 50 "$WORK/api.log" >&2
  fi
  rm -rf "$WORK"
  echo "verify: cleaned up $WORK (exit $status)"
}
trap cleanup EXIT
trap 'exit 130' INT TERM

free_port() {
  python3 -c 'import socket; s=socket.socket(); s.bind(("127.0.0.1",0)); print(s.getsockname()[1])'
}

wait_for() {
  for _ in $(seq 60); do curl -sf "$1" >/dev/null && return 0; sleep 1; done
  echo "verify: $1 did not come up" >&2
  return 1
}

# The service reads its time zone from TZ, like production, and sets it on
# every database session.
export TZ="${TZ:-Europe/Berlin}"
echo "verify: time zone $TZ"

PG_PORT=$(free_port)
echo "verify: Postgres on 127.0.0.1:$PG_PORT in $WORK"
initdb -D "$PGDATA" -U matthias --auth=trust -E UTF8 >/dev/null
pg_ctl -D "$PGDATA" -l "$WORK/postgres.log" -w \
  -o "-p $PG_PORT -c listen_addresses=127.0.0.1 -c unix_socket_directories=''" start >/dev/null
createdb -h 127.0.0.1 -p "$PG_PORT" -U matthias matthias

export MIGRATE_DATABASE_URL="postgres://matthias@127.0.0.1:$PG_PORT/matthias?sslmode=disable"
export DATABASE_URL="postgres://matthias_app:matthias_app_dev@127.0.0.1:$PG_PORT/matthias?sslmode=disable"
export APP_DB_PASSWORD=matthias_app_dev
export SEED_DEMO=true
export JWT_SECRET=verify-only-jwt-secret-0123456789abcdef
export UPLOAD_DIR="$WORK/uploads"
# The e2e suite delivers a webhook test event to a receiver on 127.0.0.1.
export WEBHOOK_ALLOW_PRIVATE_TARGETS=true
export WEBHOOK_POLL_INTERVAL=1s
# The publication-deadline stories set the time they are judged at (X-Test-Now).
export TEST_CLOCK=true
export GOFLAGS=-count=1

cd "$API_DIR"
echo "verify: migrate + seed"
go run ./cmd/migrate
go run ./cmd/seed
go build -o "$WORK/api" ./cmd/server

API_PORT=$(free_port)
API="http://127.0.0.1:$API_PORT"
WEB_URL=""
if [ "$WEB" = 1 ]; then
  WEB_PORT=$(free_port)
  WEB_URL="http://127.0.0.1:$WEB_PORT"
fi
STORY_PORT=$(free_port)
PORT=$API_PORT CORS_ORIGINS="${WEB_URL:-http://127.0.0.1},http://localhost:$STORY_PORT" "$WORK/api" >"$WORK/api.log" 2>&1 &
API_PID=$!
wait_for "$API/readyz"
echo "verify: readyz ok at $API"

echo "verify: login smoke"
LOGIN=$(curl -sf -X POST "$API/api/v1/auth/login" -H 'Content-Type: application/json' \
  -d '{"email":"demo@matthias.de","password":"demo1234"}')
[[ "$LOGIN" == *'"token"'* ]] || { echo "verify: login returned no token" >&2; exit 1; }
echo "verify: login ok"

SECURITY_BASE_URL=$API go test -tags security ./internal/securitytest/
E2E_BASE_URL=$API go test -tags e2e ./internal/e2etest/

if [ "$UNIT" = 1 ]; then
  # Under trust auth any password is accepted, so this test cannot pass here.
  TEST_DATABASE_URL=$MIGRATE_DATABASE_URL go test -skip '^TestSetRolePasswordAcceptsAnyCharacters$' ./...
fi

if [ "$WEB" = 1 ]; then
  echo "verify: building Flutter web against $API"
  (cd "$REPO/apps/app" && flutter build web --release --no-web-resources-cdn \
    --dart-define=API_URL="$API/api/v1" -o "$WORK/web" >"$WORK/flutter.log" 2>&1) \
    || { tail -n 50 "$WORK/flutter.log" >&2; exit 1; }
  python3 "$REPO/scripts/serve_spa.py" "$WEB_PORT" "$WORK/web" >/dev/null 2>&1 &
  WEB_PID=$!
  for _ in $(seq 30); do curl -sf -o /dev/null "$WEB_URL/" && break; sleep 1; done
  curl -sf -o /dev/null "$WEB_URL/main.dart.js"
  PREFLIGHT=$(curl -sf -o /dev/null -D - -X OPTIONS "$API/api/v1/auth/login" \
    -H "Origin: $WEB_URL" -H 'Access-Control-Request-Method: POST')
  grep -qi "access-control-allow-origin: $WEB_URL" <<<"$PREFLIGHT" \
    || { echo "verify: API does not allow CORS from $WEB_URL" >&2; exit 1; }
  echo "verify: web app served at $WEB_URL, CORS allows it"
fi

if [ "$STORIES" = 1 ]; then
  DRIVER_PORT=$(free_port)
  "$CHROMEDRIVER" --port="$DRIVER_PORT" >"$WORK/chromedriver.log" 2>&1 &
  DRIVER_PID=$!
  wait_for "http://127.0.0.1:$DRIVER_PORT/status"
  for story in "$REPO"/apps/app/integration_test/*_test.dart; do
    echo "verify: UI stories in ${story#"$REPO"/}"
    (cd "$REPO/apps/app" && flutter drive -d web-server --browser-name=chrome --headless \
      --driver-port="$DRIVER_PORT" --web-port="$STORY_PORT" \
      --dart-define=API_URL="$API/api/v1" --dart-define=OTEL=false \
      --driver=test_driver/integration_test.dart --target="$story")
  done
fi

echo "verify: all checks passed"
if [ "$KEEP" = 1 ]; then
  echo "verify: API $API${WEB_URL:+, web $WEB_URL}; demo@matthias.de / demo1234. Press Enter to tear down."
  read -r _
fi
