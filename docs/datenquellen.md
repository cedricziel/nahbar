# Datenquellen

Nahbar ruft zur Laufzeit keine fremden Dienste für Stammdaten ab. Was an fremden Daten im Produkt steckt, steht hier mit Quelle, Lizenz und Stand.

## Postleitzahlen und Orte

Beim Anlegen und Bearbeiten eines Kunden schlägt Nahbar zur Postleitzahl den Ort vor. Die Zuordnung stammt aus den **GeoNames Postal Codes** für Deutschland und liegt als Datei im API-Image. Die Eingabe verlässt Nahbar nicht.

| | |
| --- | --- |
| Quelle | [GeoNames Postal Codes, Deutschland](https://download.geonames.org/export/zip/DE.zip) von [www.geonames.org](https://www.geonames.org) |
| Lizenz | [Creative Commons Attribution 4.0](https://creativecommons.org/licenses/by/4.0/) |
| Stand | Abruf am 10.12.2026 |
| Bearbeitung | Nur Orte, deren Name GeoNames einem Ortsverzeichnis zuordnen konnte, je Postleitzahl alphabetisch. Postleitzahlen von Firmen, Behörden und Hochschulen fehlen. |

Die Daten können veralten. Dann schlägt Nahbar keinen Ort vor und das Feld „Ort“ bleibt frei eingebbar. Eine Aktualisierung erzeugt `scripts/update-plz.sh`; ein Pull Request im Jahr genügt.
