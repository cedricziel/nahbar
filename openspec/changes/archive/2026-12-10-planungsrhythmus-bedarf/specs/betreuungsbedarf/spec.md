## MODIFIED Requirements

### Requirement: Betreuungsbedarf am Kunden

Ein Kunde SHALL einen Betreuungsbedarf haben können, bestehend aus Rhythmus und Dauer je Besuch. Beide Angaben MUST optional sein. Der Rhythmus MUST eines dieser Muster sein: „wöchentlich“ jede N. Woche (N von 1 bis 12) mit 1 bis 7 Besuchen je Woche und optional den gewünschten Wochentagen, deren Zahl dann der Zahl der Besuche entspricht; ein tägliches oder monatliches Muster aus `planungsrhythmus`; oder „nach Bedarf“. Die Option „Nicht an Feiertagen“ SHALL wie bei Serien wählbar sein. Die Dauer MUST eine ganze Zahl von 15 bis 600 Minuten sein. Die Kundenseite MUST den Bedarf anzeigen, etwa „wöchentlich 2x, je 90 Minuten“, „14-tägig“ für jede 2. Woche mit einem Besuch, „jede 3. Woche 1x“, „wöchentlich 2x (Mo, Do)“, „werktags“, „jeden 3. Tag“, „monatlich am 1. Mo“ oder „nach Bedarf“, und fehlende Angaben als fehlend kennzeichnen. Jede Änderung SHALL im Änderungsverlauf des Kunden stehen.

#### Scenario: Bedarf erfassen

- **WHEN** Matthias bei Frau Meier den Rhythmus „wöchentlich“ mit 2 Besuchen und eine Dauer von 90 Minuten speichert
- **THEN** zeigt ihre Kundenseite „wöchentlich 2x, je 90 Minuten“, und der Änderungsverlauf nennt Matthias und die neuen Werte

#### Scenario: Bedarf ändern und entfernen

- **WHEN** Matthias den Bedarf von Frau Meier auf „14-tägig“ mit 120 Minuten ändert und später die Dauer leert
- **THEN** zeigt die Kundenseite zuerst „14-tägig, je 120 Minuten“ und danach „14-tägig, Dauer fehlt“

#### Scenario: Unplausible Dauer

- **WHEN** Matthias für Frau Meier eine Dauer von 10 Minuten oder von 601 Minuten speichert
- **THEN** lehnt Nahbar die Eingabe mit dem Hinweis „Die Dauer je Besuch muss zwischen 15 und 600 Minuten liegen“ ab und behält den bisherigen Bedarf

#### Scenario: Unzulässiger Rhythmus

- **WHEN** Matthias für Frau Meier „wöchentlich“ mit 8 Besuchen, „jede 13. Woche“ oder „wöchentlich 2x“ mit drei gewünschten Wochentagen speichern will
- **THEN** lehnt Nahbar die Eingabe ab, nennt die zulässigen Rhythmen und behält den bisherigen Bedarf

#### Scenario: Kunde ohne Bedarf

- **WHEN** Matthias die Kundenseite eines Kunden öffnet, für den kein Bedarf erfasst ist
- **THEN** zeigt sie „Kein Betreuungsbedarf erfasst“, und der Kunde erscheint nicht im offenen Bedarf

#### Scenario: Täglicher Bedarf mit Wunschtagen

- **WHEN** Matthias bei Werner Müller „jeden Werktag, nicht an Feiertagen“ mit 30 Minuten und bei Frau Meier „wöchentlich 2x“ mit den Wunschtagen Montag und Donnerstag speichert
- **THEN** zeigt die Kundenseite von Werner Müller „werktags, ohne Feiertage, je 30 Minuten“ und die von Frau Meier „wöchentlich 2x (Mo, Do), Dauer fehlt“

#### Scenario: Betreuung nach Bedarf

- **WHEN** Matthias bei Hans Becker den Rhythmus „nach Bedarf“ mit 60 Minuten speichert
- **THEN** zeigt die Kundenseite „nach Bedarf, je 60 Minuten“, und Hans Becker erscheint nicht im offenen Bedarf

### Requirement: Offener Betreuungsbedarf in der Planung

Die Planung MUST eine Liste „Offener Bedarf“ anbieten. Sie SHALL für eine wählbare Woche, vorgegeben die aktuelle, jeden aktiven Kunden mit Rhythmus außer „nach Bedarf“ zeigen, dessen Serien den Bedarf nicht decken. Bedarf und Planung MUST dafür auf durchschnittliche Besuche je Woche umgerechnet werden, jeweils mal Dauer in Minuten: wöchentlich jede N. Woche mit n Besuchen n/N, also ein 14-tägiger Bedarf einen halben Besuch; täglich 7; jeden N. Tag 7/N; werktags 5; nur Sonn- und Feiertage 1; Samstag, Sonntag und Feiertage 2; monatlich 12/52. Feiertage und die Option „Nicht an Feiertagen“ MUST die Umrechnung nicht ändern. Jede aktive Serie des Kunden, die in der Woche gilt, MUST nach derselben Umrechnung mit ihrer Dauer zählen, eine Serie mit mehreren Wochentagen mit je einem Besuch je Wochentag, auch in einer Woche, in der sie nicht läuft. Verglichen und angezeigt MUST auf zwei Nachkommastellen gerundet werden. Ein Kunde SHALL offen sein, wenn weniger Besuche geplant sind als gebraucht oder, bei bekannter Dauer, weniger Minuten. Jeder Besuch MUST einzeln geplant sein: Eine längere Serie ersetzt keinen fehlenden Besuch, auch wenn ihre Minuten reichen. Eine Doppelbesetzung (dieselbe Serie mit zwei Kräften) MUST als ein Besuch mit ihrer Dauer zählen; braucht der Kunde zwei Kräfte, MUST nur eine Doppelbesetzung mit beiden Kräften zählen und eine Serie mit einer Kraft nicht. Einzelne Besuche ohne Serie und Abwesenheiten MUST die Deckung nicht ändern. Die Liste MUST je Kunde geplante und benötigte Besuche und Minuten je Woche zeigen und eine fehlende Dauer kennzeichnen. Sie MUST nach dem Anlegen, Ändern oder Beenden einer Serie den neuen Stand zeigen.

#### Scenario: Ungeplanter Kunde erscheint

- **WHEN** Nicole nach Matthias' Import den offenen Bedarf öffnet und für Renate Lange noch keine Serie besteht
- **THEN** steht Renate Lange in der Liste mit „0 von 2 Besuchen, 0 von 180 Minuten je Woche“

#### Scenario: 14-tägiger Bedarf zählt halb

- **WHEN** Werner Müller „14-tägig, je 180 Minuten“ braucht und Nicole für ihn eine 14-tägige Serie über 180 Minuten angelegt hat
- **THEN** fehlt Werner Müller im offenen Bedarf, in der Woche, in der die Serie läuft, und in der Woche dazwischen

#### Scenario: Teilweise gedeckter Bedarf

- **WHEN** Renate Lange „wöchentlich 2x, je 90 Minuten“ braucht und nur eine wöchentliche Serie über 90 Minuten hat
- **THEN** steht sie im offenen Bedarf mit „1 von 2 Besuchen, 90 von 180 Minuten je Woche“

#### Scenario: Zu kurze Serie

- **WHEN** Helga Schneider „wöchentlich 1x, je 120 Minuten“ braucht und ihre einzige Serie 90 Minuten dauert
- **THEN** steht sie im offenen Bedarf mit „1 von 1 Besuch, 90 von 120 Minuten je Woche“

#### Scenario: Liste aktualisiert sich

- **WHEN** Nicole für Renate Lange eine zweite wöchentliche Serie über 90 Minuten anlegt und danach die erste zum Monatsende beendet
- **THEN** verschwindet Renate Lange sofort aus dem offenen Bedarf und erscheint wieder, sobald Nicole eine Woche nach dem Monatsende wählt

#### Scenario: Bedarf ohne Dauer

- **WHEN** Hans Becker „14-tägig“ ohne Dauer braucht und keine Serie hat
- **THEN** steht er im offenen Bedarf mit „0 von 0,5 Besuchen je Woche“ und dem Hinweis „Dauer fehlt“

#### Scenario: Inaktive Kunden fehlen

- **WHEN** Gerda Schmidt einen Bedarf hat, aber pausiert ist, und Nicole den offenen Bedarf öffnet
- **THEN** fehlt Gerda Schmidt in der Liste

#### Scenario: Eine lange Serie ersetzt keine zwei Besuche

- **WHEN** Renate Lange „wöchentlich 2x, je 90 Minuten“ braucht und nur eine wöchentliche Serie über 180 Minuten hat
- **THEN** steht sie im offenen Bedarf mit „1 von 2 Besuchen, 180 von 180 Minuten je Woche“

#### Scenario: Werktage decken keinen täglichen Bedarf

- **WHEN** Werner Müller „täglich, je 30 Minuten“ braucht und eine Serie „jeden Werktag“ über 30 Minuten hat
- **THEN** steht er im offenen Bedarf mit „5 von 7 Besuchen, 150 von 210 Minuten je Woche“

#### Scenario: Jeden dritten Tag und monatlich umgerechnet

- **WHEN** Frau Meier „jeden 3. Tag, je 60 Minuten“ und Hans Becker „monatlich am 1. Mo, je 120 Minuten“ braucht und keiner eine Serie hat
- **THEN** steht Frau Meier mit „0 von 2,33 Besuchen, 0 von 140 Minuten je Woche“ und Hans Becker mit „0 von 0,23 Besuchen, 0 von 27,69 Minuten je Woche“ in der Liste

#### Scenario: Gleiches Muster deckt den Bedarf

- **WHEN** Werner Müller „jeden Werktag, nicht an Feiertagen, je 30 Minuten“ braucht und Nicole eine Serie „jeden Werktag“ über 30 Minuten ohne die Feiertagsoption anlegt
- **THEN** fehlt Werner Müller im offenen Bedarf, auch in der Woche ab 29. März 2027 mit dem Ostermontag

### Requirement: Bedarf in Serien einplanen

Nicole SHALL aus dem offenen Bedarf eines Kunden Serien anlegen, indem sie Betreuungskraft, Leistung, Beginn, das erste Datum und bei wöchentlichem Bedarf die Wochentage wählt. Nahbar MUST dafür Betreuungskräfte vorschlagen: zuerst bevorzugte, dann solche, die schon beim Kunden waren, dann die übrigen; ausgeschlossene nie, und solche mit einem harten Konflikt an einem Tag der Serien nicht. Die Serien MUST den Rhythmus des Bedarfs übernehmen, einschließlich „Nicht an Feiertagen“, und ihr Ende MUST Beginn plus Dauer sein; ohne Dauer MUST Nicole das Ende angeben. Für einen wöchentlichen Bedarf MUST Nahbar je gewähltem Wochentag eine Serie mit dem Intervall des Bedarfs anlegen; die Wunschtage SHALL vorausgewählt sein, Nicole MUST höchstens so viele Wochentage wählen, wie Besuche fehlen, und ab jeder 2. Woche die Startwoche. Für einen täglichen oder monatlichen Bedarf MUST Nahbar genau eine Serie mit dem Muster des Bedarfs anlegen. Nahbar MUST alle gewählten Serien gemeinsam anlegen oder bei einem harten Konflikt keine, und SHALL weiche Warnungen nennen. Nahbar MUST nie selbst einen Wochentag, eine Uhrzeit oder eine Betreuungskraft festlegen; vorausgewählte Wunschtage legt Nahbar erst mit Nicoles Bestätigung an.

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

## ADDED Requirements

### Requirement: Bestehender Bedarf und Import nach der Umstellung

Ein vor der Umstellung erfasster Bedarf MUST unverändert bleiben: „wöchentlich nx“ wird jede Woche mit n Besuchen ohne Wunschtage, „14-tägig“ jede 2. Woche mit einem Besuch. Der Kundenimport MUST weiter genau die heutigen Schreibweisen lesen und auf diese beiden Formen abbilden.

#### Scenario: Bedarf nach dem Einspielen

- **WHEN** die Änderung `planungsrhythmus-bedarf` eingespielt wird und Matthias die Kundenseiten von Renate Lange („wöchentlich 2x, je 90 Minuten“) und Werner Müller („14-tägig, je 180 Minuten“) öffnet
- **THEN** zeigen beide denselben Text wie vorher, und der offene Bedarf rechnet für beide wie vorher

#### Scenario: Import bildet auf das neue Muster ab

- **WHEN** Matthias eine Kundenliste mit „zweimal wöchentlich“ und „alle 14 Tage“ importiert und danach den Bedarf-Dialog öffnet
- **THEN** zeigt der Dialog „Wöchentlich, jede Woche, 2 Besuche“ bzw. „Wöchentlich, jede 2. Woche, 1 Besuch“

### Requirement: Bedarf-Dialog mit Mustern

Der Dialog für den Betreuungsbedarf MUST dieselben Musterarten wie der Serien-Dialog anbieten (Wöchentlich, Täglich, Monatlich) und zusätzlich „Nach Bedarf“ und „Kein Rhythmus“. Bei „Wöchentlich“ MUST er Intervall, Zahl der Besuche und optionale Wunschtage zeigen und eine abweichende Zahl von Wunschtagen vor dem Speichern melden. Er MUST bei 320 px und 1280 px bedienbar sein.

#### Scenario: Wunschtage passen nicht zur Zahl der Besuche

- **WHEN** Matthias im Bedarf-Dialog „wöchentlich, 2 Besuche“ wählt und drei Wunschtage ankreuzt
- **THEN** zeigt der Dialog am Feld „Bitte genau 2 Wunschtage wählen oder keine“, und Speichern bleibt ohne Wirkung
