# Tasks

Setzt `mitarbeiter-erfassung` voraus. Jeder Test wird zuerst rot geschrieben und läuft in CI.

## 1. Backend

- [ ] 1.1 Migration `employee_documents` und `employee_document_intervals` mit RLS und Änderungsverlauf; Verifikation: Migrationstest und `TestEveryTenantTableIsTrackedOrExempt` bestehen
- [ ] 1.2 Routen zum Hochladen, Auflisten, Herunterladen, Ändern und Löschen mit Dateityp- und Größenprüfung wie bei Kundendokumenten, „nur eingesehen“ nur beim Führungszeugnis; Verifikation: Integrationstests „Führerschein ablegen“, „Falscher Dateityp“, „Einsicht vermerken“, „Ohne Datei bei anderer Art“ und „Dokument löschen“
- [ ] 1.3 Prüfabstände je Mandant mit Vorgaben und Berechnung der Wiedervorlage (maßgebliches Dokument je Art); Verifikation: Tabellentest der Berechnung und Integrationstests „Neuer Nachweis ersetzt den alten“, „Führerschein alle 18 Monate“, „Personalausweis mit Ablaufdatum“ und „Unzulässiger Prüfabstand“
- [ ] 1.4 `documentReminders` und fehlende Nachweise in der Mitarbeiterantwort, Filter `reminders=due`, keine Warnung nach dem Austritt; Verifikation: Integrationstests „Wiedervorlage in 45 Tagen“, „Überfällige Wiedervorlage“, „Ausgeschiedene Kraft“, „Schwerbehinderung ohne Nachweis“ und „Basisqualifikation ohne Urkunde“
- [ ] 1.5 Rechte, Zugriffsprotokoll, Datenauskunft und Löschung, Ausgabe im Assistenten und in MCP nur mit Art und Wiedervorlage; Verifikation: Einträge in `permissions_test.go`, Integrationstests „Teamleitung sieht die Warnung, nicht die Datei“ und „Abruf im Zugriffsprotokoll“, `TestEveryTrackedTableOfAPersonIsCoveredByTheirErasure`
- [ ] 1.6 Journey-Test in `apps/api/internal/e2etest`: Matthias legt Führerschein und Führungszeugnis (nur eingesehen) ab, stellt den Prüfabstand um, und die Kraft erscheint im Filter „Wiedervorlage fällig“; Verifikation: Test läuft in CI grün

## 2. App

- [ ] 2.1 Abschnitt „Dokumente“ auf der Mitarbeiterseite mit Hochladen, Verlauf je Art, „nur eingesehen“ beim Führungszeugnis und Berufsurkunde nur mit Basisqualifikation; Verifikation: Widget-Test bei 320 px und 1280 px, Szenario „Berufsurkunde nur mit Basisqualifikation“
- [ ] 2.2 Warnungen und „Nachweis fehlt“ in der Mitarbeiterliste über dieselbe Komponente wie ablaufende Qualifikationen (#517), Filter „Wiedervorlage fällig“; Verifikation: Widget-Test mit fälliger, überfälliger und fehlender Wiedervorlage
- [ ] 2.3 Einstellung der Prüfabstände je Dokumentart; Verifikation: Widget-Test

## 3. Verifikation und Auslieferung

- [ ] 3.1 `verify.sh --unit`, `flutter analyze --no-fatal-infos`, `flutter test` und `openspec validate --all` bestehen; `make score` sinkt nicht
- [ ] 3.2 Deploy auf Hive durch den Orchestrator und URL melden (https://nahbar.58lab.org)
