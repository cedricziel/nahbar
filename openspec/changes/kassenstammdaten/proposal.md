# Proposal

## Why

Matthias braucht eine Maske für die Stammdaten der Pflegekassen (28. Dezember 2026): Kontaktdaten, welche Budgets eine Kasse zahlt und wohin welche Rechnung geht. Heute gibt es in den Einstellungen nur einen Dialog mit Name, Art, IK-Nummer, einer Anschrift, Telefon und E-Mail.

## What Changes

- Eigene Seite „Kassen & Kostenträger“ mit Liste und Detailseite.
- Oben die Kasse mit Kontaktdaten und Hauptansprechpartner.
- Darunter je Budget die Auswahl „Kasse zahlt selbst“, „Geht an andere Stelle“ oder „Wird nicht gezahlt“, mit Empfänger und Versandweg.
- Ansprechpartner mit Telefon, E-Mail und Zuständigkeit.
- Die Abrechnung adressiert und versendet jede Rechnung nach diesen Angaben.

Nicht-Ziele:

- Übertragung über die Telematikinfrastruktur und DTA.
- Automatischer Postversand über einen Dienstleister.
- Mehrere Kostenträger je Kunde, etwa Beihilfe neben der Kasse.

## Entschieden

Das Rechnungskennzeichen der Kassen ist der Paragraf des Budgets. Er steht als Vertragsgrundlage auf der Rechnung; ein eigenes Feld je Kasse entfällt.

## Capabilities

### New Capabilities

- `kassenstammdaten`: Kostenträger mit Budgets, Rechnungswegen und Ansprechpartnern.

## Impact

- **Backend:** Tabellen für Rechnungswege und Ansprechpartner, Adressierung beim Ausstellen.
- **Frontend:** neue Seite mit Route, Ersatz des Dialogs in den Einstellungen.
- **Deployment:** Migration, keine Änderung am Hive-Compose-Stack.
