#!/usr/bin/env bash
# Runs the web image (nginx.conf baked in) in Docker and checks that the app,
# its static files and the proxied API all carry the security headers, and
# that nginx hides its version. Build the image first, e.g.
#   docker build -f deploy/hive/web.Dockerfile -t nahbar-web:test .
#   WEB_IMAGE=nahbar-web:test deploy/hive/test/nginx-headers.sh
set -euo pipefail
cd "$(dirname "$0")/.."

WEB_IMAGE="${WEB_IMAGE:?set WEB_IMAGE to the built nahbar-web image}"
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

# header <path> <name> [curl args] prints the value of one response header.
header() {
  docker exec "$name-client" curl -s -o /dev/null -D - "${@:3}" "http://$name-web$1" |
    tr -d '\r' | awk -v h="$(tr '[:upper:]' '[:lower:]' <<<"$2")" '
      { i = index($0, ": ") }
      i && tolower(substr($0, 1, i - 1)) == h { print substr($0, i + 2) }'
}

csp="default-src 'self'; script-src 'self' 'wasm-unsafe-eval'; style-src 'self' 'unsafe-inline'; img-src 'self' data: blob:; font-src 'self' data:; connect-src 'self'; media-src 'self' blob:; worker-src 'self' blob:; manifest-src 'self'; object-src 'none'; base-uri 'self'; form-action 'self'; frame-ancestors 'none'"

build=$(docker exec "$name-web" ls /usr/share/nginx/html/v)
entry="/v/$build/main.dart.js"

for path in / /index.html "$entry" /clients/42 /api/v1/ping /healthz /oauth/token /.well-known/oauth-protected-resource; do
  expect "$path Strict-Transport-Security" "$(header "$path" Strict-Transport-Security)" "max-age=31536000"
  expect "$path Content-Security-Policy" "$(header "$path" Content-Security-Policy)" "$csp"
  expect "$path X-Frame-Options" "$(header "$path" X-Frame-Options)" "DENY"
  expect "$path X-Content-Type-Options" "$(header "$path" X-Content-Type-Options)" "nosniff"
  expect "$path Referrer-Policy" "$(header "$path" Referrer-Policy)" "no-referrer"
  expect "$path Permissions-Policy" "$(header "$path" Permissions-Policy)" \
    "camera=(self), microphone=(self), geolocation=(self), payment=(), usb=()"
  expect "$path Server hides the version" "$(header "$path" Server)" "nginx"
done

for path in / /index.html /login /flutter_bootstrap.js /sw.js /manifest.json /clients/42; do
  expect "$path Cache-Control" "$(header "$path" Cache-Control)" "no-cache"
done
for path in "$entry" "/v/$build/canvaskit/canvaskit.wasm" "/v/$build/assets/FontManifest.json"; do
  expect "$path Cache-Control" "$(header "$path" Cache-Control)" "public, max-age=31536000, immutable"
done

status() {
  docker exec "$name-client" curl -s -o /dev/null -w '%{http_code}' "http://$name-web$1"
}
expect "$entry is served" "$(status "$entry")" "200"
expect "a build no longer deployed answers 404" "$(status /v/0000000000000000/main.dart.js)" "404"
# The emoji fonts keep their address across builds, and one that is not there
# must not answer with the app's HTML.
font="/$(docker exec "$name-web" sh -c 'cd /usr/share/nginx/html && find fallback-fonts -name "*.woff2" | head -1')"
missing=/fallback-fonts/notocoloremoji/v0/missing.woff2
expect "$font is served" "$(status "$font")" "200"
expect "$font has the font type" "$(header "$font" Content-Type)" "font/woff2"
expect "$font Cache-Control" "$(header "$font" Cache-Control)" "public, max-age=31536000, immutable"
expect "a missing font answers 404" "$(status "$missing")" "404"
expect "a missing font is not kept" "$(header "$missing" Cache-Control)" "no-cache"
# As a browser behind Pangolin asks for them.
gzip=(-H 'Accept-Encoding: gzip, br' -H 'Via: 1.1 pangolin')
wasm="/v/$build/canvaskit/canvaskit.wasm"
for path in "$entry" "$wasm" /v/$build/assets/FontManifest.json / /flutter_bootstrap.js; do
  expect "$path is sent compressed" "$(header "$path" Content-Encoding "${gzip[@]}")" "gzip"
  expect "$path varies by encoding" "$(header "$path" Vary "${gzip[@]}")" "Accept-Encoding"
done
expect "$entry keeps its type" "$(header "$entry" Content-Type "${gzip[@]}")" "application/javascript"
expect "$wasm keeps its type" "$(header "$wasm" Content-Type "${gzip[@]}")" "application/wasm"
expect "$entry is sent plain without Accept-Encoding" "$(header "$entry" Content-Encoding)" ""
for path in /api/v1/ping /oauth/authorize; do
  expect "$path stays uncompressed" "$(header "$path" Content-Encoding "${gzip[@]}")" ""
done

for path in /api/v1/ping /healthz /oauth/token /.well-known/oauth-authorization-server; do
  expect "$path leaves Cache-Control to the API" "$(header "$path" Cache-Control)" ""
done

# The authorization page keeps the API's own policy, once, and each header it
# sets is not repeated by nginx.
page=/oauth/authorize
expect "$page body comes from the API" "$(docker exec "$name-client" curl -s "http://$name-web$page")" "page"
expect "$page has exactly one Content-Security-Policy" "$(header "$page" Content-Security-Policy | wc -l | tr -d ' ')" "1"
expect "$page keeps the API's Content-Security-Policy" "$(header "$page" Content-Security-Policy)" \
  "default-src 'none'; form-action 'self' https://client.example"
for h in X-Frame-Options X-Content-Type-Options Referrer-Policy; do
  expect "$page sends $h once" "$(header "$page" "$h" | wc -l | tr -d ' ')" "1"
done
expect "$page Cache-Control is the API's" "$(header "$page" Cache-Control)" "no-store"
expect "$page keeps Strict-Transport-Security" "$(header "$page" Strict-Transport-Security)" "max-age=31536000"
expect "only the exact authorization path is exempt from the app's CSP" \
  "$(header /oauth/authorize/x Content-Security-Policy)" "$csp"

exit "$failures"
