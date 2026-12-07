#!/usr/bin/env bash
set -euo pipefail

if [ "$#" != 2 ]; then
  echo "usage: $0 <api-base-url> <web-port>" >&2
  exit 2
fi

api=$1
web_port=$2
driver=${CHROMEDRIVER:-$(command -v chromedriver || true)}
time_limit=$(command -v gtimeout || command -v timeout || true)
[ -x "$driver" ] || { echo "stories: missing chromedriver (set CHROMEDRIVER)" >&2; exit 2; }
[ -n "$time_limit" ] || { echo "stories: missing GNU timeout (install coreutils)" >&2; exit 2; }

work=$(mktemp -d)
driver_port=$(python3 -c 'import socket; s=socket.socket(); s.bind(("127.0.0.1",0)); print(s.getsockname()[1])')
"$driver" --port="$driver_port" >"$work/chromedriver.log" 2>&1 &
driver_pid=$!
cleanup() {
  local status=$?
  kill "$driver_pid" 2>/dev/null || true
  wait "$driver_pid" 2>/dev/null || true
  if [ "$status" != 0 ]; then
    tail -n 50 "$work/chromedriver.log" >&2
  fi
  rm -rf "$work"
}
trap cleanup EXIT
trap 'exit 130' INT TERM

for _ in $(seq 30); do
  curl -fsS "http://127.0.0.1:$driver_port/status" >/dev/null 2>&1 && break
  sleep 1
done
curl -fsS "http://127.0.0.1:$driver_port/status" >/dev/null

cd "$(dirname "$0")/../apps/app"
for story in integration_test/*_test.dart; do
  echo "stories: $story"
  start=$SECONDS
  status=0
  "$time_limit" --kill-after=10s 150s flutter drive -d web-server --headless \
    --driver-port="$driver_port" --web-port="$web_port" \
    --dart-define=API_URL="$api" --dart-define=OTEL=false \
    --driver=test_driver/integration_test.dart --target="$story" || status=$?
  echo "stories: $story finished in $((SECONDS - start))s (exit $status)"
  [ "$status" = 0 ] || exit "$status"
done
