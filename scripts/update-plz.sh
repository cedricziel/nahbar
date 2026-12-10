#!/usr/bin/env bash
# Refresh apps/api/internal/postcode/plz.tsv from the GeoNames postal code list
# for Germany (CC BY 4.0, https://www.geonames.org). Run once a year, review the
# diff and commit it.
#
# Usage: scripts/update-plz.sh [path/to/DE.zip]
# Without an argument the list is downloaded.
set -euo pipefail

URL="https://download.geonames.org/export/zip/DE.zip"
REPO=$(git -C "$(dirname "$0")" rev-parse --show-toplevel)
OUT="$REPO/apps/api/internal/postcode/plz.tsv"
WORK=$(mktemp -d)
trap 'rm -rf "$WORK"' EXIT

if [ $# -ge 1 ]; then
  cp "$1" "$WORK/DE.zip"
else
  curl -sSfL --max-time 120 -o "$WORK/DE.zip" "$URL"
fi
unzip -q -o "$WORK/DE.zip" DE.txt -d "$WORK"

# DE.txt is tab separated: country, postal code, place, ..., accuracy. Besides
# places it lists companies, authorities and universities that own a postal code
# ("Commerzbank AG"). Those rows have no accuracy: GeoNames fixes the position
# of a row by matching its name to a place, and accuracy 1, 4 or 6 marks a match.
# Keep only matched rows, and per code the distinct places, sorted. Codes that
# belong only to institutions drop out; nobody lives there.
python3 -I - "$WORK/DE.txt" "$OUT" "$(date +%F)" "$URL" <<'PY'
import re
import sys

source, target, fetched, url = sys.argv[1:5]
places = {}
with open(source, encoding="utf-8") as handle:
    for line in handle:
        fields = line.rstrip("\n").split("\t")
        if len(fields) < 12 or fields[11].strip() not in ("1", "4", "6"):
            continue
        plz, place = fields[1].strip(), fields[2].strip()
        if re.fullmatch(r"[0-9]{5}", plz) and place:
            places.setdefault(plz, set()).add(place)
if len(places) < 8000:
    sys.exit(f"update-plz: only {len(places)} postal codes in {source}, refusing to write")
with open(target, "w", encoding="utf-8", newline="\n") as out:
    out.write("# Postleitzahlen und Orte in Deutschland, aufbereitet von scripts/update-plz.sh.\n")
    out.write(f"# Quelle: GeoNames Postal Codes, {url}\n")
    out.write("# Lizenz: Creative Commons Attribution 4.0 (https://creativecommons.org/licenses/by/4.0/), https://www.geonames.org\n")
    out.write(f"# Abruf: {fetched}\n")
    out.write("# Aufbereitung: nur Orte, deren Name GeoNames einem Ortsverzeichnis zuordnen konnte; Firmen- und Behördenpostleitzahlen fehlen.\n")
    out.write("# Zeilen: Postleitzahl, Tab, Orte alphabetisch durch Tab getrennt.\n")
    for plz in sorted(places):
        out.write(plz + "\t" + "\t".join(sorted(places[plz])) + "\n")
print(f"update-plz: {len(places)} postal codes written to {target}")
PY
