# Tasks

## 1. Backend

- [x] 1.1 Migrationen `014_datev_export_settings.sql` (Standardwerte) und `015_credit_note_reference.sql` (Verweis der Stornorechnung); `go run ./cmd/migrate` besteht
- [x] 1.2 CSV-Export mit Zeitraum, ohne Entwürfe, mit Storno-Bezug; Integrationstest besteht
- [x] 1.3 DATEV-Buchungsstapel gegen eine Golden-Datei prüfen (Kopfzeile, Spalten, Buchungen, Storno als Gegenbuchung); Integrationstest besteht
- [x] 1.4 Mandantentrennung, Rollen und Audit-Eintrag testen; Integrations- und Sicherheitstests bestehen

## 2. App

- [ ] 2.1 Export-Dialog mit Zeitraum und Format an den Button „Export“ hängen; Widget-Test besteht
- [ ] 2.2 Layout bei 320 px prüfen; Widget-Test ohne Überlauf besteht

## 3. Später

- [ ] 3.1 DATEV-Einstellungen in der App bearbeitbar machen; Änderung wirkt auf den nächsten Export
- [ ] 3.2 Export auf Hive deployen; `https://nahbar.58lab.org` liefert beide Dateien
