# Spec Delta

## Purpose

Urlaub und Abwesenheiten planbar machen: Anträge, Genehmigung, Saldo, Krankmeldungen und die Auswirkung auf den Dienstplan.

## ADDED Requirements

### Requirement: Urlaubsanspruch und Saldo

Das System SHALL je Mitarbeiter den jährlichen Urlaubsanspruch, den Übertrag aus dem Vorjahr, genehmigte Urlaubstage und den Restanspruch anzeigen. Der Restanspruch MUST sich aus Anspruch plus Übertrag minus genehmigten Urlaubstagen ergeben.

#### Scenario: Saldo anzeigen

- **WHEN** ein Mitarbeiter 28 Tage Anspruch, 3 Tage Übertrag und 10 genehmigte Tage hat
- **THEN** zeigt das System 21 verbleibende Urlaubstage

#### Scenario: Saldo nach einer Änderung aktualisieren

- **WHEN** eine Abwesenheit genehmigt, abgelehnt oder storniert wird
- **THEN** lädt die Anwendung nur den Saldo des betroffenen Mitarbeiters über `GET /api/v1/absences/balance` neu und zeigt neben dem Restanspruch die durch offene Anträge reservierten Tage

#### Scenario: Offene Anträge reservieren Tage

- **WHEN** ein Mitarbeiter 5 Resttage hat und bereits 3 Tage beantragt sind, deren Genehmigung noch aussteht
- **THEN** weist das System einen weiteren Antrag über 3 Tage ab, weil nur 2 Tage verfügbar sind, während der Restanspruch weiter 5 Tage zeigt

#### Scenario: Übertrag verfällt

- **WHEN** der konfigurierte Übertragungszeitraum endet und Resturlaub aus dem Vorjahr nicht genommen wurde
- **THEN** markiert das System den verfallenden Übertrag und zeigt ihn getrennt an

### Requirement: Urlaubsantrag

Das System SHALL es Mitarbeitern ermöglichen, Urlaub mit Start- und Enddatum, Art und Bemerkung zu beantragen. Die Anzahl der Urlaubstage MUST aus den Arbeitstagen im Zeitraum berechnet werden; Wochenenden und Feiertage des Bundeslandes MUST nicht zählen. Die Feiertage MUST für jedes Jahr berechnet werden (feste Feiertage sowie die von Ostern abhängigen), nicht aus einer festen Jahresliste stammen. Ein Urlaubsantrag MUST innerhalb eines Kalenderjahres liegen, weil der Saldo je Kalenderjahr geführt wird. Ein Antrag MUST abgelehnt werden, wenn er den verfügbaren Urlaub (Restanspruch minus bereits beantragte Tage) übersteigt.

#### Scenario: Urlaub über ein Wochenende

- **WHEN** ein Mitarbeiter von Freitag bis Montag Urlaub beantragt
- **THEN** berechnet das System zwei Urlaubstage

#### Scenario: Feiertag im Zeitraum

- **WHEN** in den beantragten Zeitraum ein gesetzlicher Feiertag in Nordrhein-Westfalen fällt
- **THEN** zählt der Feiertag nicht als Urlaubstag

#### Scenario: Feiertage in späteren Jahren

- **WHEN** ein Mitarbeiter im Jahr 2027 Urlaub von Montag, 22. März, bis Mittwoch, 31. März, beantragt
- **THEN** zählen Karfreitag (26. März) und Ostermontag (29. März) nicht, das System berechnet 6 Urlaubstage

#### Scenario: Antrag über den Jahreswechsel

- **WHEN** ein Urlaubsantrag vom 28. Dezember bis zum 5. Januar des Folgejahres gestellt wird
- **THEN** weist das System ihn ab und verlangt einen Antrag je Kalenderjahr

#### Scenario: Überschneidung mit vorhandener Abwesenheit

- **WHEN** für einen Zeitraum bereits ein beantragter oder genehmigter Urlaub, eine Krankmeldung oder eine sonstige Abwesenheit des Mitarbeiters existiert
- **THEN** weist das System den neuen Eintrag ab; stornierte und abgelehnte Einträge blockieren den Zeitraum nicht

### Requirement: Genehmigung und Ablehnung

Das System SHALL Urlaubsanträge durch `teamlead`, `pdl` oder `office` genehmigen oder mit Begründung ablehnen können. Nur genehmigte Anträge MUST den Urlaubssaldo reduzieren.

#### Scenario: Antrag genehmigen

- **WHEN** eine Teamleitung einen Antrag genehmigt
- **THEN** wechselt der Status auf `approved` und der Saldo wird reduziert

#### Scenario: Antrag ablehnen

- **WHEN** eine Teamleitung einen Antrag mit Begründung ablehnt
- **THEN** wechselt der Status auf `rejected`, der Saldo bleibt unverändert und der Mitarbeiter sieht die Begründung

#### Scenario: Antragsliste mit ungültigem Filter

- **WHEN** die Abwesenheitsliste mit einem `month`, der kein Monat im Format JJJJ-MM ist, einer `employeeId`, die keine ID ist, oder einem `status` oder `type` außerhalb der bekannten Werte (und `all`) abgerufen wird
- **THEN** antwortet die API mit `400 Bad Request` und einer deutschen Meldung, statt die ungefilterte Liste zu liefern
- **AND** das gilt auch für Aufrufer, die nur ihre eigenen Anträge sehen

### Requirement: Krankmeldung und sonstige Abwesenheit

Das System SHALL Krankmeldungen und sonstige Abwesenheiten durch `office`, `pdl` oder die Teamleitung des Teams erfassen. Mitarbeiter SHALL sich selbst krankmelden können. Krankmeldungen MUST sofort wirksam erfasst werden (ohne Genehmigungsschritt), die Verfügbarkeit im Dienstplan reduzieren, aber keinen Urlaubstag verbrauchen.

#### Scenario: Krankmeldung erfassen

- **Story:** S2 AK2, S13 AK1
- **WHEN** das Büro für einen Mitarbeiter eine Krankmeldung vom 3. bis 5. des Monats erfasst
- **THEN** gelten die Tage als abwesend und betroffene Einsätze werden als konfliktbehaftet markiert

#### Scenario: Selbst krankmelden

- **Story:** S13 AK1
- **WHEN** ein Mitarbeiter sich für die laufende Woche krankmeldet
- **THEN** ist die Krankmeldung sofort `approved`, der Urlaubssaldo bleibt unverändert und eine Teamleitung eines anderen Teams kann für diesen Mitarbeiter keine Krankmeldung erfassen

### Requirement: Konflikt mit Einsätzen

Das System SHALL bei Urlaubsanträgen und Krankmeldungen alle betroffenen Einsätze anzeigen, das heißt die geplanten und laufenden Einsätze des Mitarbeiters im Zeitraum der Abwesenheit. Vor der Genehmigung MUST die Auswirkung auf die Besetzung sichtbar sein. Die Liste MUST über die API abrufbar sein und dem Rollenumfang folgen: Teamleitungen sehen Abwesenheiten aller Teams, Mitarbeiter nur eigene und dabei nur bereits veröffentlichte Einsätze, Mandantengrenzen bleiben gewahrt. Stornierte und erledigte Einsätze sowie abgelehnte oder stornierte Abwesenheiten MUST nicht als Konflikt zählen.

#### Scenario: Urlaub kollidiert mit Einsätzen

- **Story:** S2 AK2
- **WHEN** ein Mitarbeiter Urlaub für Tage beantragt, an denen er eingeplant ist
- **THEN** zeigt der offene Antrag die Anzahl und die Liste der betroffenen Einsätze (Datum, Uhrzeit, Kunde, Leistung) und verweist auf „Vertretung zuweisen“ im Dienstplan der betroffenen Woche

#### Scenario: Antrag ohne Einsätze im Zeitraum

- **WHEN** der Mitarbeiter im beantragten Zeitraum nicht eingeplant ist
- **THEN** zeigt der Antrag „Keine Einsätze betroffen“ und bietet keine Vertretungszuweisung an

#### Scenario: Konflikte einer anderen Teamleitung

- **WHEN** eine Teamleitung die betroffenen Einsätze einer Abwesenheit aus einem anderen Team abruft und den Antrag genehmigen will
- **THEN** liefert das System die Einsätze, weist die Genehmigung aber mit `403 Forbidden` ab und der Antrag bleibt offen

### Requirement: Urlaubskalender

Das System SHALL einen Monatskalender mit Urlauben, offenen Anträgen und Krankmeldungen bereitstellen, in dem sich Monate vor- und zurückblättern lassen. Wochenenden und gesetzliche Feiertage des Bundeslandes MUST markiert sein; die Feiertage MUST das System über die API liefern (`GET /api/v1/holidays?year=`), damit Clients keine eigene Feiertagsberechnung führen. Offene Anträge MUST sich von genehmigten Abwesenheiten unterscheiden. Ein Tag SHALL auf Auswahl auflisten, welche Mitarbeiter abwesend sind. Der Kalender MUST nach Team filterbar sein. Die Auswirkung auf Einsätze zeigt die Konfliktanzeige am Antrag, nicht der Kalender; eine Filterung nach Standort folgt mit den Standort-Stammdaten.

#### Scenario: Monate blättern

- **WHEN** der Nutzer im Kalender den nächsten Monat wählt
- **THEN** zeigt der Kalender den Folgemonat (im Dezember den Januar des Folgejahres) mit dessen Abwesenheiten und Feiertagen

#### Scenario: Feiertage und Wochenenden

- **WHEN** der Nutzer März 2027 öffnet
- **THEN** sind Karfreitag (26. März) und Ostermontag (29. März) als Feiertag und alle Samstage und Sonntage als Wochenende markiert

#### Scenario: Abwesende eines Tages

- **WHEN** der Nutzer einen Tag auswählt, an dem ein Urlaub genehmigt und ein weiterer beantragt ist
- **THEN** listet der Kalender beide Mitarbeiter mit Art und Status („Offen“ für den Antrag)

#### Scenario: Teamkalender öffnen

- **WHEN** eine Teamleitung den Kalender öffnet oder nach einem Team filtert
- **THEN** steht der Teamfilter auf ihrem Team und zeigt dessen Abwesenheiten im gewählten Monat, und nach der Wahl von „Alle Teams“ oder eines anderen Teams zeigt er die Abwesenheiten dieser Teams

### Requirement: Stornierung von Urlaub

Das System SHALL beantragte und genehmigte Abwesenheiten stornieren bzw. zurückziehen können, solange der Zeitraum noch nicht vollständig vergangen ist. Mitarbeiter MUST nur eigene Abwesenheiten, Teamleitungen nur die ihres Teams stornieren können. Bei Stornierung MUST der Urlaubssaldo wiederhergestellt werden; der Datensatz bleibt mit Status `cancelled` und Audit-Eintrag erhalten.

#### Scenario: Urlaub stornieren

- **WHEN** ein genehmigter Urlaub für die Folgewoche storniert wird
- **THEN** erhöht sich der Restanspruch um die betroffenen Urlaubstage und der Mitarbeiter wird wieder verfügbar

#### Scenario: Vergangener Urlaub

- **WHEN** der Zeitraum eines genehmigten Urlaubs vollständig in der Vergangenheit liegt
- **THEN** weist das System die Stornierung ab
