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

delivery_vars=(
  DELIVERY_EMAIL_ADDRESS=smtp.example.org:587
  DELIVERY_EMAIL_USER=test-user
  DELIVERY_EMAIL_PASSWORD=test-password
  DELIVERY_EMAIL_FROM=zugang@example.org
  DELIVERY_SMS_URL=https://sms.example.org/send
  DELIVERY_SMS_TOKEN=test-token
  DELIVERY_SMS_FROM=Nahbar
)
delivery_settings() {
  local env_file="$1"
  shift
  env -i PATH="$PATH" HOME="$HOME" "$@" docker compose --env-file "$env_file" -f docker-compose.yml config --format json |
    python3 -c 'import json, sys
services = json.load(sys.stdin)["services"]
for service, spec in services.items():
    for key, value in sorted(spec.get("environment", {}).items()):
        if key.startswith("DELIVERY_"):
            print(f"{service}.{key}=" + (value or ""))'
}
expected_delivery() {
  printf 'api.%s\n' "$@" | sort
}
delivery_blank=()
for setting in "${delivery_vars[@]}"; do delivery_blank+=("${setting%%=*}="); done
expect "delivery credentials default to empty and reach only the API" \
  "$(delivery_settings /dev/null "${base[@]}" APP_DB_PASSWORD=s3cr3t)" "$(expected_delivery "${delivery_blank[@]}")"
expect "the checked-in .env example keeps delivery disabled" \
  "$(delivery_settings .env.example)" "$(expected_delivery "${delivery_blank[@]}")"
expect "the example delivery values reach only the API" \
  "$(delivery_settings .env.example "${delivery_vars[@]}")" "$(expected_delivery "${delivery_vars[@]}")"

expect "every role may connect an MCP app by default" "$(grep -c 'OAUTH_ALLOWED_ROLES: ""' <<<"$out")" "1"
expect "the OAuth role list reaches the api" \
  "$(render APP_DB_PASSWORD=s3cr3t OAUTH_ALLOWED_ROLES=office,pdl | grep -c 'OAUTH_ALLOWED_ROLES: office,pdl')" "1"

expect "api, migrate and seed run in Europe/Berlin by default, the backup follows" "$(grep -c 'TZ: Europe/Berlin' <<<"$out")" "4"
expect "TZ reaches api, migrate and seed, and the backup unless BACKUP_TZ says otherwise" \
  "$(render APP_DB_PASSWORD=s3cr3t TZ=UTC | grep -c 'TZ: UTC')" "4"
out_tokyo="$(render APP_DB_PASSWORD=s3cr3t TZ=UTC BACKUP_TZ=Asia/Tokyo)"
expect "BACKUP_TZ overrides TZ for the backup only" \
  "$(grep -c 'TZ: UTC' <<<"$out_tokyo")/$(grep -c 'TZ: Asia/Tokyo' <<<"$out_tokyo")" "3/1"

expect "backups run at 02:30 by default" "$(grep -c 'BACKUP_TIME: "02:30"' <<<"$out")" "1"
expect "backups keep 14 daily and 12 monthly dumps" \
  "$(grep -cE 'BACKUP_KEEP_(DAILY: "14"|MONTHLY: "12")' <<<"$out")" "2"
expect "no backup recipient by default" "$(grep -c 'BACKUP_AGE_RECIPIENT: ""' <<<"$out")" "1"
expect "the backup recipient reaches the backup service" \
  "$(render APP_DB_PASSWORD=s3cr3t BACKUP_AGE_RECIPIENT=age1test | grep -c 'BACKUP_AGE_RECIPIENT: age1test')" "1"
expect "uploads require explicit EU confirmation by default" \
  "$(grep -c 'BACKUP_UPLOAD_EU_CONFIRMED: "false"' <<<"$out")" "1"
expect "the EU confirmation reaches the backup service" \
  "$(render APP_DB_PASSWORD=s3cr3t BACKUP_UPLOAD_EU_CONFIRMED=true | grep -c 'BACKUP_UPLOAD_EU_CONFIRMED: "true"')" "1"
expect "backups land in ./backups by default" \
  "$(grep -cE "source: $(pwd)/backups$" <<<"$out")" "1"
expect "no other service waits for the backup service" \
  "$(env -i PATH="$PATH" HOME="$HOME" "${base[@]}" APP_DB_PASSWORD=s3cr3t \
    docker compose --env-file /dev/null -f docker-compose.yml config --format json | python3 -c 'import json,sys; s=json.load(sys.stdin)["services"]; print(sum("backup" in v.get("depends_on", {}) for v in s.values()))')" "0"
expect "the api reads the backup status read-only" \
  "$(grep -c 'target: /var/lib/nahbar-backup' <<<"$out")/$(grep -A3 'target: /var/lib/nahbar-backup' <<<"$out" | grep -c 'read_only: true')" "2/1"
expect "a backup older than 26 hours is stale by default" "$(grep -c 'BACKUP_MAX_AGE: 26h' <<<"$out")" "1"

expect "routing is off by default" "$(grep -c 'image: ghcr.io/project-osrm' <<<"$out" || true)" "0"
routing="$(render APP_DB_PASSWORD=s3cr3t COMPOSE_PROFILES=routing OSRM_URL=http://osrm:5000)"
expect "the profile routing adds preparation and routing with one pinned image" \
  "$(grep -oE 'image: ghcr.io/project-osrm/osrm-backend:[0-9.]+-debian@sha256:[0-9a-f]{64}' <<<"$routing" | sort | uniq -c | awk '{print $1}')" "2"
expect "OSRM_URL reaches the api" "$(grep -c 'OSRM_URL: http://osrm:5000' <<<"$routing")" "1"
expect "only the web server publishes a port, and nothing waits for the routing services" \
  "$(env -i PATH="$PATH" HOME="$HOME" "${base[@]}" APP_DB_PASSWORD=s3cr3t COMPOSE_PROFILES=routing \
    docker compose --env-file /dev/null -f docker-compose.yml config --format json | python3 -c 'import json,sys
s=json.load(sys.stdin)["services"]
print([n for n,v in s.items() if v.get("ports")], sum(d.startswith("osrm") for v in s.values() for d in v.get("depends_on", {})))')" "['web'] 0"

exit "$failures"
