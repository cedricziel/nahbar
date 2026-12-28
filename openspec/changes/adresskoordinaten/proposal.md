# Echte Koordinaten für Adressen

## Why

Ab dem 1. April 2027 sollen Fahrtkosten über Nahbar ausgezahlt werden. Die Entfernungen stimmen heute nicht:

- Die App sendet für Kundschaft und Mitarbeitende keine Koordinaten. Neue und importierte Datensätze erhalten 0,0.
- Das Büro jedes Mandanten liegt als Vorgabe in der Düsseldorfer Innenstadt. Nur die Demodaten setzen einen anderen Punkt.
- Ohne Wohnort rechnet die Fahrtenkette stillschweigend ab diesem Büro. Die erste und die letzte Fahrt des Tages beginnen und enden dann in Düsseldorf.
- Hat die Kundenadresse keine Koordinaten, nimmt das System jede Check-in-Position an, auch eine weit entfernte.

## What Changes

- Nahbar führt ein Adressverzeichnis für Nordrhein-Westfalen aus den amtlichen Gebäudereferenzen und sucht Adressen darin im eigenen System. Keine Adresse verlässt Nahbar.
- Anlegen, Bearbeiten und Importieren von Kundschaft und Mitarbeitenden sowie die Stammdaten des Trägers ermitteln die Position der Adresse.
- Jede Position hat einen Stand: gefunden, von Hand gesetzt, nicht gefunden, mehrdeutig, außerhalb des Verzeichnisses oder offen. Das Büro sieht ihn und kann die Position von Hand setzen.
- Eine unbekannte Position ergibt eine unvollständige Fahrt, nie einen Ersatzpunkt.

## Capabilities

### New Capabilities

- `adresskoordinaten`: Adressverzeichnis, Ermittlung und Stand der Position, Setzen von Hand, Wirkung auf Fahrten.

### Modified Capabilities

- `fahrtkosten` (Change `mvp-prototyp`): Szenario „Fehlende Position“ verlangt die Position der Kundenadresse.

## Nicht-Ziele

- Adressen außerhalb von NRW werden nicht automatisch gefunden. Das Büro setzt sie von Hand.
- Keine Karte in der App und keine Anfrage an einen fremden Adress- oder Kartendienst.
- Keine Einkaufsfahrten (Change `einkaufsfahrten`) und kein Routing auf der Straße (Change `routing-dienst`).
- Fahrten in eingereichten, genehmigten oder unterschriebenen Abrechnungen ändern sich nicht.
- Bestandsdaten und offene Fahrten: Der Vorschlag steht in `design.md` und wird erst nach Freigabe durch den Auftraggeber gebaut.

## Impact

API (Kunde, Mitarbeitende, Träger, Import, Fahrtenkette, Anonymisierung), additive Migration, Betriebsbefehl zum Laden des Verzeichnisses, Hive-Stack, App (Kundenakte, Personalangaben, Stammdaten), Datenschutz- und Betriebsdokumentation.
