## ADDED Requirements

### Requirement: Bedarfseinsätze am Kunden

Der Betreuungsbedarf eines Kunden SHALL aus einem bis vier Bedarfseinsätzen bestehen. Jeder Bedarfseinsatz MUST eine Bezeichnung haben, vorgegeben „Einsatz 1“ bis „Einsatz 4“ und frei änderbar, etwa „morgens“, mit 1 bis 40 Zeichen und je Kunde eindeutig ohne Rücksicht auf Groß- und Kleinschreibung. Er SHALL außerdem haben: einen Rhythmus, eine Dauer, eine Leistungsart und die Zahl der Kräfte, jeweils mit den Regeln und Meldungen aus „Betreuungsbedarf am Kunden“ und „Leistungsart am Betreuungsbedarf“; optional einen Beginn oder ein Zeitfenster „von–bis“; optional eine Stammkraft. Die Stammkraft MUST eine aktive Betreuungskraft des Mandanten sein, die beim Kunden nicht ausgeschlossen ist. Die Kundenseite MUST je Bedarfseinsatz eine Zeile aus Bezeichnung, Rhythmus, Zeit, Dauer, Leistungsart und Stammkraft zeigen. Hat der Kunde genau einen Bedarfseinsatz ohne eigene Bezeichnung, Zeit und Stammkraft, MUST die Kundenseite den Bedarf wie bisher ohne Bezeichnung zeigen. Jede Änderung SHALL im Änderungsverlauf des Kunden mit der Bezeichnung des Bedarfseinsatzes stehen.

#### Scenario: Morgens und abends erfassen

- **WHEN** Matthias bei Werner Müller „morgens“ mit „täglich“, Beginn 08:00, 45 Minuten und Stammkraft Petra sowie „abends“ mit „täglich“, Zeitfenster 17:30–19:00 und 30 Minuten ohne Stammkraft speichert
- **THEN** zeigt die Kundenseite „Einsatz 1 morgens: täglich, ab 08:00, je 45 Minuten, Petra“ und „Einsatz 2 abends: täglich, 17:30–19:00, je 30 Minuten“, und der Änderungsverlauf nennt Matthias und beide Einsätze

#### Scenario: Höchstens vier Einsätze

- **WHEN** Matthias bei Werner Müller, der schon vier Bedarfseinsätze hat, einen fünften anlegen will
- **THEN** lehnt Nahbar das mit dem Hinweis „Ein Kunde hat höchstens vier Einsätze“ ab und behält die vier Einsätze

#### Scenario: Unzulässige Zeit, Bezeichnung oder Stammkraft

- **WHEN** Matthias bei Werner Müller das Zeitfenster 19:00–17:30, für einen zweiten Einsatz die Bezeichnung „Morgens“ oder als Stammkraft Kathrin speichern will, die bei Werner Müller ausgeschlossen ist
- **THEN** lehnt Nahbar jede Eingabe mit dem Hinweis „Das Zeitfenster muss vor seinem Ende beginnen“, „Diese Bezeichnung gibt es bei diesem Kunden schon“ bzw. „Diese Betreuungskraft kann nicht Stammkraft sein“ ab und behält die bisherigen Einsätze

#### Scenario: Einsatz entfernen

- **WHEN** Matthias bei Werner Müller den Einsatz „abends“ entfernt, für den Nicole schon eine Serie eingeplant hat
- **THEN** zeigt die Kundenseite nur noch „morgens“, die Serie läuft unverändert weiter, gehört aber zu keinem Einsatz mehr, und der Änderungsverlauf nennt den entfernten Einsatz

#### Scenario: Doppelbesetzung je Einsatz

- **WHEN** Matthias bei Werner Müller für „morgens“ „braucht 2 Kräfte“ anhakt, für „abends“ nicht, und Werner Müller je eine tägliche Serie mit einer Kraft um 08:00 und um 18:00 hat
- **THEN** zeigt die Kundenseite „2 Kräfte“ nur in der Zeile „morgens“, im offenen Bedarf steht „Werner Müller, morgens“ mit „0 von 7 Besuchen“, und „abends“ ist gedeckt

#### Scenario: Petra ändert keine Einsätze

- **WHEN** Petra bei Werner Müller einen Einsatz anlegen oder die Stammkraft von „morgens“ ändern will
- **THEN** lehnt Nahbar beides ab, und die Einsätze bleiben unverändert

### Requirement: Bestehender Bedarf wird Einsatz 1

Ein vor der Umstellung erfasster Bedarf MUST ohne Verlust zum Bedarfseinsatz „Einsatz 1“ werden, mit Rhythmus, Dauer, Leistungsart, Zahl der Kräfte und „Nicht an Feiertagen“ wie zuvor, ohne Zeit und ohne Stammkraft. Kundenseite, offener Bedarf und Einplanen MUST für diese Kunden dasselbe zeigen und rechnen wie zuvor. Der Kundenimport MUST den Bedarf jeder Zeile als „Einsatz 1“ anlegen.

#### Scenario: Bedarf nach der Umstellung

- **WHEN** die Änderung `bedarf-einsaetze` eingespielt wird und Matthias die Kundenseite von Renate Lange („wöchentlich 2x, je 90 Minuten, Alltagsbegleitung“) und Nicole den offenen Bedarf öffnet
- **THEN** zeigt die Kundenseite denselben Text wie vorher, der Bedarf-Dialog zeigt ihn als „Einsatz 1“, und Renate Lange steht mit denselben Zahlen im offenen Bedarf wie vorher

#### Scenario: Import legt Einsatz 1 an

- **WHEN** Matthias eine Kundenliste mit „zweimal wöchentlich“ und 90 Minuten importiert
- **THEN** hat der neue Kunde genau einen Bedarfseinsatz „Einsatz 1“ mit „wöchentlich 2x, je 90 Minuten“

### Requirement: Offener Bedarf je Bedarfseinsatz

Der offene Bedarf MUST die Deckung je Bedarfseinsatz nach den Regeln aus „Offener Betreuungsbedarf in der Planung“ und „doppelbesetzung“ rechnen und je ungedecktem Bedarfseinsatz eine Zeile mit Kunde, Bezeichnung, Zeit und Stammkraft zeigen. Jede aktive Serie des Kunden in der Woche MUST zu höchstens einem Bedarfseinsatz zählen: zu dem, dem sie zugeordnet ist; ohne Zuordnung bei einem Kunden mit einem Bedarfseinsatz zu diesem; sonst zu dem einzigen Bedarfseinsatz, dessen Beginn ihr Beginn ist oder in dessen Zeitfenster ihr Beginn liegt, beide Grenzen eingeschlossen. Eine Serie, die so zu keinem oder zu mehreren Bedarfseinsätzen passt, MUST nirgends zählen, und jede Zeile des Kunden MUST „n Serien ohne Einsatz“ nennen. Der Rhythmus einer Serie MUST nur über die Umrechnung in Besuche je Woche zählen, nicht über die Zuordnung. Der Serien-Dialog SHALL bei Kunden mit mehreren Bedarfseinsätzen eine Auswahl „Einsatz“ anbieten, die eine Serie einem Bedarfseinsatz desselben Kunden oder keinem zuordnet. Die Tabelle MUST nach Stammkraft filtern lassen, und ihr Export MUST die Spalten „Einsatz“, „Zeit“ und „Stammkraft“ enthalten.

#### Scenario: Abends fehlt

- **WHEN** Werner Müller „morgens“ (täglich, ab 08:00, je 45 Minuten) und „abends“ (täglich, 17:30–19:00, je 30 Minuten) braucht und nur eine tägliche Serie um 08:00 über 45 Minuten mit Petra hat
- **THEN** steht im offenen Bedarf nur die Zeile „Werner Müller, abends“ mit „0 von 7 Besuchen, 0 von 210 Minuten je Woche“

#### Scenario: Serie ohne Zuordnung im Zeitfenster

- **WHEN** Nicole für Werner Müller zusätzlich eine tägliche Serie um 18:00 über 30 Minuten anlegt, ohne einen Einsatz zu wählen
- **THEN** zählt die Serie für „abends“, und Werner Müller fehlt im offenen Bedarf

#### Scenario: Serie passt zu keinem Einsatz

- **WHEN** Werner Müller statt der Abendserie eine tägliche Serie um 13:00 über 30 Minuten ohne Zuordnung hat
- **THEN** steht „Werner Müller, abends“ mit „0 von 7 Besuchen“ und dem Hinweis „1 Serie ohne Einsatz“ im offenen Bedarf

#### Scenario: Zuordnung schlägt die Uhrzeit

- **WHEN** Nicole die Serie um 13:00 im Serien-Dialog dem Einsatz „abends“ zuordnet
- **THEN** zählt sie für „abends“, der Hinweis „Serie ohne Einsatz“ verschwindet, und Werner Müller fehlt im offenen Bedarf

#### Scenario: Werktagsserie für einen täglichen Einsatz

- **WHEN** Werner Müller „morgens“ täglich ab 08:00 je 45 Minuten braucht und seine Serie um 08:00 nur werktags läuft
- **THEN** steht „Werner Müller, morgens“ mit „5 von 7 Besuchen, 225 von 315 Minuten je Woche“ im offenen Bedarf

#### Scenario: Einsatz eines anderen Kunden

- **WHEN** Nicole eine Serie von Renate Lange dem Einsatz „abends“ von Werner Müller zuordnen will
- **THEN** lehnt Nahbar das mit dem Hinweis „Dieser Einsatz gehört zu einem anderen Kunden“ ab

#### Scenario: Nach Stammkraft filtern und exportieren

- **WHEN** Nicole den offenen Bedarf nach der Stammkraft Petra filtert und exportiert
- **THEN** zeigt die Tabelle nur offene Einsätze mit Stammkraft Petra, und der Export enthält die Spalten „Einsatz“, „Zeit“ und „Stammkraft“

## MODIFIED Requirements

### Requirement: Bedarf in Serien einplanen

Nicole SHALL aus dem offenen Bedarf eines Kunden Serien für einen Bedarfseinsatz anlegen, indem sie Betreuungskraft, Leistung, Beginn, das erste Datum und bei wöchentlichem Bedarf die Wochentage wählt. Nahbar MUST dafür Betreuungskräfte vorschlagen: zuerst die Stammkraft des Bedarfseinsatzes, dann bevorzugte, dann solche, die schon beim Kunden waren, dann die übrigen; ausgeschlossene nie, und solche mit einem harten Konflikt an einem Tag der Serien nicht. Die Serien MUST den Rhythmus des Bedarfseinsatzes übernehmen, einschließlich „Nicht an Feiertagen“, und ihr Ende MUST Beginn plus Dauer sein; ohne Dauer MUST Nicole das Ende angeben. Für einen wöchentlichen Bedarf MUST Nahbar je gewähltem Wochentag eine Serie mit dem Intervall des Bedarfs anlegen; die Wunschtage SHALL vorausgewählt sein, Nicole MUST höchstens so viele Wochentage wählen, wie Besuche fehlen, und ab jeder 2. Woche die Startwoche. Für einen täglichen oder monatlichen Bedarf MUST Nahbar genau eine Serie mit dem Muster des Bedarfs anlegen. Die Stammkraft SHALL vorausgewählt sein, wenn sie aktiv ist, Nicole sie einplanen darf und sie keinen harten Konflikt hat; sonst MUST Nahbar den Grund nennen und keine Kraft vorauswählen. Der Beginn des Bedarfseinsatzes oder der Anfang seines Zeitfensters SHALL als Beginn vorausgewählt sein; ein gewählter Beginn außerhalb des Zeitfensters MUST eine weiche Warnung ergeben. Jede angelegte Serie MUST dem Bedarfseinsatz zugeordnet sein. Nahbar MUST alle gewählten Serien gemeinsam anlegen oder bei einem harten Konflikt keine, und SHALL weiche Warnungen nennen. Nahbar MUST nie selbst einen Wochentag, eine Uhrzeit oder eine Betreuungskraft festlegen; Vorausgewähltes legt Nahbar erst mit Nicoles Bestätigung an.

#### Scenario: Zwei Wochentage einplanen

- **WHEN** Nicole für Renate Lange („wöchentlich 2x, je 90 Minuten“) Petra, Montag und Donnerstag, Beginn 10:00 ab 4. Januar 2027 wählt
- **THEN** legt Nahbar zwei wöchentliche Serien montags und donnerstags 10:00–11:30 an, und Renate Lange verschwindet aus dem offenen Bedarf

#### Scenario: 14-tägigen Bedarf einplanen

- **WHEN** Nicole für Werner Müller („14-tägig, je 180 Minuten“) Petra, Dienstag, Beginn 09:00 und die Startwoche ab 4. Januar 2027 wählt
- **THEN** legt Nahbar eine 14-tägige Serie dienstags 09:00–12:00 mit dieser Startwoche an

#### Scenario: Vorschläge für die Betreuungskraft

- **WHEN** Nicole für Renate Lange Montag 10:00 wählt, Frau Lange Petra bevorzugt und Kathrin ausschließt und Claudia montags bis 11:00 schon eingeplant ist
- **THEN** steht Petra oben in den Vorschlägen, Kathrin und Claudia fehlen, und erst Nicoles Auswahl legt etwas an

#### Scenario: Konflikt verhindert alle Serien

- **WHEN** Nicole für Renate Lange Montag und Donnerstag 10:00 mit Petra wählt und Petra donnerstags 10:00–11:00 schon eine Serie hat
- **THEN** legt Nahbar keine der beiden Serien an, nennt den Konflikt am Donnerstag, und Renate Lange bleibt mit „0 von 2 Besuchen“ im offenen Bedarf

#### Scenario: Mehr Wochentage als Bedarf

- **WHEN** Nicole für Helga Schneider („wöchentlich 1x“) zwei Wochentage wählt
- **THEN** lehnt Nahbar das mit dem Hinweis ab, dass nur noch ein Besuch je Woche fehlt

#### Scenario: Bedarf auf zwei Betreuungskräfte verteilen

- **WHEN** Nicole für Renate Lange zuerst Montag mit Petra und danach Donnerstag mit Sandra einplant
- **THEN** steht Renate Lange nach dem ersten Schritt mit „1 von 2 Besuchen“ in der Liste und fehlt nach dem zweiten

#### Scenario: Wunschtage sind vorausgewählt

- **WHEN** Nicole den Bedarf von Frau Meier („wöchentlich 2x (Mo, Do), je 90 Minuten“) einplanen will
- **THEN** sind Montag und Donnerstag vorausgewählt, Nicole kann sie ändern, und erst ihre Bestätigung legt die Serien an

#### Scenario: Täglichen Bedarf einplanen

- **WHEN** Nicole für Werner Müller („jeden Werktag, nicht an Feiertagen, je 30 Minuten“) Petra, Beginn 08:00 ab 4. Januar 2027 wählt
- **THEN** legt Nahbar genau eine Serie „jeden Werktag, nicht an Feiertagen“ 08:00–08:30 an, ohne nach Wochentagen zu fragen

#### Scenario: Einsatz mit Stammkraft einplanen

- **WHEN** Nicole im offenen Bedarf bei „Werner Müller, morgens“ (täglich, ab 08:00, je 45 Minuten, Alltagsbegleitung, Petra) auf „Einplanen“ tippt und ab 4. Januar 2027 bestätigt
- **THEN** sind Petra, Beginn 08:00, Ende 08:45 und Alltagsbegleitung vorausgewählt, Nahbar legt genau eine tägliche Serie 08:00–08:45 mit Petra an, die Serie ist „morgens“ zugeordnet, und die Zeile „Werner Müller, morgens“ verschwindet

#### Scenario: Stammkraft mit Konflikt

- **WHEN** Nicole „Werner Müller, morgens“ einplanen will und Petra täglich 08:00–09:00 schon eine Serie bei einem anderen Kunden hat
- **THEN** ist keine Kraft vorausgewählt, die Planung nennt „Petra ist um 08:00 schon eingeplant“, und Petra fehlt in den Vorschlägen

#### Scenario: Beginn außerhalb des Zeitfensters

- **WHEN** Nicole „Werner Müller, abends“ (17:30–19:00) einplant, statt des vorausgewählten Beginns 17:30 den Beginn 20:00 wählt und bestätigt
- **THEN** nennt Nahbar die Warnung „Beginn liegt außerhalb des Zeitfensters 17:30–19:00“, legt die Serie trotzdem an und ordnet sie „abends“ zu
