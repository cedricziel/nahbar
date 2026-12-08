#!/usr/bin/env bash
# Opens the web image in headless Chrome, so that the browser, not only the
# header values, judges the security headers:
#
#   app    the app starts and the browser reports no Content-Security-Policy
#          violation while it does
#   frame  a page of another origin that frames the app is blocked
#
# Build the image first, e.g.
#   docker build -f deploy/hive/web.Dockerfile -t nahbar-web:test .
#   WEB_IMAGE=nahbar-web:test deploy/hive/test/nginx-browser.sh app
# CHROME names the browser binary (default: google-chrome).
set -euo pipefail
cd "$(dirname "$0")/.."

mode="${1:?usage: nginx-browser.sh app|frame}"
WEB_IMAGE="${WEB_IMAGE:?set WEB_IMAGE to the built nahbar-web image}"
CHROME="${CHROME:-google-chrome}"
NGINX_IMAGE="nginx:1.27-alpine"
name="matthias-nginx-browser-$$"
work="$(mktemp -d)"
pages_pid=""
cleanup() {
  [[ -z "$pages_pid" ]] || kill "$pages_pid" >/dev/null 2>&1 || true
  docker rm -f "$name-api" "$name-web" >/dev/null 2>&1 || true
  docker network rm "$name" >/dev/null 2>&1 || true
  rm -rf "$work"
}
trap cleanup EXIT

docker network create "$name" >/dev/null
docker run -d --name "$name-api" --network "$name" --network-alias api \
  -v "$PWD/test/echo-api.conf:/etc/nginx/conf.d/default.conf:ro" "$NGINX_IMAGE" >/dev/null
docker run -d --name "$name-web" --network "$name" -p 127.0.0.1::80 "$WEB_IMAGE" >/dev/null
app="http://127.0.0.1:$(docker port "$name-web" 80/tcp | head -1 | sed 's/.*://')"
for _ in $(seq 40); do
  curl -s -o /dev/null "$app/readyz" && break
  sleep 0.5
done

failures=0
expect() {
  if [[ "$2" == "$3" ]]; then echo "ok   $1"; else echo "FAIL $1: want $3, got $2"; failures=$((failures + 1)); fi
}

# browse <url> <dom file> <log file> loads the page with the browser's console
# messages on stderr and waits (in virtual time) for the app to boot.
browse() {
  timeout 120 "$CHROME" --headless=new --disable-gpu --no-sandbox \
    --user-data-dir="$work/profile-$RANDOM" --enable-logging=stderr --v=0 \
    --virtual-time-budget=20000 --dump-dom "$1" >"$2" 2>"$3" || true
}
# violations counts the console messages about a Content-Security-Policy or a
# blocked frame.
violations() { grep -ciE 'Content Security Policy|Refused to|X-Frame-Options' "$1" || true; }

case "$mode" in
app)
  browse "$app/" "$work/dom.html" "$work/console.log"
  expect "the app boots (Flutter's glass pane is in the page)" \
    "$(grep -c 'flt-glass-pane' "$work/dom.html" || true)" "1"
  expect "the browser reports no CSP violation while the app starts" "$(violations "$work/console.log")" "0"
  ;;
frame)
  mkdir "$work/foreign"
  printf '<!doctype html><title>foreign</title><iframe src="%s/"></iframe>\n' "$app" >"$work/foreign/index.html"
  port="$(python3 -c 'import socket; s = socket.socket(); s.bind(("127.0.0.1", 0)); print(s.getsockname()[1])')"
  python3 -m http.server "$port" --bind 127.0.0.1 --directory "$work/foreign" >/dev/null 2>&1 &
  pages_pid=$!
  disown "$pages_pid"
  for _ in $(seq 20); do
    curl -s -o /dev/null "http://127.0.0.1:$port/" && break
    sleep 0.25
  done
  browse "http://127.0.0.1:$port/" "$work/dom.html" "$work/console.log"
  expect "the foreign page itself loaded" "$(grep -c '<title>foreign</title>' "$work/dom.html" || true)" "1"
  blocked="$(grep -F "$app/" "$work/console.log" | grep -cF "frame-ancestors 'none'" || true)"
  expect "the browser blocks the frame by frame-ancestors 'none'" "$([[ "$blocked" -ge 1 ]] && echo yes || echo no)" yes
  ;;
*)
  echo "unknown mode $mode" >&2
  exit 2
  ;;
esac

if ((failures)); then cat "$work/console.log" >&2; fi
exit "$failures"
