#!/usr/bin/env bash
# Starts the web image on an IPv6-enabled network, as on Hive, before the API
# exists, and checks that nginx serves the app within a few seconds, survives
# the missing API and proxies to it once it appears. Build the image first, e.g.
#   docker build -f deploy/hive/web.Dockerfile -t matthias-web:test .
#   WEB_IMAGE=matthias-web:test deploy/hive/test/nginx-startup.sh
set -euo pipefail
cd "$(dirname "$0")/.."

WEB_IMAGE="${WEB_IMAGE:?set WEB_IMAGE to the built matthias-web image}"
NGINX_IMAGE="nginx:1.27-alpine"
CURL_IMAGE="curlimages/curl:8.11.1"
START_BUDGET_SECONDS=5
name="matthias-nginx-startup-$$"
cleanup() {
  docker rm -f "$name-api" "$name-web" "$name-client" >/dev/null 2>&1 || true
  docker network rm "$name" >/dev/null 2>&1 || true
}
trap cleanup EXIT

docker network create --ipv6 --subnet "fdd0:$((RANDOM % 9000 + 1000))::/64" "$name" >/dev/null
docker run -d --name "$name-client" --network "$name" --entrypoint sleep "$CURL_IMAGE" 600 >/dev/null

failures=0
expect() {
  if [[ "$2" == "$3" ]]; then echo "ok   $1"; else echo "FAIL $1: want $3, got $2"; failures=$((failures + 1)); fi
}
status() { docker exec "$name-client" curl -s -o /dev/null -m 2 -w '%{http_code}' "http://$name-web$1" || true; }

start=$(date +%s)
docker run -d --name "$name-web" --network "$name" "$WEB_IMAGE" >/dev/null
for _ in $(seq $((START_BUDGET_SECONDS * 4))); do
  [[ "$(status /)" == 200 ]] && break
  sleep 0.25
done
elapsed=$(($(date +%s) - start))
expect "app is served within ${START_BUDGET_SECONDS}s of start" \
  "$([[ "$(status /)" == 200 && $elapsed -le $START_BUDGET_SECONDS ]] && echo yes || echo "no (${elapsed}s)")" yes
expect "web keeps running without the API" "$(docker inspect -f '{{.State.Running}}' "$name-web")" true
expect "missing API answers 502" "$(status /healthz)" 502

docker run -d --name "$name-api" --network "$name" --network-alias api \
  -v "$PWD/test/echo-api.conf:/etc/nginx/conf.d/default.conf:ro" "$NGINX_IMAGE" >/dev/null
for _ in $(seq 30); do
  [[ "$(status /readyz)" == 200 ]] && break
  sleep 0.5
done
expect "API is reached once it starts" "$(status /readyz)" 200

if ((failures)); then docker logs "$name-web" >&2; fi
exit "$failures"
