#!/usr/bin/env bash
# Runs the real nginx.conf in Docker and checks that the access log keeps the
# request path but never the query string (client search terms, filters).
set -euo pipefail
cd "$(dirname "$0")/.."

NGINX_IMAGE="nginx:1.27-alpine"
CURL_IMAGE="curlimages/curl:8.11.1"
name="matthias-nginx-log-$$"
cleanup() {
  docker rm -f "$name-api" "$name-web" "$name-client" >/dev/null 2>&1 || true
  docker network rm "$name" >/dev/null 2>&1 || true
}
trap cleanup EXIT

docker network create "$name" >/dev/null
docker run -d --name "$name-api" --network "$name" --network-alias api \
  -v "$PWD/test/echo-api.conf:/etc/nginx/conf.d/default.conf:ro" "$NGINX_IMAGE" >/dev/null
docker run -d --name "$name-client" --network "$name" --entrypoint sleep "$CURL_IMAGE" 600 >/dev/null
docker run -d --name "$name-web" --network "$name" \
  -e NGINX_ENVSUBST_FILTER='^TRUSTED_PROXY_' -e "TRUSTED_PROXY_CIDR=127.0.0.1/32" \
  -v "$PWD/nginx.conf:/etc/nginx/templates/default.conf.template:ro" "$NGINX_IMAGE" >/dev/null
for _ in $(seq 20); do
  docker exec "$name-client" curl -s -o /dev/null "http://$name-web/readyz" && break
  sleep 0.5
done

get() { docker exec "$name-client" curl -s -o /dev/null "http://$name-web$1"; }
get '/api/v1/clients?query=Mustermann&status=active'
get '/mcp?token=geheim'
get '/index.html?demo=Privat'
sleep 1
logs="$(docker logs "$name-web" 2>&1)"

failures=0
expect() {
  if [[ "$2" == "$3" ]]; then echo "ok   $1"; else echo "FAIL $1: want $3, got $2"; failures=$((failures + 1)); fi
}
count() { grep -c -- "$1" <<<"$logs" || true; }

expect "api path is logged" "$(count 'GET /api/v1/clients"')" "1"
expect "mcp path is logged" "$(count 'GET /mcp"')" "1"
expect "search term stays out of the log" "$(count 'Mustermann')" "0"
expect "query parameter names stay out of the log" "$(count 'status=active')" "0"
expect "token in a query stays out of the log" "$(count 'geheim')" "0"
expect "static page query stays out of the log" "$(count 'Privat')" "0"

exit "$failures"
