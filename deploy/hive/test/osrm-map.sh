#!/usr/bin/env bash
# Runs the loops of osrm-download and osrm-prepare from docker-compose.yml once
# each, with stubs for wget and the OSRM tools: a new map replaces the old one
# only when download and preparation both succeed.
# Story: routing-dienst: Erneuerung scheitert
set -euo pipefail
cd "$(dirname "$0")/.."

work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT
mkdir "$work/bin" "$work/map"
env -i PATH="$PATH" HOME="$HOME" POSTGRES_PASSWORD=pg JWT_SECRET=jwt APP_DB_PASSWORD=pw COMPOSE_PROFILES=routing \
  docker compose --env-file /dev/null -f docker-compose.yml config --format json |
  python3 -c 'import json, sys
for name, spec in json.load(sys.stdin)["services"].items():
    if name in ("osrm-download", "osrm-prepare"):
        open(f"{sys.argv[1]}/{name}.sh", "w").write(spec["command"][2].replace("$$", "$"))' "$work"

# The loops end at their first sleep.
printf '#!/bin/sh\nkill "$PPID"\n' >"$work/bin/sleep"
cat >"$work/bin/wget" <<'STUB'
#!/bin/sh
[ "$DOWNLOAD" = ok ] || [ "$DOWNLOAD" = damaged ] || exit 8
case "$4" in
  *.md5) if [ "$DOWNLOAD" = ok ]; then md5sum <part.pbf; else echo "0123456789abcdef0123456789abcdef  map"; fi >"$3" ;;
  *) echo "$MAP" >"$3" ;;
esac
STUB
printf '#!/bin/sh\nfor last; do :; done\ncp "$last" next/map.osrm\n' >"$work/bin/osrm-extract"
printf '#!/bin/sh\ntrue\n' >"$work/bin/osrm-partition"
printf '#!/bin/sh\n[ "$PREPARE" = ok ]\n' >"$work/bin/osrm-customize"
chmod +x "$work"/bin/*

round() { # MAP DOWNLOAD PREPARE
  for step in osrm-download osrm-prepare; do
    # The stub of sleep ends the loop with a signal the shell would report.
    { (cd "$work/map" && PATH="$work/bin:$PATH" MAP="$1" DOWNLOAD="$2" PREPARE="$3" MAX_AGE_DAYS=30 THREADS=1 MAP_URL=https://map.example/x.osm.pbf \
      sh "$work/$step.sh" >>"$work/log" 2>&1) || true; } 2>/dev/null
  done
}
failures=0
expect() {
  if [[ "$2" == "$3" ]]; then echo "ok   $1"; else echo "FAIL $1: want $3, got $2"; failures=$((failures + 1)); fi
}
current() { cat "$work/map/current/map.osrm" 2>/dev/null || echo none; }
outdate() { rm -f "$work/map/fresh" "$work/map/failed"; }

round first missing ok
expect "without a download there is no map" "$(current)" none
round first ok ok
expect "the first map is used" "$(current)" first
round second ok ok
expect "a fresh map is not downloaded again" "$(current)" first
outdate; round second missing ok
expect "a failed download keeps the map" "$(current)" first
round second damaged ok
expect "a damaged download keeps the map" "$(current)" first
round second ok broken
expect "a failed preparation keeps the map" "$(current)" first
round second ok ok
expect "a failed preparation is not repeated at once" "$(current)" first
outdate; command sleep 1; round second ok ok
expect "the next map replaces the old one" "$(current)" second
expect "only the current data stay" "$(find "$work/map" -mindepth 1 -maxdepth 1 ! -name fresh | wc -l)" 2

[[ "$failures" == 0 ]] || cat "$work/log"
exit "$failures"
