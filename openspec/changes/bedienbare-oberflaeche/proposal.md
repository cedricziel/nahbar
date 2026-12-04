# Proposal

## Why

Rund 20 Schaltflächen sahen bedienbar aus und taten nichts, und der Konflikthinweis im Dienstplan zeigte erfundene Namen. Das Suchfeld in der Kopfzeile war nur ein Bild mit dem Kürzel „⌘K“. Sieben Icon-Buttons hatten keine Beschriftung, sodass ein Screenreader nur „Schaltfläche“ vorlas (Issue #137).

## What Changes

- „Neuer Einsatz“ (Übersicht) und „Dienstplan öffnen“ (Termine) öffnen den Dienstplan. „Einsatz planen“ (Kunde) und „Einsatz zuweisen“ (Mitarbeitende) öffnen ihn gefiltert auf die Person. „Urlaub eintragen“ öffnet das Abwesenheitsformular mit der Person vorbelegt. „Kalender“ (Urlaub) springt zum Abwesenheitskalender.
- Exporte: „Export“ bei Kunden, Mitarbeitenden, Budgets und Terminen, „Mahnliste“ im Mahnwesen und „Bericht“ auf der Übersicht speichern genau die Liste als CSV, die der Bildschirm gerade zeigt, mit Filtern und Rollensicht. Das Format ist Excel-tauglich: Semikolon, UTF-8 mit BOM, deutsche Kopfzeilen, Zahlen und Daten, Dateiname wie `kunden-2026-12-04.csv`. Die Dateien entstehen in der App aus den geladenen Daten, nicht auf dem Server.
- „Alle anzeigen“ (letzte Einsätze eines Kunden) öffnet die Terminliste, gefiltert auf diesen Kunden. „Details“ (Feld-App) und der Pfeil in der Terminliste öffnen den Einsatz.
- Der Konflikthinweis im Dienstplan zeigt keine erfundenen Konflikte mehr, sondern berechnet sie aus Krankmeldungen sowie genehmigten und beantragten Abwesenheiten von Mitarbeitenden mit Einsätzen in der angezeigten Woche. Offene Anträge führen mit „Antrag prüfen“ zur Urlaubsseite, betroffene Einsätze mit „Vertretung vorschlagen“ in den bestehenden Vertretungsdialog. Ohne Konflikte erscheint der Hinweis nicht.
- „Änderungsprotokoll“ und „Speichern“ in den Einstellungen entfallen: Die Formulare speichern selbst, das Änderungsprotokoll entsteht in einer eigenen Änderung.
- Die Kopfzeilen-Suche findet Kunden und Mitarbeitende nach Namen und Rechnungen nach Nummer oder Kunde, aus den bereits geladenen Daten des Mandanten und nur in Bereichen, die die Rolle öffnen darf. Das Kürzel „⌘K“ entfällt.
- Seitliches Wischen wechselt in der Feld-App die Tabs und im schmalen Dienstplan die Tage. Auf Touch-Geräten verschiebt erst langes Drücken einen Einsatz, damit Wischen über dem Dienstplan scrollt.
- Jeder Icon-Button hat einen deutschen Tooltip. Ein Test schlägt fehl, sobald in `lib/` ein leerer Handler oder ein Icon-Button ohne Tooltip auftaucht.

Nicht-Ziele: serverseitige Exporte, ein Änderungsprotokoll in den Einstellungen, eine serverseitige Volltextsuche, Tastenkürzel.

## Capabilities

### New Capabilities

- `bedienbare-oberflaeche`: keine Attrappen, Kopfzeilen-Suche, beschriftete Icon-Buttons, Wischgesten.

### Modified Capabilities

Keine.

## Impact

- **Frontend:** mehrere Seiten unter `screens/`, neue `screens/global_search.dart`, `csv_export.dart` und `schedule_conflicts.dart`, `screens/shell.dart`.
- **Backend:** keine Änderung.
- **Deployment:** keine Änderung am Hive-Compose-Stack, keine Migration.
