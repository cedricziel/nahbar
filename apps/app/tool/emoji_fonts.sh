#!/usr/bin/env bash
# The web app serves the emoji fonts that Flutter's engine downloads on demand
# from its own origin (web/fallback-fonts). The engine names the files, and a
# Flutter upgrade may rename them, which would silently turn emoji into boxes.
#
#   tool/emoji_fonts.sh          fail unless web/fallback-fonts holds them
#   tool/emoji_fonts.sh <dir>    the same for a built copy, e.g. build/web/fallback-fonts
#   tool/emoji_fonts.sh --fetch  download them into web/fallback-fonts
set -euo pipefail
app=$(cd "$(dirname "$0")/.." && pwd)
fetch=""
dir="$app/web/fallback-fonts"
case "${1:-}" in
  --fetch) fetch=yes ;;
  ?*) case "$1" in /*) dir=$1 ;; *) dir="$PWD/$1" ;; esac ;;
esac
cd "$app"

flutter precache --web >/dev/null
root=$(flutter --version --machine | sed -n 's/.*"flutterRoot": *"\([^"]*\)".*/\1/p')
list="$root/bin/cache/flutter_web_sdk/lib/ui/src/engine/font_fallback_data.dart"
expected=$(grep -A1 -E "'Noto Color Emoji [0-9]+'" "$list" |
  grep -oE "'[^']+\.woff2'" | tr -d "'" | LC_ALL=C sort)
if [ -z "$expected" ]; then
  echo "emoji_fonts: no emoji fonts found in $list; the engine's list changed." >&2
  exit 1
fi

if [ -n "$fetch" ]; then
  work=$(mktemp -d)
  trap 'rm -rf "$work"' EXIT
  while read -r path; do
    mkdir -p "$work/$(dirname "$path")"
    curl -fsS --proto '=https' -o "$work/$path" "https://fonts.gstatic.com/s/$path"
    [ "$(head -c4 "$work/$path")" = wOF2 ] || { echo "emoji_fonts: $path is no WOFF2 font" >&2; exit 1; }
  done <<<"$expected"
  rm -rf web/fallback-fonts/notocoloremoji/v*
  mkdir -p web/fallback-fonts
  cp -R "$work/." web/fallback-fonts/
fi

present=$(cd "$dir" 2>/dev/null && find . -name '*.woff2' | sed 's|^\./||' | LC_ALL=C sort || true)
if [ "$present" != "$expected" ]; then
  echo "emoji_fonts: $dir does not hold the emoji fonts this Flutter asks for" >&2
  echo "(< expected, > present). Run apps/app/tool/emoji_fonts.sh --fetch." >&2
  diff <(echo "$expected") <(echo "$present") >&2 || true
  exit 1
fi
[ -f "$dir/notocoloremoji/OFL.txt" ] || { echo "emoji_fonts: $dir/notocoloremoji/OFL.txt is missing" >&2; exit 1; }
echo "emoji_fonts: $dir holds the $(wc -l <<<"$expected" | tr -d ' ') emoji fonts and their licence."
