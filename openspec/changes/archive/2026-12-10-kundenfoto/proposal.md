# Proposal

## Why

Im Video-Feedback vom 09.12.2026 vermisst Matthias auf der Kundenseite ein Foto der Kundin. Im Büro hilft es, Kundinnen bei Anrufen und in Listen zuzuordnen. Eine neue Betreuungskraft erkennt an der Tür, dass sie bei der richtigen Person ist. Heute zeigt Nahbar überall nur Initialen.

## What Changes

- Neue Capability **Kundenfoto**: Je Kunde gibt es höchstens ein Foto. Das Büro lädt es hoch, ersetzt es oder entfernt es. Beim Hochladen bestätigt es, dass die Einwilligung der Kundin vorliegt.
- Erlaubt sind JPEG und PNG bis 5 MB; Nahbar prüft den Dateiinhalt, nicht nur die Endung.
- Die Kundenseite zeigt das Foto im Kopf, die Kundenliste als runden Avatar statt der Initialen. Ohne Foto bleiben die Initialen.
- Die Feld-App zeigt das Foto im Einsatz statt der Initialen, aber nur bei eigenem veröffentlichtem Einsatz. Das ist günstig, weil die Einsatzkarte den gemeinsamen Avatar schon nutzt.
- Das Foto ist Teil von Auskunft, Löschung und Anonymisierung (`datenschutz-betroffenenrechte`).

Nicht-Ziele: mehrere Fotos oder ein Fotoverlauf, Zuschneiden oder Drehen in der App, Aufnahme mit der Kamera in der Feld-App, Foto im Kundenportal, Fotos von Mitarbeitenden, Foto auf Rechnung oder Leistungsnachweis, Gesichtserkennung.

## Capabilities

### New Capabilities

- `kundenfoto`: Ein Foto je Kunde mit Hochladen, Ersetzen, Entfernen und Anzeige in Büro und Feld-App.

### Modified Capabilities

Keine.

## Impact

- **Backend:** neue Tabelle für Kundenfotos (Migration), Routen zum Hochladen, Abrufen und Entfernen, Erweiterung von Auskunft und Löschung.
- **Frontend:** gemeinsamer `Avatar` bekommt eine Variante mit Bild; Kundenseite, Kundenliste und Einsatzkarte der Feld-App nutzen sie.
- **Deployment:** eine Migration; der Hive-Compose-Stack bleibt unverändert. Fotos liegen in Postgres und sind damit Teil der bestehenden Sicherung.
- **Datenschutz:** Ein Foto ist ein personenbezogenes Datum; siehe `design.md`.
