# Tasks

Jeder Test wird zuerst rot geschrieben und läuft in CI.

## 1. Backend

- [x] 1.1 Migration: Tabelle `employee_personnel` (Verlauf nur mit Feldnamen, ohne Werte, kein Webhook), `tenants.full_time_weekly_hours` (Vorgabe 40); Verifikation: Migrationstest und `TestEveryTenantTableIsTrackedOrExempt` mit der Kategorie „erfasst ohne Werte“ bestehen
- [x] 1.2 Ableitung der Beschäftigungsart aus Ehrenamt, Minijob, Wochenstunden und Vollzeit-Einstellung, Abwärtskompatibilität für `employmentType` in API, Import und MCP; Verifikation: Tabellentest der Ableitung und Integrationstests „Ehrenamtliche Kraft ohne Stunden“, „Teilzeit ergibt sich aus den Stunden“, „Minijob“, „Ehrenamt und Minijob zugleich“ und „Import mit alter Beschäftigungsart“
- [x] 1.3 Einstellung Vollzeit-Wochenstunden mit Bereichsprüfung; Verifikation: Integrationstests „Vollzeit auf 39 Stunden stellen“ und „Unzulässige Vollzeit“
- [x] 1.4 Validierung von SV-Nummer, Steuer-ID (Prüfziffer), IBAN (Prüfsumme) und Grad der Behinderung; Verifikation: Tabellentests mit synthetischen gültigen und ungültigen Werten, Integrationstests „Falsche IBAN“ und „Falsche Steuer-ID“
- [x] 1.5 Berechtigungen `personalakte.lesen` und `personalakte.bearbeiten` mit Rollenvorlagen, Ausblenden in Liste, Detail, Export, Assistent und MCP, Maskierung im Änderungsverlauf; Verifikation: Einträge in `permissions_test.go`, Integrationstests „Teamleitung sieht keine Personalangaben“, „Änderung ohne Recht“, „Maskierter Änderungsverlauf“ und „Verlauf ohne Werte auch für das Büro“
- [x] 1.5a Webhooks, Assistent und MCP ohne Personalangaben für alle Rollen; Verifikation: Integrationstest „Webhook ohne Personalangaben“ (Zustellung an einen Testempfänger) und MCP-Test „MCP-Werkzeuge des Büros ohne Personalangaben“ für `entity_version`, `compare` und `list_changes`
- [x] 1.6 Personalangaben in Datenauskunft und Löschung; Verifikation: Test „Personalangaben in der Datenauskunft“ und `TestEveryTrackedTableOfAPersonIsCoveredByTheirErasure`
- [x] 1.7 Journey-Test in `apps/api/internal/e2etest`: Matthias legt eine Minijob-Kraft mit Personalbogen und Basisqualifikation an, eine Teamleitung sieht sie ohne Personalangaben; Verifikation: Test läuft in CI grün

## 2. App

- [x] 2.1 Mitarbeiterdialog mit Kontrollkästchen Ehrenamt, Minijob und Basisqualifikation sowie der Liste weiterer Qualifikationen; Verifikation: Widget-Test bei 320 px und 1280 px, Szenarien „Basisqualifikation ankreuzen“ und „Basisqualifikation entfernen“
- [x] 2.2 Umschalter Stunden/Prozent mit Umrechnung; Verifikation: Widget-Tests „Halbe Stelle in Prozent“ und „Krummer Anteil“
- [x] 2.3 Abschnitt „Personalangaben“ auf der Mitarbeiterseite, nur mit `personalakte.lesen`, Minijob-Felder nur bei Minijob; Verifikation: Widget-Tests „Personalbogen erfassen“ und „Minijob-Angaben nur bei Minijob“
- [x] 2.4 Vollzeit-Wochenstunden in den Betriebsdaten; Verifikation: Widget-Test

## 3. Verifikation und Auslieferung

- [x] 3.1 `verify.sh --unit`, `flutter analyze --no-fatal-infos`, `flutter test` und `openspec validate --all` bestehen; `make score` sinkt nicht
- [x] 3.2 Deploy auf Hive durch den Orchestrator und URL melden (https://nahbar.58lab.org) — deployt fcb01ff6 (Job 8566)
