# urlaub-jahresplaner Specification

## Purpose

Matthias und Nicole sehen die Abwesenheiten aller Mitarbeitenden eines Jahres in einer Übersicht: eine Zeile je Person, eine Spalte je Tag.

## Requirements

### Requirement: Ansicht Jahr auf der Urlaubsseite

Die Seite „Urlaub“ SHALL zwischen „Monat“ (bisheriger Kalender, Vorgabe) und „Jahr“ umschalten lassen. Ansicht und Jahr MUST im Pfad stehen (`/vacation?view=jahr&year=2027`); ohne Jahr MUST das aktuelle Jahr gelten. Der Jahresplaner MUST das Jahr vor- und zurückblättern lassen und „Dieses Jahr“ anbieten.

#### Scenario: Jahresplaner öffnen

- **WHEN** Matthias auf der Seite „Urlaub“ „Jahr“ wählt, während das aktuelle Jahr 2026 ist
- **THEN** steht `/vacation?view=jahr&year=2026` im Pfad und der Planer zeigt das Jahr 2026

#### Scenario: Jahr wechseln

- **WHEN** Matthias im Jahresplaner 2026 „Nächstes Jahr“ wählt und danach „Dieses Jahr“
- **THEN** zeigt der Planer zuerst 2027 mit dessen Abwesenheiten und Feiertagen und danach wieder 2026

### Requirement: Zeilen, Spalten und Markierungen

Der Jahresplaner MUST je aktiver Mitarbeiterin und aktivem Mitarbeiter im Umfang der angemeldeten Person eine Zeile zeigen, auch ohne Abwesenheit, sortiert nach Nachname. Er MUST je Tag des Jahres eine Spalte mit der Tageszahl zeigen, unter Überschriften für die zwölf Monate. Samstage, Sonntage und die Feiertage in NRW aus der Feiertags-API MUST schattiert sein; ein Feiertag MUST seinen Namen als Tooltip tragen. Jeder Tag einer Abwesenheit MUST in der Zeile der Person markiert sein:

- genehmigter Urlaub mit „U“, Krankmeldung mit „K“, genehmigte sonstige Abwesenheit mit „S“, jeweils gefüllt in der Farbe der Art wie im Monatskalender;
- ein offener Antrag mit demselben Buchstaben, aber nur umrandet und mit dem Tooltip „Beantragt“;
- abgelehnte und stornierte Abwesenheiten MUST nicht erscheinen.

Eine Abwesenheit über den Jahreswechsel MUST in beiden Jahren mit den Tagen des jeweiligen Jahres erscheinen. Der heutige Tag MUST hervorgehoben sein. Eine Legende MUST die Markierungen und die Schattierung erklären.

#### Scenario: Genehmigter und beantragter Urlaub

- **GIVEN** Petra hat genehmigten Urlaub vom 2. bis 13. August 2027 und Sandra einen offenen Antrag vom 9. bis 20. August 2027
- **WHEN** Matthias den Jahresplaner 2027 öffnet
- **THEN** sind in Petras Zeile die Tage 2. bis 13. August gefüllt mit „U“ markiert, in Sandras Zeile die Tage 9. bis 20. August nur umrandet mit „U“ und dem Tooltip „Beantragt“

#### Scenario: Feiertage und Wochenenden

- **WHEN** Matthias den Jahresplaner 2027 öffnet
- **THEN** sind Karfreitag (26. März 2027) und Ostermontag (29. März 2027) mit ihrem Namen als Tooltip sowie alle Samstage und Sonntage schattiert

#### Scenario: Abgelehnter Antrag fehlt

- **GIVEN** Nicole hat Sandras Antrag vom 9. bis 20. August 2027 abgelehnt
- **WHEN** Matthias den Jahresplaner 2027 öffnet
- **THEN** zeigt Sandras Zeile im August keine Markierung

#### Scenario: Urlaub über den Jahreswechsel

- **GIVEN** Petra hat genehmigten Urlaub vom 28. Dezember 2026 bis 8. Januar 2027
- **WHEN** Matthias erst 2026 und dann 2027 öffnet
- **THEN** sind 2026 die Tage 28. bis 31. Dezember markiert und 2027 die Tage 1. bis 8. Januar

#### Scenario: Mitarbeiterin ohne Abwesenheit

- **WHEN** Matthias den Jahresplaner öffnet und Sandra im Jahr keine Abwesenheit hat
- **THEN** hat Sandra trotzdem eine Zeile, ohne Markierung

### Requirement: Filter und Umfang

Der Jahresplaner MUST denselben Teamfilter wie der Monatskalender haben; für eine Teamleitung MUST er auf ihrem Team stehen. Der Umfang MUST dem Monatskalender entsprechen: Büro sieht alle, die Teamleitung ihr Team und auf Wahl andere Teams, soweit ihr Recht reicht, eine Betreuungskraft nur ihre eigene Zeile. Der Planer MUST zu einer Krankmeldung weder Grund noch Notiz zeigen.

#### Scenario: Teamleitung öffnet den Jahresplaner

- **WHEN** Nicole als Teamleitung den Jahresplaner öffnet
- **THEN** steht der Teamfilter auf ihrem Team und der Planer zeigt nur dessen Mitarbeitende, und nach „Alle Teams“ zeigt er alle, die der Monatskalender ihr bei „Alle Teams“ zeigt

#### Scenario: Betreuungskraft sieht nur sich

- **WHEN** Petra als Betreuungskraft den Jahresplaner öffnet
- **THEN** zeigt er nur Petras Zeile

### Requirement: Abwesenheit aus dem Planer öffnen

Ein Tipp auf eine Markierung MUST die Abwesenheit mit Person, Art, Zeitraum, Tagen und Status öffnen und die Aktionen anbieten, die die Seite „Urlaub“ für diese Abwesenheit und diese Person schon anbietet: „Genehmigen“ und „Ablehnen“ für offene Anträge mit dem Recht zur Freigabe, „Stornieren“ nach den Regeln aus `urlaubsplanung`. Nach einer Aktion MUST der Planer den neuen Stand zeigen.

#### Scenario: Antrag aus dem Planer genehmigen

- **GIVEN** Sandra hat einen offenen Antrag vom 9. bis 20. August 2027
- **WHEN** Nicole im Jahresplaner auf eine der umrandeten Markierungen tippt und „Genehmigen“ wählt
- **THEN** ist der Antrag genehmigt, und Sandras Tage 9. bis 20. August sind gefüllt mit „U“ markiert

#### Scenario: Keine Freigabe ohne Recht

- **WHEN** Petra im Jahresplaner auf ihren eigenen offenen Antrag tippt
- **THEN** zeigt die Abwesenheit keine Aktionen „Genehmigen“ oder „Ablehnen“

### Requirement: Jahresplaner auf schmalen Bildschirmen

Der Jahresplaner MUST bei 320 px Breite ohne waagrechtes Scrollen der Seite bedienbar sein: Die Namensspalte MUST stehen bleiben und die Tage MUST innerhalb des Planers waagrecht scrollen. Beim Öffnen MUST der Planer zum aktuellen Monat scrollen, wenn das gezeigte Jahr das aktuelle ist, sonst zum Januar.

#### Scenario: Jahresplaner auf dem Handy

- **WHEN** Nicole den Jahresplaner des aktuellen Jahres bei 320 px Breite öffnet
- **THEN** scrollt die Seite nicht waagrecht, die Namen bleiben links stehen, und der aktuelle Monat ist sichtbar
