# Tasks

## 1. Datenbank

- [ ] 1.1 Migration `invoice_documents`: Tabelle, RLS, nur `SELECT`/`INSERT` für die Anwendungsrolle, Trigger gegen Ändern und vorzeitiges Löschen, Löschfunktion für abgelaufene Festschreibungen einer Kundin
- [ ] 1.2 Tabelle in `untrackedTables` aufnehmen (Prüfsumme steht im Audit-Log)

## 2. Backend

- [ ] 2.1 Fehlschlagender Integrationstest: Anschrift nach dem Ausstellen ändern, PDF und Leistungsnachweis bleiben byte-gleich; ein Entwurf zeigt die neue Anschrift
- [ ] 2.2 Rendering von Rechnung und Leistungsnachweis vom Request lösen
- [ ] 2.3 Ausstellen und Storno schreiben fest; PDF-Abrufe liefern die Festschreibung
- [ ] 2.4 Detailansicht und Audit nennen die Prüfsumme
- [ ] 2.5 Trigger-Test: Ändern und Löschen werden abgewiesen
- [ ] 2.6 Nachträgliche Festschreibung beim Start, Test mit Altbestand
- [ ] 2.7 Anonymisierung löscht abgelaufene Festschreibungen

## 3. Verifikation

- [ ] 3.1 `go test ./...`, `verify`-Skill und `openspec validate --all` bestehen
