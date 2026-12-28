## Context

Kontakte liegen als JSON-Liste am Kunden und werden beim Speichern als Ganzes ersetzt.

## Decisions

- Keine Migration. Vorhandene Kontakte ohne Anschrift werden mit leeren Feldern ausgeliefert.
- Die Anschrift eines Angehörigen ist ein Kontaktdatum wie Telefon und E-Mail: Sie steht in der Datenauskunft und wird mit den Kontakten gelöscht. Die Feld-App erhält eine eigene, schmalere Kontaktsicht ohne Anschrift.
- Deployment: keine Änderung am Hive-Compose-Stack. API vor App ausrollen, weil die alte API unbekannte Kontaktfelder ablehnt.

## Risks

- Eine ältere App, die Kontakte ohne die neuen Felder speichert, leert eine erfasste Anschrift.
