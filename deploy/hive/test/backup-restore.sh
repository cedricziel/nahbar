#!/usr/bin/env bash
# Backs up a seeded throwaway compose stack with the backup service, restores
# the dump into a new database and compares the row count of every table.
# Also checks that no dump is written without an age recipient, that a failed
# dump leaves no file, S3 upload and that retention keeps 14 daily and
# 12 monthly backups but never foreign files.
#
#   IMAGE_TAG=ci deploy/hive/test/backup-restore.sh
#
# ghcr.io/cedricziel/nahbar-{api,backup}:$IMAGE_TAG must exist locally.
set -euo pipefail

IMAGE_TAG="${IMAGE_TAG:?set IMAGE_TAG to the local image tag}"
backup_image="ghcr.io/cedricziel/nahbar-backup:$IMAGE_TAG"
compose_file="$(cd "$(dirname "$0")/.." && pwd)/docker-compose.yml"

work="$(mktemp -d "$(dirname "$compose_file")/.backup-test.XXXXXX")"
project="nahbar-backup-test-$$"
s3_container="$project-s3"
export POSTGRES_PASSWORD="bk$RANDOM$RANDOM" APP_DB_PASSWORD="bk$RANDOM$RANDOM"
export JWT_SECRET="backup-test-jwt-secret-$RANDOM$RANDOM$RANDOM" SEED_DEMO=true
export ADDRESS_REGISTER_URL="" # no download in tests
export BACKUP_DIR="$work/backups" BACKUP_AGE_RECIPIENT=""
export BACKUP_TZ=Europe/Berlin BACKUP_TIME=02:30
export BACKUP_RCLONE_REMOTE="" BACKUP_UPLOAD_EU_CONFIRMED=""
export BACKUP_S3_ENDPOINT="http://$s3_container:8080" BACKUP_S3_REGION=eu-central-1
export BACKUP_S3_BUCKET=nahbar BACKUP_S3_PREFIX=daily
export BACKUP_S3_ACCESS_KEY_ID=test-access-key BACKUP_S3_SECRET_ACCESS_KEY=test-secret-key
mkdir -p "$BACKUP_DIR"
cat >"$work/compose.yml" <<'EOF'
services:
  backup:
    command: ["sleep", "infinity"]
    stop_grace_period: 1s
EOF

compose() { docker compose --env-file /dev/null -p "$project" -f "$compose_file" -f "$work/compose.yml" "$@"; }
# shellcheck disable=SC2329 # Invoked by the EXIT trap.
cleanup() {
  if [[ "$1" != 0 ]]; then
    compose logs --tail=30 >&2 || true
    docker logs --tail=30 "$s3_container" >&2 || true
  fi
  docker rm -f "$s3_container" >/dev/null 2>&1 || true
  compose down -v --remove-orphans >/dev/null 2>&1 || true
  # The container writes as root; remove its files the same way.
  docker run --rm -v "$work:/w" --entrypoint rm "$backup_image" -rf /w/backups >/dev/null 2>&1 || true
  rm -rf "$work"
}
trap 'cleanup "$?"' EXIT

failures=0
expect() {
  if [[ "$2" == "$3" ]]; then echo "ok   $1"; else echo "FAIL $1: want $3, got $2"; failures=$((failures + 1)); fi
}
fails() { if "$@" >/dev/null 2>&1; then echo no; else echo yes; fi; }
count() { wc -l | tr -d ' '; }
dumps() { find "$BACKUP_DIR" -maxdepth 1 -name 'nahbar-*.dump.age' | sort; }
status_field() { python3 -c 'import json,sys; print(json.load(sys.stdin)[sys.argv[1]])' "$1" <<<"$status"; }
restore() {
  compose run --rm -T --pull never -v "$work/identity.txt:/run/secrets/age-identity:ro" \
    -v "$work/download:/download:ro" backup backup-restore "/download/$dumpname" matthias_restore
}
s3() {
  compose exec -T backup rclone "$@" --config /dev/null \
    --s3-provider Other --s3-endpoint "$BACKUP_S3_ENDPOINT" --s3-region "$BACKUP_S3_REGION" \
    --s3-access-key-id "$BACKUP_S3_ACCESS_KEY_ID" --s3-secret-access-key "$BACKUP_S3_SECRET_ACCESS_KEY" \
    --s3-no-check-bucket
}
row_counts() {
  compose exec -T postgres psql -U matthias -d "$1" -XAtq -c "
    SELECT table_name || '=' || (xpath('/row/c/text()',
      query_to_xml(format('SELECT count(*) AS c FROM public.%I', table_name), false, true, '')))[1]::text
    FROM information_schema.tables
    WHERE table_schema = 'public' AND table_type = 'BASE TABLE' ORDER BY table_name"
}

# Retention across 14 months, including two runs on 19 Feb and two manual dumps.
retained="$(docker run --rm --entrypoint sh "$backup_image" -c '
  mkdir -p /b && cd /b
  for m in $(seq -w 1 12); do
    touch "nahbar-2025${m}01T023000Z.dump.age"
  done
  for d in $(seq 0 49); do
    touch "nahbar-$(date -u -d "@$((1767225600 + d * 86400))" +%Y%m%dT023000Z).dump.age"
  done
  touch nahbar-20260219T010000Z.dump.age backup-2025-12-01.sql.gz matthias-2025-12-01.dump
  BACKUP_DIR=/b BACKUP_KEEP_DAILY=14 BACKUP_KEEP_MONTHLY=12 backup-prune 2>/dev/null
  ls /b')"
expect "retention keeps 14 days plus the newest backup of each of the 11 older months" \
  "$(grep -c '^nahbar-' <<<"$retained")" 25
expect "retention removes backups outside the 12 retained months" \
  "$(grep -cE '^nahbar-20250[12]' <<<"$retained" || true)" 0
expect "retention keeps the newest backup of January" "$(grep -c '^nahbar-20260131T023000Z' <<<"$retained")" 1
expect "retention drops the rest of January" "$(grep -c '^nahbar-202601[0-2]' <<<"$retained" || true)" 0
expect "retention keeps only the newest backup of a day" "$(grep -c '^nahbar-20260219' <<<"$retained")" 1
expect "retention leaves manual backups alone" "$(grep -c -e '^backup-' -e '^matthias-' <<<"$retained")" 2

compose pull --policy missing postgres
compose up -d --pull never --wait postgres
compose up --pull never migrate seed >/dev/null
docker run --rm --entrypoint age-keygen "$backup_image" >"$work/identity.txt" 2>/dev/null
BACKUP_AGE_RECIPIENT="$(grep -o 'age1[0-9a-z]*' "$work/identity.txt" | head -1)"
export BACKUP_AGE_RECIPIENT
compose up -d --pull never backup

if out="$(compose exec -T -e BACKUP_AGE_RECIPIENT= backup backup-now 2>&1)"; then refused=no; else refused=yes; fi
expect "no recipient: backup-now fails" "$refused" yes
expect "no recipient: the error names BACKUP_AGE_RECIPIENT" "$(grep -c 'BACKUP_AGE_RECIPIENT' <<<"$out")" 1
expect "no recipient: no dump is written" "$(dumps | count)" 0

docker run -d --name "$s3_container" --network "${project}_default" --entrypoint sh "$backup_image" -ec '
  mkdir -p /objects/nahbar
  exec rclone serve s3 /objects --addr :8080 --auth-key "$1"
' s3 "$BACKUP_S3_ACCESS_KEY_ID,$BACKUP_S3_SECRET_ACCESS_KEY" >/dev/null
s3_path=":s3:$BACKUP_S3_BUCKET/$BACKUP_S3_PREFIX"
# Check that the bucket is reachable before testing the refusal to upload.
objects="$(s3 lsf ":s3:$BACKUP_S3_BUCKET")"
expect "S3 starts without objects" "$objects" ""
# A realistic backlog: 14 newer days and 12 newer months put the 2020 dump
# outside both retention windows (retention counts backups, not ages).
compose exec -T backup sh -c '
  for d in $(seq -w 1 14); do touch "/backups/nahbar-202612${d}T000000Z.dump.age"; done
  for m in $(seq -w 1 12); do touch "/backups/nahbar-2025${m}01T000000Z.dump.age"; done
  touch /backups/nahbar-20200101T000000Z.dump.age'
if out="$(compose exec -T backup backup-now 2>&1)"; then refused=no; else refused=yes; fi
expect "S3 without EU confirmation: backup-now fails" "$refused" yes
expect "S3 without EU confirmation: expired local dumps are still pruned" \
  "$(fails compose exec -T backup test -e /backups/nahbar-20200101T000000Z.dump.age)" yes
expect "S3 without EU confirmation: the error names the setting" \
  "$(grep -c 'BACKUP_UPLOAD_EU_CONFIRMED' <<<"$out" || true)" 1
objects="$(s3 lsf ":s3:$BACKUP_S3_BUCKET")"
expect "S3 without EU confirmation: no object is uploaded" "$objects" ""
expect "S3 without EU confirmation: no success status is recorded" \
  "$(fails compose exec -T backup test -e /var/lib/nahbar-backup/status.json)" yes
compose exec -T backup sh -c 'rm -f /backups/nahbar-*.dump.age'

mkdir "$work/clock" "$work/download"
# Advance the scheduler from 02:29 to 02:31 in Berlin without waiting two minutes.
cat >"$work/clock/date" <<'EOF'
#!/bin/sh
exec /bin/date -d "@$(cat /tmp/backup-clock)" "$@"
EOF
cat >"$work/clock/sleep" <<'EOF'
#!/bin/sh
now="$(cat /tmp/backup-clock)"
[ "$now" -lt "$(cat /tmp/backup-clock-end)" ] || exit 42
echo "$((now + 60))" >/tmp/backup-clock
EOF
chmod +x "$work/clock/date" "$work/clock/sleep"

code=0
out="$(compose run --rm -T --pull never -v "$work/clock:/clock:ro" -e BACKUP_UPLOAD_EU_CONFIRMED=true backup sh -ec '
  /bin/date -u -d "2026-02-20 01:29:00" +%s >/tmp/backup-clock
  /bin/date -u -d "2026-02-20 01:31:00" +%s >/tmp/backup-clock-end
  PATH="/clock:$PATH" exec backup-loop
' 2>&1)" || code=$?
printf '%s\n' "$out"
expect "the scheduler evaluates each simulated minute" "$code" 42
expect "the scheduler runs one backup on the same day" "$(grep -c 'dumping database' <<<"$out" || true)" 1

dumpname=nahbar-20260220T013000Z.dump.age
expect "one encrypted dump is written" "$(dumps | count)" 1
expect "the dump is saved at 02:30 Berlin time" "$(basename "$(dumps)")" "$dumpname"
# The container writes as root with private modes; read its files from inside.
expect "the dump is age-encrypted" "$(compose exec -T backup head -c 21 "/backups/$dumpname")" "age-encryption.org/v1"
status="$(compose exec -T backup cat /var/lib/nahbar-backup/status.json)"
expect "the status names the dump" "$(status_field file)" "$dumpname"
expect "the status carries the dump's sha256" "$(status_field sha256)" \
  "$(docker run --rm -v "$BACKUP_DIR:/b:ro" --entrypoint sha256sum "$backup_image" "/b/$dumpname" | cut -d' ' -f1)"

objects="$(s3 lsf "$s3_path")"
expect "S3 contains only the scheduled dump" "$objects" "$dumpname"
s3 cat "$s3_path/$dumpname" >"$work/download/$dumpname"
expect "the S3 object matches the local encrypted dump" "$(shasum -a 256 "$work/download/$dumpname" | cut -d' ' -f1)" \
  "$(status_field sha256)"

expect "unreachable database: backup-now fails" "$(fails compose exec -T -e PGHOST=no-such-host backup backup-now)" yes
expect "unreachable database: no partial file is left" "$(find "$BACKUP_DIR" -name '.*partial' | count)" 0
expect "unreachable database: the status is unchanged" \
  "$(compose exec -T backup cat /var/lib/nahbar-backup/status.json)" "$status"

restore
before="$(row_counts matthias)"
expect "the backed-up database has demo clients" "$(grep -c '^clients=[1-9]' <<<"$before")" 1
expect "the restored database has the same row counts" "$(row_counts matthias_restore)" "$before"

expect "restore refuses an existing database" "$(fails restore)" yes
expect "the existing database is unchanged afterward" "$(row_counts matthias_restore)" "$before"

exit "$failures"
