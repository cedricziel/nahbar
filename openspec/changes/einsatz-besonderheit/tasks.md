# Tasks

## 1. Backend

- [ ] 1.1 Migration `089_visit_besonderheit.sql`: `notes_by`, `notes_at`, `team_hint_by`, `team_hint_at` an `visits`; Verifikation: Migrationstest und `TestEveryTenantTableIsTrackedOrExempt` bestehen
- [ ] 1.2 `PUT /visits/{id}/notes` (Berechtigung `einsaetze.durchfuehren`, nur eigener Einsatz, `409` mit `reason` `not_started`, `cancelled`, `reviewed`, `locked`, `invoiced`; `422` über 500 Zeichen), Audit `update_visit_notes`; Verifikation: Integrationstest je Fall, Büro erhält `403`
- [ ] 1.3 Check-out prüft `notes` auf 500 Zeichen und setzt `notes_by` und `notes_at`; `PUT /visits/{id}/hint` setzt `team_hint_by` und `team_hint_at`; Verifikation: Integrationstest „Besonderheit vom Büro ergänzen“ zeigt beide Texte mit Autor
- [ ] 1.4 Einsatzantwort für Mitarbeiterzugänge mit `notesBy`, `notesAt`, `teamHintBy`, `teamHintAt`; `clientVisit` und Leistungsnachweis-PDF ohne Besonderheit; Verifikation: Integrationstest mit `kunde@` und Text-Suche im PDF
- [ ] 1.5 Löschung der Betreuungsdokumentation leert auch `notes_by` und `notes_at`; Verifikation: `internal/erasure`-Test
- [ ] 1.6 Deutsche Meldungen für `notes` und die `409`-Gründe; Verifikation: `TestUserFacingErrorsHaveGermanMessages`

## 2. Feld-App

- [ ] 2.1 Einsatzansicht: Reihenfolge „Besonderheiten des Kunden“, Erstgespräch, „Besonderheit vom Büro“ (Autor, Zeitpunkt), Abschnitt „Besonderheit von <Vorname>“ statt „Notizen zum Einsatz“ mit `maxLength: 500` und Sperre nach der Prüfung; Verifikation: Widget-Test bei 320 px und 1280 px
- [ ] 2.2 Chips „Arztfahrt“, „Einkauf“, „Begleitung“ und „Wie vom Büro vermerkt“; Verifikation: Widget-Test „Schnellwahl Arztfahrt“
- [ ] 2.3 „Speichern“ legt `PUT /visits/{id}/notes` in die Warteschlange, `409` erscheint unter den Sync-Konflikten; Verifikation: Widget-Test offline mit „1 Erfassung wartet auf Verbindung“

## 3. Büro-Oberfläche

- [ ] 3.1 Einsatzdetail mit beiden Besonderheiten, Autor und Zeitpunkt; Verifikation: Widget-Test
- [ ] 3.2 Tagesprüfung: Kennzeichen „Besonderheit“ in der Liste, Symbol mit Tooltip im Zeitstrahl, Schalter „Nur mit Besonderheit“ mit `besonderheit=1`; Verifikation: Widget-Tests in `day_review_timeline_test.dart`
- [ ] 3.3 Spalte „Besonderheit“ und Zähler in der Summenzeile der `NahbarTable`; Verifikation: `day_review_table_test.dart`. Die CSV-Kopfzeile im bestehenden Test „Gefilterter Export“ ändert sich
- [ ] 3.4 Umbenennung „Besonderheiten des Kunden“ (Kundenmaske, Kundenakte als Lesefeld, Feld-App), „Besonderheit bearbeiten“ und „Besonderheit vom Büro“ im Dienstplan, Labels in `changes_model.dart` (`care_hints`, `team_hint`, `notes`, `update_visit_hint`, `update_visit_notes`); Verifikation: `apps/app/test/visit_hint_forms_test.dart` auf die neuen Beschriftungen umstellen („Kundenhinweis“, „Einsatzhinweis bearbeiten“, „Hinweis für die Betreuungskraft“); `grep -rn "Kundenhinweis\|Einsatzhinweis" apps/app/lib` findet nichts mehr

## 4. Story-Tests

- [ ] 4.1 `pending` in `apps/api/internal/e2etest/story_einsatz_besonderheit_test.go` und `apps/app/integration_test/einsatz_besonderheit_test.dart` durch echte Tests ersetzen, Journey `TestStoriesEinsatzBesonderheit/Arztfahrt in der Tagesprüfung` eingeschlossen, und erst dann unter „Arztfahrt beim Check-out“, „Besonderheit während des Einsatzes“, „Besonderheit vom Büro ergänzen“, „Arztfahrt ohne Netz“, „Schnellwahl Arztfahrt“, „Arztfahrt in der Tagesprüfung“ und „Spalte Besonderheit“ die Zeile `- **Story:** S6 AK1` ergänzen (vorher würde der Ratchet S6 AK1 als gesunken melden, weil `abrechnungstakt` „Bericht ist optional“ sie schon erfüllt); Verifikation: `make score` und `make score-ratchet` zeigen S6 AK1 weiter als erfüllt
- [ ] 4.2 `flutter analyze --no-fatal-infos`, `flutter test`, `verify.sh --unit` und `openspec validate --all` bestehen; Verifikation: CI grün

## 5. Deployment

- [ ] 5.1 Deploy nach Hive (Orchestrator) und URL melden (https://nahbar.58lab.org)
