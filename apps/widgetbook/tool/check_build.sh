#!/usr/bin/env bash
# Fails when the web build of the catalog holds an address of a real instance,
# a local API address, the API base the app falls back to, or the demo login.
# The catalog is public: it must run without an API and ship no way into one.
#
#   tool/check_build.sh [build/web]
set -euo pipefail

dir="${1:-build/web}"
[ -d "$dir" ] || { echo "check_build: $dir is not a directory" >&2; exit 2; }

forbidden=(58lab.org localhost 127.0.0.1 demo1234 demo@matthias.de)
status=0
hits="$(mktemp)"
trap 'rm -f "$hits"' EXIT

for needle in "${forbidden[@]}"; do
  if grep -rIlF -- "$needle" "$dir" > "$hits" 2>/dev/null; then
    echo "check_build: '$needle' found in the build:" >&2
    sed 's/^/  /' "$hits" >&2
    status=1
  fi
done

# `/api/v1` is only allowed as the tail of the placeholder `https://api.invalid`.
allowed='https://api.invalid/api/v1'
while IFS= read -r hit; do
  case "$hit" in
    *"$allowed") ;;
    *)
      echo "check_build: '/api/v1' without '$allowed' in the build: …${hit}" >&2
      status=1
      ;;
  esac
done < <(grep -rIohE -- '.{0,30}/api/v1' "$dir" || true)

if [ "$status" -eq 0 ]; then
  echo "check_build: $dir is free of API targets and the demo login."
fi
exit "$status"
