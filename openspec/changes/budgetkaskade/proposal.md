# Budgetkaskade

## Why

Matthias hat am 28. Dezember 2026 entschieden: Ein Kunde kann mehrere Budgets nutzen, schreibt aber weiter nur einen Leistungsnachweis je Monat. Die Abrechnung verteilt den Betrag der Reihe nach auf die Budgets.

Heute hält Nahbar nur fest, ob der Kunde den Entlastungsbetrag nutzt. Der Abtretungstext auf dem Leistungsnachweis (Änderung `abtretung-bei-unterschrift`) braucht diese Angabe für jedes Budget.

## What Changes

- **Genutzte Budgets je Kunde.** Neben dem Entlastungsbetrag lassen sich Verhinderungspflege und Umwandlungsanspruch als genutzt eintragen.
- **Folgt später:** Umwandlungsanspruch als Konto, Reihenfolge der Budgets, Verteilung in der Abrechnung mit einer Rechnung je Budget und die Prüfung der Abtretung je Budget. Diese Teile bauen auf dem Budgetkonto 2027 und den Kassenstammdaten auf und kommen mit ihrer eigenen Spezifikation in diese Änderung.

## Nicht-Ziele

- Keine Änderung an der Abrechnung in diesem Schritt. Welches Budget ein Einsatz belastet, hängt weiter von seiner Leistungsart ab.
- Keine Leistungen der Tagespflege.
