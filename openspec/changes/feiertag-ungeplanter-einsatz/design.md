# Design

## Kontext

`seriesRunsOn` (`apps/api/internal/api/series_pattern.go`) gibt bei `SkipHolidays` an einem NRW-Feiertag `false` zurück. Dieselbe Regel steuert Besuchserzeugung, Wochenansicht, Konfliktprüfung, Abwesenheiten, Wochenstunden und Budgetprognose. Besuche einer Serie entstehen als Zeilen in `visits`, sobald die Woche angelegt oder veröffentlicht wird; vorher zeigt der Dienstplan die Serie virtuell.

## Entscheidungen

- **Zwei Fragen statt einer.** `seriesRunsOn` bleibt die Regel „Serie läuft an diesem Tag“ und liefert am Feiertag wieder `true`, auch mit `SkipHolidays`. Eine neue Funktion `seriesHolidayConflict(p, day)` meldet `true`, wenn `SkipHolidays` gesetzt ist und der Tag ein NRW-Feiertag ist. Besuchserzeugung und Wochenansicht legen den Einsatz an und markieren ihn; Wochenstunden, Auslastung, Konfliktprüfung, Abwesenheitskonflikte und Budgetprognose überspringen markierte Tage wie bisher.
- **Datenmodell.** Migration `077_visit_replan_reason.sql`: `visits.replan_reason TEXT NULL CHECK (replan_reason IN ('holiday'))`. `NULL` heißt verbindlich geplant. Ein Teilindex `(tenant_id, planned_start) WHERE replan_reason IS NOT NULL` trägt den Zähler im Dienstplan. Bestehende Zeilen bleiben `NULL`; Besuche, die heute am Feiertag fehlen, entstehen beim nächsten Anlegen der Woche, sofern die Woche noch nicht begonnen hat.
- **API.**
  - `GET /api/v1/schedule` liefert je Eintrag `replanReason` (`"holiday"` oder fehlt) und je Woche `unplannedCount`. Virtuelle Einträge am Feiertag tragen ebenfalls `replanReason`.
  - `POST /api/v1/visits/{id}/resolve-unplanned` mit `{"action": "keep" | "cancel"}`; „Verschieben“ nutzt das bestehende `PUT /visits/{id}/reschedule`, das `replan_reason` leert. `cancel` setzt `status = 'cancelled'` mit dem Grund „Feiertag“ und erzeugt keinen Ausfall. Recht: `einsaetze.umplanen`. Ein Einsatz ohne `replan_reason` antwortet mit `409` und „Dieser Einsatz ist bereits geplant.“
  - Planveröffentlichung, Tagesplan der Feld-App, Rechnungserzeugung und Budgetprognose filtern `replan_reason IS NOT NULL` heraus.
  - Der Änderungsverlauf hält Anlage als ungeplant und die Auflösung mit Aktion fest.
- **Oberfläche.** Der Dienstplan zeigt den Einsatz am Feiertag mit gestricheltem Rahmen und dem Text „Ungeplant – Feiertag“ (Farbe aus `theme.dart`, Warnton). Ein Tipp öffnet das bestehende Einsatz-Menü mit den drei Aktionen oben. Der Wochenkopf zeigt „1 ungeplanter Einsatz“ als Hinweis-Chip, der zur ersten Stelle springt. Die Vorschau im Serien-Dialog zeigt Feiertage zwischen den fünf Terminen als eigene Zeile „<Datum> <Feiertag> – wird ungeplant“; sie zählen nicht zu den fünf.
- **Rechte.** Sehen wie den Dienstplan; Auflösen mit `einsaetze.umplanen` (Büro, PDL, Teamleitung im eigenen Team). Feldkräfte sehen ungeplante Einsätze nie.

## Deployment

Eine Migration (077), keine neue Umgebungsvariable; der Hive-Compose-Stack bleibt unverändert. Nach dem Deploy erscheinen in noch nicht begonnenen Wochen die bisher fehlenden Feiertagstermine als ungeplant; das Büro sollte die nächsten Feiertage (etwa Karfreitag und Ostermontag) einmal durchgehen.

## Datenschutz und Aufbewahrung

Keine neuen personenbezogenen Daten; `replan_reason` ist ein Planungsmerkmal am Einsatz und folgt dessen Aufbewahrung. Standort- und Rechnungsdaten sind nicht betroffen.

## Tests

- Journey-Test: `TestJourneyFeiertagUngeplant` in `apps/api/internal/e2etest/journey_feiertag_ungeplant_test.go`.
- Pending-Story-Tests: `apps/api/internal/e2etest/story_feiertag_ungeplanter_einsatz_test.go` und `apps/app/integration_test/feiertag_ungeplant_test.dart`.
- Bestehende Tests, die das alte Verhalten prüfen und geändert werden müssen: siehe `tasks.md`.
