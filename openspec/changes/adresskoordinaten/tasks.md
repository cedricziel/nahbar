# Tasks

## 1. Adressverzeichnis

- [ ] 1.1 Suche mit angeglichenen Schreibweisen und Umrechnung nach WGS84; Verifikation: Go-Tests gegen Referenzpunkte, Abweichung unter 1 m
- [ ] 1.2 Befehl `addresses` lädt das Verzeichnis in einer Transaktion und überspringt einen frischen Bestand; Verifikation: Go-Test mit erfundener Datei, einmaliger Lauf mit den echten Daten
- [ ] 1.3 Dienst `addresses` im Hive-Stack, Sicherung ohne Verzeichnis; Verifikation: `docker compose config`, Sicherungstest

## 2. Positionen

- [ ] 2.1 Stand der Position, Ermittlung bei Kundschaft, Mitarbeitenden, Import und Träger; Verifikation: Integrationstests je Weg
- [ ] 2.2 Position von Hand setzen und zurücksetzen; Verifikation: Integrations- und Rechtetests
- [ ] 2.3 Fahrtenkette ohne Ersatzpunkte; Verifikation: Integrationstests für fehlendes Büro, fehlenden Wohnort und fehlende Kundenposition
- [ ] 2.4 Keine Koordinaten in Protokoll und Webhooks, Löschung bei Anonymisierung; Verifikation: Datenschutztests

## 3. App

- [ ] 3.1 Stand und Dialog „Position setzen“ in Kundenakte, Personalangaben und Stammdaten; Verifikation: Widget-Tests und Katalogeinträge

## 4. Bestand (nach Freigabe)

- [ ] 4.1 Positionen für den Bestand ermitteln; Verifikation: Probelauf nennt Anzahlen, zweiter Lauf ändert nichts
- [ ] 4.2 Offene Fahrten neu berechnen; Verifikation: Test, dass Fahrten in Abrechnungen, korrigierte und verworfene Fahrten gleich bleiben

## 5. Auslieferung

- [ ] 5.1 Deploy nach Hive (Orchestrator) und URL melden; Verifikation: `/readyz` nennt den Commit, das Protokoll von `addresses` nennt den Umfang
