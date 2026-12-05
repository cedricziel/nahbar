#!/usr/bin/env bash
# Checks how docker-compose.yml turns .env values into service settings: the
# app role password is required and reaches migrate and api, and demo seeding
# is off unless SEED_DEMO says otherwise.
set -euo pipefail
cd "$(dirname "$0")/.."

base=(POSTGRES_PASSWORD=pg JWT_SECRET=jwt)
render() { env -i PATH="$PATH" HOME="$HOME" "${base[@]}" "$@" docker compose --env-file /dev/null -f docker-compose.yml config; }

failures=0
expect() {
  if [[ "$2" == "$3" ]]; then echo "ok   $1"; else echo "FAIL $1: want $3, got $2"; failures=$((failures + 1)); fi
}

if err="$(render 2>&1 >/dev/null)"; then missing=accepted; else missing="rejected: $(grep -o 'set APP_DB_PASSWORD in .env' <<<"$err" | head -1)"; fi
expect "missing APP_DB_PASSWORD is rejected" "$missing" "rejected: set APP_DB_PASSWORD in .env"

out="$(render APP_DB_PASSWORD=s3cr3t)"
expect "api connects with APP_DB_PASSWORD" \
  "$(grep -c 'DATABASE_URL: postgres://matthias_app:s3cr3t@postgres' <<<"$out")" "1"
expect "migrate receives APP_DB_PASSWORD" "$(grep -c 'APP_DB_PASSWORD: s3cr3t' <<<"$out")" "1"
expect "the old development password is gone" "$(grep -c 'matthias_app_dev' <<<"$out" || true)" "0"
expect "demo seeding is off by default" "$(grep -c 'SEED_DEMO: "false"' <<<"$out")" "1"
expect "demo seeding can be enabled" \
  "$(render APP_DB_PASSWORD=s3cr3t SEED_DEMO=true | grep -c 'SEED_DEMO: "true"')" "1"
expect "the app network has a fixed subnet" "$(grep -c 'subnet: 10.242.17.0/24' <<<"$out")" "1"
expect "the app subnet can be changed" \
  "$(render APP_DB_PASSWORD=s3cr3t APP_SUBNET=10.9.8.0/24 | grep -c 'subnet: 10.9.8.0/24')" "1"
expect "telemetry is off by default" "$(grep -c 'OTEL_EXPORTER_OTLP_ENDPOINT: ""' <<<"$out")" "1"
expect "the collector endpoint reaches the api" \
  "$(render APP_DB_PASSWORD=s3cr3t OTEL_EXPORTER_OTLP_ENDPOINT=https://otel.example | grep -c 'OTEL_EXPORTER_OTLP_ENDPOINT: https://otel.example')" "1"
expect "the public URL defaults to the production origin in api and migrate" \
  "$(grep -c 'PUBLIC_BASE_URL: https://nahbar.58lab.org' <<<"$out")" "2"
expect "the public URL reaches api and migrate, whose /app/tenant prints links with it" \
  "$(render APP_DB_PASSWORD=s3cr3t PUBLIC_BASE_URL=https://example.test | grep -c 'PUBLIC_BASE_URL: https://example.test')" "2"
expect "every role may connect an MCP app by default" "$(grep -c 'OAUTH_ALLOWED_ROLES: ""' <<<"$out")" "1"
expect "the OAuth role list reaches the api" \
  "$(render APP_DB_PASSWORD=s3cr3t OAUTH_ALLOWED_ROLES=office,pdl | grep -c 'OAUTH_ALLOWED_ROLES: office,pdl')" "1"

exit "$failures"
