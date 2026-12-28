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

## Hausadressen in Nordrhein-Westfalen

Nahbar sucht die Position einer Adresse im eigenen Verzeichnis der Hausadressen. Die Adresse verlässt Nahbar dabei nicht; geladen wird nur die öffentliche Datei.

| | |
| --- | --- |
| Quelle | [Gebäudereferenzen, Geobasis NRW](https://www.opengeodata.nrw.de/produkte/geobasis/lk/akt/gebref_txt/) |
| Lizenz | [Datenlizenz Deutschland – Zero – Version 2.0](https://www.govdata.de/dl-de/zero-2-0) |
| Umfang | 4.513.544 Einträge in 396 Gemeinden, geprüft mit dem Datenstand 01.10.2026 |
| Bearbeitung | Umrechnung von EPSG:25832 nach WGS84; angeglichene Schreibweise von Straßen und Orten |
| Aktualisierung | Dienst `addresses`, siehe `docs/betrieb/betriebshandbuch.md` |

Die Datei enthält keine Postleitzahlen und keine Ortsteile. Kommt eine Straße mit derselben Hausnummer in einer Gemeinde mehrfach vor, meldet Nahbar die Adresse als mehrdeutig. Das betrifft 0,13 % der Adressen, vor allem in Duisburg. Adressen außerhalb von NRW fehlen.

## Straßenkarte

Der Routing-Dienst berechnet Fahrtstrecken auf einer Karte von OpenStreetMap. Er läuft im eigenen Stack; geladen wird nur die öffentliche Karte.

| | |
| --- | --- |
| Quelle | [Geofabrik, Nordrhein-Westfalen](https://download.geofabrik.de/europe/germany/nordrhein-westfalen.html), © [OpenStreetMap-Mitwirkende](https://www.openstreetmap.org/copyright) |
| Lizenz | [Open Database License 1.0](https://opendatacommons.org/licenses/odbl/1-0/) |
| Bearbeitung | Aufbereitung mit [OSRM](https://project-osrm.org) und dem Profil für Autos |
| Aktualisierung | Dienst `osrm-download`, siehe `docs/betrieb/routing-einrichten.md` |
