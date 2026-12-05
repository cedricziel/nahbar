#!/bin/sh
# Moves every file of a Flutter web build except the entry points under
# v/<content hash>/, which nginx serves as immutable, and points the bootstrap
# and the service worker cache there. Prints the hash. Usage: version-web.sh <dir>
set -eu
cd "${1:?usage: version-web.sh <build dir>}"

# These keep their URLs: the page, what it and the manifest name, and the
# files the browser or the app look up by name.
keep=" index.html 50x.html flutter_bootstrap.js sw.js manifest.json favicon.png favicon.svg icons version.json flutter_service_worker.js .last_build_id "
set --
for f in * .last_build_id; do
  case "$keep" in *" $f "*) ;; *) [ -e "$f" ] && set -- "$@" "$f" ;; esac
done

hash=$(find "$@" -type f | LC_ALL=C sort | xargs sha256sum | sha256sum | cut -c1-16)
mkdir -p "v/$hash"
mv "$@" "v/$hash/"

sed -i "s|^const BUILD_DIR = \"\";|const BUILD_DIR = \"v/$hash/\";|" flutter_bootstrap.js
sed -i "s|^const CACHE = 'nahbar-app';|const CACHE = 'nahbar-$hash';|" sw.js
grep -q "^const BUILD_DIR = \"v/$hash/\";" flutter_bootstrap.js
grep -q "^const CACHE = 'nahbar-$hash';" sw.js
echo "$hash"
