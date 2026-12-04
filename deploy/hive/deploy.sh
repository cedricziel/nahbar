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

DEST="${HIVE_DEST:-$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)}"
cd "$DEST"

test -f .env || {
  echo "Missing $DEST/.env. Copy .env.example and fill it in."
  exit 1
}
grep -q '^APP_DB_PASSWORD=.' .env || {
  echo "$DEST/.env lacks APP_DB_PASSWORD. Add it (see .env.example) before deploying."
  exit 1
}

echo "==> Pull images (tag: ${IMAGE_TAG:-from .env, default main})"
docker compose pull

echo "==> Start stack"
docker compose up -d --remove-orphans
docker compose ps

echo "==> Healthcheck"
web_port="$(docker compose port web 80)"
curl --retry 12 --retry-delay 5 --retry-connrefused -fsS "http://127.0.0.1:${web_port##*:}/healthz" >/dev/null || {
  echo "Healthcheck failed. Check: cd $DEST && docker compose logs --tail=100"
  exit 1
}

echo "Deployed. Running images:"
docker compose images
