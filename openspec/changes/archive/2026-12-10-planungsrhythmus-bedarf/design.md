# Design: Muster im Betreuungsbedarf

## Bestand

- `clients.care_visits` (1–7), `care_interval_weeks` (1 oder 2), `care_minutes` (Migration 061), dazu Leistungsart und „2 Kräfte“ (063, 065).
- `CareDemand.validate` und `careRhythmLabel` in `care_demand.go`; der offene Bedarf in `care_demand_open.go`; das Einplanen in `care_demand_series.go`.
- `csvimport.CareRhythm` liefert `(visits, intervalWeeks)`.

## Datenmodell

Migration (Nummer nach `planungsrhythmus-serien`) ergänzt `clients` um dieselben Musterfelder wie die Serien, mit Präfix `care_`:

| Spalte                                  | Bedeutung                                                             |
| --------------------------------------- | --------------------------------------------------------------------- |
| `care_pattern`                          | `weekly`, `daily`, `monthly`, `on_demand` oder `NULL` (kein Rhythmus) |
| `care_weekdays SMALLINT[]`              | Wunschtage bei `weekly`, leer oder genau `care_visits` Tage           |
| `care_daily_kind`, `care_interval_days` | wie bei Serien                                                        |
| `care_month_ordinal`, `care_weekday`    | wie bei Serien                                                        |
| `care_skip_holidays BOOLEAN`            | „Nicht an Feiertagen“                                                 |

- `care_interval_weeks` wird auf 1–12 erweitert; die Regel „14-tägig nur mit einem Besuch“ entfällt.
- Bestandsdaten: `care_pattern = 'weekly'`, wo `care_visits` gesetzt ist; sonst `NULL`.
- Die Spalten laufen über `track_entity('clients', …)` in den Änderungsverlauf.

## Ein gemeinsamer Mustertyp

Der Go-Typ `Pattern` aus `planungsrhythmus-serien` wird für Bedarf und Serie verwendet, ebenso Validierung und Kurztext. Der Bedarf ergänzt nur `on_demand` und die Zahl der Besuche bei `weekly`.

`weeklyVisits(p Pattern, visits int) float64` liefert die durchschnittlichen Besuche je Woche:

| Muster                 | je Woche         |
| ---------------------- | ---------------- |
| weekly, N, n Besuche   | n / N            |
| daily every_n, N       | 7 / N (N = 1: 7) |
| daily workdays         | 5                |
| daily sundays_holidays | 1                |
| daily weekend_holidays | 2                |
| monthly                | 12 / 52          |
| on_demand              | nicht berechnet  |

Eine Serie zählt mit `weeklyVisits(pattern, len(weekdays))` bei `weekly`, sonst mit ihrem Muster. Minuten sind Besuche mal Dauer. Verglichen wird auf zwei Nachkommastellen gerundet, damit drei Serien „jeden 3. Tag“ nicht an Rundungsfehlern scheitern. Die Regel „ein langer Besuch ersetzt keinen fehlenden“ und die Regel für zwei Kräfte bleiben unverändert.

## Einplanen

- `weekly`: wie heute je gewähltem Wochentag eine Serie, nun mit `interval_weeks = N` und Startwoche ab N ≥ 2. Die Wunschtage kommen als Vorauswahl in die Antwort des offenen Bedarfs; die App setzt sie, angelegt wird erst mit Nicoles Bestätigung.
- `daily`, `monthly`: genau eine Serie mit dem Muster des Bedarfs; die Wochentagsauswahl entfällt.
- `skip_holidays` wird übernommen.

## Import

`csvimport.CareRhythm` bleibt unverändert und liefert weiter `(visits, intervalWeeks)`; der Import schreibt daraus `care_pattern = 'weekly'`.

## Datenschutz und Aufbewahrung

Keine neuen personenbezogenen Daten; Wunschtage gehören zum Bedarf und werden mit dem Kunden gelöscht. Standort- und Rechnungsdaten unberührt.

## Deployment

Eine Migration, keine Umgebungsvariable, kein neuer Dienst; der Hive-Compose-Stack bleibt unverändert. Auslieferung nach oder zusammen mit `planungsrhythmus-serien`.
