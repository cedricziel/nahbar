# Spec Delta

## Purpose

Mitarbeiterstammdaten als Grundlage für Einsatzplanung, Auslastung, Urlaub und Fahrtkosten – inklusive Beschäftigungsart, Qualifikationen und vertraglichem Stundenrahmen.

## ADDED Requirements

### Requirement: Mitarbeiterstammdaten

Das System SHALL Mitarbeiter mit Vor- und Nachname, Kontaktdaten, Eintrittsdatum, Team, Standort und Aktivstatus verwalten. Mitarbeiter MUST deaktiviert statt gelöscht werden, sobald Einsätze oder Abrechnungen existieren.

#### Scenario: Mitarbeiter deaktivieren

- **WHEN** ein Mitarbeiter mit abgeschlossenen Einsätzen deaktiviert wird
- **THEN** bleibt er in historischen Plänen und Abrechnungen sichtbar, erscheint aber nicht mehr in der Besetzungsauswahl

### Requirement: Beschäftigungsart und Wochenstunden

Das System SHALL die Beschäftigungsarten `full_time`, `part_time`, `minijob` und `honorary` unterstützen und je Mitarbeiter die vertraglichen Wochenstunden erfassen. Aus den Wochenstunden MUST ein Monats-Sollwert abgeleitet werden.

#### Scenario: Monats-Sollwert berechnen

- **WHEN** ein Mitarbeiter 20 Wochenstunden hat
- **THEN** zeigt das System einen Monats-Sollwert von 86,6 Stunden (20 × 4,33)

#### Scenario: Ehrenamt ohne feste Stunden

- **WHEN** ein Mitarbeiter die Beschäftigungsart `honorary` hat
- **THEN** ist der Monats-Sollwert 0 und die Auslastung wird informativ statt als Pflichtkennzahl angezeigt

### Requirement: Qualifikationen

Das System SHALL Qualifikationen wie Basisqualifikation nach § 45a SGB XI, Betreuungskraft nach § 53c SGB XI, Fachkraft und Erste Hilfe mit Ausstellungs- und Ablaufdatum erfassen. Ablaufende Qualifikationen MUST 60 Tage vor Ablauf markiert werden.

#### Scenario: Ablaufende Qualifikation

- **WHEN** eine Qualifikation in 45 Tagen abläuft
- **THEN** erscheint der Mitarbeiter mit Warnhinweis in der Qualifikationsübersicht

#### Scenario: Einsatz ohne Pflichtqualifikation

- **WHEN** ein Mitarbeiter ohne gültige Basisqualifikation für einen Betreuungseinsatz eingeplant wird
- **THEN** blockiert die Dienstplanung den Einsatz mit einem Qualifikationskonflikt

### Requirement: Urlaubsanspruch

Das System SHALL je Mitarbeiter den jährlichen Urlaubsanspruch in Tagen, den Übertrag aus dem Vorjahr und den bereits genehmigten Verbrauch verwalten. Der Restanspruch MUST als Anspruch plus Übertrag minus genehmigte Urlaubstage berechnet werden.

#### Scenario: Resturlaub anzeigen

- **WHEN** ein Mitarbeiter 30 Tage Anspruch, 2 Tage Übertrag und 12 genehmigte Urlaubstage hat
- **THEN** zeigt das System 20 verbleibende Urlaubstage

#### Scenario: Unterjähriger Eintritt

- **WHEN** ein Mitarbeiter am 1. Juli eintritt
- **THEN** wird der Jahresanspruch anteilig für die verbleibenden Monate berechnet

### Requirement: Benutzerkonto und Rolle

Das System SHALL optional ein Benutzerkonto mit dem Mitarbeiter verknüpfen und die Rolle `field`, `teamlead`, `pdl` oder `office` zuweisen. Ein Mitarbeiter MUST höchstens ein aktives Benutzerkonto je Mandant besitzen.

#### Scenario: Feldkraft mit Konto

- **WHEN** ein Mitarbeiter als Feldkraft angelegt und mit einem Konto verknüpft wird
- **THEN** sieht er in der Feld-App ausschließlich seine eigenen Einsätze

### Requirement: Teams und Standorte

Das System SHALL Mitarbeiter Teams und Standorten zuordnen. Teamleitungen MUST nur die Mitarbeiter und Einsätze ihrer zugeordneten Teams sehen und freigeben können.

#### Scenario: Teamleitung sieht fremdes Team

- **WHEN** eine Teamleitung einen Mitarbeiter eines anderen Teams öffnet
- **THEN** verweigert das System den Zugriff
