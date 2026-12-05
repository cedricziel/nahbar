#!/usr/bin/env bash
# Backs up a seeded throwaway compose stack with the backup service, restores
# the dump into a new database and compares the row count of every table.
# Also checks that no dump is written without an age recipient, that a failed
# dump leaves no file, the upload hook and that retention keeps 14 daily and
# 12 monthly backups but never foreign files.
#
#   IMAGE_TAG=ci deploy/hive/test/backup-restore.sh
#
# ghcr.io/cedricziel/nahbar-{api,backup}:$IMAGE_TAG must exist locally.
set -euo pipefail

IMAGE_TAG="${IMAGE_TAG:?set IMAGE_TAG to the local image tag}"
backup_image="ghcr.io/cedricziel/nahbar-backup:$IMAGE_TAG"
compose_file="$(cd "$(dirname "$0")/.." && pwd)/docker-compose.yml"

work="$(mktemp -d)"
project="nahbar-backup-test-$$"
export POSTGRES_PASSWORD="bk$RANDOM$RANDOM" APP_DB_PASSWORD="bk$RANDOM$RANDOM"
export JWT_SECRET="backup-test-jwt-secret-$RANDOM$RANDOM$RANDOM" SEED_DEMO=true
export BACKUP_DIR="$work/backups" BACKUP_AGE_RECIPIENT=""
mkdir -p "$BACKUP_DIR"

compose() { docker compose -p "$project" -f "$compose_file" "$@"; }
cleanup() {
  compose down -v --remove-orphans >/dev/null 2>&1 || true
  # The container writes as root; remove its files the same way.
  docker run --rm -v "$work:/w" --entrypoint rm "$backup_image" -rf /w/backups >/dev/null 2>&1 || true
  rm -rf "$work"
}
trap cleanup EXIT

failures=0
expect() {
  if [[ "$2" == "$3" ]]; then echo "ok   $1"; else echo "FAIL $1: want $3, got $2"; failures=$((failures + 1)); fi
}
fails() { if "$@" >/dev/null 2>&1; then echo no; else echo yes; fi; }
count() { wc -l | tr -d ' '; }
dumps() { find "$BACKUP_DIR" -maxdepth 1 -name 'nahbar-*.dump.age' | sort; }
status_field() { python3 -c 'import json,sys; print(json.load(sys.stdin)[sys.argv[1]])' "$1" <<<"$status"; }
restore() {
  compose run --rm -T --pull never -v "$work/identity.txt:/run/secrets/age-identity:ro" backup \
    backup-restore "/backups/$dumpname" matthias_restore
}
row_counts() {
  compose exec -T postgres psql -U matthias -d "$1" -XAtq -c "
    SELECT table_name || '=' || (xpath('/row/c/text()',
      query_to_xml(format('SELECT count(*) AS c FROM public.%I', table_name), false, true, '')))[1]::text
    FROM information_schema.tables
    WHERE table_schema = 'public' AND table_type = 'BASE TABLE' ORDER BY table_name"
}

# Retention, on files only: 50 daily backups (1 Jan to 19 Feb), a second
# backup on 19 Feb and two manual dumps.
retained="$(docker run --rm --entrypoint sh "$backup_image" -c '
  mkdir -p /b && cd /b
  for d in $(seq 0 49); do
    touch "nahbar-$(date -u -d "@$((1767225600 + d * 86400))" +%Y%m%dT023000Z).dump.age"
  done
  touch nahbar-20260219T010000Z.dump.age backup-2025-12-01.sql.gz matthias-2025-12-01.dump
  BACKUP_DIR=/b BACKUP_KEEP_DAILY=14 BACKUP_KEEP_MONTHLY=12 backup-prune 2>/dev/null
  ls /b')"
expect "retention keeps 14 days plus the newest backup of each older month" \
  "$(grep -c '^nahbar-' <<<"$retained")" 15
expect "retention keeps the newest backup of January" "$(grep -c '^nahbar-20260131T023000Z' <<<"$retained")" 1
expect "retention drops the rest of January" "$(grep -c '^nahbar-202601[0-2]' <<<"$retained" || true)" 0
expect "retention keeps only the newest backup of a day" "$(grep -c '^nahbar-20260219' <<<"$retained")" 1
expect "retention leaves manual backups alone" "$(grep -c -e '^backup-' -e '^matthias-' <<<"$retained")" 2

compose pull --policy missing postgres
compose up -d --pull never --wait postgres
compose up --pull never migrate seed >/dev/null
compose up -d --pull never backup

if out="$(compose exec -T backup backup-now 2>&1)"; then refused=no; else refused=yes; fi
expect "no recipient: backup-now fails" "$refused" yes
expect "no recipient: the error names BACKUP_AGE_RECIPIENT" "$(grep -c 'BACKUP_AGE_RECIPIENT' <<<"$out")" 1
expect "no recipient: no dump is written" "$(dumps | count)" 0

docker run --rm --entrypoint age-keygen "$backup_image" >"$work/identity.txt" 2>/dev/null
BACKUP_AGE_RECIPIENT="$(grep -o 'age1[0-9a-z]*' "$work/identity.txt" | head -1)"
export BACKUP_AGE_RECIPIENT
compose up -d --pull never backup
compose exec -T backup backup-now

dump="$(dumps | head -1)"
dumpname="$(basename "$dump")"
expect "one encrypted dump is written" "$(dumps | count)" 1
# The container writes as root with private modes; read its files from inside.
expect "the dump is age-encrypted" "$(compose exec -T backup head -c 21 "/backups/$dumpname")" "age-encryption.org/v1"
status="$(compose exec -T backup cat /var/lib/nahbar-backup/status.json)"
expect "the status names the dump" "$(status_field file)" "$dumpname"
expect "the status carries the dump's sha256" "$(status_field sha256)" \
  "$(docker run --rm -v "$BACKUP_DIR:/b:ro" --entrypoint sha256sum "$backup_image" "/b/$dumpname" | cut -d' ' -f1)"

expect "unreachable database: backup-now fails" "$(fails compose exec -T -e PGHOST=no-such-host backup backup-now)" yes
expect "unreachable database: no partial file is left" "$(find "$BACKUP_DIR" -name '.*partial' | count)" 0
expect "unreachable database: the status is unchanged" \
  "$(compose exec -T backup cat /var/lib/nahbar-backup/status.json)" "$status"

restore
before="$(row_counts matthias)"
expect "the backed-up database has demo clients" "$(grep -c '^clients=[1-9]' <<<"$before")" 1
expect "the restored database has the same row counts" "$(row_counts matthias_restore)" "$before"

expect "restore refuses an existing database" "$(fails restore)" yes

# The upload path, with a local directory as the rclone target.
compose exec -T -e BACKUP_RCLONE_REMOTE=/backups/offsite backup backup-now 2>/dev/null
expect "the upload copies the newest dump" "$(compose exec -T backup ls /backups/offsite)" \
  "$(basename "$(dumps | tail -1)")"

exit "$failures"
