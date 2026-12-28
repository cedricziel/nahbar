# Proposal

## Why

Matthias hat am 28. Dezember 2026 entschieden: Je Kunde und Monat gibt es einen Leistungsnachweis, und die Aufteilung auf die Budgets geschieht erst in der Abrechnung. Heute hängt das Budget fest an der Leistungsart, und die Abrechnung kann nur den Überhang auf eine Privatrechnung verschieben.

## What Changes

- Je Kunde wählbare Budgets: Entlastungsbetrag, Verhinderungspflege, Umwandlungsanspruch (§ 45a SGB XI, neu).
- Reihenfolge der Budgets mit Standard je Mandant, je Kunde änderbar.
- Die Abrechnung verteilt den Monatsbetrag nach dieser Reihenfolge und stellt je Budget eine eigene Rechnung.
- Monatsgrenze für Verhinderungspflege je Kunde: Der Jahresrest verteilt sich gleichmäßig auf die verbleibenden Monate; alternativ fester Höchstbetrag oder keine Grenze.
- Was die Budgets nicht decken, geht immer als Privatrechnung an den Kunden, ohne Rückfrage.
- Rechnet ein Pflegedienst die Sachleistung ab, schaltet das Büro den Umwandlungsanspruch des Kunden ganz ab.
- Ein Leistungsnachweis nennt alle gewählten Budgets.
- Budgetübersicht je Kunde als Monatstabelle: Rechnungsbetrag, Anteil je gewähltem Budget in der Reihenfolge des Kunden, privater Betrag und Rest von Entlastungsbetrag und Verhinderungspflege.

Nicht-Ziele:

- Überbrückungsbetrag und Tagespflege.
- Änderungen an ausgestellten Rechnungen und unterschriebenen Nachweisen.
- Ausfälle: Sie gehen weiter privat an den Kunden.

## Offene Fragen

1. Die Beträge des Umwandlungsanspruchs sind 40 % der Sachleistung 2026 (796, 1.497, 1.859 und 2.299 €), die 2027 unverändert bleibt. Nach der Verkündung mit dem Bundesgesetzblatt vergleichen.

Entschieden (Matthias, 28. Dezember 2026): eine Rechnung je Kunde und Budget; Pflegedienst und Umwandlungsanspruch schließen sich aus; der Umwandlungsanspruch verfällt am Monatsende; ein Einsatz, der auf zwei Budgets fällt, steht mit Teilbetrag auf beiden Rechnungen.

## Capabilities

### New Capabilities

- `budgetkaskade`: Budgets je Kunde, Reihenfolge und Verteilung in der Abrechnung.

## Impact

- **Backend:** Budgetwahl und Reihenfolge am Kunden, Betrag für den Umwandlungsanspruch, Rechnungserzeugung.
- **Frontend:** Kundendialog, Budgetseite, Monatsabrechnung.
- **Deployment:** Migrationen, keine Änderung am Hive-Compose-Stack.
