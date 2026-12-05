# Tasks

## 1. Backend

- [ ] 1.1 PDFs zusammenführen und Bilder als Seite einbinden (Unit-Test: Seitenzahl und Text des Ergebnisses)
- [ ] 1.2 Deckblatt je Kostenträger rendern (Unit-Test: Nummern, Kunden, Summe im Text)
- [ ] 1.3 Einzelerzeugung als wiederverwendbare Aktion ohne Verhaltensänderung (bestehende Rechnungstests bleiben grün)
- [ ] 1.4 `GET /invoices/billing-run?month=` mit Gruppen, Summen und Hinderungsgründen (Integrationstest)
- [ ] 1.5 `POST /invoices/billing-run` mit Ausgang je Kunde, Sicherungspunkt je Kunde (Integrationstest: gemischter Lauf, 403 ohne Ausstellrecht)
- [ ] 1.6 `GET /invoices/billing-run/bundle?month=&payer=&format=pdf|zip` (Integrationstest: Inhalt, 404 ohne Rechnungen)
- [ ] 1.7 Routen in Berechtigungs- und Sicherheitstabellen, deutsche Meldungen in `messages.go` (`TestUserFacingErrorsHaveGermanMessages`)

## 2. App

- [ ] 2.1 API-Client und Modelle für Vorschau, Lauf und Paket (Unit-Test)
- [ ] 2.2 Seite „Monatsabrechnung“ mit Route, Navigation und Paletteneintrag, berechtigungsabhängig (Widget-Tests bei 320 px und 1280 px)

## 3. Verifikation

- [ ] 3.1 `verify.sh --unit`, `flutter test`, `flutter analyze` und `openspec validate --all` bestehen
- [ ] 3.2 Deploy auf Hive und URL melden (übernimmt der Orchestrator)
