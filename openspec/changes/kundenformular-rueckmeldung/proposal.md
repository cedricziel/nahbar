## Why

Matthias und Nicole haben das Formular „Neuer Kunde“ am 11. Dezember 2026 durchgespielt. Dabei fiel auf:

- Zu Kontakten und Angehörigen lässt sich keine Anschrift festhalten.
- „E-Mail für Rechnungen“ und „Versicherungsart“ stehen weit unten im Erstgespräch, gehören aber zu den Stammdaten.
- „Braucht 2 Kräfte“ drängt sich beim Anlegen auf, obwohl das erst beim Planen der Besuche entschieden wird.

## What Changes

- Ein Kontakt bekommt optional Straße, Postleitzahl und Ort. Zur Postleitzahl wird der Ort wie beim Kunden vorgeschlagen. Die Kundenseite zeigt die Anschrift.
- „E-Mail für Rechnungen“ steht im Kundendialog nach „Telefon“, „Versicherungsart“ bei Kostenträger und Versichertennummer.
- Der Dialog für neue Kunden fragt nicht nach zwei Kräften; ein neuer Kunde beginnt mit einer Kraft.

## Capabilities

### Modified Capabilities

- `kunden-eingabehilfen`: Anschrift der Kontakte.
- `erstgespraech`: Lage von Rechnungs-E-Mail und Versicherungsart im Kundendialog.
- `doppelbesetzung`: Zwei Kräfte werden nicht beim Anlegen erfasst.

## Nicht-Ziele

- Die Versicherungsart wird nicht aus dem Kostenträger abgeleitet.
- Keine Anschrift-Spalten für Kontakte im CSV-Import.
- Die Feld-App bekommt die Anschrift eines Angehörigen nicht (Datenminimierung).
- Keine Änderung am Bedarfsdialog der Kundenseite und am Planen mit zweiter Kraft.

## Offene Fragen

- Soll die Versicherungsart aus dem gewählten Kostenträger folgen (Vorschlag von Matthias)? Dazu müsste jeder Kostenträger seine Art kennen.
- Soll der CSV-Import die Anschrift eines Kontakts übernehmen?

## Impact

API (Kontakt, Prüfung der Postleitzahl), App (Kundendialog, Kundenseite). Keine Migration: Kontakte liegen bereits als JSON am Kunden. Datenauskunft, Löschung und Änderungsverlauf erfassen die Kontakte als Ganzes und damit auch die Anschrift.
