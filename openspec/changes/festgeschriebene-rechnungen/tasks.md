# Tasks

## 1. Datenbank

- [x] 1.1 Migration `invoice_documents`: Tabelle, RLS, nur `SELECT`/`INSERT` für die Anwendungsrolle, Trigger gegen Ändern und vorzeitiges Löschen, Löschfunktion für abgelaufene Festschreibungen einer Kundin
- [x] 1.2 Tabelle mit `track_entity` ohne die Spalte `data` im Änderungsprotokoll erfassen

## 2. Backend

- [x] 2.1 Fehlschlagender Integrationstest: Anschrift nach dem Ausstellen ändern, PDF und Leistungsnachweis bleiben byte-gleich; ein Entwurf zeigt die neue Anschrift
- [x] 2.2 Rendering von Rechnung und Leistungsnachweis vom Request lösen
- [x] 2.3 Ausstellen und Storno schreiben fest; PDF-Abrufe liefern die Festschreibung
- [x] 2.4 Detailansicht und Audit nennen die Prüfsumme
- [x] 2.5 Trigger-Test: Ändern und Löschen werden abgewiesen
- [x] 2.6 Nachträgliche Festschreibung beim Start, Test mit Altbestand
- [x] 2.7 Anonymisierung löscht abgelaufene Festschreibungen

## 3. Verifikation

- [x] 3.1 `go test ./...`, `verify`-Skill und `openspec validate --all` bestehen
