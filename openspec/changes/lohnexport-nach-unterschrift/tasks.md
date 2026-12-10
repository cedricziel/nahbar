# Tasks

Jeder Test entsteht zuerst rot und wird mit dem Verhalten grün. Das Szenario „Lohnexport mit Unterschriftsdatum“ behält seinen Titel, erwartet aber, dass Peters Abrechnung fehlt; sein bestehender Test zählt im Score weiter als erledigt und MUST im Bau umgestellt werden (Task 1.1).

## 1. Backend

- [x] 1.1 `exportPayrollCSV` filtert auf `signed_at IS NOT NULL` und setzt `X-Unsigned-Statements`; Verifikation: der Integrationstest `Story: fahrtkosten-unterschrift: Lohnexport mit Unterschriftsdatum` in `apps/api/internal/api/travel_signature_integration_test.go` (Zeile 273) erwartet heute Peters Zeile mit leerer Spalte und wird auf „Peter fehlt, Header 1“ umgestellt; der Pending-Test „Nach der Unterschrift im Export“ in `apps/api/internal/e2etest/story_lohnexport_nach_unterschrift_test.go` wird gebaut

## 2. App

- [ ] 2.1 Hinweis „Nicht im Lohnexport, weil die Unterschrift fehlt“ auf der Fahrtkostenseite mit Link auf den Filter „Unterschrift offen“; Verifikation: der Pending-Test „Hinweis auf fehlende Unterschriften“ in `apps/app/integration_test/lohnexport_unterschrift_test.dart` wird gebaut, bei 320 px und 1280 px

## 3. Verifikation und Auslieferung

- [x] 3.1 Journey-Test `TestJourneyLohnexportNachUnterschrift` in `apps/api/internal/e2etest/journey_lohnexport_nach_unterschrift_test.go`: genehmigte Abrechnung fehlt im Export, Kraft unterschreibt, Export enthält sie; Verifikation: grün im `verify`-Skill
- [ ] 3.2 `verify`-Skill, `flutter analyze --no-fatal-infos`, `flutter test`, `openspec validate --all` und `make score-ratchet` bestehen; Verifikation: Ausgaben im PR
- [ ] 3.3 Deploy nach Hive (Orchestrator) und URL melden; Verifikation: `GET /readyz` auf https://nahbar.58lab.org antwortet `200`, und der Lohnexport des Demomandanten enthält keine Abrechnung ohne Unterschrift
