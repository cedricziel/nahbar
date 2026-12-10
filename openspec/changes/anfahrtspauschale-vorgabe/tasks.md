# Tasks

Jeder Test entsteht zuerst rot und wird mit dem Verhalten grün.

## 1. Backend

- [x] 1.1 Konstante `defaultTravelFlat` und Migration `078_default_travel_flat.sql` (idempotent, ohne Zuordnung, überspringt Mandanten mit `AF` oder eigener „Anfahrtspauschale“); Verifikation: Migrationstest mit einem Mandanten ohne und einem mit eigener Pauschale zu 6,00 € (der Pending-Test „Bestehende eigene Pauschale bleibt“ in `apps/api/internal/e2etest/story_anfahrtspauschale_vorgabe_test.go` wird dorthin verlegt oder gebaut), dazu ein Test, dass Konstante und Migration dieselben Werte tragen
- [x] 1.2 Betriebsbefehl legt die Vorgabe mit dem Mandanten an; Verifikation: Pending-Test „Neuer Mandant hat die Anfahrtspauschale“ in `apps/api/internal/e2etest/story_anfahrtspauschale_vorgabe_test.go` gebaut
- [x] 1.3 Demodaten legen die Vorgabe an und hängen sie an „Einzelbetreuung“; Verifikation: Pending-Test „Demorechnung an die Pflegekasse mit Anfahrt“ gebaut; die E2E-Suite bleibt grün, und Tests, die feste Beträge für Demo-Einsätze „Einzelbetreuung“ erwarten, werden um die Pauschale ergänzt (Suche nach `"EB"` und „Einzelbetreuung“ in `apps/api/internal/e2etest/`)

## 2. App

- [x] 2.1 Katalogdialog schlägt bei „pauschal je Einsatz“ 5,00 € vor, ohne eigene oder bestehende Preise zu überschreiben; Verifikation: Pending-Tests „Dialog schlägt 5,00 € vor“ und „Eigener Preis bleibt“ in `apps/app/integration_test/anfahrtspauschale_vorgabe_test.dart` gebaut, bei 320 px und 1280 px

## 3. Verifikation und Auslieferung

- [x] 3.1 Journey-Test `TestJourneyAnfahrtspauschaleVorgabe` in `apps/api/internal/e2etest/journey_anfahrtspauschale_vorgabe_test.go`: Katalog zeigt die Vorgabe, Nicole ordnet sie einer Leistung nach § 45b zu, Rechnung an die Pflegekasse und Budgetkonto enthalten sie; Verifikation: grün im `verify`-Skill
- [ ] 3.2 `verify`-Skill, `flutter analyze --no-fatal-infos`, `flutter test`, `openspec validate --all` und `make score-ratchet` bestehen; Verifikation: Ausgaben im PR
- [ ] 3.3 Deploy nach Hive (Orchestrator) und URL melden; Verifikation: `GET /readyz` auf https://nahbar.58lab.org antwortet `200`, und der Katalog des Live-Mandanten zeigt „Anfahrtspauschale 5,00 € je Einsatz“
