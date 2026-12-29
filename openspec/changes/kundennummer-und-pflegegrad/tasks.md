## 1. Kundennummer

- [x] 1.1 Migration mit Einstellung je Mandant und Nummern für bestehende Kunden (Verifikation: Migrationstest in `internal/db`)
- [x] 1.2 Vergabe beim Anlegen und Import, Einstellung über die API (Verifikation: Story-Tests zu `kundennummer`)
- [x] 1.3 Kopf, Liste, Export, Suche und Einstellungen in der App (Verifikation: Widget-Tests bei 320 px und 1280 px)

## 2. Pflegegradverlauf

- [x] 2.1 Verlauf speichern, bestehende Pflegegrade übernehmen (Verifikation: Migrationstest in `internal/db`)
- [x] 2.2 Verlauf in Auskunft, Archivierung und Anonymisierung (Verifikation: Tests in `internal/erasure`)
- [ ] 2.3 „seit“ im Kopf, Verlauf bei den Stammdaten (Verifikation: Widget-Tests bei 320 px und 1280 px)

## 3. Auslieferung

- [ ] 3.1 Deploy auf Hive nach Freigabe und URL melden (Verifikation: `/readyz` nennt den Stand, der Kopf zeigt die Kundennummer)
