# Tasks

## 1. Backend

- [x] 1.1 PDFs zusammenführen und Bilder als Seite einbinden (Unit-Test: Seitenzahl und Text des Ergebnisses)
- [x] 1.2 Deckblatt je Kostenträger rendern (Unit-Test: Nummern, Kunden, Summe im Text)
- [x] 1.3 Einzelerzeugung als wiederverwendbare Aktion ohne Verhaltensänderung (bestehende Rechnungstests bleiben grün)
- [x] 1.4 `GET /invoices/billing-run?month=` mit Gruppen, Summen und Hinderungsgründen (Integrationstest)
- [x] 1.5 `POST /invoices/billing-run` mit Ausgang je Kunde, Sicherungspunkt je Kunde (Integrationstest: gemischter Lauf, 403 ohne Ausstellrecht)
- [x] 1.6 `GET /invoices/billing-run/bundle?month=&payer=&format=pdf|zip` (Integrationstest: Inhalt, 404 ohne Rechnungen)
- [x] 1.7 Routen in Berechtigungs- und Sicherheitstabellen, deutsche Meldungen in `messages.go` (`TestUserFacingErrorsHaveGermanMessages`)
- [x] 1.9 Digital unterschriebene Leistungsnachweise eines Monats als ein PDF über alle Kostenträger, mit der Zahl der Nachweise ohne digitale Unterschrift in der Vorschau (Integrationstest: zehn von zwölf, alphabetisch, ohne Rechnungen, `404`, Zugriffsprotokoll)

- [ ] 1.8 Hinderungsgrund „Leistungen nicht zur Abrechnung freigegeben“ in Vorschau und Lauf, sobald der Status `gesperrt` im Change `leistungsfreigabe` existiert (Integrationstest: Kundin mit Status `freigegeben` bleibt im Lauf Entwurf; Story-Test „Monat noch nicht freigegeben“)

## 2. App

- [x] 2.1 API-Client und Modelle für Vorschau, Lauf und Paket (Unit-Test)
- [x] 2.2 Seite „Monatsabrechnung“ mit Route, Navigation und Paletteneintrag, berechtigungsabhängig (Widget-Tests bei 320 px und 1280 px)
- [x] 2.3 Karte „Unterschriebene Leistungsnachweise“ mit Zahl der fehlenden Nachweise und Download (Widget-Tests bei 320 px und 1280 px)

## 3. Verifikation

- [x] 3.1 `verify.sh --unit`, `flutter test`, `flutter analyze` und `openspec validate --all` bestehen
- [ ] 3.2 Deploy auf Hive und URL melden (übernimmt der Orchestrator)
