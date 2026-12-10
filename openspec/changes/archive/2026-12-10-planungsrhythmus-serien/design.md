# Design: Muster für Serien

## Bestand

- `assignments` hat einen `weekday` (1–7), `interval_weeks` (1 oder 2) und `anchor_week` (Montag oder `NULL`, Migration 060).
- `seriesRunsIn(week, interval, anchor)` und `seriesRunsSQL`/`seriesShareWeeksSQL` (`series_rhythm.go`) sind die einzigen Stellen, die die Parität einer 14-tägigen Serie rechnen. Die Besuchserzeugung (`handlers_schedule.go`) läuft Tag für Tag 28 Tage voraus und prüft `d.Weekday() == weekday` und `seriesRunsIn`.
- Die Konfliktprüfung vergleicht Wochentag, Uhrzeit, Gültigkeit und per SQL die Parität.
- `apps/api/internal/holidays` kennt die gesetzlichen Feiertage in NRW (`IsNRW`).

## Datenmodell

Migration `066_series_pattern.sql` (Nummer beim Bauen prüfen) ergänzt `assignments`:

| Spalte          | Typ                              | Bedeutung                                                                 |
| --------------- | -------------------------------- | ------------------------------------------------------------------------- |
| `pattern`       | `TEXT NOT NULL DEFAULT 'weekly'` | `weekly`, `daily`, `monthly`                                              |
| `weekdays`      | `SMALLINT[]`                     | Wochentage 1–7 bei `weekly`, aufsteigend, mindestens einer                |
| `daily_kind`    | `TEXT`                           | `every_n`, `workdays`, `sundays_holidays`, `weekend_holidays` bei `daily` |
| `interval_days` | `SMALLINT`                       | N bei `daily`/`every_n`, 1–31 (1 = jeden Tag)                             |
| `month_ordinal` | `SMALLINT`                       | 1–4 oder −1 (letzter) bei `monthly`; Wochentag in `weekday`               |
| `skip_holidays` | `BOOLEAN NOT NULL DEFAULT false` | „Nicht an Feiertagen“                                                     |

- `interval_weeks` wird auf 1–12 erweitert; `anchor_week` gilt ab `interval_weeks > 1`. Die Prüfregel aus 060 wird entsprechend gelockert.
- Bestandsdaten: `pattern = 'weekly'`, `weekdays = ARRAY[weekday]`. `weekday` bleibt bei `weekly` der erste Wochentag des Musters, damit Leser, die das Feld kennen, nichts verlieren; neue Logik liest `weekdays`.
- Ein CHECK hält die Kombinationen zusammen (etwa `daily_kind` nur bei `daily`, `skip_holidays` nicht bei `sundays_holidays`/`weekend_holidays`).
- Die Spalten laufen über den bestehenden `track_entity('assignments', …)`-Trigger in den Änderungsverlauf.

## Eine Regel für „läuft an diesem Tag“

`seriesRunsOn(s Pattern, day time.Time) bool` in `series_rhythm.go` ersetzt die Kombination aus Wochentag und `seriesRunsIn`:

- `weekly`: Wochentag in `weekdays` und `(Montag(day) − anchor) / 7 mod N = 0`.
- `daily/every_n`: `(day − validFrom) mod N = 0`.
- `daily/workdays`: Montag bis Freitag.
- `daily/sundays_holidays`: Sonntag oder `holidays.IsNRW(day)`.
- `daily/weekend_holidays`: Samstag, Sonntag oder `IsNRW(day)`.
- `monthly`: Wochentag passt und der Tag ist der n. (bzw. letzte) dieses Wochentags im Monat.
- Danach: `skip_holidays && IsNRW(day)` → läuft nicht.

Tage zählen in `time.Local` wie bisher (`daysBetween`, `mondayOf`); keine Zone im Code.

Besuchserzeugung, Wochenansicht, Abwesenheitskonflikte und Wochenstunden rufen nur noch `seriesRunsOn`. Die SQL-Zwillinge entfallen.

## Konfliktprüfung

Die SQL-Parität reicht für Muster nicht. Die Prüfung lädt die Serien der Kraft, deren Uhrzeit und Gültigkeit sich mit der neuen Serie überschneiden, und prüft in Go Tag für Tag, ob beide an einem gemeinsamen Tag laufen. Der Prüfzeitraum ist die gemeinsame Gültigkeit, höchstens 366 Tage ab dem späteren Beginn: Darin wiederholen sich alle Wochen- und Tagesintervalle bis 12 Wochen bzw. 31 Tage, und jedes Monatsmuster und jeder Feiertag kommt vor. Die Meldung nennt den ersten gemeinsamen Tag. Die Prüfung im Serienimport (`slotOverlaps`) nutzt dieselbe Funktion.

## Bearbeiten ab einem Datum

Das Teilen einer Serie übernimmt alle Musterfelder in den neuen Teil, solange die Änderung sie nicht ändert. Bei `daily/every_n` zählt N im neuen Teil ab seinem „gültig ab“; die Oberfläche zeigt das vor dem Speichern. Künftige, nicht einzeln geänderte Besuche werden nach dem neuen Muster neu erzeugt, wie heute.

## Doppelbesetzung

Beide Plätze einer Doppelbesetzung teilen die Serie und damit das Muster. Die Prüfung je Kraft nutzt `seriesRunsOn`.

## Oberfläche

`SeriesRhythmFields` wird zum Musterwähler: Auswahl Wöchentlich / Täglich / Monatlich, darunter die passenden Felder (Intervall und Wochentag-Chips, Tagesvariante, Ordinal und Wochentag), dazu der Schalter „Nicht an Feiertagen“, wo erlaubt. Eine Zeile „Nächste Termine“ zeigt die ersten fünf Tage nach dem Muster. Der Dienstplan zeigt den Kurztext des Musters an der Serie (siehe Spec).

## Datenschutz und Aufbewahrung

Keine neuen personenbezogenen Daten; Standort- und Rechnungsdaten unberührt.

## Deployment

Eine Migration, keine neue Umgebungsvariable, kein neuer Dienst; der Hive-Compose-Stack bleibt unverändert. Die Migration ist rückwärtskompatibel für laufende App-Versionen, die nur `weekday` und `interval_weeks` 1/2 kennen: Sie sehen Serien mit mehreren Wochentagen am ersten Wochentag. Die App wird mit der API zusammen ausgeliefert.

## Risiken

- **Erzeugungshorizont:** Tägliche Muster erzeugen bis zu 29 Besuche je Serie im 28-Tage-Fenster. Die Erzeugung ist schon tagesweise; die Last steigt linear.
- **Alte Clients:** Ein Client, der `weekday` und `intervalWeeks` sendet, aber kein Muster, darf ein Muster nicht zurücksetzen (wie `keepRhythm` heute).
