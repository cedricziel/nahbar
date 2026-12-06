# Tasks

## 1. Backend

- [ ] 1.1 Migration für Hinweise (Zugang, Art, Text, Einsatz, Zeitpunkt, gelesen am) mit Mandantentrennung; Verifikation: Migrationstest und `TestEveryTenantTableIsTrackedOrExempt` bestehen
- [ ] 1.2 `GET /api/v1/notices` und `POST /api/v1/notices/{id}/read`, nur eigene Hinweise; Verifikation: Story-Tests „Petra sieht nur ihre Hinweise“, „Hinweis als gelesen markieren“ und „Fremden Hinweis markieren“
- [ ] 1.3 Hinweis bei Verschieben und bei Wechsel der Mitarbeiter:in eines veröffentlichten Einsatzes, nicht bei Entwürfen; Verifikation: Story-Tests „Verschobener Einsatz“, „Entwurf ändern“, „Wechsel der Mitarbeiterin“ ohne `pending`
- [ ] 1.4 Löschfristen (gelesen 30 Tage, ungelesen 90 Tage) in der Aufbewahrung des Mandanten; Verifikation: Unit-Test mit festgelegter Zeit

## 2. App

- [ ] 2.1 Glocke mit Zähler, Hinweisliste und Sprung zum Einsatz; Verifikation: UI-Story „Glocke zeigt ungelesene Hinweise“ ohne `pending`, Widget-Test bei 320 px und 1280 px
- [ ] 2.2 Der leere Zustand bleibt „Keine neuen Benachrichtigungen“; Verifikation: UI-Story „Keine Hinweise“

## 3. Verifikation und Auslieferung

- [ ] 3.1 `verify.sh --unit --stories`, `flutter test` und `openspec validate --all` bestehen; `make score` zeigt die Szenarien als erfüllt
- [ ] 3.2 Deploy auf Hive durch den Orchestrator und URL melden (https://nahbar.58lab.org)
