# Feiertag: ungeplanter Einsatz statt Ausfall

## Why

Eine Serie mit „Nicht an Feiertagen“ legt heute an einem gesetzlichen Feiertag in Nordrhein-Westfalen keinen Besuch an; der Termin fällt ersatzlos weg. Das Büro merkt davon nichts, und die Kundin bekommt in dieser Woche einen Besuch weniger. Matthias hat am 10. Dezember 2026 auf die Frage A6 geantwortet:

> „Nach Wochentag. Kollidiert ein Einsatz mit einem Feiertag, wird er als ungeplanter Einsatz markiert (nicht ersatzlos gestrichen).“

Der erste Teil bestätigt das gebaute monatliche Muster (1. bis 4. oder letzter Wochentag des Monats, `seriesRunsOn` in `apps/api/internal/api/series_pattern.go`). Der zweite Teil ändert das Verhalten am Feiertag.

## What Changes

- **Feiertag erzeugt einen ungeplanten Einsatz.** Mit „Nicht an Feiertagen“ entsteht am Feiertag ein Einsatz der Serie mit dem Merkmal „ungeplant (Feiertag)“, statt dass der Termin entfällt. Er behält Kundin, Kraft, Leistung und Uhrzeit der Serie als Vorschlag.
- **Ungeplant heißt: nicht verbindlich.** Ein ungeplanter Einsatz geht nicht in die Feld-App, nicht in die Planveröffentlichung, nicht in Wochenstunden, Auslastung, Budgetprognose oder Abrechnung, bis das Büro ihn auflöst.
- **Auflösen.** Das Büro entscheidet je ungeplantem Einsatz: „Am Feiertag stattfinden lassen“, „Verschieben“ (anderer Tag oder andere Uhrzeit) oder „Absagen“. Danach ist er ein normaler Einsatz oder abgesagt, ohne Ausfallgebühr.
- **Sichtbar im Dienstplan.** Der Dienstplan zeigt ungeplante Einsätze am Feiertag hervorgehoben mit „Ungeplant – Feiertag“ und nennt ihre Zahl in der Woche; der Serien-Dialog zeigt sie in der Vorschau.
- Das monatliche Muster nach Wochentag bleibt, wie es ist.

## Nicht-Ziele

- Kein automatischer Ersatztermin; das Büro entscheidet.
- Keine anderen Feiertagskalender als Nordrhein-Westfalen, keine betrieblichen Schließtage.
- Keine Änderung der Muster „nur Sonn- und Feiertage“ und „Samstag, Sonntag und Feiertage“; dort ist der Feiertag ein regulärer Termin.
- Keine Benachrichtigung der Kundin oder der Kraft über den ungeplanten Einsatz; sie erfahren es wie bei jeder Umplanung nach der Auflösung.
- Ein Monatsmuster nach festem Kalendertag (etwa „jeden 15.“) bleibt ausgeschlossen.
