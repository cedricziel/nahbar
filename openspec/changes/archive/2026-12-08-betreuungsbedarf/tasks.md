# Tasks

Jede Gruppe ist ein PR unter etwa 500 Zeilen, in dieser Reihenfolge. Jeder Build-PR ersetzt die `pending`-Aufrufe seiner Szenarien in `apps/api/internal/e2etest/story_betreuungsbedarf_test.go` durch echte Tests, führt `make score` aus und committet `stand.md` und `stand.json`.

## 1. 14-tägige Serien, API

- [x] 1.1 Migration (nächste freie Nummer): `assignments.interval_weeks`, `assignments.anchor_week` mit Checks; `seriesRunsIn` in Go und `seriesRunsSQL` mit Unit-Test über den Jahreswechsel 2026/27 und einen Anker nach dem Datum. Verifikation: `TZ=UTC .claude/skills/verify/scripts/verify.sh --unit` besteht.
- [x] 1.2 `ensureVisits`, Wochenansicht, `split`/`update`, Typen und Datenauskunft kennen den Rhythmus. Verifikation: Story-Tests „14-tägige Serie anlegen“, „Startwoche bestimmt die Wochen“, „Wochenansicht in der freien Woche“, „Bestehende Serien bleiben wöchentlich“, „Serie ab einem Datum ändern“ und „Von wöchentlich auf 14-tägig umstellen“ laufen ohne `pending`.
- [x] 1.3 Konfliktprüfung: Überschneidung, Abwesenheiten und Wochenstunden zählen nur laufende Wochen. Verifikation: Story-Tests der Anforderung „Konflikte bei 14-tägigen Serien“ und „Veröffentlichung und Vertretung bei 14-tägigen Serien“ laufen ohne `pending`.

Wenn 1.2 und 1.3 zusammen unter 500 Zeilen bleiben, dürfen sie ein PR sein.

## 2. 14-tägige Serien, App

- [x] 2.1 Seriendialog mit Rhythmus und Startwoche, Chip „alle 14 Tage“ im Dienstplan; `models.dart`/`api_mapping.dart` lesen `intervalWeeks` und `anchorWeek`. Verifikation: Widget-Test für Dialog und Chip, `flutter analyze --no-fatal-infos` sauber.
- [x] 2.2 Meilenstein: Deploy auf Hive durch den Orchestrator und URL melden. Verifikation: Matthias kann auf der gemeldeten URL eine 14-tägige Serie anlegen. Bewiesen durch `TestJourneyBetreuungsbedarf` (`apps/api/internal/e2etest/journey_betreuungsbedarf_test.go`): Matthias plant Werner Müller aus seiner Arbeitsmappe als 14-tägige Serie, die im Dienstplan der Startwoche und zwei Wochen später steht.

## 3. Bedarf am Kunden, API

- [x] 3.1 Migration (061): `clients.care_visits`, `care_interval_weeks`, `care_minutes` mit Checks; `careDemand` in `GET/POST/PUT /clients`, `PUT /clients/{id}/care-demand` mit `dienstplan.bearbeiten` oder `klienten.bearbeiten`; Datenauskunft und Löschung (`erasure.go`) berücksichtigen die Spalten. Verifikation: Story-Tests der Anforderungen „Betreuungsbedarf am Kunden“ und „Berechtigungen für den Betreuungsbedarf“ (ohne „Teamleitung plant nur ihr Team ein“) laufen ohne `pending`; ein Löschtest prüft die geleerten Spalten.

## 4. Bedarf im Import

Beginnt erst, wenn #446 und #449 gemerged sind; beide ändern `import_fields.go` und den Import-E2E-Test.

- [x] 4.1 Parser `csvimport.CareRhythm` und `csvimport.CareMinutes` mit Tabellentest über alle Schreibweisen der Spec und unbekannte Texte. Verifikation: Unit-Tests bestehen.
- [x] 4.2 Felder `care_rhythm` („Besuchsrhythmus“; Aliasse „Rhythmus“, „Turnus“, „Häufigkeit“) und `care_minutes` („Dauer je Besuch (Minuten)“; Aliasse „Dauer“, „Besuchsdauer“, „Minuten je Besuch“) für die Art `clients` in `import_fields.go`; `import_plan.go` meldet Zeilenfehler in der Spalte und setzt den Bedarf. Verifikation: Story-Tests der Anforderung „Betreuungsbedarf importieren“ laufen ohne `pending`, mit `testdata/matthias/matthias-testdaten-besuchsrhythmus.xlsx` und den CSV-Fassungen.
- [x] 4.3 `matthias_beispieldaten_test.go` deckt die zweite Arbeitsmappe ab: alle 20 Kunden mit Bedarf, keine verlorenen Spalten mehr außer den bekannten. Verifikation: `go test -tags e2e` gegen eine Wegwerf-Instanz (`verify`-Skill) besteht.

## 5. Bedarf am Kunden, App

- [x] 5.1 Zeile „Betreuungsbedarf“ auf der Kundenseite, Bearbeiten-Dialog, Felder im Kundendialog. Verifikation: Widget-Test für Anzeige, fehlende Teile und Validierung 15–600.
- [x] 5.2 Meilenstein: Deploy durch den Orchestrator und URL melden. Verifikation: Matthias importiert seine zweite Arbeitsmappe auf der gemeldeten URL und sieht den Bedarf auf den Kundenseiten. Bewiesen durch `TestJourneyBetreuungsbedarf`: Import der zweiten Arbeitsmappe über Vorschau und Lauf, der Bedarf aller 20 Kunden auf `GET /clients/{id}` und im offenen Bedarf.

## 6. Offener Bedarf

- [x] 6.1 API `GET /care-demand/open?week=` mit der Deckungsrechnung aus dem Design. Verifikation: Story-Tests der Anforderung „Offener Betreuungsbedarf in der Planung“ laufen ohne `pending`.
- [x] 6.2 App: Seite `/schedule/open-demand` mit `NahbarTable`, Wochenwahl als gemeinsames Widget, `KpiCard` im Dienstplan, Eintrag in `docs/oberflaeche.md` und im Inventar des Skills `ui-components`. Verifikation: Widget-Test für Tabelle, Summenzeile, leeren Zustand und Export; Budgets in `design_system_lint_test.dart` steigen nicht.

## 7. Bedarf einplanen

- [x] 7.1 API: gemeinsame Rangfolge aus `substituteSuggestions` herausziehen; `GET /clients/{id}/care-demand/candidates` und `POST /clients/{id}/care-demand/series` mit Transaktion und Konflikten je Wochentag. Verifikation: Story-Tests der Anforderung „Bedarf in Serien einplanen“ und „Teamleitung plant nur ihr Team ein“ laufen ohne `pending`; die Story-Tests des Vertretungsvorschlags bleiben grün.
- [x] 7.2 App: Seite `/schedule/open-demand/:clientId` mit Wochentagen, Beginn, Datum, Startwoche und `SearchSelect` der Vorschläge. Verifikation: Widget-Test für Auswahl, berechnetes Ende, Konfliktanzeige und Rückkehr zur Liste.
- [x] 7.3 Meilenstein: Deploy durch den Orchestrator und URL melden. Verifikation: Nicole plant auf der gemeldeten URL Renate Lange mit zwei Wochentagen ein, und Renate Lange verschwindet aus dem offenen Bedarf. Bewiesen durch `TestJourneyBetreuungsbedarf` (API) und `apps/app/test/care_demand_journey_test.dart` (Seiten und Routen der App): Nicole plant Renate Lange mit zwei Wochentagen ein, und sie verschwindet aus dem offenen Bedarf.
