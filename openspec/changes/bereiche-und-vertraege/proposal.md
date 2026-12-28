## Why

Nahbar kennt je Kunde einen Status ohne Grund und Datum und nur das Ende des Vertrags. Wer pausiert, warum und bis wann, steht nirgends. Die Skizze der Kundenakte sieht dafür den Reiter „Bereiche & Verträge“ vor.

## What Changes

- Neuer Reiter „Bereiche & Verträge“ mit einem Abschnitt für den Seniorenservice.
- Statuswechsel mit Datum und Grund, dazu ein Verlauf.
- Vertrag mit Art, Beginn, Ende und Kündigung.
- Zahlungsweg des Kunden mit SEPA-Mandat, geschützt durch eigene Berechtigungen.
- Der Status im Kundenkopf öffnet den Reiter.

## Capabilities

### New Capabilities

- `bereichsstatus`: Status eines Kunden im Seniorenservice mit Datum, Grund und Verlauf.
- `betreuungsvertrag`: Vertragsdaten eines Kunden.
- `zahlungsweg`: Überweisung oder SEPA-Lastschrift eines Kunden.

## Nicht-Ziele

- Die Bereiche ambulant und Tagespflege sowie Rechte je Bereich.
- Interessent und Warteliste mit Aufnahme, Budgetprüfung und Kostenvoranschlag.
- Lastschriften einziehen oder als Bankdatei ausgeben; Nahbar speichert nur das Mandat.
- Verträge aus Vorlagen erstellen und digital unterschreiben.

## Offen

- Der Auftraggeber muss die Vertragsarten und Kündigungsangaben bestätigen.
- Die Aufbewahrung des SEPA-Mandats ist auf dem Planungsboard „zu klären“. Dieser Change nimmt die Frist für Abrechnungsunterlagen an.

## Impact

API, Datenbank, Berechtigungskatalog, Löschjob, Datenauskunft, Kundenformular und Kundenseite.
