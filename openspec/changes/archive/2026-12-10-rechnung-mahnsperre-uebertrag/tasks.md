# Tasks

Jeder Test wird zuerst rot geschrieben und läuft in CI.

## 1. Zahlungsziel

- [x] 1.1 Migration `tenants.payment_term_days`, Fälligkeit beim Ausstellen daraus; Verifikation: Integrationstests „Zahlungsziel 30 Tage“ (mit PDF-Text) und „Unzulässiges Zahlungsziel“
- [x] 1.2 `PUT /invoices/{id}/due-date` mit Prüfungen und Änderungsverlauf, PDF unverändert; Verifikation: Integrationstests „Frau Meier zahlt zum Monatsende“, „Zahltermin vor dem Ausstellungstag“ und „Bezahlte Rechnung“, Eintrag in `permissions_test.go`
- [x] 1.3 App: Spalte „Fällig am“ in der gemeinsamen Rechnungstabelle, Anzeige des ursprünglichen Datums, Dialog „Zahltermin verschieben“, Einstellung Zahlungsziel; Verifikation: Widget-Test „Nach Fälligkeit sortieren“ bei 320 px und 1280 px

## 2. Mahnsperre

- [x] 2.1 Migration der Sperrspalten, Routen zum Setzen und Aufheben, Ablauf ohne Job; Verifikation: Integrationstests „Rechnung in Klärung mit der Pflegekasse“, „Sperre ohne Grund“ und „Sperre läuft ab“
- [x] 2.2 Mahnen gesperrter Rechnungen ablehnen (API, Assistent, MCP), Filter `blocked` in der Mahnliste, kein Grund in Mahnschreiben und Assistent; Verifikation: Integrationstests „Mahnung trotz Sperre“, „Mahnliste ohne gesperrte Rechnungen“ und „Assistent nennt keinen Grund“
- [x] 2.3 App: Kennzeichen und Filter in der Mahnliste, Aktion in der Rechnungsansicht; Verifikation: Widget-Test

## 3. Übertrag

- [x] 3.1 Migration: Buchungsart `carryover`, `invoice_lines.carryover_payment_id`; Verifikation: Migrationstest, bestehende Buchungen unverändert
- [x] 3.2 Übertrag buchen und löschen, Zahlungsstand „übertragen“, Storno-Sperre; Verifikation: Integrationstests „Teilzahlung und Übertrag“, „Bezahlte Rechnung übertragen“, „Übertrag vor dem Ausstellen zurücknehmen“, „Übertrag nach dem Ausstellen“ und „Storno der alten Rechnung“
- [x] 3.3 Übertrag in der Rechnungserzeugung je Kunde und Empfänger, Rückfall bei Verwerfen und Storno; Verifikation: Integrationstests „Übertrag in der Januarrechnung“, „Storno der Folgerechnung“ und „Anderer Empfänger“
- [x] 3.4 Budgetkonto, Budgetprüfung, Aufteilung und Buchhaltungsexport ohne Übertragspositionen; Verifikation: Integrationstests „Budget bleibt unberührt“ und „Buchhaltungsexport ohne doppelten Erlös“
- [x] 3.5 App: Aktion „Rest auf Folgerechnung übertragen“ und Zahlungsstand „übertragen“ in der Rechnungsansicht; Verifikation: Widget-Test
- [x] 3.6 Journey-Test in `apps/api/internal/e2etest`: Rechnung ausstellen, Teilzahlung, Übertrag, Folgerechnung mit Übertragsposition, Mahnsperre auf einer anderen Rechnung verhindert die Mahnung; Verifikation: Test läuft in CI grün

## 4. Verifikation und Auslieferung

- [x] 4.1 `verify.sh --unit`, `flutter analyze --no-fatal-infos`, `flutter test` und `openspec validate --all` bestehen; `make score` sinkt nicht
- [x] 4.2 Deploy auf Hive durch den Orchestrator und URL melden (https://nahbar.58lab.org) — deployt fcb01ff6 (Job 8566)
