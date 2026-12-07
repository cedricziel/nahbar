#!/usr/bin/env bash
# Checks that preflight removes only containers whose compose project label
# differs from the stack's project, and leaves the stack's own alone.
set -euo pipefail
cd "$(dirname "$0")/.."

tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
mkdir -p "$tmp/bin"

cat > "$tmp/bin/docker" <<'SH'
#!/usr/bin/env bash
case "$1" in
  compose) echo '{"name":"ix-matthias","services":{"postgres":{},"api":{}}}' ;;
  ps) printf 'ix-matthias-postgres-1\nix-matthias-api-1\nmatthias-dev-api-1\nix-other-db-1\n' ;;
  inspect)
    case "$4" in
      ix-matthias-postgres-1) echo old-project ;;
      ix-matthias-api-1) echo ix-matthias ;;
      matthias-dev-api-1) echo matthias-dev ;;
      *) echo ix-other ;;
    esac
    ;;
  rm) printf '%s\n' "$3" >> "$RM_LOG" ;;
esac
SH
chmod +x "$tmp/bin/docker"

: > "$tmp/removed"
PATH="$tmp/bin:$PATH" RM_LOG="$tmp/removed" ./preflight.sh . >/dev/null

if grep -qx 'ix-matthias-postgres-1' "$tmp/removed"; then
  echo "ok   stale container removed"
else
  echo "FAIL stale container was left in place"; exit 1
fi
if grep -qx 'ix-matthias-api-1' "$tmp/removed"; then
  echo "FAIL running stack container was removed"; exit 1
else
  echo "ok   stack container kept"
fi
if grep -qx 'matthias-dev-api-1' "$tmp/removed"; then
  echo "FAIL sibling project container was removed"; exit 1
else
  echo "ok   sibling project container kept"
fi
if grep -qx 'ix-other-db-1' "$tmp/removed"; then
  echo "FAIL unrelated container was removed"; exit 1
else
  echo "ok   unrelated container kept"
fi
