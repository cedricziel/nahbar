# Tasks

## 1. Backend

- [x] 1.1 Migration: Einsatzunterschrift der Kundin (Zeitpunkt, Herkunft), Prüfstatus je Einsatz (wer, wann), Leistungsnachweis je Kundin und Monat (Monatsunterschrift, Papiervermerk, Sperre) mit Einführungsmonat; Verifikation: Migrationstest und `TestEveryTenantTableIsTrackedOrExempt`
- [x] 1.2 Berechtigung „Leistungen prüfen und freigeben“ (Umfang alle oder Team) im Katalog; Büro und Pflegedienstleitung alle, Teamleitung Team; Verifikation: Katalog- und Rollentests, Story-Tests „Betreuungskraft prüft Einsätze“ und „Nicole prüft Einsätze eines anderen Teams“
- [x] 1.3 Kundin unterschreibt einen abgeschlossenen Einsatz, auch nachträglich; Verifikation: Story-Tests zu „Unterschrift der Kundin je Einsatz“ ohne `pending`
- [x] 1.4 Leistungsnachweis mit Status, Monatsunterschrift und Papiervermerk samt Rücknahme und Audit-Einträgen; Verifikation: Story-Tests zu „Leistungsnachweis mit Status“ und „Unterschrift auf Papier vermerken“
- [x] 1.5 Übersicht fehlender Unterschriften; Verifikation: Story-Tests zu „Übersicht fehlender Unterschriften“
- [x] 1.6 Tagesprüfung mit Plan, Ist, Hervorhebung, Einzel- und Sammelfreigabe; Verifikation: Story-Tests zu „Tagesprüfung“
- [x] 1.7 Zeitkorrektur in der Tagesprüfung über die Korrekturfunktion aus `einsatzkorrekturen`, Prüfstatus fällt bei Korrektur zurück; Verifikation: Story-Tests zu „Zeiten in der Tagesprüfung korrigieren“, keine zweite Kopie der Korrekturlogik
- [ ] 1.8 Übersicht des Vormonats und Monatsfreigabe mit Aufzählung des Offenen, Sperre in einer Transaktion; Verifikation: Story-Tests zu „Übersicht des Vormonats“ und „Monatsfreigabe“, Nebenläufigkeitstest Freigabe gegen Offline-Erfassung
- [ ] 1.9 Sperre in allen Änderungswegen mit Begründung für Berechtigte und Grund `locked` für Kundin und Betreuungskraft; Verifikation: Story-Tests zu „Sperre eines freigegebenen Monats“, Sync-Konfliktliste kennt den Grund
- [ ] 1.10 Rechnungen nur für gesperrte Monate oder Monate vor dem Einführungsmonat, Grund `month_not_released`; Verifikation: Story-Tests zu „Freigabe als Voraussetzung der Abrechnung“, bestehende Rechnungstests bleiben grün
- [ ] 1.11 Routen in Berechtigungs- und Sicherheitstabellen, deutsche Meldungen in `messages.go`; Verifikation: `TestUserFacingErrorsHaveGermanMessages` und Sicherheitssuite

## 2. App

- [ ] 2.1 „Meine Betreuung“: Einsätze und Monatsnachweis unterschreiben (UI-Story-Test, 320 px und 1280 px)
- [x] 2.2 Seite „Tagesprüfung“ mit Hervorhebung, Einzel- und Sammelfreigabe, Zeitkorrektur (Widget-Tests, 320 px und 1280 px)
- [ ] 2.3 Seite „Monatsfreigabe“ mit Übersicht, Offenem, fehlenden Unterschriften und Papiervermerk (Widget-Tests, 320 px und 1280 px)
- [ ] 2.4 Navigation und Befehlspalette nur für Berechtigte (Widget-Test)

## 3. Verifikation und Auslieferung

- [ ] 3.1 `make score` zeigt S7, S8 und S9 erfüllt; `openspec validate --all` und `verify.sh` bestehen
- [ ] 3.2 Deploy auf Hive und URL melden (übernimmt der Orchestrator)
