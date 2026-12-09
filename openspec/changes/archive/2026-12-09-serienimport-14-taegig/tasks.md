# Tasks

Ein Build-PR unter etwa 500 Zeilen. Er ersetzt die `pending`-Aufrufe in `apps/api/internal/e2etest/story_serienimport_14_taegig_test.go` durch echte Tests, führt `make score` aus und committet `stand.md` und `stand.json`.

## 1. Rhythmus im Serienimport

Beginnt erst, wenn keine andere Import-Aufgabe (`bedarf-leistungsart` Task 2, `import-lohn-45b-befristung` Task 2) offen ist.

- [x] 1.1 Felder `rhythm` und `anchorWeek` der Art `assignments`; Lesen in `planAssignment`; `seriesShareWeeks` in Go mit Unit-Test über den Jahreswechsel; rhythmusbewusste `slotOverlaps`; Testdaten `testdata/matthias/einsatzplan-14-taegig.csv` (UTF-8 mit BOM) mit wöchentlichen und 14-tägigen Zeilen. Verifikation: alle neun Story-Tests der Anforderung „14-tägige Serien importieren“ laufen ohne `pending`; `TZ=UTC .claude/skills/verify/scripts/verify.sh --unit` besteht; die Story-Tests „Laufende Serien importieren“ (`csv-import`) bleiben grün.

## 2. Meilenstein

- [x] 2.1 Deploy auf Hive durch den Orchestrator und URL melden. Verifikation: Matthias importiert auf der gemeldeten URL einen Einsatzplan mit 14-tägigen Zeilen, und die Serien stehen nur in ihren Wochen im Dienstplan. Bewiesen durch `TestJourneySerienimport14Taegig` (`apps/api/internal/e2etest/journey_serienimport_14_taegig_test.go`): Import von `einsatzplan-14-taegig.csv` über Vorschau und Lauf, danach `GET /schedule` für die Startwoche und die Woche danach.
