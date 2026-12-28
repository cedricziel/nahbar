# Eigener Routing-Dienst für Fahrtstrecken

## Why

Ohne Routing-Dienst rechnet Nahbar mit Luftlinie mal 1,3. Für ausgezahlte Fahrtkosten soll die Strecke auf der Straße zählen.

## What Changes

- Der Hive-Stack erhält einen eigenen OSRM-Dienst ohne veröffentlichten Port. Maßgeblich ist die schnellste Route.
- Ein getrennter Dienst lädt die Straßenkarte, bereitet sie auf und erneuert sie.
- Fällt der Dienst aus oder liegt ein Punkt außerhalb der Karte, bleibt die gekennzeichnete Schätzung.

## Capabilities

### New Capabilities

- `routing-dienst`: Betrieb des Routing-Dienstes, Kartenbereich, Ausfall.

## Nicht-Ziele

- Kein Cloud-Routing und kein öffentlicher Demo-Server.
- Keine kürzeste Route, keine Verkehrslage, keine Karte in der App.
- Bereits berechnete Fahrten ändern sich nicht von selbst; offene Fahrten berechnet `/app/positions` auf Wunsch neu.

## Impact

Hive-Stack, OSRM-Anbindung der API, Betriebs- und Datenschutzdokumentation. Voraussetzung ist der Change `adresskoordinaten`.
