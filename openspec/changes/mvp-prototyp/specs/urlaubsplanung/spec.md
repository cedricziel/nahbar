# Spec Delta

## Purpose

Urlaub und Abwesenheiten planbar machen: Anträge, Genehmigung, Saldo, Krankmeldungen und die Auswirkung auf den Dienstplan.

## ADDED Requirements

### Requirement: Urlaubsanspruch und Saldo

Das System SHALL je Mitarbeiter den jährlichen Urlaubsanspruch, den Übertrag aus dem Vorjahr, genehmigte Urlaubstage und den Restanspruch anzeigen. Der Restanspruch MUST sich aus Anspruch plus Übertrag minus genehmigten Urlaubstagen ergeben.

#### Scenario: Saldo anzeigen

- **WHEN** ein Mitarbeiter 28 Tage Anspruch, 3 Tage Übertrag und 10 genehmigte Tage hat
- **THEN** zeigt das System 21 verbleibende Urlaubstage

#### Scenario: Übertrag verfällt

- **WHEN** der konfigurierte Übertragungszeitraum endet und Resturlaub aus dem Vorjahr nicht genommen wurde
- **THEN** markiert das System den verfallenden Übertrag und zeigt ihn getrennt an

### Requirement: Urlaubsantrag

Das System SHALL es Mitarbeitern ermöglichen, Urlaub mit Start- und Enddatum, Art und Bemerkung zu beantragen. Die Anzahl der Urlaubstage MUST aus den Arbeitstagen im Zeitraum berechnet werden; Wochenenden und Feiertage des Bundeslandes MUST nicht zählen.

#### Scenario: Urlaub über ein Wochenende

- **WHEN** ein Mitarbeiter von Freitag bis Montag Urlaub beantragt
- **THEN** berechnet das System zwei Urlaubstage

#### Scenario: Feiertag im Zeitraum

- **WHEN** in den beantragten Zeitraum ein gesetzlicher Feiertag in Nordrhein-Westfalen fällt
- **THEN** zählt der Feiertag nicht als Urlaubstag

### Requirement: Genehmigung und Ablehnung

Das System SHALL Urlaubsanträge durch `teamlead`, `pdl` oder `office` genehmigen oder mit Begründung ablehnen können. Nur genehmigte Anträge MUST den Urlaubssaldo reduzieren.

#### Scenario: Antrag genehmigen

- **WHEN** eine Teamleitung einen Antrag genehmigt
- **THEN** wechselt der Status auf `approved` und der Saldo wird reduziert

#### Scenario: Antrag ablehnen

- **WHEN** eine Teamleitung einen Antrag mit Begründung ablehnt
- **THEN** wechselt der Status auf `rejected`, der Saldo bleibt unverändert und der Mitarbeiter sieht die Begründung

### Requirement: Krankmeldung und sonstige Abwesenheit

Das System SHALL Krankmeldungen und sonstige Abwesenheiten durch das Büro erfassen. Krankmeldungen MUST die Verfügbarkeit im Dienstplan reduzieren, aber keinen Urlaubstag verbrauchen.

#### Scenario: Krankmeldung erfassen

- **WHEN** das Büro für einen Mitarbeiter eine Krankmeldung vom 3. bis 5. des Monats erfasst
- **THEN** gelten die Tage als abwesend und betroffene Einsätze werden als konfliktbehaftet markiert

### Requirement: Konflikt mit Einsätzen

Das System SHALL bei Urlaubsanträgen und Krankmeldungen alle betroffenen Einsätze anzeigen. Vor der Genehmigung MUST die Auswirkung auf die Besetzung sichtbar sein.

#### Scenario: Urlaub kollidiert mit Einsätzen

- **WHEN** ein Mitarbeiter Urlaub für Tage beantragt, an denen er eingeplant ist
- **THEN** zeigt der Antrag die betroffenen Einsätze und schlägt verfügbare Vertretungen vor

### Requirement: Urlaubskalender

Das System SHALL einen Monatskalender mit Urlauben, Krankmeldungen und Einsätzen je Team bereitstellen. Der Kalender MUST nach Team und Standort filterbar sein.

#### Scenario: Teamkalender öffnen

- **WHEN** eine Teamleitung den Kalender ihres Teams öffnet
- **THEN** sieht sie alle Abwesenheiten und Einsätze des Teams im gewählten Monat

### Requirement: Stornierung von Urlaub

Das System SHALL genehmigten Urlaub stornieren können, solange der Zeitraum noch nicht vollständig vergangen ist. Bei Stornierung MUST der Urlaubssaldo wiederhergestellt werden.

#### Scenario: Urlaub stornieren

- **WHEN** ein genehmigter Urlaub für die Folgewoche storniert wird
- **THEN** erhöht sich der Restanspruch um die betroffenen Urlaubstage und der Mitarbeiter wird wieder verfügbar
