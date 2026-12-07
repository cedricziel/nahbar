#!/usr/bin/env bash
# Remove containers that carry this stack's names but belong to another compose
# project. An interrupted `docker compose up` can leave such a container behind
# in `created` state; compose then refuses to create its replacement ("name is
# already in use") and every later deploy fails the same way. `app.stop` does
# not remove it, and `app.delete` cannot remove what its compose project does
# not own.
#
#   ./preflight.sh [directory-with-docker-compose.yml]
#
# Runs before `docker compose down` in deploy.sh. Safe to run repeatedly: it
# only removes containers whose compose project label differs from this one.
set -euo pipefail

DEST="${1:-$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)}"
cd "$DEST"

project="$(docker compose config --format json |
  python3 -c 'import json, sys; print(json.load(sys.stdin).get("name", ""))')"
if [ -z "$project" ]; then
  echo "preflight: could not read the compose project name" >&2
  exit 1
fi

# TrueNAS installs the same compose file as app "ix-<name>"; accept both
# spellings so a stale container from either path is found.
projects=("$project")
case "$project" in
  ix-*) ;;
  *) projects+=("ix-$project") ;;
esac

removed=0
for candidate in "${projects[@]}"; do
  while IFS= read -r name; do
    [ -n "$name" ] || continue
    owner="$(docker inspect -f '{{ index .Config.Labels "com.docker.compose.project" }}' "$name" 2>/dev/null || true)"
    if [ "$owner" != "$candidate" ]; then
      echo "preflight: removing orphan container $name (compose project '${owner:-none}')"
      docker rm -f "$name" >/dev/null
      removed=$((removed + 1))
    fi
  done < <(docker ps -a --format '{{.Names}}' | grep -E "^${candidate}-" || true)
done

echo "preflight: $removed orphan container(s) removed for project $project"
