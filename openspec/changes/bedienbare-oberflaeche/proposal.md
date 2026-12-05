# Proposal

## Why

Rund 20 Schaltflächen sahen bedienbar aus und taten nichts. Das Suchfeld in der Kopfzeile war nur ein Bild mit dem Kürzel „⌘K“. Sieben Icon-Buttons hatten keine Beschriftung, sodass ein Screenreader nur „Schaltfläche“ vorlas (Issue #137).

## What Changes

- „Neuer Einsatz“ (Übersicht) und „Dienstplan öffnen“ (Termine) öffnen den Dienstplan. „Einsatz planen“ (Kunde) und „Einsatz zuweisen“ (Mitarbeitende) öffnen ihn gefiltert auf die Person. „Urlaub eintragen“ öffnet das Abwesenheitsformular mit der Person vorbelegt. „Kalender“ (Urlaub) springt zum Abwesenheitskalender.
- Entfernt, bis es die Funktion gibt: „Export“ bei Kunden, Mitarbeitenden, Budgets und Terminen, „Bericht“ (Übersicht), „Mahnliste“, „Änderungsprotokoll“ und „Speichern“ (Einstellungen, die Formulare speichern selbst), „Alle anzeigen“ (letzte Einsätze eines Kunden), „Details“ (Feld-App), der Pfeil in der Terminliste und die Aktionen im Konflikthinweis des Dienstplans.
- Die Kopfzeilen-Suche findet Kunden und Mitarbeitende nach Namen und Rechnungen nach Nummer oder Kunde, aus den bereits geladenen Daten des Mandanten und nur in Bereichen, die die Rolle öffnen darf. Das Kürzel „⌘K“ entfällt.
- Seitliches Wischen wechselt in der Feld-App die Tabs und im schmalen Dienstplan die Tage. Auf Touch-Geräten verschiebt erst langes Drücken einen Einsatz, damit Wischen über dem Dienstplan scrollt.
- Jeder Icon-Button hat einen deutschen Tooltip. Ein Test schlägt fehl, sobald in `lib/` ein leerer Handler oder ein Icon-Button ohne Tooltip auftaucht.

Nicht-Ziele: Exporte für Kunden, Mitarbeitende, Budgets und Termine, ein Änderungsprotokoll in den Einstellungen, eine serverseitige Volltextsuche, Tastenkürzel.

## Capabilities

### New Capabilities

- `bedienbare-oberflaeche`: keine Attrappen, Kopfzeilen-Suche, beschriftete Icon-Buttons, Wischgesten.

### Modified Capabilities

Keine.

## Impact

- **Frontend:** mehrere Seiten unter `screens/`, neue `screens/global_search.dart`, `screens/shell.dart`.
- **Backend:** keine Änderung.
- **Deployment:** keine Änderung am Hive-Compose-Stack, keine Migration.
