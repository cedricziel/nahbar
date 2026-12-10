# Design

## Kontext

`exportPayrollCSV` (`apps/api/internal/api/handlers_travel.go`) wählt Abrechnungen mit `status = 'approved'` im Zeitraum. Die Unterschrift steht seit Migration 073 an der Abrechnung (`signed_at`).

## Entscheidungen

- **Filter.** Beide Abfragen des Exports bekommen `AND ts.signed_at IS NOT NULL`.
- **Meldung.** Die Antwort trägt den Header `X-Unsigned-Statements` mit der Zahl der genehmigten, nicht unterschriebenen Abrechnungen im Zeitraum. Ist der Export dadurch leer, bleibt es bei `200` mit Kopfzeile.
- **Oberfläche.** Die Fahrtkostenseite zeigt beim Lohnexport vor dem Herunterladen den Hinweis „Nicht im Lohnexport, weil die Unterschrift fehlt: <Name> (<Monat>)“, je Abrechnung eine Zeile, mit dem vorhandenen Filter „Unterschrift offen“ als Link. Hinweis-Komponente und Textstile aus `theme.dart`.
- **Datenmodell, Migration.** Keine; die Nummern 077–079 werden hier nicht gebraucht.
- **Rechte.** Unverändert `fahrtkostenabrechnungen.exportieren`.

## Deployment

Keine Migration, keine Umgebungsvariable; der Hive-Compose-Stack bleibt unverändert. Ab dem Deploy fehlen nicht unterschriebene Abrechnungen im Lohnexport; das Büro sollte offene Unterschriften vor dem nächsten Lohnlauf über den Filter „Unterschrift offen“ prüfen.

## Datenschutz und Aufbewahrung

Keine neuen Daten. Der Lohnexport enthält weniger Zeilen als bisher; Fahrten mit Standortbezug sind wie bisher nur als Von/Nach-Text enthalten.

## Tests

- Journey-Test: `TestJourneyLohnexportNachUnterschrift` in `apps/api/internal/e2etest/journey_lohnexport_nach_unterschrift_test.go`.
- Pending-Story-Tests: `apps/api/internal/e2etest/story_lohnexport_nach_unterschrift_test.go` und `apps/app/integration_test/lohnexport_unterschrift_test.dart`.
