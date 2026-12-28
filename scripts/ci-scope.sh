#!/usr/bin/env bash
# Reads changed paths on stdin and prints which CI areas they can break, as
# GitHub step outputs: code (anything beyond specs and docs), api, app.
# Only paths known to be harmless narrow the run; any other path runs it all.
set -euo pipefail

api=false
app=false
seen=false
while IFS= read -r path || [ -n "$path" ]; do
  seen=true
  case "$path" in
    # The Flutter lint and catalog tests read this inventory.
    .claude/skills/ui-components/*) app=true ;;
    openspec/* | docs/* | .claude/*) ;;
    apps/app/* | apps/widgetbook/* | tools/nahbar_lints/*) app=true ;;
    apps/api/*) api=true ;;
    */*) api=true app=true ;;
    *.md) ;;
    *) api=true app=true ;;
  esac
done
[ "$seen" = true ] || { api=true; app=true; }

code=false
if [ "$api" = true ] || [ "$app" = true ]; then code=true; fi
printf 'code=%s\napi=%s\napp=%s\n' "$code" "$api" "$app"
