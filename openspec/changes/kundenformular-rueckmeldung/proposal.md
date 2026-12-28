## Why

Matthias und Nicole haben das Formular „Neuer Kunde“ am 11. Dezember 2026 durchgespielt. Dabei fiel auf:

- Zu Kontakten und Angehörigen lässt sich keine Anschrift festhalten.
- „E-Mail für Rechnungen“ und „Versicherungsart“ stehen weit unten im Erstgespräch, gehören aber zu den Stammdaten.
- „Braucht 2 Kräfte“ drängt sich beim Anlegen auf, obwohl das erst beim Planen der Besuche entschieden wird.

## What Changes

- Ein Kontakt bekommt optional Straße, Postleitzahl und Ort. Zur Postleitzahl wird der Ort wie beim Kunden vorgeschlagen. Die Kundenseite zeigt die Anschrift.
- „E-Mail für Rechnungen“ steht im Kundendialog nach „Telefon“, „Versicherungsart“ bei Kostenträger und Versichertennummer.
- Die Angaben zur Abrechnung stehen in der Reihenfolge Kostenträger, Versichertennummer, Abrechnungsart (Planungstafel vom 28. Dezember 2026).
- Die Versicherungsart folgt aus der Art des Kostenträgers: Pflegekasse ergibt „gesetzlich“, private Pflegeversicherung „privat“. Andere Kostenträger lassen sie, wie sie ist. Sie bleibt änderbar.
- Das Erstgespräch hält fest, ob es eine Patientenverfügung gibt und wo sie liegt. Das Dokument kommt nicht in Nahbar.
- Der Dialog für neue Kunden fragt nicht nach zwei Kräften; ein neuer Kunde beginnt mit einer Kraft.

## Capabilities

### Modified Capabilities

- `kunden-eingabehilfen`: Anschrift der Kontakte.
- `erstgespraech`: Lage von Rechnungs-E-Mail und Versicherungsart im Kundendialog, Versicherungsart aus dem Kostenträger, Patientenverfügung.
- `doppelbesetzung`: Zwei Kräfte werden nicht beim Anlegen erfasst.

## Nicht-Ziele

- Bestehende Kunden behalten ihre Versicherungsart, bis jemand den Kostenträger wechselt.
- Die Feld-App zeigt die Patientenverfügung nicht.
- Keine Anschrift-Spalten für Kontakte im CSV-Import.
- Die Feld-App bekommt die Anschrift eines Angehörigen nicht (Datenminimierung).
- Keine Änderung am Bedarfsdialog der Kundenseite und am Planen mit zweiter Kraft.

## Offene Fragen

- Soll der CSV-Import die Anschrift eines Kontakts übernehmen?

## Impact

API (Kontakt, Prüfung der Postleitzahl), App (Kundendialog, Kundenseite). Kontakte liegen bereits als JSON am Kunden; die Patientenverfügung bekommt zwei Spalten. Datenauskunft, Löschung und Änderungsverlauf erfassen die Kontakte als Ganzes und damit auch die Anschrift.
