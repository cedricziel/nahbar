# Proposal

## Why

Matthias hat die Rückfrage A24 aus dem Antwortbogen beantwortet (`docs/feedback/2026-12-09-matthias-video.md`):

> **A24** Soll Nahbar Ihre Excel-Planung mit gerader und ungerader Woche nachbilden, oder reichen 14-tägige Serien plus Soll-Ist je Kraft? Wie soll die Fahrzeit dazukommen: per Routenplaner oder pauschal je Einsatz?
> Antwort: „Die Excel-Planung ist schon in zwei Wochen geteilt, damit man die Wochen gleichmäßig bebuchen kann. Fahrzeit: keine Antwort.“

Abgleich mit dem Code: 14-tägige Serien mit Startwoche gibt es (`vierzehntaegige-serien`). Die Auslastung rechnet Soll, Plan und Ist aber nur je Monat (`GET /utilization?month=…`, `apps/api/internal/api/utilization.go:104`). Ob eine Kraft in der geraden und der ungeraden Woche gleich viel zu tun hat, sieht man heute nur, wenn man im Dienstplan zwei Wochen nacheinander öffnet und selbst rechnet.

## What Changes

- **Zwei-Wochen-Planer:** Eine neue Ansicht der Auslastung zeigt je Kraft Woche A (ungerade Kalenderwoche) und Woche B (die folgende gerade Kalenderwoche) nebeneinander. Je Woche stehen dort Soll, geplante und erbrachte Stunden, dazu der Unterschied der geplanten Stunden zwischen A und B.
- **Gleichmäßig bebuchen:** Eine Kraft, deren geplante Stunden in A und B um mehr als 2 Stunden auseinanderliegen, wird als „ungleich verteilt“ markiert.
- **Grundlage:** dieselben Einsätze und dieselbe Soll-Rechnung wie die Auslastung. Wöchentliche Serien zählen in beiden Wochen, 14-tägige nur in ihrer Woche.

## Nicht-Ziele

- Fahrzeit zwischen Einsätzen: Matthias hat das nicht beantwortet.
- Die Excel-Tabelle als Eingabemaske nachbauen oder Serien aus der Ansicht anlegen. Geplant wird weiter im Dienstplan.
- Ein automatischer Vorschlag, welche Serie in die andere Woche wandern soll.
- Eine Monats- oder Jahresansicht nach Wochenpaaren.

## Capabilities

### New Capabilities

- `zwei-wochen-planer`: Soll, Plan und Ist je Kraft für ein Paar aus ungerader und gerader Kalenderwoche, mit Markierung ungleicher Verteilung.

### Modified Capabilities

Keine.

## Impact

- **Backend:** Route `GET /utilization/two-weeks`, die die Soll-Rechnung der Auslastung wiederverwendet. Keine Migration; die reservierte Nummer 084 bleibt frei.
- **Frontend:** Ansicht „Zwei Wochen“ unter der Auslastung mit eigener Route.
- **Deployment:** keine Änderung am Hive-Compose-Stack.
