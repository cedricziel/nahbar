# Design

## Fälligkeit

Eine Frage ist offen für eine Kraft, wenn alle drei Bedingungen gelten:

- Sie hat ein Vertragsende `contract_end` und kein Austrittsdatum, das vor oder auf dem Vertragsende liegt.
- Heute ist mindestens `contract_end - 4 Monate` (Kalendermonate, Tag des Betriebs nach `TZ`). Für den 31.01.2027 ist das der 30.09.2026; für ein Monatsende rechnet Postgres `date - interval '4 months'` auf den letzten gültigen Tag.
- Es gibt keine Entscheidung für genau dieses Vertragsende.

Nahbar berechnet die Frage beim Lesen; es gibt keinen Hintergrundjob. Auch ein überschrittenes Vertragsende bleibt eine offene Frage, bis jemand entscheidet.

## Datenmodell (Migration `082_contract_end_decisions.sql`)

`employee_contract_decisions` je Mandant (RLS, `track_entity` für den Änderungsverlauf):

- `employee_id`, `contract_end DATE NOT NULL` (das Ende, über das entschieden wurde);
- `decision TEXT CHECK (decision IN ('uebernehmen', 'verlaengern', 'auslaufen'))`;
- `new_contract_end DATE`, Pflicht genau bei `verlaengern` und dann später als `contract_end`;
- `note TEXT` (höchstens 500 Zeichen), `decided_by`, `decided_at`;
- `UNIQUE (tenant_id, employee_id, contract_end)`.

Hinweise: neue Art `contract_decision_due` in `notices` mit `employee_id` statt `visit_id`. Ein eindeutiger Index auf Zugang, Kraft und Vertragsende verhindert doppelte Hinweise.

## API

- `GET /contract-decisions/open` liefert die offenen Fragen (Kraft, Team, Vertragsende, fällig seit). Das Recht ist `mitarbeitende.bearbeiten`.
- Beim Lesen der Hinweise (`GET /notices`) legt Nahbar für den Zugang fehlende Hinweise der Art `contract_decision_due` an, wenn er `mitarbeitende.bearbeiten` hat. Ein Zugang bekommt den Hinweis je Kraft und Vertragsende also genau einmal, auch wenn er ihn liest oder löscht. Der Text lautet „Befristung von <Vorname Nachname> endet am <Datum>: übernehmen, verlängern oder auslaufen lassen?“. Ein Tipp darauf öffnet die Mitarbeiterseite.
- `POST /employees/{id}/contract-decision` mit `{decision, newContractEnd?, note?}`, Recht `mitarbeitende.bearbeiten`, in einer Transaktion:
  - Bei `uebernehmen` wird `contract_end` NULL.
  - Bei `verlaengern` wird `contract_end` auf `newContractEnd` gesetzt. Liegt das neue Ende nicht nach dem alten, antwortet die API mit `422` und „Die Verlängerung muss nach dem bisherigen Vertragsende liegen“.
  - Bei `auslaufen` wird `exit_date` auf `contract_end` gesetzt, über denselben Weg wie das Speichern des Austrittsdatums (`endPlanningAtExit`, `handlers_masterdata.go:931`). Ein früheres Austrittsdatum bleibt.
  - Ohne offene Frage antwortet die API mit `409`.
- Offene Hinweise der Art `contract_decision_due` zu dieser Kraft und diesem Vertragsende werden für alle Zugänge als gelesen markiert.
- `GET /employees/{id}` liefert `contractDecisions` (neueste zuerst) für Zugänge mit `mitarbeitende.lesen`.

## App

- Übersicht: Abschnitt „Befristungen entscheiden“ mit einer Zeile je offener Frage (Name, Team, Vertragsende, Schaltfläche „Entscheiden“), nur mit `mitarbeitende.bearbeiten`. Die Zeilen nutzen die gemeinsame Listenkomponente der Übersicht, keine Kopie.
- Mitarbeiterseite: Bei offener Frage steht über der Befristung ein Hinweis mit „Entscheiden“. Der Dialog „Befristung entscheiden“ bietet drei Optionen und bei „Verlängern“ ein Datumsfeld. Er ist ein kurzer, fokussierter Dialog (`docs/oberflaeche.md`). Darunter steht der Verlauf der Entscheidungen.

## Rechte

Entscheiden und die Liste sehen nur Zugänge mit `mitarbeitende.bearbeiten` (Vorlagen Büro, Geschäftsführung, Verwaltung, PDL). Die Teamleitung hat das Recht nicht, sieht keine Frage und bekommt keinen Hinweis.

## Datenschutz und Aufbewahrung

Eine Entscheidung ist ein Personaldatum der Kraft. Sie gehört zur Datenauskunft und wird mit der Kraft gelöscht (`datenschutz-betroffenenrechte`), wie Lohn und Befristung. Webhooks, Assistent und MCP geben sie nicht aus.

## Deployment

Migration 082, kein neuer Job, keine neue Umgebungsvariable. Der Hive-Compose-Stack bleibt unverändert.

## Tests

- Journey-Test `TestJourneyBefristungEntscheidung` in `apps/api/internal/e2etest/journey_befristung_entscheidung_test.go`: Matthias (demo@) sieht die Frage zu einer Kraft mit Vertragsende in drei Monaten in der Übersicht und als Hinweis. Er verlängert um ein Jahr, und die Frage verschwindet. Nicole (team@) sieht keine Frage.
- Story-Tests in `apps/api/internal/e2etest/story_befristung_entscheidung_test.go` (anfangs `pending`).
