#!/bin/sh
# Renders every app icon from icon.svg (rounded, transparent corners) and
# icon-fullbleed.svg (square, glyph inside the maskable safe zone).
# Needs rsvg-convert and ImageMagick. Run from apps/app.
set -eu
cd "$(dirname "$0")/../.."
src=tool/icons/icon.svg
full=tool/icons/icon-fullbleed.svg
png() { rsvg-convert -w "$2" -h "$2" "$1" -o "$3"; }

cp "$src" web/favicon.svg
png "$src" 32 web/favicon.png
png "$src" 192 web/icons/Icon-192.png
png "$src" 512 web/icons/Icon-512.png
png "$full" 192 web/icons/Icon-maskable-192.png
png "$full" 512 web/icons/Icon-maskable-512.png
png "$full" 180 web/icons/apple-touch-icon.png

for d in mdpi:48 hdpi:72 xhdpi:96 xxhdpi:144 xxxhdpi:192; do
  png "$src" "${d#*:}" "android/app/src/main/res/mipmap-${d%%:*}/ic_launcher.png"
done

# iOS rejects icons with an alpha channel.
ios=ios/Runner/Assets.xcassets/AppIcon.appiconset
for f in "$ios"/Icon-App-*.png; do
  size=$(magick identify -format '%w' "$f")
  png "$full" "$size" "$f"
  magick "$f" -background '#0F766E' -alpha remove -alpha off "$f"
done
