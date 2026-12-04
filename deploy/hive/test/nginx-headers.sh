#!/usr/bin/env bash
# Runs the web image (nginx.conf baked in) in Docker and checks that the app,
# its static files and the proxied API all carry the security headers, and
# that nginx hides its version. Build the image first, e.g.
#   docker build -f deploy/hive/web.Dockerfile -t matthias-web:test .
#   WEB_IMAGE=matthias-web:test deploy/hive/test/nginx-headers.sh
set -euo pipefail
cd "$(dirname "$0")/.."

WEB_IMAGE="${WEB_IMAGE:?set WEB_IMAGE to the built matthias-web image}"
NGINX_IMAGE="nginx:1.27-alpine"
CURL_IMAGE="curlimages/curl:8.11.1"
name="matthias-nginx-headers-$$"
cleanup() {
  docker rm -f "$name-api" "$name-web" "$name-client" >/dev/null 2>&1 || true
  docker network rm "$name" >/dev/null 2>&1 || true
}
trap cleanup EXIT

docker network create "$name" >/dev/null
docker run -d --name "$name-api" --network "$name" --network-alias api \
  -v "$PWD/test/echo-api.conf:/etc/nginx/conf.d/default.conf:ro" "$NGINX_IMAGE" >/dev/null
docker run -d --name "$name-client" --network "$name" --entrypoint sleep "$CURL_IMAGE" 600 >/dev/null
docker run -d --name "$name-web" --network "$name" "$WEB_IMAGE" >/dev/null
for _ in $(seq 20); do
  docker exec "$name-client" curl -s -o /dev/null "http://$name-web/readyz" && break
  sleep 0.5
done

failures=0
expect() {
  if [[ "$2" == "$3" ]]; then echo "ok   $1"; else echo "FAIL $1: want $3, got $2"; failures=$((failures + 1)); fi
}

# header <path> <name> prints the value of one response header.
header() {
  docker exec "$name-client" curl -s -o /dev/null -D - "http://$name-web$1" |
    tr -d '\r' | awk -v h="$(tr '[:upper:]' '[:lower:]' <<<"$2")" '
      { i = index($0, ": ") }
      i && tolower(substr($0, 1, i - 1)) == h { print substr($0, i + 2) }'
}

csp="default-src 'self'; script-src 'self' 'wasm-unsafe-eval'; style-src 'self' 'unsafe-inline'; img-src 'self' data: blob:; font-src 'self' data:; connect-src 'self'; media-src 'self' blob:; worker-src 'self' blob:; manifest-src 'self'; object-src 'none'; base-uri 'self'; form-action 'self'; frame-ancestors 'none'"

for path in / /index.html /main.dart.js /clients/42 /api/v1/ping /healthz; do
  expect "$path Strict-Transport-Security" "$(header "$path" Strict-Transport-Security)" "max-age=31536000"
  expect "$path Content-Security-Policy" "$(header "$path" Content-Security-Policy)" "$csp"
  expect "$path X-Frame-Options" "$(header "$path" X-Frame-Options)" "DENY"
  expect "$path X-Content-Type-Options" "$(header "$path" X-Content-Type-Options)" "nosniff"
  expect "$path Referrer-Policy" "$(header "$path" Referrer-Policy)" "no-referrer"
  expect "$path Permissions-Policy" "$(header "$path" Permissions-Policy)" \
    "camera=(self), microphone=(self), geolocation=(self), payment=(), usb=()"
  expect "$path Server hides the version" "$(header "$path" Server)" "nginx"
done

for path in / /index.html /main.dart.js /sw.js /manifest.json /clients/42; do
  expect "$path Cache-Control" "$(header "$path" Cache-Control)" "no-cache"
done
for path in /api/v1/ping /healthz; do
  expect "$path leaves Cache-Control to the API" "$(header "$path" Cache-Control)" ""
done

exit "$failures"
