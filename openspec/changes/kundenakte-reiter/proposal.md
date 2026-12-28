## Why

Die Kundenseite war eine lange Seite. Der Auftraggeber und die Teamleitung wollen Reiter und das Wichtigste auf einen Blick (Konzept „Kundenakte“ vom Planungsboard, 11.12.2026; Ergänzung „Letzte Einsätze“ und „Nächste Einsätze“ vom 15.12.2026).

## What Changes

- Die Kundenseite bekommt die Reiter Übersicht, Stammdaten, Kontakte, Budgets, Dokumente und Verlauf. Der offene Reiter steht in der Adresse (`?tab=`).
- Die Übersicht zeigt Besonderheiten, Eckdaten, das Budget in Kurzform, die nächsten und letzten Einsätze, den Einsatzbedarf und die Abwesenheiten.
- Die Karte „Budget-Warnungen“ wandert an das Ende des Dashboards.
- Der Dialog „Einsatz planen“ zeigt das Budget des gewählten Kunden.
- Nur die App ändert sich; die API bleibt.

## Capabilities

### New Capabilities

- `kundenakte`: Aufbau der Kundenseite in Reiter und Budgethinweise beim Planen.

## Nicht-Ziele

- Die Reiter „Bereiche & Verträge“, „Anträge“ und „Aufgaben“: dafür gibt es noch keine Daten; leere Reiter werden nicht angelegt.
- Die Kontaktanschrift der Angehörigen: sie kommt mit `kundenformular-rueckmeldung`; der Reiter Kontakte zeigt sie.
- Neue Endpunkte, Felder oder Berechtigungen.

## Impact

Flutter-App (`apps/app`), Komponentenkatalog, `docs/oberflaeche.md`. Kein Einfluss auf den Hive-Compose-Stack.
