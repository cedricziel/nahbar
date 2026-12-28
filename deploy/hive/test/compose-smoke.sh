#!/usr/bin/env bash
# Starts the compose stack from locally available images in a throwaway project
# (random port on 127.0.0.1, fresh volumes, removed on exit) and checks health,
# the seeded demo login, the web app and, with PREVIOUS_TAG, a rollback.
#
#   IMAGE_TAG=ci deploy/hive/test/compose-smoke.sh
#   IMAGE_TAG=new PREVIOUS_TAG=old deploy/hive/test/compose-smoke.sh
#
# Both ghcr.io/cedricziel/nahbar-api:$IMAGE_TAG and ...nahbar-web:$IMAGE_TAG
# must exist locally and are never pulled; only the postgres image is fetched
# (if it is missing), because --pull never would otherwise skip it too.
set -euo pipefail

IMAGE_TAG="${IMAGE_TAG:?set IMAGE_TAG to the local image tag}"
PREVIOUS_TAG="${PREVIOUS_TAG:-}"
compose_file="$(cd "$(dirname "$0")/.." && pwd)/docker-compose.yml"

work="$(mktemp -d)"
project="matthias-smoke-$$"
port="$(python3 -c 'import socket; s = socket.socket(); s.bind(("127.0.0.1", 0)); print(s.getsockname()[1])')"
export POSTGRES_PASSWORD="smoke-$RANDOM$RANDOM"
export JWT_SECRET="smoke-jwt-secret-$RANDOM$RANDOM$RANDOM$RANDOM"
export APP_DB_PASSWORD="smoke$RANDOM$RANDOM" SEED_DEMO=true
export ADDRESS_REGISTER_URL="" # no download in tests
export WEB_BIND_ADDRESS=127.0.0.1 WEB_PORT="$port" CORS_ORIGINS="http://127.0.0.1:$port"
export PUBLIC_BASE_URL="http://127.0.0.1:$port"
export BACKUP_DIR="$work/backups"
backup_image="ghcr.io/cedricziel/nahbar-backup:$IMAGE_TAG"
BACKUP_AGE_RECIPIENT="$(docker run --rm --entrypoint age-keygen "$backup_image" 2>/dev/null | grep -o 'age1[0-9a-z]*' | head -1)"
export BACKUP_AGE_RECIPIENT

compose() { docker compose -p "$project" -f "$compose_file" "$@"; }
cleanup() {
  compose down -v --remove-orphans >/dev/null 2>&1 || true
  # The backup container writes as root; remove its files the same way.
  docker run --rm -v "$work:/w" --entrypoint rm "$backup_image" -rf /w/backups >/dev/null 2>&1 || true
  rm -rf "$work"
}
trap cleanup EXIT

base="http://127.0.0.1:$port"
failures=0
check() {
  if [[ "$2" == "$3" ]]; then echo "ok   $1"; else echo "FAIL $1: want $3, got $2"; failures=$((failures + 1)); fi
}
status() { curl -s -o /dev/null -w '%{http_code}' "$@"; }
wait_healthy() {
  for _ in $(seq 60); do
    [[ "$(status "$base/healthz")" == 200 ]] && return
    sleep 1
  done
  compose logs --tail=50 >&2
  echo "stack did not become healthy" >&2
  exit 1
}
running_image() { docker inspect -f '{{.Config.Image}}' "$(compose ps -q "$1")"; }

compose pull --policy missing postgres
IMAGE_TAG="$IMAGE_TAG" compose up -d --pull never
wait_healthy

check "healthz" "$(status "$base/healthz")" 200
check "readyz" "$(status "$base/readyz")" 200
check "backup check fails before the first backup" "$(status "$base/readyz?check=backup")" 503
compose exec -T backup backup-now 2>/dev/null
check "backup check passes after a backup" "$(status "$base/readyz?check=backup")" 200
token="$(curl -s -X POST "$base/api/v1/auth/login" -H 'Content-Type: application/json' \
  -d '{"email":"demo@matthias.de","password":"demo1234"}' | python3 -c 'import json,sys; print(json.load(sys.stdin).get("token",""))')"
check "seeded demo login returns a token" "$([[ -n "$token" ]] && echo yes || echo no)" yes
check "authenticated API call" "$(status "$base/api/v1/clients" -H "Authorization: Bearer $token")" 200
check "web root serves the Flutter app" "$(curl -s "$base/" | grep -q 'flutter' && echo yes || echo no)" yes
check "MCP answers 401 with a pointer to the OAuth metadata" \
  "$(curl -s -o /dev/null -D - -X POST "$base/mcp" | tr -d '\r' | grep -ic "^www-authenticate: bearer .*resource_metadata=\"$base/.well-known/oauth-protected-resource")" 1
check "OAuth protected resource metadata is proxied" \
  "$(curl -s "$base/.well-known/oauth-protected-resource" | python3 -c 'import json,sys; print(json.load(sys.stdin).get("resource",""))')" "$base/mcp"
check "OAuth authorization server metadata is proxied" \
  "$(curl -s "$base/.well-known/oauth-authorization-server" | python3 -c 'import json,sys; print(json.load(sys.stdin).get("issuer",""))')" "$base"
check "unknown OAuth client gets an error page, not the app" \
  "$(status "$base/oauth/authorize?client_id=nope&response_type=code")" 400
check "the authorization page sends one CSP, the API's" \
  "$(curl -s -o /dev/null -D - "$base/oauth/authorize?client_id=nope" | tr -d '\r' | grep -ic '^content-security-policy: default-src .none.')" 1
check "SPA deep link falls back to index.html" "$(status "$base/some/deep/link")" 200
check "api runs tag $IMAGE_TAG" "$(running_image api)" "ghcr.io/cedricziel/nahbar-api:$IMAGE_TAG"
check "web runs tag $IMAGE_TAG" "$(running_image web)" "ghcr.io/cedricziel/nahbar-web:$IMAGE_TAG"

if [[ -n "$PREVIOUS_TAG" ]]; then
  IMAGE_TAG="$PREVIOUS_TAG" compose up -d --pull never
  wait_healthy
  check "rollback: healthz" "$(status "$base/healthz")" 200
  check "rollback: api runs tag $PREVIOUS_TAG" "$(running_image api)" "ghcr.io/cedricziel/nahbar-api:$PREVIOUS_TAG"
  check "rollback: web runs tag $PREVIOUS_TAG" "$(running_image web)" "ghcr.io/cedricziel/nahbar-web:$PREVIOUS_TAG"
  check "rollback: demo data survived" "$(status "$base/api/v1/clients" -H "Authorization: Bearer $token")" 200
fi

exit "$failures"
