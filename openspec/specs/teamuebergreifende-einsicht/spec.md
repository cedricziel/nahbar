# teamuebergreifende-einsicht Specification

## Purpose

Die Leitungsebene (PDL und Teamleitung) sieht Dienstplan, Einsätze, Abwesenheiten und Kennzahlen aller Teams. Planen und Freigeben bleibt für die Teamleitung im eigenen Team.

## Requirements

### Requirement: Teamleitung sieht alle Teams

Eine Teamleitung MUST Mitarbeitende, Kunden, den Dienstplan mit Serien und Einsätzen, einzelne Einsätze, Abwesenheiten mit dem Urlaubskalender, den offenen Bedarf, die Übersicht und die Auslastung aller Teams des Mandanten sehen dürfen, so wie die Teamleitung des jeweiligen Teams sie sieht. Dienstplan, Urlaubskalender, Übersicht und Auslastung SHALL für eine Teamleitung mit ihrem eigenen Team als Filter öffnen; sie MUST ein anderes Team oder alle Teams wählen können. Hat sie kein Team, SHALL der Filter auf „Alle Teams“ stehen.

#### Scenario: Dienstplan eines anderen Teams ansehen

- **WHEN** Nicole, Teamleitung von Team Nord, im Dienstplan der aktuellen Woche das Team Süd wählt
- **THEN** sieht sie die Serien und Einsätze der Mitarbeitenden von Team Süd mit Zeit, Kunde und Leistung

#### Scenario: Einsatz eines anderen Teams öffnen

- **WHEN** Nicole die Einsatzliste der Woche abruft und einen Einsatz von Sandra aus Team Süd öffnet
- **THEN** enthält die Liste die Einsätze beider Teams, und der Einsatz von Sandra antwortet mit Zeit, Kunde, Leistung und Status statt mit 404

#### Scenario: Urlaubskalender aller Teams

- **WHEN** Nicole den Urlaubskalender öffnet und „Alle Teams“ wählt, während Sandra aus Team Süd genehmigten Urlaub hat
- **THEN** zeigt der Kalender Sandras Urlaub, und Nicole kann die von Sandras Urlaub betroffenen Einsätze abrufen

#### Scenario: Mitarbeitende und Kunden aller Teams

- **WHEN** Nicole die Mitarbeiterliste und die Kundenliste öffnet
- **THEN** enthalten beide Listen auch Mitarbeitende von Team Süd und Kunden, die nur Team Süd betreut

#### Scenario: Offener Bedarf aller Teams

- **WHEN** Nicole den offenen Bedarf öffnet und Frau Lange nur von Team Süd betreut wird
- **THEN** steht Frau Lange mit ihrem Bedarf in der Liste

#### Scenario: Übersicht und Auslastung eines anderen Teams

- **WHEN** Nicole in der Übersicht und in der Auslastung das Team Süd wählt
- **THEN** zeigen beide die Kennzahlen und die Mitarbeitenden von Team Süd, und der Drilldown auf Sandra listet ihre Einsätze und Abwesenheiten des Monats

#### Scenario: Eigenes Team ist vorausgewählt

- **WHEN** Nicole den Dienstplan, den Urlaubskalender, die Übersicht oder die Auslastung öffnet
- **THEN** steht der Teamfilter auf Team Nord, und nach der Wahl von „Alle Teams“ erscheinen auch die Daten von Team Süd

### Requirement: Teamleitung ändert nur ihr eigenes Team

Für Mitarbeitende anderer Teams MUST eine Teamleitung weiterhin weder Serien anlegen, ändern, teilen oder beenden noch Bedarf mit ihnen einplanen, Einsätze verschieben, vertreten, absagen oder korrigieren, Leistungen oder Arbeitszeiten freigeben oder korrigieren, Abwesenheiten beantragen, freigeben oder stornieren. Die API MUST solche Änderungen mit 403 ablehnen und nichts ändern. Die App MUST fremde Serien und Einsätze ohne Bearbeiten-, Vertretungs- und Verschieben-Aktionen zeigen.

#### Scenario: Fremde Serie nur lesen

- **WHEN** Nicole im Dienstplan eine Serie von Sandra aus Team Süd öffnet und sie per API auf eine andere Uhrzeit legen will
- **THEN** zeigt die App die Serie ohne Bearbeiten-Aktion, die API antwortet mit 403, und die Serie bleibt unverändert

#### Scenario: Keine Vertretung in einem anderen Team

- **WHEN** Nicole für einen Einsatz von Sandra aus Team Süd eine Vertretung zuweisen oder den Einsatz verschieben will
- **THEN** antwortet die API mit 403, der Einsatz bleibt bei Sandra, und die App bietet beide Aktionen nicht an

#### Scenario: Fremden Urlaubsantrag sehen, nicht freigeben

- **WHEN** Nicole Sandras offenen Urlaubsantrag im Kalender sieht und ihn genehmigen will
- **THEN** antwortet die API mit 403, der Antrag bleibt offen, und die Teamleitung von Team Süd kann ihn genehmigen

### Requirement: Ausnahmen von der teamübergreifenden Einsicht

Fahrten und Fahrtkostenabrechnungen MUST eine Teamleitung weiterhin nur für ihr eigenes Team sehen. Anhänge (Fotos, Sprachmemos) an Einsätzen anderer Teams MUST ihr verborgen bleiben. Eine künftige Pflegedokumentation der Tagespflege MUST NOT unter diese Einsicht fallen; ihre Leserechte legt die Änderung fest, die sie einführt.

#### Scenario: Fahrten bleiben im eigenen Team

- **WHEN** Nicole die Fahrten und die Fahrtkostenabrechnungen des Monats abruft
- **THEN** enthalten beide nur Mitarbeitende von Team Nord, und Sandras Fahrt aus Team Süd antwortet mit 404

#### Scenario: Anhänge fremder Einsätze bleiben verborgen

- **WHEN** Nicole einen Einsatz von Sandra aus Team Süd öffnet, an dem ein Foto hängt
- **THEN** sieht sie Zeit, Kunde, Leistung und Status, aber das Foto weder in der Liste der Anhänge noch per Download

### Requirement: Rollenebenen des Betriebs

Die Ebenen des Betriebs MUST sich so auf die Systemrollen abbilden: Geschäftsführung auf `geschaeftsfuehrung` und `buero` („Admin“), PDL auf `pdl`, Teamleitung auf `teamleitung`, ausführende Mitarbeitende auf `betreuungskraft`. `geschaeftsfuehrung`, `buero` und `pdl` MUST alle Teams sehen und ändern dürfen. `teamleitung` MUST alle Teams sehen und nur das eigene ändern dürfen. `betreuungskraft` MUST weiterhin nur die eigenen veröffentlichten Einsätze, Abwesenheiten und Fahrten sehen.

#### Scenario: PDL sieht und plant alle Teams

- **WHEN** die PDL eine Serie für Sandra aus Team Süd anlegt und den Dienstplan von Team Nord öffnet
- **THEN** legt Nahbar die Serie an, und der Dienstplan zeigt Team Nord

#### Scenario: Betreuungskraft sieht nur Eigenes

- **WHEN** Petra die Einsatzliste der Woche und den Urlaubskalender abruft
- **THEN** enthalten beide nur ihre eigenen veröffentlichten Einsätze und Abwesenheiten, und der Dienstplan antwortet mit 403
