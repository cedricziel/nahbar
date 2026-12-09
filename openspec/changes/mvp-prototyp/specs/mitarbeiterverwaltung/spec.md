# Spec Delta

## Purpose

Mitarbeiterstammdaten als Grundlage für Einsatzplanung, Auslastung, Urlaub und Fahrtkosten – inklusive Beschäftigungsart, Qualifikationen und vertraglichem Stundenrahmen.

## ADDED Requirements

### Requirement: Mitarbeiterstammdaten

Das System SHALL Mitarbeiter mit Vor- und Nachname, Kontaktdaten, Eintrittsdatum, optionalem Austrittsdatum, Team, Standort und Aktivstatus verwalten. Das Austrittsdatum ist der letzte Arbeitstag und MUST auf oder nach dem Eintrittsdatum liegen. Mitarbeiter MUST deaktiviert statt gelöscht werden, sobald Einsätze oder Abrechnungen existieren.

#### Scenario: Mitarbeiter deaktivieren

- **WHEN** ein Mitarbeiter mit abgeschlossenen Einsätzen deaktiviert wird
- **THEN** bleibt er in historischen Plänen und Abrechnungen sichtbar, erscheint aber nicht mehr in der Besetzungsauswahl

#### Scenario: Austrittsdatum erfassen

- **WHEN** das Büro im Stammdatendialog eines Mitarbeiters mit Eintritt am 1. Januar 2026 das Austrittsdatum 31. Dezember 2026 einträgt
- **THEN** speichert das System das Datum, und ein Leeren des Feldes entfernt es wieder

#### Scenario: Austritt vor Eintritt

- **WHEN** ein Austrittsdatum vor dem Eintrittsdatum gespeichert werden soll
- **THEN** lehnt das System die Änderung mit einem Feldfehler am Austrittsdatum ab

#### Scenario: Besetzungsauswahl nach dem Austritt

- **Story:** S17 AK3
- **WHEN** ein Mitarbeiter am 14. Dezember 2026 ausscheidet und die Dienstplanung die Woche ab dem 21. Dezember 2026 zeigt
- **THEN** erscheint er in dieser Woche weder in der Wochenansicht noch in der Besetzungsauswahl; in der Woche seines Austritts erscheint er noch

#### Scenario: Austrittsdatum beendet bestehende Planung

- **WHEN** das Büro für einen Mitarbeiter das Austrittsdatum 14. Dezember 2026 speichert oder auf diesen Tag vorzieht und er offene oder später endende Serien sowie geplante, weder begonnene noch abgerechnete Einsätze nach diesem Tag hat
- **THEN** enden diese Serien in derselben Speicherung am 14. Dezember 2026, die Einsätze danach bleiben geplant und werden in der Wochenansicht als „Vertretung nötig" markiert, und der Stammdatendialog meldet nach dem Speichern die Zahl der beendeten Serien und der Einsätze, die eine Vertretung brauchen, etwa „3 Einsätze nach dem Austritt brauchen eine Vertretung"; Serien, die spätestens am Austrittstag enden, sowie begonnene und abgerechnete Einsätze bleiben unverändert

#### Scenario: Austrittsdatum später verschieben

- **WHEN** das Büro ein gespeichertes Austrittsdatum auf einen späteren Tag verschiebt oder entfernt
- **THEN** bleiben bereits am alten Austrittstag beendete Serien beendet, und Einsätze bis zum neuen Austrittstag brauchen keine Vertretung mehr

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

- **WHEN** einem Einsatz eine Vertretung zugewiesen wird, der eine am Einsatztag gültige Qualifikation des ursprünglichen Mitarbeiters fehlt
- **THEN** weist das System den Einsatz zu und gibt eine Warnung mit der fehlenden Qualifikation zurück, ohne den Einsatz zu blockieren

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

Das System SHALL Mitarbeiter Teams und Standorten zuordnen. Teamleitungen MUST die Mitarbeiter und Einsätze aller Teams sehen, aber nur die ihrer zugeordneten Teams freigeben können.

#### Scenario: Teamleitung sieht fremdes Team

- **WHEN** eine Teamleitung einen Mitarbeiter eines anderen Teams öffnet und dessen Urlaubsantrag oder Abrechnung freigeben will
- **THEN** zeigt das System den Mitarbeiter und verweigert die Freigabe
