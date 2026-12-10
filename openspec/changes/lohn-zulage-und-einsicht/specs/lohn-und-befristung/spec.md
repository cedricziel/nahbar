## MODIFIED Requirements

### Requirement: Lohn mit Gültigkeit

Je Mitarbeiter:in SHALL Nahbar Lohneinträge führen, jeweils mit einem Datum „gültig ab“ und einem Stundenlohn, einem Monatsgehalt oder beidem, in Euro mit Cent. Ein Eintrag MUST mindestens einen Betrag größer null haben, und je Person und Datum MUST es höchstens einen Eintrag geben. Gültig ist an einem Tag der Eintrag mit dem spätesten „gültig ab“, das nicht nach diesem Tag liegt. Die Mitarbeiterseite MUST den heute gültigen Lohn und die Historie zeigen, nur für Zugänge nach „Wer Löhne sieht“. Jede Änderung SHALL im Änderungsverlauf stehen.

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

- **WHEN** Petra als Betreuungskraft ihre eigenen Mitarbeiterdaten und ihre Lohnhistorie abruft
- **THEN** enthalten die Mitarbeiterdaten keine Lohnangaben, und die Lohnhistorie antwortet mit 403

### Requirement: Lohn und Befristung importieren

Der Mitarbeiterimport SHALL die Felder „Befristet bis“ (Aliasse „Befristung“, „Befristet“, „Vertragsende“), „Stundenlohn“, „Monatsgehalt“ (Aliasse „Monatslohn“, „Gehalt“, „Monatsbrutto“) und „Lohn gültig ab“ (Alias „Lohn ab“) anbieten und Spalten mit diesen Namen von selbst zuordnen. Rechnerische Spalten MUST NOT von selbst zugeordnet werden. Beträge MUST im deutschen Format mit Komma, optionalem Tausenderpunkt und „€“ gelesen werden. Ein Lohn ohne „Lohn gültig ab“ MUST ab dem Eintritt gelten, ohne Eintritt ab dem Importtag. Ein unlesbarer Wert MUST ein Fehler der Zeile sein, und der Import MUST dann nichts anlegen. Lohnspalten MUST nur mit `verguetung.bearbeiten` importiert werden.

#### Scenario: Matthias' Mitarbeiterliste mit Lohn und Befristung

- **WHEN** Matthias seine Arbeitsmappe mit den Mitarbeiterinnen importiert
- **THEN** ordnet die Vorschau „Befristet bis“, „Grundlohn €/Std.“ und „Zulage §45b €/Std.“ von selbst zu, nicht aber „Gesamtlohn €/Std.“ und „Rechnerischer Monatsbruttolohn €“, und nach dem Import ist Sandra Hoffmeister befristet bis 31.01.2027 mit 14,50 € + 0,50 € Zulage § 45b = 15,00 €/Std. seit 01.02.2025

#### Scenario: Lohn gültig ab im Import

- **WHEN** Matthias eine Mitarbeiterliste importiert, in der Petra „Stundenlohn 15,60“ und „Lohn gültig ab 01.04.2027“ trägt und Claudia einen Stundenlohn ohne „Lohn gültig ab“ mit Eintritt 01.07.2025
- **THEN** gilt Petras Lohn ab 1. April 2027 und Claudias ab 1. Juli 2025

#### Scenario: Unlesbarer Lohn im Import

- **WHEN** Matthias eine Mitarbeiterliste hochlädt, in der Zeile 3 den Stundenlohn „fünfzehn“ trägt
- **THEN** meldet die Vorschau für Zeile 3 in der Spalte „Stundenlohn“ einen Fehler, und der Import legt niemanden an

#### Scenario: Lohnspalten ohne Berechtigung

- **WHEN** die PDL eine Mitarbeiterliste mit der Spalte „Gesamtlohn €/Std.“ importiert und sie dem Feld „Stundenlohn“ zuordnet
- **THEN** lehnt Nahbar den Import mit dem Hinweis ab, dass sie keine Lohnangaben pflegen darf, und legt niemanden an; ohne diese Zuordnung gelingt der Import

## ADDED Requirements

### Requirement: Zulage § 45b

Ein Lohneintrag SHALL neben dem Stundenlohn als Grundlohn optional eine Zulage § 45b je Stunde in Euro mit Cent führen. Eine Zulage MUST nur zusammen mit einem Grundlohn je Stunde gespeichert werden. Der Gesamtstundenlohn MUST die Summe aus Grundlohn und Zulage sein und MUST NOT gespeichert werden. Ein Stundenlohn von vor dieser Änderung MUST als Grundlohn ohne Zulage gelten.

#### Scenario: Grundlohn mit Zulage § 45b

- **WHEN** Matthias für Sandra einen Grundlohn von 14,50 € und eine Zulage § 45b von 0,50 € je Stunde gültig ab 1. Februar 2025 speichert
- **THEN** zeigt Sandras Mitarbeiterseite „14,50 € + 0,50 € Zulage § 45b = 15,00 €/Std. seit 01.02.2025“, und die API liefert Grundlohn, Zulage und Gesamtstundenlohn 15,00 € getrennt

#### Scenario: Kraft ohne Zulage

- **WHEN** Matthias für Melanie einen Grundlohn von 14,50 € ohne Zulage speichert
- **THEN** zeigt Melanies Mitarbeiterseite „14,50 €/Std.“, und ihr Gesamtstundenlohn ist 14,50 €

#### Scenario: Zulage nur mit Stundenlohn

- **WHEN** Matthias für Andrea ein Monatsgehalt von 556,00 € mit einer Zulage § 45b von 0,50 € und ohne Grundlohn je Stunde speichern will
- **THEN** lehnt Nahbar mit dem Hinweis „Die Zulage § 45b gilt nur zusammen mit einem Stundenlohn“ ab und legt nichts an

#### Scenario: Bisheriger Stundenlohn bleibt der Gesamtlohn

- **WHEN** Sandra vor der Änderung 15,00 €/Std. hatte und die Änderung eingespielt wird
- **THEN** zeigt ihre Mitarbeiterseite weiter „15,00 €/Std.“ als Grundlohn ohne Zulage, bis Matthias einen aufgeteilten Eintrag speichert

### Requirement: Grundlohn und Zulage importieren

Der Mitarbeiterimport SHALL „Grundlohn €/Std.“, „Grundlohn“, „Lohn €/Std.“ und „Stundenlohn €“ von selbst dem Stundenlohn zuordnen und ein Feld „Zulage § 45b“ mit den Aliassen „Zulage §45b €/Std.“, „Zulage § 45b €/Std.“, „Zulage §45b“ und „Zulage 45b“ anbieten. „Gesamtlohn €/Std.“ MUST nur dann von selbst dem Stundenlohn zugeordnet werden, wenn die Datei keine Grundlohn-Spalte hat. Eine Zulage ohne Grundlohn in derselben Zeile MUST ein Fehler der Zeile sein.

#### Scenario: Nur Gesamtlohn in der Liste

- **WHEN** Matthias eine Mitarbeiterliste ohne Grundlohn-Spalte importiert, in der Petra „Gesamtlohn €/Std. 15,00“ trägt
- **THEN** ordnet die Vorschau „Gesamtlohn €/Std.“ dem Grundlohn zu, und Petra hat danach 15,00 €/Std. ohne Zulage

#### Scenario: Zulage ohne Grundlohn im Import

- **WHEN** Matthias eine Mitarbeiterliste hochlädt, in der Zeile 4 eine Zulage § 45b von 0,50 €, aber keinen Grundlohn trägt
- **THEN** meldet die Vorschau für Zeile 4 einen Fehler an der Zulage, und der Import legt niemanden an

### Requirement: Wer Löhne sieht

Lohnangaben MUST nur Zugänge mit `verguetung.lesen` sehen, mit der Reichweite „Alle“ für alle Kräfte oder „Eigene Teams“ nur für die Kräfte im Team des Zugangs. Für jede andere Kraft MUST die Mitarbeiterantwort ohne Lohnangaben kommen und die Lohnhistorie mit 403 antworten; das gilt auch für Änderungsverlauf und Datenauskunft. Pflegen MUST nur, wer `verguetung.bearbeiten` hat.

#### Scenario: PDL sieht alle Löhne

- **WHEN** die PDL Petras Mitarbeiterseite öffnet und danach einen Lohneintrag für Petra speichern will
- **THEN** sieht sie Petras Lohn und die Historie, und das Speichern antwortet mit 403

#### Scenario: Teamleitung sieht die Löhne ihres Teams

- **WHEN** Nicole als Teamleitung von Team A die Mitarbeiterseite von Petra aus Team A und die einer Kraft aus Team B öffnet
- **THEN** sieht sie Petras Lohn mit Historie, bei der Kraft aus Team B keine Lohnangaben, und deren Lohnhistorie antwortet mit 403

### Requirement: Lohnrechte in den Rollenvorlagen

Die Vorlagen Büro, Geschäftsführung und Verwaltung MUST `verguetung.lesen` mit „Alle“ und `verguetung.bearbeiten` haben, die Vorlage PDL nur `verguetung.lesen` mit „Alle“, die Vorlage Teamleitung nur `verguetung.lesen` mit „Eigene Teams“, alle übrigen Vorlagen keines. Eine eigene Rolle mit `verguetung.lesen` MUST beim Einspielen dieser Änderung die Reichweite „Alle“ bekommen.

#### Scenario: Eigene Rolle behält die Einsicht

- **WHEN** ein Mandant vor der Änderung eine eigene Rolle „Buchhaltung“ mit `verguetung.lesen` hatte und die Änderung eingespielt wird
- **THEN** hat die Rolle `verguetung.lesen` mit „Alle“, und ihre Zugänge sehen weiter alle Löhne
