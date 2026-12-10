# Tasks

Jeder Test entsteht zuerst rot und wird mit dem Verhalten grün. Das Szenario „Kein Selbstzahler bei Versicherten“ behält seinen Titel, erwartet aber „Privat“ statt „§ 45b SGB XI“; sein bestehender Test zählt im Score weiter als erledigt und MUST im Bau umgestellt werden (Task 1.2).

## 1. Backend

- [ ] 1.1 `contractBasis` im Paket `pdf` ersetzt `contractKinds` und kennt „Privat“; Verifikation: Unit-Tests in `apps/api/internal/pdf/proof_sheet_test.go`; die Tests mit `Story: leistungsnachweis-vordruck: Vertragsart nach § 45b` (Zeile 206) und `… Verhinderungspflege im selben Monat` (Zeile 228) bleiben grün
- [ ] 1.2 Leistungsnachweis nennt bei Privatabrechnung „Privat“ und je Monat alle Grundlagen; Verifikation: Pending-Test „Kasse und Privat im selben Monat“ in `apps/api/internal/e2etest/story_vertragsgrundlage_test.go` gebaut; der Integrationstest `Story: leistungsnachweis-vordruck: Kein Selbstzahler bei Versicherten` in `apps/api/internal/api/proof_sheet_integration_test.go` (Zeile 59) erwartet heute „AOK Musterland – § 45b SGB XI“ und wird auf „AOK Musterland – Privat“ umgestellt
- [ ] 1.3 Rechnungs-PDF mit „Vertragsgrundlage: …“, fester § 45b-Satz in `apps/api/internal/pdf/invoice.go` entfällt; festgeschriebene PDFs bleiben; Verifikation: Pending-Tests „Kassenrechnung nach § 45b“, „Kassenrechnung über Verhinderungspflege“, „Privatrechnung“ und „Festgeschriebene Rechnung bleibt“ gebaut; `apps/api/internal/pdf/invoice_test.go` wird angepasst, wo er den alten Satz erwartet
- [ ] 1.4 `GET /invoices/{id}` liefert `contractBasis`; Verifikation: API-Teil von „Vertragsgrundlage im Rechnungsdetail“ im Story-Test

## 2. App

- [ ] 2.1 Rechnungsdetail zeigt „Vertragsgrundlage“ im Kopf; Verifikation: Pending-Test „Vertragsgrundlage im Rechnungsdetail“ in `apps/app/integration_test/vertragsgrundlage_test.dart` gebaut, bei 320 px und 1280 px

## 3. Verifikation und Auslieferung

- [ ] 3.1 Journey-Test `TestJourneyVertragsgrundlage` in `apps/api/internal/e2etest/journey_vertragsgrundlage_test.go`: Kassen- und Privatrechnung desselben Monats erzeugen, PDFs und Detail prüfen, Leistungsnachweis ohne Rechnungsbezug prüfen; Verifikation: grün im `verify`-Skill
- [ ] 3.2 `verify`-Skill, `flutter analyze --no-fatal-infos`, `flutter test`, `openspec validate --all` und `make score-ratchet` bestehen; Verifikation: Ausgaben im PR
- [ ] 3.3 Deploy nach Hive (Orchestrator) und URL melden; Verifikation: `GET /readyz` auf https://nahbar.58lab.org antwortet `200`, und eine Demo-Rechnung an eine Pflegekasse zeigt im PDF „Vertragsgrundlage: § 45b SGB XI“
