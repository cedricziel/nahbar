# Proposal

## Why

Matthias hat die Rückfragen A21 und A22 aus dem Antwortbogen beantwortet (`docs/feedback/2026-12-09-matthias-video.md`):

> **A21** Nahbar speichert einen Gesamtstundenlohn. Brauchen Sie die „Zulage § 45b“ getrennt vom Grundlohn?
> Antwort: „Ja, getrennt, weil nicht alle die Zulage automatisch bekommen.“

> **A22** Löhne sehen Büro, Geschäftsführung und Verwaltung, nicht aber PDL, Teamleitung und die Kraft selbst. Passt das?
> Antwort: „Nein: PDL und Teamleitung dürfen Löhne auch sehen, gerade für die wirtschaftliche Auslastung.“

Abgleich mit dem Code:

- Ein Lohneintrag kennt nur `hourly_cents` und `monthly_cents` (`apps/api/internal/db/migrations/064_wages_contract_end_relief.sql:10`). Der Import ordnet „Gesamtlohn €/Std.“ dem Stundenlohn zu und lässt „Grundlohn €/Std.“ und „Zulage §45b €/Std.“ ausdrücklich liegen (`apps/api/internal/api/import_fields.go:72`, Test `apps/api/internal/e2etest/story_import_lohn_45b_befristung_test.go:156`).
- `verguetung.lesen` ist eine Berechtigung ohne Reichweite (`apps/api/internal/api/permissions.go:83`). Die Vorlagen PDL und Teamleitung haben sie nicht (`permissions.go:170` und `:190`).

## What Changes

- **Zulage § 45b getrennt:** Ein Lohneintrag führt den Grundlohn je Stunde und optional eine Zulage § 45b je Stunde. Nahbar zeigt den Gesamtstundenlohn als Summe. Weil die Zulage im Eintrag mit „gültig ab“ steht, hat sie dieselbe Historie wie der Grundlohn.
- **Bestehende Einträge:** Ihr Stundenlohn war der Gesamtlohn. Er bleibt als Grundlohn ohne Zulage stehen, der Gesamtstundenlohn ändert sich also nicht. Das Büro teilt ihn bei Bedarf von Hand auf.
- **Import:** „Grundlohn €/Std.“ wird von selbst dem Grundlohn zugeordnet, „Zulage §45b €/Std.“ der Zulage. „Gesamtlohn €/Std.“ wird nur zugeordnet, wenn die Datei keine Grundlohn-Spalte hat.
- **Wer Löhne sieht:** `verguetung.lesen` bekommt die Reichweiten „Alle“ und „Eigene Teams“. Die PDL sieht alle Löhne, die Teamleitung nur die Löhne der Kräfte ihres Teams. Beide dürfen Löhne nicht pflegen. Die Kraft selbst sieht ihren Lohn weiterhin nicht.

**Entscheidung zur Teamleitung:** Sie sieht nur die Löhne ihres eigenen Teams, obwohl sie Mitarbeitende, Dienstplan und Auslastung aller Teams sehen darf (`teamuebergreifende-einsicht`). Matthias begründet die Einsicht mit der wirtschaftlichen Auslastung; dafür braucht die Teamleitung die Löhne der Kräfte, die sie selbst einplant. Löhne anderer Teams sind Personaldaten ohne diesen Zweck (Datenminimierung). Braucht Matthias mehr, kann er einer eigenen Rolle `verguetung.lesen` mit „Alle“ geben.

## Nicht-Ziele

- Eine Ansicht der wirtschaftlichen Auslastung (Lohnkosten gegen Erlöse je Kraft oder Team). Diese Änderung schafft nur die Einsicht; die Ansicht braucht eine eigene Klärung mit Matthias.
- Weitere Zulagen (Nacht, Feiertag, Fahrzeit) und Lohnabrechnung.
- Die Kraft sieht ihren eigenen Lohn in der Feld-App.
- Die Zulage im Monatsgehalt: Matthias' Liste führt sie nur je Stunde.
- Bestehende Stundenlöhne automatisch aufteilen: Nahbar weiß nicht, wer die Zulage bekommt.

## Capabilities

### New Capabilities

Keine.

### Modified Capabilities

- `lohn-und-befristung`: Zulage § 45b im Lohneintrag, Import von Grundlohn und Zulage, Einsicht für PDL und Teamleitung.

## Impact

- **Backend:** Migration 081 (`allowance_45b_cents`, Grants eigener Rollen), Lohnrouten, Mitarbeiterantwort, Änderungsverlauf und Datenauskunft mit Reichweite, Importfelder, Rollenvorlagen.
- **Frontend:** Lohndialog und Lohnhistorie mit Grundlohn, Zulage und Summe; Reichweite im Rolleneditor.
- **Deployment:** nur die Migration; Hive-Compose-Stack unverändert.
