# lohn-und-befristung Specification

## Purpose

Lohn mit Gültigkeitsdatum und Befristung als Stammdaten der Mitarbeitenden, gepflegt von Hand oder per Import.

## Requirements

### Requirement: Lohn mit Gültigkeit

Je Mitarbeiter:in SHALL Nahbar Lohneinträge führen, jeweils mit einem Datum „gültig ab“ und einem Stundenlohn, einem Monatsgehalt oder beidem, in Euro mit Cent. Ein Eintrag MUST mindestens einen Betrag größer null haben, und je Person und Datum MUST es höchstens einen Eintrag geben. Gültig ist an einem Tag der Eintrag mit dem spätesten „gültig ab“, das nicht nach diesem Tag liegt. Die Mitarbeiterseite MUST den heute gültigen Lohn und die Historie zeigen. Lohneinträge MUST nur Zugänge mit der Berechtigung `verguetung.lesen` sehen und nur mit `verguetung.bearbeiten` anlegen, ändern oder löschen; alle anderen erhalten die Mitarbeitenden ohne Lohnangaben. Jede Änderung SHALL im Änderungsverlauf stehen.

#### Scenario: Stundenlohn erfassen

- **WHEN** Matthias für Petra einen Stundenlohn von 15,00 € gültig ab 1. Januar 2027 speichert
- **THEN** zeigt Petras Mitarbeiterseite ab dem 1. Januar 2027 „15,00 €/Std. seit 01.01.2027“, und der Änderungsverlauf nennt Matthias und den Betrag

#### Scenario: Lohnerhöhung ab einem Datum

- **WHEN** Petra 15,00 €/Std. ab 1. Januar 2027 hat und Matthias 15,60 €/Std. ab 1. April 2027 einträgt
- **THEN** gilt am 31. März 2027 der Betrag 15,00 € und am 1. April 2027 der Betrag 15,60 €, und die Historie zeigt beide Einträge, den neueren oben

#### Scenario: Monatsgehalt statt Stundenlohn

- **WHEN** Matthias für Andrea ein Monatsgehalt von 556,00 € ohne Stundenlohn gültig ab 1. Januar 2027 speichert
- **THEN** zeigt Andreas Mitarbeiterseite „556,00 €/Monat seit 01.01.2027“

#### Scenario: Lohn ohne Betrag

- **WHEN** Matthias einen Lohneintrag ohne Stundenlohn und ohne Monatsgehalt oder mit einem Betrag von 0,00 € speichern will
- **THEN** lehnt Nahbar den Eintrag mit dem Hinweis „Bitte einen Stundenlohn oder ein Monatsgehalt angeben“ ab

#### Scenario: Lohn nur für Berechtigte

- **WHEN** Nicole als Teamleitung und Petra als Betreuungskraft Petras Mitarbeiterdaten und die Lohnhistorie abrufen
- **THEN** enthalten die Mitarbeiterdaten keine Lohnangaben, und die Lohnhistorie antwortet mit 403

### Requirement: Befristung

Je Mitarbeiter:in SHALL Nahbar ein optionales Vertragsende „befristet bis“ führen, das nicht vor dem Eintrittsdatum liegen MUST. Die Mitarbeiterseite MUST die Befristung zeigen. Die Mitarbeiterliste MUST Mitarbeitende markieren, deren Befristung in den nächsten 30 Tagen endet. Eine Serie oder ein Einsatz nach dem Ende der Befristung MUST beim Speichern eine weiche Warnung erzeugen, aber gespeichert werden. Die Befristung MUST NOT wie das Austrittsdatum Planung beenden oder sperren.

#### Scenario: Befristung erfassen

- **WHEN** Matthias für Sandra „befristet bis 31.01.2027“ speichert
- **THEN** zeigt Sandras Mitarbeiterseite „befristet bis 31.01.2027“, und ihr Austrittsdatum bleibt leer

#### Scenario: Befristung endet bald

- **WHEN** Matthias am 5. Januar 2027 die Mitarbeiterliste öffnet und Sandras Befristung am 31. Januar 2027 endet, Melanies am 31. März 2027
- **THEN** trägt Sandra die Markierung „Befristung endet 31.01.2027“, Melanie nicht

#### Scenario: Serie über die Befristung hinaus

- **WHEN** Nicole für Sandra, befristet bis 31.01.2027, eine wöchentliche Serie ab 4. Januar 2027 ohne Ende anlegt
- **THEN** speichert Nahbar die Serie mit der Warnung „Die Befristung von Sandra endet am 31.01.2027“, und die Einsätze im Februar entstehen wie geplant

#### Scenario: Befristung vor dem Eintritt

- **WHEN** Matthias für Sandra mit Eintritt 01.02.2025 eine Befristung bis 31.12.2024 speichern will
- **THEN** lehnt Nahbar das mit dem Hinweis „Die Befristung darf nicht vor dem Eintritt enden“ ab

### Requirement: Lohn und Befristung importieren

Der Mitarbeiterimport SHALL die Felder „Befristet bis“ (Aliasse „Befristung“, „Befristet“, „Vertragsende“), „Stundenlohn“ (Aliasse „Gesamtlohn €/Std.“, „Lohn €/Std.“, „Stundenlohn €“), „Monatsgehalt“ (Aliasse „Monatslohn“, „Gehalt“, „Monatsbrutto“) und „Lohn gültig ab“ (Alias „Lohn ab“) anbieten und Spalten mit diesen Namen von selbst zuordnen. Spalten mit einem rechnerischen Wert wie „Rechnerischer Monatsbruttolohn €“ MUST NOT von selbst als Monatsgehalt zugeordnet werden. Beträge MUST im deutschen Format mit Komma und optionalem Tausenderpunkt und „€“ gelesen werden. Ein Lohn ohne „Lohn gültig ab“ MUST ab dem Eintrittsdatum gelten, ohne Eintrittsdatum ab dem Tag des Imports. Ein unlesbarer Betrag oder ein unlesbares Datum MUST ein Fehler der Zeile sein, und der Import MUST dann nichts anlegen. Lohnspalten MUST nur importieren dürfen, wer `verguetung.bearbeiten` hat.

#### Scenario: Matthias' Mitarbeiterliste mit Lohn und Befristung

- **WHEN** Matthias seine Arbeitsmappe mit den Mitarbeiterinnen importiert
- **THEN** ordnet die Vorschau „Befristet bis“ und „Gesamtlohn €/Std.“ von selbst zu, nicht aber „Rechnerischer Monatsbruttolohn €“, und nach dem Import ist Sandra Hoffmeister befristet bis 31.01.2027 mit 15,00 €/Std. seit 01.02.2025

#### Scenario: Lohn gültig ab im Import

- **WHEN** Matthias eine Mitarbeiterliste importiert, in der Petra „Stundenlohn 15,60“ und „Lohn gültig ab 01.04.2027“ trägt und Claudia einen Stundenlohn ohne „Lohn gültig ab“ mit Eintritt 01.07.2025
- **THEN** gilt Petras Lohn ab 1. April 2027 und Claudias ab 1. Juli 2025

#### Scenario: Unlesbarer Lohn im Import

- **WHEN** Matthias eine Mitarbeiterliste hochlädt, in der Zeile 3 den Stundenlohn „fünfzehn“ trägt
- **THEN** meldet die Vorschau für Zeile 3 in der Spalte „Stundenlohn“ einen Fehler, und der Import legt niemanden an

#### Scenario: Lohnspalten ohne Berechtigung

- **WHEN** die PDL eine Mitarbeiterliste mit der Spalte „Gesamtlohn €/Std.“ importiert und sie dem Feld „Stundenlohn“ zuordnet
- **THEN** lehnt Nahbar den Import mit dem Hinweis ab, dass sie keine Lohnangaben pflegen darf, und legt niemanden an; ohne diese Zuordnung gelingt der Import
