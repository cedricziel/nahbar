# Design

## Kontext

`outageVisit` erkennt einen Ausfall (`handlers_invoice.go:159`). `billedMinutes` setzt für ihn 60 Minuten, `outageLines` bildet je Ausfall eine Position mit `outageMinutes`, und der Leistungsnachweis setzt `outageMinutes` (`handlers_proof.go:193`), das PDF schreibt „Ausfall (1 Stunde)“ (`pdf/proof.go:48`).

## Entscheidungen

- **Dauer.** `billedMinutes` rechnet für einen Ausfall die geplante Dauer `planned_end - planned_start`, gerundet auf angefangene Viertelstunden wie die tatsächliche Dauer eines geleisteten Einsatzes. Ausgestellte Rechnungen lesen weiter `visits.billed_minutes` und bleiben unverändert.
- **Bezeichnung.** `outageLine(day, minutes)` liefert „Ausfall am TT.MM.JJJJ (90 Minuten)“; der Leistungsnachweis zeigt „Ausfall (90 Minuten)“. `outageMinutes` entfällt.
- **Keine Einstellung.** Die Regel ist heute fest. Eine Mandanteneinstellung brächte eine Migration, einen Dialog und zwei Testpfade für ein Verhalten, das kein Mandant verlangt.
- **API.** Keine neue Route; `billable` und `generate` liefern die neuen Minuten.
- **Rechte.** Unverändert.
- **Migration.** Keine.

## Deployment

Keine Migration, keine neue Umgebungsvariable; der Hive-Compose-Stack bleibt unverändert. Nach dem Deploy berechnen neu erzeugte Rechnungen Ausfälle mit der geplanten Dauer.

## Datenschutz und Aufbewahrung

Keine neuen Daten. Rechnungen folgen der bestehenden Aufbewahrung (zehn Jahre); der Absagegrund bleibt Einsatzkräften verborgen.

## Tests

- Journey-Test: `TestJourneyAusfallVolleBerechnung` in `apps/api/internal/e2etest/journey_ausfall_volle_berechnung_test.go`: Frau Meier sagt einen 90-Minuten-Einsatz am Einsatztag ab, Nicole rechnet ab; die Rechnung an Frau Meier enthält 90 Minuten und die Anfahrtspauschale, der Leistungsnachweis zeigt „Ausfall (90 Minuten)“, das Budget bleibt unberührt.
- Geänderte Szenarien behalten ihre Titel; die Tests, die heute 60 Minuten prüfen, nennt `tasks.md`.
