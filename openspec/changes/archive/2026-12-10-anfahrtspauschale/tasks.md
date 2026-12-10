# Tasks

Jede Task beginnt mit einem roten Test; erst danach folgt der Code.

## 1. Backend

- [x] 1.1 Migration: Abrechnungsart und Zusatzleistung an Leistungen, Anzahl an Rechnungspositionen, eingefrorener Pauschalbetrag am Einsatz; Verifikation: Migrationstest und `TestEveryTenantTableIsTrackedOrExempt` bestehen
- [x] 1.2 Katalog-API mit Abrechnungsart, Zusatzleistung und Prüfung (keine Ketten, nur pauschale, aktive Leistung desselben Mandanten); Verifikation: Integrationstests „Anfahrtspauschale anlegen“ und „Unzulässige Zusatzleistung“
- [x] 1.3 Rechnungserzeugung mit Pauschalpositionen je Preis, eine je Doppelbesetzungspaar, keine bei Ausfall, Freigabe beim Storno; Verifikation: Integrationstests „Pauschale unabhängig von der Dauer“, „Anfahrtspauschale zu jedem Einsatz“, „Doppelbesetzung mit einer Pauschale“, „Ausfall ohne Pauschale“, „Preisänderung im Monat“, „Storno gibt die Pauschale frei“
- [x] 1.4 Budgetkonto, Budgetprüfung, Aufteilung und Warnungen zählen die Pauschale; Verifikation: Integrationstest „Pauschale verbraucht das Budget“
- [x] 1.5 Fahrten bleiben außerhalb der Rechnung; Verifikation: `TestInvoiceHasNoTravelCostPosition` bleibt unverändert grün, neuer Test „Fahrten ohne Pauschale“
- [x] 1.6 Rechnungs-PDF zeigt Anzahl bei Pauschalen; Verifikation: PDF-Texttest „Pauschale im Rechnungs-PDF“
- [x] 1.7 Journey-Test in `apps/api/internal/e2etest`: Katalog mit Anfahrtspauschale anlegen, Monat mit Einsätzen und Doppelbesetzung abrechnen, Summe und Budgetkonto prüfen

## 2. App

- [x] 2.1 Katalogdialog mit Abrechnungsart und Zusatzleistung (`SearchSelect<T>` erst ab mehr als fünf Leistungen), Hinweis in der Katalogliste; Verifikation: Widget-Test „Zusatzleistung wählen“ bei 320 px und 1280 px
- [x] 2.2 Rechnungsdetail zeigt „Anzahl“ bei Pauschalpositionen; Verifikation: Widget-Test

## 3. Verifikation und Auslieferung

- [x] 3.1 `verify.sh --unit`, `flutter test`, `flutter analyze --no-fatal-infos` und `openspec validate --all` bestehen; `make score` sinkt nicht
- [x] 3.2 Deploy auf Hive durch den Orchestrator und URL melden (https://nahbar.58lab.org) — deployt fcb01ff6 (Job 8566)
