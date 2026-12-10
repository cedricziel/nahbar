# Tasks

Jeder Test wird zuerst auf das neue Verhalten umgestellt und ist dann rot.

## 0. Freigabe

- [x] 0.1 Bestätigung, dass Matthias' Antwort zu R1 die Board-Story S12 AK2 („Ausfall mit 1 Stunde“) ablöst, und Katalogtext in `docs/stories/katalog.md` angepasst; Verifikation: Kommentar im PR und geänderte Zeile S12 AK2

## 1. Backend

- [x] 1.1 `billedMinutes` rechnet einen Ausfall mit der geplanten Dauer auf angefangene Viertelstunden; `outageMinutes` entfällt; Verifikation: diese Tests prüfen heute 60 Minuten und werden umgestellt:
  - `apps/api/internal/e2etest/story_einsatzkorrekturen_test.go` „Kundin sagt am Einsatztag ab“ und „Ausfall zählt eine Stunde auch bei kürzerem Einsatz“ (`wantBilled(…, 60)`);
  - `apps/api/internal/e2etest/story_einsatzkorrekturen_test.go` „Ausfall steht in der Rechnung“;
  - `apps/api/internal/api/outage_billing_integration_test.go:53` (`… (1 Stunde)/60`)
- [x] 1.2 Position „Ausfall am TT.MM.JJJJ (90 Minuten)“ und Leistungsnachweis „Ausfall (90 Minuten)“; Verifikation: `apps/api/internal/api/visit_corrections_stories_test.go:93` und `apps/api/internal/pdf/proof_test.go:122` prüfen die neue Bezeichnung

## 2. Verifikation und Auslieferung

- [x] 2.1 Journey-Test `TestJourneyAusfallVolleBerechnung` in `apps/api/internal/e2etest/journey_ausfall_volle_berechnung_test.go`; Verifikation: grün im `verify`-Skill
- [ ] 2.2 `verify`-Skill, `openspec validate --all` und `make score-ratchet` bestehen; Verifikation: Ausgaben im PR
- [ ] 2.3 Archivreihenfolge: `einsatzkorrekturen` wird vor diesem Change archiviert, weil der Delta-Spec deren Requirement ändert; Verifikation: `openspec archive ausfall-volle-berechnung` meldet keinen fehlenden Ziel-Spec
- [ ] 2.4 Deploy nach Hive (Orchestrator) und URL melden; Verifikation: `GET /readyz` auf https://nahbar.58lab.org antwortet `200`, und die Abrechnungsvorschau eines Ausfalls von 90 Minuten zeigt 90 Minuten
