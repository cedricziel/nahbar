#!/bin/sh
# Moves every file of a Flutter web build except the entry points and the
# fallback fonts, which are versioned by their own names, under
# v/<content hash>/, which nginx serves as immutable, and points the bootstrap
# and the service worker cache there, and stores a gzip copy of each compressible
# file next to it for nginx's gzip_static. Prints the hash.
# Usage: version-web.sh <dir>
set -eu
cd "${1:?usage: version-web.sh <build dir>}"

# These keep their URLs: the page, what it and the manifest name, and the
# files the browser or the app look up by name. The fallback fonts keep theirs
# so that a copy a browser holds stays good after the next build.
keep=" index.html 50x.html flutter_bootstrap.js sw.js manifest.json favicon.png favicon.svg icons version.json flutter_service_worker.js .last_build_id fallback-fonts "
set --
for f in * .last_build_id; do
  case "$keep" in *" $f "*) ;; *) [ -e "$f" ] && set -- "$@" "$f" ;; esac
done

hash=$(find "$@" -type f | LC_ALL=C sort | xargs sha256sum | sha256sum | cut -c1-16)
mkdir -p "v/$hash"
mv "$@" "v/$hash/"

# Compressed once here at the highest level instead of on every request.
find "v/$hash" -type f \( -name '*.js' -o -name '*.mjs' -o -name '*.wasm' -o -name '*.json' \
  -o -name '*.ttf' -o -name '*.otf' -o -name '*.css' -o -name '*.svg' \) -exec gzip -9 -k {} +

sed -i "s|^const BUILD_DIR = \"\";|const BUILD_DIR = \"v/$hash/\";|" flutter_bootstrap.js
sed -i "s|^const CACHE = 'nahbar-app';|const CACHE = 'nahbar-$hash';|" sw.js
grep -q "^const BUILD_DIR = \"v/$hash/\";" flutter_bootstrap.js
grep -q "^const CACHE = 'nahbar-$hash';" sw.js
echo "$hash"
