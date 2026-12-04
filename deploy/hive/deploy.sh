#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
HIVE_HOST="${HIVE_HOST:-hive}"
HIVE_DEST="${HIVE_DEST:-/mnt/hive/apps/matthias}"
WEB_PORT="${WEB_PORT:-8088}"
APP_URL="${APP_URL:-https://nahbar.58lab.org}"

echo "==> Build API (linux/amd64)"
mkdir -p "$ROOT/deploy/hive/bin"
cd "$ROOT/apps/api"
go mod tidy
for cmd in server migrate seed retention; do
  output="$cmd"
  if [[ "$cmd" == server ]]; then output=api; fi
  CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" \
    -o "$ROOT/deploy/hive/bin/$output" "./cmd/$cmd"
done

echo "==> Build Flutter web"
cd "$ROOT/apps/app"
flutter pub get
flutter build web --release
rm -rf "$ROOT/deploy/hive/web"
mkdir -p "$ROOT/deploy/hive/web"
cp -R build/web/. "$ROOT/deploy/hive/web/"

echo "==> Check remote .env"
ssh "$HIVE_HOST" "test -f '$HIVE_DEST/.env'" || {
  echo "Missing $HIVE_DEST/.env on $HIVE_HOST. Copy deploy/hive/.env.example and fill it in."
  exit 1
}

ssh "$HIVE_HOST" "grep -q '^APP_DB_PASSWORD=.' '$HIVE_DEST/.env'" || {
  echo "$HIVE_DEST/.env on $HIVE_HOST lacks APP_DB_PASSWORD. Add it (see deploy/hive/.env.example) before deploying."
  exit 1
}

echo "==> Sync release to $HIVE_HOST:$HIVE_DEST"
ssh "$HIVE_HOST" "mkdir -p '$HIVE_DEST'"
rsync -az --exclude '.env' --exclude 'data' --exclude 'releases' \
  "$ROOT/deploy/hive/" "$HIVE_HOST:$HIVE_DEST/"
rsync -az --delete "$ROOT/deploy/hive/web/" "$HIVE_HOST:$HIVE_DEST/web/"

echo "==> Start stack"
ssh "$HIVE_HOST" "cd '$HIVE_DEST' && docker compose --env-file .env up -d --build --remove-orphans && docker compose ps"

echo "==> Healthcheck"
ssh "$HIVE_HOST" "curl -fsS 'http://127.0.0.1:${WEB_PORT}/healthz' >/dev/null" || {
  echo "Healthcheck failed. Check: ssh $HIVE_HOST 'cd $HIVE_DEST && docker compose logs --tail=100'"
  exit 1
}

echo "Deployed: $APP_URL"
