## 1. Anträge

- [ ] 1.1 Datenbank, API und Berechtigungen (Verifikation: Story-Tests zu `antraege`, Security-Suite)
- [ ] 1.2 Reiter „Dokumente & Anträge“ und Kachel der Übersicht (Verifikation: Widget-Tests bei 320 px und 1280 px)
- [ ] 1.3 Anträge im Änderungsprotokoll nach Leserecht und Reichweite filtern (Verifikation: Security-Suite mit eigener Rolle ohne `antraege.lesen`)

## 2. Fristen

- [ ] 2.1 „gültig bis“ an Kundendokumenten mit Hinweis (Verifikation: Story-Tests zu `dokumentfristen`)
- [ ] 2.2 Löschjob, Auskunft und Archivierung (Verifikation: Tests in `internal/retention` und `internal/erasure`)
- [ ] 2.3 Verarbeitungsverzeichnis ergänzen (Verifikation: Abschnitt nennt Daten, Rollen und Frist)

## 3. Auslieferung

- [ ] 3.1 Deploy auf Hive nach Freigabe und URL melden (Verifikation: `/readyz` nennt den Stand, ein Testantrag erscheint in der Kachel)
