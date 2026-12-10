# Proposal

## Why

Matthias hat die Rückfrage A23 aus dem Antwortbogen beantwortet (`docs/feedback/2026-12-09-matthias-video.md`):

> **A23** Eine Serie über das Vertragsende einer Befristung hinaus ist nur eine Warnung, das Austrittsdatum ist die harte Grenze. Passt das?
> Antwort: „Vier Monate vor dem Vertragsende soll Nahbar die Entscheidungsfrage stellen, ob die Kraft übernommen wird.“

Abgleich mit dem Code: Nahbar führt das Vertragsende (`employees.contract_end`) und markiert in der Mitarbeiterliste Befristungen, die in den nächsten 30 Tagen enden. Eine Serie über das Vertragsende hinaus erzeugt eine weiche Warnung (Spec `lohn-und-befristung`, Anforderung „Befristung“). Eine Frage vier Monate vorher und eine festgehaltene Entscheidung gibt es nicht.

## What Changes

- **Entscheidungsfrage:** Ab vier Monaten vor dem Ende einer Befristung fragt Nahbar alle Zugänge, die Mitarbeitende bearbeiten dürfen: „übernehmen, verlängern oder auslaufen lassen?“. Die Frage steht als Liste „Befristungen entscheiden“ in der Übersicht und kommt einmal je Zugang als Hinweis an die Glocke.
- **Entscheidung festhalten:** Wer die Frage beantwortet, wählt eine der drei Antworten:
  - „Übernehmen“ hebt die Befristung auf.
  - „Verlängern“ setzt ein späteres Vertragsende; vier Monate davor kommt die Frage wieder.
  - „Auslaufen lassen“ trägt das Vertragsende als Austrittsdatum ein, mit denselben Folgen wie ein von Hand eingetragener Austritt.
  
  Die Entscheidung steht mit Person und Zeitpunkt auf der Mitarbeiterseite und im Änderungsverlauf.
- **Bleibt:** die Markierung 30 Tage vor dem Ende und die weiche Warnung für Serien über das Vertragsende hinaus.

## Nicht-Ziele

- E-Mail oder Push-Nachricht zur Frage; die Frage erscheint nur in der App.
- Ein Vertragsdokument oder eine Verlängerungsvereinbarung erzeugen (offene Antwort A17 zu Dokumentvorlagen).
- Eine einstellbare Vorlaufzeit; vier Monate sind fest, bis Matthias etwas anderes braucht.
- Die Kraft selbst oder die Teamleitung entscheiden lassen.

## Capabilities

### New Capabilities

Keine.

### Modified Capabilities

- `lohn-und-befristung`: Entscheidungsfrage vor dem Vertragsende und festgehaltene Entscheidung (neue Anforderungen; die Anforderung „Befristung“ bleibt unverändert).

## Impact

- **Backend:** Migration 082 (`employee_contract_decisions`, Hinweisart), Routen für offene Fragen und Entscheidung, Hinweise.
- **Frontend:** Liste „Befristungen entscheiden“ in der Übersicht, Dialog „Befristung entscheiden“ auf der Mitarbeiterseite, Hinweis an der Glocke.
- **Deployment:** nur die Migration; kein neuer Job, der Hive-Compose-Stack bleibt unverändert.
