## MODIFIED Requirements

### Requirement: Nicht an Feiertagen

Eine Serie mit wöchentlichem, monatlichem oder täglichem Muster SHALL die Option „Nicht an Feiertagen“ haben, außer bei „nur Sonn- und Feiertage“ und „Samstag, Sonntag und Feiertage“. Fällt ein Termin einer Serie mit dieser Option auf einen gesetzlichen Feiertag in Nordrhein-Westfalen, MUST Nahbar den Einsatz trotzdem anlegen und als „ungeplant (Feiertag)“ markieren; er MUST NOT ersatzlos entfallen. Ein ungeplanter Einsatz MUST Kundin, Kraft, Leistung und Uhrzeit der Serie tragen, MUST NOT in der Feld-App erscheinen, MUST NOT veröffentlicht werden und MUST NOT in Wochenstunden, Auslastung, Konfliktprüfung, Budgetprognose oder Abrechnung zählen, bis das Büro ihn auflöst. Nahbar MUST keinen Ersatztermin von selbst anlegen. Ein Besuch, der vor dem Setzen der Option schon einzeln verschoben, vertreten oder begonnen wurde, MUST bleiben.

#### Scenario: Ostermontag fällt aus

- **WHEN** Petra montags eine wöchentliche Serie bei Frau Meier mit „Nicht an Feiertagen“ hat und Nicole die Woche ab 29. März 2027 anlegt
- **THEN** steht am 29. März 2027 (Ostermontag) ein Einsatz von Petra bei Frau Meier mit der Markierung „Ungeplant – Feiertag“, am 22. März und am 5. April 2027 steht je ein normaler Einsatz, und am 30. März entsteht kein Ersatz

#### Scenario: Feiertag im Monatsmuster

- **WHEN** die Serie „monatlich am letzten Freitag“ von Frau Meier „Nicht an Feiertagen“ trägt
- **THEN** ist der Einsatz am 26. März 2027 (Karfreitag) als „Ungeplant – Feiertag“ markiert, und die Einsätze am 26. Februar und 30. April 2027 sind normale Einsätze

#### Scenario: Ungeplanter Einsatz bleibt der Kraft verborgen

- **WHEN** Petra am Ostermontag, 29. März 2027, die Feld-App öffnet und ihr Einsatz bei Frau Meier noch ungeplant ist
- **THEN** zeigt ihr Tagesplan diesen Einsatz nicht, und die Auslastung rechnet ihn Petra nicht an

#### Scenario: Option bei Feiertagsmustern

- **WHEN** Nicole eine Serie „nur Sonn- und Feiertage“ mit „Nicht an Feiertagen“ speichern will
- **THEN** bietet der Dialog die Option nicht an, und die API lehnt die Kombination mit dem Hinweis „Dieses Muster schließt Feiertage ein“ ab

### Requirement: Muster in der Oberfläche

Der Serien-Dialog MUST das Muster mit den Arten Wöchentlich, Täglich und Monatlich anbieten und darunter nur die Felder der gewählten Art zeigen. Er MUST vor dem Speichern die nächsten fünf Termine nach dem Muster zeigen; ist „Nicht an Feiertagen“ gesetzt, MUST er Feiertage dazwischen als eigene Zeile „wird ungeplant“ zeigen, die nicht zu den fünf Terminen zählt. Der Dienstplan MUST an jeder Serie einen Kurztext des Musters zeigen: „wöchentlich Mo, Do“, „alle 14 Tage“ für jede 2. Woche, „jede 3. Woche Mi“, „täglich“, „jeden 3. Tag“, „werktags“, „sonn- und feiertags“, „Sa, So und feiertags“, „monatlich am 1. Mo“ oder „monatlich am letzten Fr“, mit dem Zusatz „ohne Feiertage“, wenn die Option gesetzt ist. Der Dienstplan MUST ungeplante Einsätze mit „Ungeplant – Feiertag“ hervorheben und im Wochenkopf ihre Zahl nennen. Der Dialog MUST bei 320 px und 1280 px bedienbar sein.

#### Scenario: Vorschau der nächsten Termine

- **WHEN** Nicole im Serien-Dialog „Täglich“, „jeden Werktag“ und „Nicht an Feiertagen“ ab 25. März 2027 wählt
- **THEN** zeigt der Dialog als nächste Termine den 25. März, 30. März, 31. März, 1. April und 2. April 2027 und dazwischen die Zeilen „26.03.2027 Karfreitag – wird ungeplant“ und „29.03.2027 Ostermontag – wird ungeplant“

#### Scenario: Kurztext im Dienstplan

- **WHEN** Nicole die Woche ab 29. März 2027 öffnet, in der Frau Meier eine Serie „wöchentlich Mo“ mit „Nicht an Feiertagen“ hat
- **THEN** steht an der Serie „wöchentlich Mo, ohne Feiertage“, und am Ostermontag steht der Einsatz mit „Ungeplant – Feiertag“ statt eines normalen Besuchs

#### Scenario: Ungeplanter Einsatz im Dienstplan

- **WHEN** Nicole die Woche ab 29. März 2027 öffnet und Frau Meier, Werner Müller und Herr Krause je eine Serie montags mit „Nicht an Feiertagen“ haben
- **THEN** nennt der Wochenkopf „3 ungeplante Einsätze“, und ein Tipp darauf springt zum ersten ungeplanten Einsatz am Ostermontag

## ADDED Requirements

### Requirement: Ungeplanten Einsatz auflösen

Das Büro, die PDL und die Teamleitung im eigenen Team MUST einen ungeplanten Einsatz auflösen können: „Am Feiertag stattfinden lassen“ macht ihn zu einem normalen Einsatz am Feiertag; „Verschieben“ legt ihn auf einen anderen Tag oder eine andere Uhrzeit und macht ihn zu einem normalen Einsatz; „Absagen“ sagt ihn mit dem Grund „Feiertag“ ab, ohne Ausfallgebühr. Erst danach SHALL er wie jeder Einsatz veröffentlicht, gezählt und abgerechnet werden. Wer keine Einsätze umplanen darf, MUST mit `403` abgewiesen werden. Ein Einsatz, der nicht ungeplant ist, MUST mit `409` und „Dieser Einsatz ist bereits geplant.“ abgewiesen werden. Jede Auflösung MUST im Änderungsverlauf stehen. Die Entscheidung „Am Feiertag stattfinden lassen“ MUST eine spätere Änderung der Serie überstehen: Der Einsatz an diesem Tag bleibt ein normaler Einsatz, so wie ein abgesagter Feiertagseinsatz nicht neu entsteht.

#### Scenario: Feiertagseinsatz findet statt

- **WHEN** Nicole den ungeplanten Einsatz von Petra bei Frau Meier am 29. März 2027 mit „Am Feiertag stattfinden lassen“ auflöst und die Woche veröffentlicht
- **THEN** ist der Einsatz ein normaler Einsatz, Petra sieht ihn in der Feld-App, und die Auslastung rechnet ihn ihr an

#### Scenario: Feiertagseinsatz verschieben

- **WHEN** Nicole den ungeplanten Einsatz vom 29. März 2027 auf Dienstag, 30. März 2027, 14:00–15:00 verschiebt
- **THEN** steht am 30. März ein normaler Einsatz von Petra bei Frau Meier, am 29. März steht keiner mehr, und der Wochenkopf nennt keinen ungeplanten Einsatz

#### Scenario: Feiertagseinsatz absagen

- **WHEN** Nicole den ungeplanten Einsatz vom 29. März 2027 absagt
- **THEN** ist der Einsatz mit dem Grund „Feiertag“ abgesagt, die Märzrechnung von Frau Meier enthält weder ihn noch eine Ausfallgebühr, und der Änderungsverlauf nennt Nicole und „Absagen“

#### Scenario: Feldkraft darf nicht auflösen

- **WHEN** Petra versucht, ihren ungeplanten Einsatz vom 29. März 2027 über die API aufzulösen
- **THEN** antwortet Nahbar mit `403`, und der Einsatz bleibt ungeplant

#### Scenario: Entscheidung überlebt die Serienänderung

- **WHEN** Nicole den ungeplanten Einsatz vom 29. März 2027 stattfinden lässt und danach die Uhrzeit der Serie von 09:00 auf 10:00 ändert
- **THEN** steht am 29. März 2027 weiter ein normaler Einsatz, jetzt um 10:00, der Wochenkopf nennt keinen ungeplanten Einsatz, und der Einsatz erscheint nicht erneut als „Ungeplant – Feiertag“
