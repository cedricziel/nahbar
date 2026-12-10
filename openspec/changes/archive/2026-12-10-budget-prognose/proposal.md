# Proposal

## Why

Das Budgetkonto zeigt Anspruch, Verbrauch und verfügbaren Betrag bis heute. Matthias findet das gut, will aber wissen, ob der Plan bis Jahresende reicht: „Mit einer Prognose aus den geplanten Einsätzen wäre das genial“ (Videofeedback vom 09.12.2026). Heute merkt das Büro erst bei der Rechnung, dass der Entlastungsbetrag im Oktober aufgebraucht ist. Dann ist es zu spät, um mit der Kundin oder den Angehörigen über weniger Einsätze oder eine Privatzahlung zu sprechen.

## What Changes

- Neue Capability **Budgetprognose** für den Entlastungsbetrag nach § 45b SGB XI: Verbrauch bis heute plus erbrachte, noch nicht abgerechnete Einsätze plus geplante Einsätze bis 31.12. gegen den Anspruch des Jahres einschließlich Übertrag.
- Geplant zählen die bereits angelegten Einsätze und die Serien des Kunden über ihren Gültigkeitszeitraum hinaus fortgeschrieben, auch für Wochen, für die noch keine Einsätze angelegt sind. Bewertet wird wie bei der Abrechnung: angefangene Viertelstunde je Einsatz, Preis am Einsatztag, Anfahrtspauschale, sofern die Leistung eine hat (`anfahrtspauschale`).
- Die Budgetkarte auf der Kundenseite zeigt „Prognose Jahresende“ und warnt: „Achtung: Budget voraussichtlich am 14.10.2026 ausgeschöpft“.
- Die Budgetsteuerung erhält die Spalte „Prognose Jahresende“, die Spalte „ausgeschöpft am“ und einen Filter „reicht nicht bis Jahresende“.

Nicht-Ziele: Prognose für Verhinderungspflege, § 45a (Umwandlungsanspruch) oder Privatbudgets, eine Finanzierungskaskade über mehrere Kostenträger, Prognose über das laufende Jahr hinaus, automatische Planänderungen, Benachrichtigungen per E-Mail, Prognose für die Kundin im Kundenportal.

## Capabilities

### New Capabilities

- `budgetprognose`: Hochrechnung des Entlastungsbetrags bis Jahresende aus Verbrauch und Plan, mit Warnung und Übersicht.

### Modified Capabilities

Keine.

## Impact

- **Backend:** Prognose im Jahresüberblick `GET /clients/{id}/budget-account` und in der Budgetliste; Fortschreibung der Serien ohne angelegte Einsätze. Keine Migration.
- **Frontend:** Budgetkarte auf der Kundenseite (Variante von `KpiCard`), Spalten und Filter in der Budgetsteuerung.
- **Deployment:** keine Änderung am Hive-Compose-Stack.
- **Datenschutz:** keine neuen Daten; die Prognose wird bei jedem Abruf berechnet und nicht gespeichert. Sie steht nur den Rollen zu, die das Budgetkonto lesen dürfen, außer der Kundin selbst.
