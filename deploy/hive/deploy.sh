#!/usr/bin/env bash
# Pull the images and restart the stack. Run this on Hive, in the directory that
# holds docker-compose.yml and .env (default: the directory of this script).
#
#   IMAGE_TAG=<full commit SHA> ./deploy.sh    # pin a release, also the rollback
#   ./deploy.sh                                # IMAGE_TAG from .env, else main
#
# The primary deploy path is the TrueNAS app (see README.md); this script does
# the same from a shell. Nothing is built or copied here: CI publishes the images.
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
DEST="${HIVE_DEST:-$SCRIPT_DIR}"
cd "$DEST"

test -f .env || {
  echo "Missing $DEST/.env. Copy .env.example and fill it in."
  exit 1
}
grep -q '^APP_DB_PASSWORD=.' .env || {
  echo "$DEST/.env lacks APP_DB_PASSWORD. Add it (see .env.example) before deploying."
  exit 1
}

echo "==> Preflight: remove containers left by interrupted deploys"
"$SCRIPT_DIR/preflight.sh" "$DEST"

project="$(docker compose config --format json |
  python3 -c 'import json, sys; print(json.load(sys.stdin).get("name", ""))')"
if docker compose ls --format json | grep -q "\"Name\":\"ix-${project}\""; then
  echo "The TrueNAS app ix-${project} manages this stack. Deploy it under Apps → ${project} instead." >&2
  exit 1
fi

echo "==> Pull images (tag: ${IMAGE_TAG:-from .env, default main})"
docker compose pull

echo "==> Recreate stack"
# down first: an interrupted up can leave a container that compose cannot
# replace, and every later up fails on the name conflict.
docker compose down --remove-orphans
# --pull never: the explicit pull above already fetched; a second pull after
# `down` would leave the stack stopped if the registry failed just then.
docker compose up -d --remove-orphans --pull never
docker compose ps

echo "==> Healthcheck"
web_port="$(docker compose port web 80)"
curl --retry 12 --retry-delay 5 --retry-connrefused -fsS "http://127.0.0.1:${web_port##*:}/healthz" >/dev/null || {
  echo "Healthcheck failed. Check: cd $DEST && docker compose logs --tail=100"
  exit 1
}

echo "Deployed. Running images:"
docker compose images
