## Why

Das Büro sucht in der Kundenliste vor allem Kontakt- und Abrechnungsdaten. Budget und Entlastungsbetrag belegen dort zwei breite Spalten, obwohl die Seite „Budgets“ und die Kundenakte beides ausführlicher zeigen. Telefon und Versichertennummer stehen dagegen erst in der Kundenakte, und für eine eigene Kennung des Büros gibt es kein Feld.

## What Changes

- Die Kundenliste zeigt Kennung, Telefon und Versichertennummer statt Budget und Entlastungsbetrag. Der CSV-Export folgt den Spalten.
- Neues Freitextfeld „Kennung“ am Kunden: im Kundendialog, in der Kundenakte und im Änderungsverlauf.
- Der Kunden-Import übernimmt die Kennung aus einer Spalte wie „Kennung“ oder „Kundenkennung“.
- Der Filter nach der Nutzung des Entlastungsbetrags bleibt und steht neben der Suche (Capability `entlastungsbetrag-nutzung`).

## Capabilities

### New Capabilities

- `kundenliste`: Spalten der Kundenliste und Kennung des Kunden.

### Modified Capabilities

- `csv-import`: Kunden-Import um das Feld „Kennung“.

## Nicht-Ziele

- Die Kennung wird nicht vergeben, nicht auf Eindeutigkeit geprüft und nicht auf Rechnungen gedruckt.
- Der Import ändert keine vorhandenen Kunden und erkennt Dubletten nicht an der Kennung.
- Budgetsteuerung, Budgetwarnungen und Kundenakte bleiben unverändert.

## Impact

API (Kunde, Kunden-Import, Archivierung, Anonymisierung), additive Migration, App (Kundenliste, Kundendialog, Kundenakte).
