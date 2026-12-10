# Tasks

Jeder Test entsteht zuerst rot und wird mit dem Verhalten grün. Baut auf `anfahrtspauschale-vorgabe` (Migration 078) auf.

## 1. Backend: Vereinbarung

- [x] 1.1 Migration `088_client_addon_prices.sql` mit Tabelle `client_addon_prices` und Funktion `client_addon_price_at`; Verifikation: Migrationstest, der Prüfbedingungen (Betrag ≥ 0, „Gültig bis“ ≥ „Gültig ab“) und die automatische Protokollierung als `client_addon_price` zeigt
- [x] 1.2 Berechtigung `kundenpreise.festlegen` in `executivePermissions`; Routen `GET/POST /clients/{id}/addon-prices`, `PUT/DELETE /clients/{id}/addon-prices/{priceId}` mit Überschneidungsprüfung unter Zeilensperre; Verifikation: Pending-Tests „Überschneidende Vereinbarung“, „Teamleitung darf keine Vereinbarung festlegen“ und „Änderung steht in der Historie“ in `apps/api/internal/e2etest/story_anfahrtspauschale_abweichend_test.go` gebaut
- [x] 1.3 Anonymisierung leert die Notiz der Vereinbarungen; Verifikation: Test im Löschpfad der Kundendaten

## 2. Backend: Abrechnung

- [x] 2.1 `addonPrice()` nimmt den vereinbarten Betrag vor dem Katalogpreis; `flatLines` gruppiert nach „vereinbart“, benennt die Position „Anfahrtspauschale (abweichende Vereinbarung)“ und lässt Gruppen zu 0,00 € weg; Verifikation: Pending-Tests „Zweiter Kunde im Haushalt zahlt den vereinbarten Betrag“, „Vereinbarung über 0,00 € ohne Position“, „Vereinbarung ab Monatsmitte“, „Vereinbarung endet“, „Katalogpreis ändert die Vereinbarung nicht“ und „Ausgestellte Rechnung bleibt“ gebaut
- [x] 2.2 Doppelbesetzung löst die Zusatzleistung je Kraft aus (`firstOfPair` entfällt in `flatLines`, beim Festschreiben von `addon_cents` und in `addonCents()`); Verifikation: der bestehende Test `TestDoubleStaffedVisitTriggersTheAddonOnce` in `apps/api/internal/api/service_addon_billing_integration_test.go:81` prüft heute eine Pauschale und wird auf zwei umgestellt
- [x] 2.3 Ein Ausfall löst die Zusatzleistung aus, auf der privaten Ausfallrechnung und ohne Budgetverbrauch; Verifikation: der bestehende Test `TestAnOutageTriggersNoAddon` in `apps/api/internal/api/service_addon_billing_integration_test.go:100` prüft heute keine Pauschale und wird auf eine Pauschale umgestellt; Pending-Test „Vereinbarung bei Doppelbesetzung und Ausfall“ gebaut
- [x] 2.4 Budgetkonto, Budgetprüfung, Aufteilung und Warnungen zählen den vereinbarten Betrag; Verifikation: Pending-Test „Budget zählt den vereinbarten Betrag“ gebaut
- [x] 2.5 Rechnungs-PDF und Leistungsnachweis: Bezeichnung der Position, Zeile „Anfahrt“ mit Doppelbesetzung und Ausfall, Hinweis „Anfahrtspauschale abweichend vereinbart: 2,50 € je Einsatz“ unter dem Raster; Verifikation: Pending-Test „Vereinbarung im PDF und im Leistungsnachweis“ gebaut; `apps/api/internal/pdf/proof_sheet.go` zählt bei Doppelbesetzung zwei Anfahrten

## 3. App

- [ ] 3.1 Karte „Abweichende Vereinbarungen“ im Bereich „Abrechnung“ der Kundenseite und Dialog nach `.claude/skills/ui-components/SKILL.md`; Verifikation: Pending-Tests „Vereinbarung in der Kundenseite anlegen“ und „Verwaltung sieht die Vereinbarung nur“ in `apps/app/integration_test/anfahrtspauschale_abweichend_test.dart` gebaut, bei 320 px und 1280 px; `flutter analyze --no-fatal-infos` ohne neue Befunde

## 4. Verifikation und Auslieferung

- [ ] 4.1 Journey-Test `TestJourneyAnfahrtspauschaleAbweichend` in `apps/api/internal/e2etest/journey_anfahrtspauschale_abweichend_test.go`; Verifikation: grün im `verify`-Skill
- [ ] 4.2 `verify`-Skill, `flutter test`, `openspec validate --all` und `make score-ratchet` bestehen; Verifikation: Ausgaben im PR
- [ ] 4.3 Deploy nach Hive (Orchestrator) und URL melden; Verifikation: `GET /readyz` auf https://nahbar.58lab.org antwortet `200`, und die Kundenseite des Demomandanten zeigt den Bereich „Abweichende Vereinbarungen“
