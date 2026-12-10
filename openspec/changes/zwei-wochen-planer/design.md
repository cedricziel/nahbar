# Design

## Wochenpaar

- Woche A ist eine ungerade ISO-Kalenderwoche, Woche B die Woche danach. Jede gewählte Woche führt auf ihr Paar: Eine ungerade Woche wird zu A, bei einer geraden ist die Woche davor A. Wer KW 2 wählt, sieht also KW 1 und KW 2.
- In Jahren mit KW 53 bildet KW 53 mit der folgenden KW 1 ein Paar. Beide Wochen sind ungerade, die Spaltenköpfe zeigen deshalb die echten Kalenderwochen („KW 53“, „KW 1“). Eine 14-tägige Serie behält ihre Startwoche und läuft weiter jede zweite Woche; sie kann dadurch nach dem Jahreswechsel in Woche B stehen. Das bildet ab, was tatsächlich geplant ist.
- Wochen beginnen montags. Tage werden in der Zeitzone des Betriebs gezählt (`TZ`).

## Rechnung je Kraft und Woche

- **Soll:** Wochenstunden der Kraft, anteilig gekürzt um genehmigte Abwesenheiten an Arbeitstagen, vor dem Eintritt und nach dem Austritt. Die Regeln sind dieselben wie bei den Soll-Stunden der Auslastung (`monthlyTarget`, `utilization.go:39`), nur über die sieben Tage der Woche statt über den Monat.
- **Geplant:** Stunden aus Einsätzen der Woche, die nicht abgesagt sind (wie „Plan“ in der Auslastung). Bei Doppelbesetzung zählen sie für beide Kräfte (`doppelbesetzung`).
- **Erbracht:** Stunden aus abgeschlossenen Einsätzen der Woche (wie „Ist“ in der Auslastung).
- **Unterschied:** geplant A minus geplant B. „Ungleich verteilt“ gilt, wenn der Betrag größer als 2,0 Stunden ist. Die Grenze ist fest; einstellbar wird sie erst, wenn Matthias es braucht.
- **Summenzeile:** die Summen von Soll, geplant und erbracht je Woche über die gefilterten Kräfte und die Zahl der Kräfte mit „ungleich verteilt“.

## API

`GET /utilization/two-weeks?week=JJJJ-MM-TT&team=…&location=…&employmentType=…` mit dem Recht `dienstplan.lesen` (wie `/utilization`). Die Antwort sieht so aus:

```json
{
  "weekA": {"start": "2027-01-04", "isoWeek": 1},
  "weekB": {"start": "2027-01-11", "isoWeek": 2},
  "items": [{"employeeId": "…", "name": "…", "team": "…",
             "a": {"targetHours": 20, "plannedHours": 7, "actualHours": 0},
             "b": {"targetHours": 20, "plannedHours": 4, "actualHours": 0},
             "plannedDifference": 3, "uneven": true}],
  "totals": {"a": {…}, "b": {…}, "uneven": 1}
}
```

Ausgeschiedene Kräfte und Ehrenamtliche ohne Wochenstunden erscheinen nur, wenn sie in einer der beiden Wochen Einsätze haben. Die Filter und der Teamvorgabewert für Teamleitungen gelten wie in der Auslastung (`teamuebergreifende-einsicht`).

## App

- Route `/utilization/two-weeks?week=…` (eine echte Route, `docs/oberflaeche.md`), erreichbar über den Umschalter „Monat | Zwei Wochen“ in der Auslastung. Der Zugriff ist in `access.dart` an `dienstplan.lesen` gebunden.
- Die Ansicht nutzt die gemeinsame Tabelle: Spaltengruppen „Woche A · KW 1 (ungerade)“ und „Woche B · KW 2 (gerade)“ mit Soll, geplant und erbracht, dazu die Spalten „Unterschied“ und „Verteilung“. Die Spalten sind sortierbar, die Summenzeile steht über den gefilterten Zeilen, und der Export folgt Filter und Sortierung. „Ungleich verteilt“ ist ein Hinweis-Chip aus `theme.dart`.
- Ein Tipp auf eine Wochenzelle öffnet den Dienstplan dieser Woche, gefiltert auf die Kraft.
- Pfeile blättern zum vorigen und nächsten Wochenpaar.

## Datenschutz

Es gibt keine neuen Daten. Die Ansicht zeigt nur Stunden, die die Auslastung schon zeigt, mit denselben Rechten.

## Deployment

Keine Migration, keine neue Umgebungsvariable. Der Hive-Compose-Stack bleibt unverändert.

## Tests

- Journey-Test `TestJourneyZweiWochenPlaner` in `apps/api/internal/e2etest/journey_zwei_wochen_planer_test.go`: Nicole (team@) plant für Petra eine wöchentliche und eine 14-tägige Serie, sieht „ungleich verteilt“, legt eine zweite 14-tägige Serie in Woche B an, und die Markierung verschwindet.
- Story-Tests in `apps/api/internal/e2etest/story_zwei_wochen_planer_test.go` (anfangs `pending`).
