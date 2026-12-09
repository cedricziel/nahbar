# Design: 14-tägige Serien im Serienimport

## Bestand

- `assignments.interval_weeks` (1 oder 2) und `assignments.anchor_week` (Montag oder `NULL`) gibt es seit Migration 060. `assignmentRequest` hat `IntervalWeeks` und `AnchorWeek`; `insertAssignment` speichert beide, und `rhythm()` (`series_rhythm.go`) setzt bei 14-tägig ohne Anker den Montag von `validFrom`.
- Der Serienimport (`planAssignment` in `import_plan.go`) setzt beides nie, also entstehen nur wöchentliche Serien.
- `csvimport.CareRhythm` (`csvimport/care.go`) liefert `(visits, intervalWeeks)` für alle Schreibweisen des Bedarfs.
- `slotOverlaps` (`import_plan.go`) vergleicht Mitarbeiter:in, Wochentag, Uhrzeit und Gültigkeit, aber keinen Rhythmus. `validateAssignment` kennt den Rhythmus schon (`seriesShareWeeksSQL`).

## Felder

In `import_fields.go`, Art `assignments`, nach `validTo`:

```go
{Key: "rhythm", Label: "Besuchsrhythmus", Aliases: []string{"Rhythmus", "Turnus", "Häufigkeit"}},
{Key: "anchorWeek", Label: "Startwoche", Aliases: []string{"Erste Woche", "Ab Woche"}},
```

Beide optional. Gleiche Aliasse wie in der Art `clients`; Zuordnungen gelten je Art.

## Lesen einer Zeile

In `planAssignment`:

1. Rhythmus leer: `IntervalWeeks = 1`.
2. Sonst `csvimport.CareRhythm`. Fehler: Zeilenfehler in der Spalte `rhythm` mit dem Text des Parsers. `visits > 1` bei `intervalWeeks = 1`: Zeilenfehler „Eine Serie läuft an einem Wochentag; bitte je Wochentag eine Zeile anlegen“. Sonst `IntervalWeeks = intervalWeeks`.
3. Startwoche nur bei `IntervalWeeks = 2`: `csvimport.Date`, dann `mondayOf` in `time.Local`; Fehler des Datumsparsers als Zeilenfehler in der Spalte `anchorWeek`. Leer: `AnchorWeek` bleibt leer, `rhythm()` setzt den Montag von `validFrom`. Bei `IntervalWeeks = 1` wird die Zelle nicht gelesen.

Die Vorschau zeigt Rhythmus und Startwoche als zusätzliche Werte der Zeile (`"Rhythmus": "14-tägig"`, `"Startwoche": "11.01.2027"`), wie sie heute „Leistungsart“ zeigt.

## Überschneidungen in der Datei

`plannedSlot` bekommt `interval` und `anchor`. `slotOverlaps` überspringt zusätzlich Paare, die nie in derselben Woche laufen: beide 14-tägig und `((anchorA - anchorB) / 7) mod 2 = 1`. Dieselbe Regel wie `seriesShareWeeksSQL`; eine Go-Hilfsfunktion `seriesShareWeeks(intervalA, anchorA, intervalB, anchorB)` in `series_rhythm.go` neben `seriesRunsIn` hält sie an einer Stelle. `validateAssignment` bleibt unverändert und bekommt den Rhythmus über `assignmentRequest`.

## Zeitzone

Montage zählen in `time.Local`, wie in `series_rhythm.go`; keine Zone im Code.

## Oberfläche

Der Import-Assistent (`apps/app/lib/screens/import_wizard.dart`) liest die Felder aus der Vorschau (`POST /import/assignments/preview`, `preview.fields`) und braucht keine Änderung. Die Vorschau zeigt die zusätzlichen Werte, die die API liefert. Nach dem Import zeigt der Dienstplan 14-tägige Serien mit `StatusChip.fortnightly`.

## Datenschutz und Aufbewahrung

Keine neuen Daten. Standort- und Rechnungsdaten unberührt.

## Deployment

Keine Migration, kein neuer Dienst, keine Umgebungsvariable, keine Änderung am Hive-Compose-Stack.

## Risiken

- **„Bis“ als Alias:** „Bis“ ist Alias von `endTime` und `validTo`. Die neuen Felder fügen keinen mehrdeutigen Alias hinzu.
- **Parallele Import-Änderungen:** `bedarf-leistungsart` und `import-lohn-45b-befristung` ändern `import_fields.go` und `import_plan.go`. Die Import-Aufgaben laufen nacheinander.
