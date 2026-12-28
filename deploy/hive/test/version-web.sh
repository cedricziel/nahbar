#!/usr/bin/env bash
# Runs version-web.sh on a fake Flutter build in the web image's base image and
# checks that the build's files move under v/<hash>/, that the bootstrap and
# the service worker point there, that the hash follows the content, and that
# compressible files get a gzip copy next to them.
set -euo pipefail
cd "$(dirname "$0")/.."

IMAGE="nginx:1.31-alpine"
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

fake_build() {
  mkdir -p "$1/canvaskit" "$1/assets/fonts" "$1/icons" "$1/fallback-fonts/emoji"
  echo emoji >"$1/fallback-fonts/emoji/0.woff2"
  echo "main $2" >"$1/main.dart.js"
  echo part >"$1/main.dart.js_1.part.js"
  echo wasm >"$1/canvaskit/canvaskit.wasm"
  echo font >"$1/assets/fonts/Roboto.ttf"
  echo manifest >"$1/assets/AssetManifest.bin"
  echo html >"$1/index.html"
  echo icon >"$1/icons/Icon-192.png"
  cp ../../apps/app/web/flutter_bootstrap.js ../../apps/app/web/sw.js "$1/"
}

run() {
  docker run --rm --user "$(id -u):$(id -g)" -v "$PWD/version-web.sh:/version-web.sh:ro" -v "$1:/build" \
    "$IMAGE" sh /version-web.sh /build
}

failures=0
expect() {
  if [[ "$2" == "$3" ]]; then echo "ok   $1"; else echo "FAIL $1: want $3, got $2"; failures=$((failures + 1)); fi
}
yes_no() { if "$@"; then echo yes; else echo no; fi; }

fake_build "$work/a" 1
fake_build "$work/b" 1
fake_build "$work/c" 2
hash_a=$(run "$work/a")
hash_b=$(run "$work/b")
hash_c=$(run "$work/c")
dir="$work/a/v/$hash_a"

expect "hash is 16 hex digits" "$(yes_no grep -qE '^[0-9a-f]{16}$' <<<"$hash_a")" yes
expect "same content, same hash" "$hash_b" "$hash_a"
expect "other content, other hash" "$(yes_no test "$hash_c" != "$hash_a")" yes
for f in main.dart.js main.dart.js_1.part.js canvaskit/canvaskit.wasm assets/fonts/Roboto.ttf; do
  expect "$f moved" "$(yes_no test -f "$dir/$f" -a ! -e "$work/a/$f")" yes
done
for f in index.html flutter_bootstrap.js sw.js icons/Icon-192.png fallback-fonts/emoji/0.woff2; do
  expect "$f stays" "$(yes_no test -f "$work/a/$f")" yes
done
expect "bootstrap loads from v/<hash>/" "$(grep '^const BUILD_DIR' "$work/a/flutter_bootstrap.js")" \
  "const BUILD_DIR = \"v/$hash_a/\";"
expect "service worker cache carries the hash" "$(grep '^const CACHE' "$work/a/sw.js")" \
  "const CACHE = 'nahbar-$hash_a';"
for f in main.dart.js main.dart.js_1.part.js canvaskit/canvaskit.wasm assets/fonts/Roboto.ttf; do
  expect "$f has a gzip copy of itself" "$(gzip -dc "$dir/$f.gz" 2>&1)" "$(cat "$dir/$f")"
done
for f in v/$hash_a/assets/AssetManifest.bin icons/Icon-192.png index.html flutter_bootstrap.js; do
  expect "$f has no gzip copy" "$(yes_no test ! -e "$work/a/$f.gz")" yes
done
expect "flutter placeholders untouched" "$(head -1 "$work/a/flutter_bootstrap.js")" "{{flutter_js}}"

exit "$failures"
