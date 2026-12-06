# Tasks

## 1. Backend

- [ ] 1.1 Migration für Arbeitstage (Mitarbeiter:in, Start, Ende, Startort `home`/`office`, Kennzeichen `nachgetragen` und `korrigiert`), eingebunden in die Änderungsverfolgung; Verifikation: Migrationstest und `TestEveryTenantTableIsTrackedOrExempt` bestehen
- [ ] 1.2 Berechtigung `arbeitszeit.korrigieren` im Katalog (Teamleitung `team`, Büro und Pflegedienstleitung `alle`); Verifikation: Katalogtests
- [ ] 1.3 `POST /work-days/start` mit Startort, Idempotenzschlüssel und `409` bei offenem Arbeitstag, `POST /work-days/{id}/end`; Verifikation: Integrationstest mit `201`, `409 already_started`, `422` bei ungültigem Startort und `403` für fremden Arbeitstag
- [ ] 1.4 Nachtrag über `POST /work-days/start` mit `startedAt` und Kennzeichen `nachgetragen`, Plausibilitätsregeln; Verifikation: Integrationstest mit Nachtrag vor dem ersten Check-in und `422` danach
- [ ] 1.5 `GET /work-days` mit Team-Umfang für die Teamleitung; Verifikation: Integrationstest, dass Nicole nur Arbeitstage ihres Teams und das Kennzeichen sieht
- [ ] 1.6 `PUT /work-days/{id}` korrigiert Start, Ende und Startort mit Pflichtgrund und Audit-Eintrag; Verifikation: Integrationstest mit Audit-Protokoll, Änderungsverlauf, `422` ohne Grund und `403` für Betreuungskraft und fremdes Team
- [ ] 1.7 Arbeitszeit eines Arbeitstags aus Start und Ende ableiten (Fahrtzeiten zwischen Einsätzen zählen mit); Verifikation: Test mit zwei Einsätzen und 20 Minuten Pause
- [ ] 1.8 Deutsche Meldungen für alle neuen Fehler; Verifikation: `TestUserFacingErrorsHaveGermanMessages`

## 2. App

- [ ] 2.1 Tagesplan: „Von zu Hause starten“, „Vom Büro starten“, laufende Arbeitszeit, „Arbeitstag beenden“; Verifikation: Widget-Test bei 320 px und 1280 px
- [ ] 2.2 „Start nachtragen“ mit Uhrzeit und Startort; Verifikation: Widget-Test
- [ ] 2.3 Start und Ende laufen über die Offline-Warteschlange mit Idempotenzschlüssel; Verifikation: Test der Warteschlange mit Neustart
- [ ] 2.4 Liste der Arbeitstage für Teamleitung mit „nachgetragen“, „korrigiert“ und Dialog „Korrigieren“ mit Pflichtgrund; Verifikation: Widget-Test bei 320 px und 1280 px

## 3. Story-Tests

- [ ] 3.1 `pending` in `story_arbeitszeit_test.go` und `arbeitszeit_test.dart` durch echte Tests ersetzen; Verifikation: `make score` zeigt S3 AK1, AK2, AK4, AK5 und S5 AK3 als erfüllt

## 4. Verifikation und Auslieferung

- [ ] 4.1 `verify.sh --unit`, `flutter test` und `openspec validate --all` bestehen
- [ ] 4.2 Deploy auf Hive durch den Orchestrator und URL melden (https://nahbar.58lab.org)
