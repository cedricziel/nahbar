# Tasks

## 1. Backend

- [x] 1.1 Migration `021_data_subject_rights.sql` (Archiv-Spalten, Fristen je Mandant, Löschfunktionen); `go run ./cmd/migrate` besteht
- [x] 1.2 Paket `internal/erasure`: Fristen, Vorschau, Löschen, Archivieren, Pflegedoku löschen, Anonymisieren; Integrationstests bestehen
- [x] 1.3 Datenauskunft als ZIP für Kunden und Mitarbeitende mit Audit-Eintrag; Integrationstests prüfen Inhalt und das Fehlen von Hashes
- [x] 1.4 Vorschau und Ausführung der Löschung mit Namensbestätigung; archivierte Datensätze aus Listen, Planung und Rechnungslauf ausgeschlossen und nur lesbar; Integrationstests bestehen
- [x] 1.5 Fristen in `GET /tenant` und `PUT /tenant/retention` (nur `office`); Integrationstests bestehen
- [x] 1.6 Neue Routen in der Sicherheits-Routentabelle; Sicherheitssuite und E2E-Lauf über die `verify`-Skill bestehen
- [x] 1.7 Abrechnungsfrist 8 Jahre als Standard und Minimum, bestehende Mandanten unverändert, Anonymisierung wartet auf festgeschriebene Rechnungen; Verifikation: Migrations- und Integrationstests

## 2. Löschjob

- [x] 2.1 `retention.Erase` löscht Pflegedoku und anonymisiert nach Fristablauf, je Mandant und idempotent; Integrationstests mit zwei Mandanten bestehen
- [x] 2.2 API startet den Lauf täglich, `cmd/retention` von Hand; Log-Zeile mit Zählern erscheint
- [x] 2.3 Verarbeitungsverzeichnis: Löschfristen, Betroffenenrechte, offene Punkte aktualisiert

## 3. App

- [x] 3.1 Kunden- und Mitarbeiterakte: „Datenauskunft (ZIP)“; Widget-Test besteht
- [x] 3.2 „Löschen / Archivieren“ mit Vorschau und Namensbestätigung; Widget-Test besteht, auch bei 320 px
- [x] 3.3 Archiv-Filter in den Listen, Fristen in den Einstellungen; Widget-Tests bestehen

## 4. Auslieferung

- [ ] 4.1 Auf Hive deployen; `https://nahbar.58lab.org` zeigt „Datenauskunft“ in der Kundenakte
