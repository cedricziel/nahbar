## 1. Status und Vertrag

- [ ] 1.1 Statusverlauf und Vertragsdaten mit Migration (Verifikation: Migrationstest in `internal/db`)
- [ ] 1.2 API und Berechtigungen (Verifikation: Story-Tests zu `bereichsstatus` und `betreuungsvertrag`, Security-Suite)
- [ ] 1.3 Reiter „Bereiche & Verträge“ und Link im Kundenkopf (Verifikation: Widget-Tests bei 320 px und 1280 px)

## 2. Zahlungsweg

- [ ] 2.1 Verschlüsselte IBAN, API und Berechtigungen (Verifikation: Story-Tests zu `zahlungsweg`, Security-Suite)
- [ ] 2.2 Abschnitt „Zahlungsweg“ im Reiter (Verifikation: Widget-Tests bei 320 px und 1280 px)
- [ ] 2.3 Vertrag, Statusgrund und Zahlungsweg im Änderungsprotokoll nach Leserecht und Reichweite filtern (Verifikation: Security-Suite mit eigener Rolle und mit `pdl`)

## 3. Datenschutz

- [ ] 3.1 Löschjob, Auskunft und Archivierung (Verifikation: Tests in `internal/retention` und `internal/erasure`)
- [ ] 3.2 Verarbeitungsverzeichnis ergänzen (Verifikation: Abschnitt nennt Bankdaten, Rollen und Frist)

## 4. Auslieferung

- [ ] 4.1 Schlüssel auf Hive setzen, nach Freigabe deployen und URL melden (Verifikation: `/readyz` nennt den Stand, der Reiter erscheint)
