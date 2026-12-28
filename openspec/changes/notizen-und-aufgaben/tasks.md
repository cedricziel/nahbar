## 1. Notizen

- [ ] 1.1 Datenbank, API und Berechtigungen (Verifikation: Story-Tests zu `kundennotizen`, Security-Suite)
- [ ] 1.2 Reiter „Verlauf & Aufgaben“ und Kachel der Übersicht (Verifikation: Widget-Tests bei 320 px und 1280 px)

## 2. Aufgaben

- [ ] 2.1 Datenbank, API und Hinweise (Verifikation: Story-Tests zu `kundenaufgaben`)
- [ ] 2.2 Aufgaben auf der Kundenseite und eigene Aufgaben im Dashboard (Verifikation: Widget-Tests bei 320 px und 1280 px)

## 3. Datenschutz

- [ ] 3.1 Frist „Schriftverkehr“, Löschjob, Auskunft und Archivierung (Verifikation: Tests in `internal/retention` und `internal/erasure`)
- [ ] 3.3 Inhalte im Änderungsprotokoll nach Leserecht und Reichweite filtern (Verifikation: Security-Suite mit eigener Rolle ohne `kundennotizen.lesen`)
- [ ] 3.2 Verarbeitungsverzeichnis ergänzen (Verifikation: Abschnitt nennt Daten, Rollen und Frist)

## 4. Auslieferung

- [ ] 4.1 Deploy auf Hive nach Freigabe und URL melden (Verifikation: `/readyz` nennt den Stand, eine Testnotiz erscheint im Reiter)
