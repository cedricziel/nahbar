#!/usr/bin/env bash
# Runs the web image (nginx.conf baked in) in Docker and checks which client
# address reaches the API as X-Real-IP, depending on TRUSTED_PROXY_CIDR.
# Build the image first, e.g.
#   docker build -f deploy/hive/web.Dockerfile -t matthias-web:test .
#   WEB_IMAGE=matthias-web:test deploy/hive/test/nginx-trust.sh
set -euo pipefail
cd "$(dirname "$0")/.."

WEB_IMAGE="${WEB_IMAGE:?set WEB_IMAGE to the built matthias-web image}"
NGINX_IMAGE="nginx:1.27-alpine"
CURL_IMAGE="curlimages/curl:8.11.1"
name="matthias-nginx-trust-$$"
cleanup() {
  docker rm -f "$name-api" "$name-web" "$name-client" >/dev/null 2>&1 || true
  docker network rm "$name" >/dev/null 2>&1 || true
}
trap cleanup EXIT

docker network create "$name" >/dev/null
docker run -d --name "$name-api" --network "$name" --network-alias api \
  -v "$PWD/test/echo-api.conf:/etc/nginx/conf.d/default.conf:ro" "$NGINX_IMAGE" >/dev/null
docker run -d --name "$name-client" --network "$name" --entrypoint sleep "$CURL_IMAGE" 600 >/dev/null
client_ip="$(docker inspect -f "{{(index .NetworkSettings.Networks \"$name\").IPAddress}}" "$name-client")"

start_web() {
  docker rm -f "$name-web" >/dev/null 2>&1 || true
  docker run -d --name "$name-web" --network "$name" \
    -e "TRUSTED_PROXY_CIDR=$1" "$WEB_IMAGE" >/dev/null
  for _ in $(seq 20); do
    docker exec "$name-client" curl -s -o /dev/null "http://$name-web/readyz" && return
    sleep 0.5
  done
  docker logs "$name-web" >&2
  echo "web did not start" >&2
  exit 1
}

# real_ip_for <header> ... prints what the API receives as X-Real-IP.
real_ip_for() {
  local args=()
  for h in "$@"; do args+=(-H "$h"); done
  docker exec "$name-client" curl -s ${args[@]+"${args[@]}"} "http://$name-web/api/v1/ping"
}

failures=0
expect() {
  if [[ "$2" == "$3" ]]; then echo "ok   $1"; else echo "FAIL $1: want $3, got $2"; failures=$((failures + 1)); fi
}

start_web "127.0.0.1/32"
expect "untrusted peer: spoofed X-Forwarded-For is ignored" \
  "$(real_ip_for 'X-Forwarded-For: 203.0.113.9')" "$client_ip"
expect "untrusted peer: spoofed X-Real-IP is ignored" \
  "$(real_ip_for 'X-Real-IP: 203.0.113.9')" "$client_ip"

start_web "192.0.2.1/32"
expect "other proxy trusted: spoof from an untrusted LAN peer is ignored" \
  "$(real_ip_for 'X-Forwarded-For: 203.0.113.9')" "$client_ip"

start_web "$client_ip/32"
expect "trusted proxy: forwarded client address is used" \
  "$(real_ip_for 'X-Forwarded-For: 198.51.100.7')" "198.51.100.7"
expect "trusted proxy: address appended by the proxy beats a client-supplied prefix" \
  "$(real_ip_for 'X-Forwarded-For: 203.0.113.9, 198.51.100.7')" "198.51.100.7"
expect "trusted proxy without header: peer address" \
  "$(real_ip_for)" "$client_ip"

exit "$failures"
