# Tasks

## 1. Backend

- [ ] 1.1 Migration: `clients.care_hints` und `visits.team_hint`, beide in der Änderungsverfolgung; Verifikation: Migrationstest und `TestEveryTenantTableIsTrackedOrExempt` bestehen
- [ ] 1.2 Kundenhinweis in Kundenmaske und API (`PUT /clients/{id}`), Länge höchstens 500 Zeichen; Verifikation: Integrationstest mit `422` bei mehr als 500 Zeichen
- [ ] 1.3 Einsatzantwort für Feldkräfte enthält Kundenhinweis, Kundentelefon und Kontakte, für Kundenzugänge nichts davon; Verifikation: Integrationstest mit Petra und Frau Meier (`kunde@`); Kundenliste und Kundenakte bleiben für Feldkräfte mit `403` gesperrt
- [ ] 1.4 Berechtigung `einsaetze.hinweisen` im Katalog (Teamleitung `team`, Büro und Pflegedienstleitung `alle`) und `PUT /visits/{id}/hint`; Verifikation: Integrationstest mit `403` für Betreuungskraft und fremdes Team, Änderungsverlauf und Markierung „Geändert“ nach Veröffentlichung
- [ ] 1.5 Deutsche Meldungen für `hint`; Verifikation: `TestUserFacingErrorsHaveGermanMessages`

## 2. App

- [ ] 2.1 Einsatzdetail: Hinweis oberhalb von „Einsatz starten“ und Abschnitt „Kontakte“; Verifikation: Widget-Test bei 320 px und 1280 px
- [ ] 2.2 Anruf per Tipp mit unterdrückter Nummer auf Android und iOS, Rückfall auf Anzeige im Browser; Verifikation: Widget-Test des Rückfalls und manuelle Prüfung der gewählten Nummer auf einem Gerät
- [ ] 2.3 Hinweis der Teamleitung in Wochenübersicht und Tagesplan; Verifikation: Widget-Test
- [ ] 2.4 Hinweisfeld im Dienstplan (Teamleitung, Büro) und Kundenhinweis in der Kundenmaske; Verifikation: Widget-Test bei 320 px und 1280 px

## 3. Story-Tests

- [ ] 3.1 `pending` in `story_einsatzhinweise_test.go`, `story_feldkontakte_test.go` und den `_test.dart`-Dateien durch echte Tests ersetzen; Verifikation: `make score` zeigt S4 AK2, AK3 und S15 AK1 bis AK3 als erfüllt

## 4. Verifikation und Auslieferung

- [ ] 4.1 `verify.sh --unit`, `flutter test` und `openspec validate --all` bestehen
- [ ] 4.2 Deploy auf Hive durch den Orchestrator und URL melden (https://nahbar.58lab.org)
