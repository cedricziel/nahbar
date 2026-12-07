#!/usr/bin/env bash
# Remove containers that carry this stack's service names but belong to another
# compose project. An interrupted `docker compose up` can leave such a container
# behind in `created` state; compose then refuses to create its replacement
# ("name is already in use") and every later deploy fails the same way.
# `app.stop` does not remove it, and `app.delete` cannot remove what its compose
# project does not own.
#
#   ./preflight.sh [directory-with-docker-compose.yml]
#
# Only names derived from the compose services are considered, so a sibling
# project such as `matthias-dev` is never touched.
set -euo pipefail

DEST="${1:-$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)}"
cd "$DEST"

removed=0
project="$(docker compose config --format json |
  python3 -c 'import json, sys; print(json.load(sys.stdin).get("name", ""))')"
if [ -z "$project" ]; then
  echo "preflight: could not read the compose project name" >&2
  exit 1
fi

# TrueNAS installs the same compose file as app "ix-<name>"; check both
# spellings so a stale container from either path is found.
while IFS=$'\t' read -r name owner_project; do
  if ! docker inspect "$name" >/dev/null 2>&1; then
    continue
  fi
  owner="$(docker inspect -f '{{ index .Config.Labels "com.docker.compose.project" }}' "$name" 2>/dev/null || true)"
  if [ "$owner" != "$owner_project" ]; then
    echo "preflight: removing orphan container $name (compose project '${owner:-none}')"
    docker rm -f "$name" >/dev/null
    removed=$((removed + 1))
  fi
done < <(docker compose config --format json | python3 -c '
import json
import sys

data = json.load(sys.stdin)
project = sys.argv[1]
projects = [project]
if not project.startswith("ix-"):
    projects.append(f"ix-{project}")
for candidate in projects:
    for service, spec in (data.get("services") or {}).items():
        name = (spec or {}).get("container_name") or f"{candidate}-{service}-1"
        print(f"{name}\t{candidate}")
' "$project")

echo "preflight: $removed orphan container(s) removed for project $project"
