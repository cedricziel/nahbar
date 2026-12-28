## ADDED Requirements

### Requirement: Ist-Zeiten durch Ziehen korrigieren

Der Zeitstrahl MUST einer Person, die in der Tagesprüfung Zeiten korrigieren darf, erlauben, den Ist-Balken eines Einsatzes zu ziehen, sofern der Einsatz weder abgesagt noch nicht stattgefunden ist und die Ist-Zeit am angezeigten Tag liegt. Ziehen in der Mitte MUST Beginn und Ende gemeinsam verschieben, Ziehen am linken oder rechten Rand nur den Beginn oder nur das Ende. Die gezogenen Zeiten MUST auf 5 Minuten gerundet sein und während des Ziehens angezeigt werden. Das Ende MUST mindestens 5 Minuten nach dem Beginn liegen; die gezogenen Zeiten MUST im angezeigten Tag und auf der Stundenachse bleiben und dürfen nicht in der Zukunft enden.

Loslassen MUST nichts speichern, sondern den Dialog „Zeiten korrigieren“ mit den neuen Zeiten öffnen, mit Pflichtbegründung und allen Prüfungen wie beim Öffnen über den Einsatz. Schließt die Person den Dialog ohne Speichern, MUST der Balken an seinem alten Platz stehen. Soll- und Arbeitstag-Balken MUST sich nicht ziehen lassen.

Mit der Maus MUST direkt gezogen werden, auf Touch erst nach langem Druck; Wischen MUST weiter den Zeitstrahl scrollen. Ein Tipp auf den Balken MUST weiter den Einsatz mit „Zeiten korrigieren“ öffnen, und ein ziehbarer Balken MUST Screenreadern beide Wege nennen.

#### Scenario: Ist-Balken verschieben

- **GIVEN** Petras Ist-Zeit bei Frau Meier ist 09:05–10:10
- **WHEN** Nicole den Balken mit der Maus um 14 Minuten nach rechts zieht
- **THEN** zeigt der Zeitstrahl beim Ziehen 09:20–10:25, der Dialog „Zeiten korrigieren“ öffnet mit diesen Zeiten, und erst „Speichern“ mit Begründung ändert den Einsatz

#### Scenario: Rand ziehen

- **GIVEN** die Ist-Zeit ist 09:05–10:10
- **WHEN** Nicole den linken Rand um 20 Minuten nach links zieht
- **THEN** schlägt der Dialog 08:45–10:10 vor

#### Scenario: Ziehen nach langem Druck

- **WHEN** Nicole auf dem Handy den Balken lange drückt und um 30 Minuten nach rechts zieht
- **THEN** schlägt der Dialog 09:35–10:40 vor

#### Scenario: Wischen scrollt auf dem Handy

- **GIVEN** der Zeitstrahl ist 320 px breit
- **WHEN** Nicole ohne langen Druck über einen Ist-Balken wischt
- **THEN** scrollt die Stundenachse, kein Dialog öffnet, und nach langem Druck lässt sich der Balken im gescrollten Zeitstrahl ziehen

#### Scenario: Abbrechen stellt den Balken zurück

- **WHEN** Nicole nach dem Ziehen im Dialog „Abbrechen“ wählt
- **THEN** steht der Balken wieder an seinem alten Platz und nichts ist gespeichert

#### Scenario: Grenzen beim Ziehen

- **GIVEN** es ist 11:32 Uhr am angezeigten Tag
- **WHEN** Nicole einen Rand oder den Balken über eine Grenze hinaus zieht
- **THEN** endet die vorgeschlagene Zeit spätestens 11:30, liegt das Ende mindestens 5 Minuten nach dem Beginn und bleibt der Beginn auf der Stundenachse

#### Scenario: Fehlenden Check-out ziehen

- **GIVEN** ein Einsatz mit Check-in 09:05, geplant bis 10:00, ohne Check-out
- **WHEN** Nicole den rechten Rand um 15 Minuten nach rechts zieht
- **THEN** schlägt der Dialog 09:05–10:15 vor

#### Scenario: Plan und Arbeitstag bleiben stehen

- **WHEN** Nicole einen Soll- oder Arbeitstag-Balken zu ziehen versucht
- **THEN** bewegt er sich nicht und kein Dialog öffnet

#### Scenario: Ohne Korrekturrecht

- **GIVEN** die angemeldete Person darf keine Zeiten prüfen
- **WHEN** sie den Ist-Balken zu ziehen versucht
- **THEN** bewegt er sich nicht und kein Dialog öffnet

#### Scenario: Abgerechneter Einsatz

- **GIVEN** der Einsatz ist bereits abgerechnet
- **WHEN** Nicole die gezogenen Zeiten speichert
- **THEN** nennt der Dialog die Ablehnung, und nach „Abbrechen“ steht der Balken wieder an seinem alten Platz

#### Scenario: Korrigieren ohne Zeiger

- **WHEN** Nicole mit Screenreader oder Tastatur den Ist-Balken auslöst
- **THEN** öffnet der Einsatz mit „Zeiten korrigieren“, und der Balken nennt diesen Weg als Hinweis
