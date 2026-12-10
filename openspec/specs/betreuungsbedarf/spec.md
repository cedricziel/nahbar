# betreuungsbedarf Specification

## Purpose

Der Betreuungsbedarf hält fest, wie oft und wie lange ein Kunde betreut wird. Die Planung zeigt, wo die Serien den Bedarf noch nicht decken, und Nicole plant den Bedarf in Serien ein, ohne dass Nahbar selbst plant.

## Requirements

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

### Requirement: Betreuungsbedarf importieren

Der Kundenimport SHALL die Felder „Besuchsrhythmus“ und „Dauer je Besuch (Minuten)“ anbieten und Spalten mit diesen Namen oder üblichen Varianten von selbst zuordnen. Der Rhythmus MUST ohne Rücksicht auf Groß- und Kleinschreibung und zusätzliche Leerzeichen erkannt werden, mindestens in diesen Schreibweisen:

- wöchentlich mit einem Besuch: „wöchentlich 1x“, „1x wöchentlich“, „einmal wöchentlich“, „wöchentlich“;
- wöchentlich mit n Besuchen (2 bis 7): „wöchentlich nx“, „nx wöchentlich“, „nx pro Woche“ sowie „zweimal wöchentlich“ und „dreimal wöchentlich“;
- 14-tägig: „14-tägig“, „14tägig“, „vierzehntägig“, „alle 14 Tage“, „alle zwei Wochen“, „zweiwöchentlich“.

Die Dauer MUST als ganze Minutenzahl gelesen werden, auch mit dem Zusatz „Min.“ oder „Minuten“. Ein unbekannter Rhythmustext oder eine unplausible Dauer MUST in der Vorschau als Fehler dieser Zeile erscheinen, und der Import MUST dann nichts anlegen. Eine leere Zelle SHALL den jeweiligen Teil des Bedarfs leer lassen.

#### Scenario: Matthias' Kundenliste mit Bedarf

- **Story:** S19 AK1
- **WHEN** Matthias die Arbeitsmappe mit den Spalten „Besuchsrhythmus“ und „Dauer je Besuch (Minuten)“ hochlädt
- **THEN** ordnet die Vorschau beide Spalten von selbst zu, und nach dem Import hat Helga Schneider „wöchentlich 1x, je 120 Minuten“, Werner Müller „14-tägig, je 180 Minuten“ und Renate Lange „wöchentlich 2x, je 90 Minuten“

#### Scenario: Schreibweisen des Rhythmus

- **Story:** S19 AK1
- **WHEN** Matthias eine Kundenliste importiert, deren Zeilen „1x wöchentlich“, „zweimal wöchentlich“, „alle 14 Tage“ und „Vierzehntägig“ als Rhythmus tragen
- **THEN** erhalten die Kunden der Reihe nach „wöchentlich 1x“, „wöchentlich 2x“, „14-tägig“ und „14-tägig“

#### Scenario: Unbekannter Rhythmus

- **Story:** S19 AK4
- **WHEN** Matthias eine Kundenliste hochlädt, in der Zeile 4 den Rhythmus „monatlich“ trägt
- **THEN** meldet die Vorschau für Zeile 4 in der Spalte „Besuchsrhythmus“ den Fehler „Unbekannter Besuchsrhythmus „monatlich““, und der Import legt keinen einzigen Kunden an

#### Scenario: Unplausible Dauer im Import

- **Story:** S19 AK4
- **WHEN** Matthias eine Kundenliste hochlädt, in der Zeile 6 die Dauer „5“ trägt
- **THEN** meldet die Vorschau für Zeile 6 den Fehler „Die Dauer je Besuch muss zwischen 15 und 600 Minuten liegen“, und der Import legt nichts an

#### Scenario: Fehlende Angaben im Import

- **Story:** S19 AK1
- **WHEN** Matthias eine Kundenliste importiert, in der bei einem Kunden die Dauer und bei einem anderen der Rhythmus leer ist
- **THEN** importiert Nahbar beide Kunden, der erste hat nur einen Rhythmus, der zweite nur eine Dauer, und beide Kundenseiten kennzeichnen die fehlende Angabe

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

### Requirement: Berechtigungen für den Betreuungsbedarf

Den Bedarf eines Kunden MUST sehen dürfen, wer den Kunden sehen darf. Ändern MUST dürfen, wer Kunden bearbeiten oder den Dienstplan bearbeiten darf. Den offenen Bedarf MUST sehen dürfen, wer den Dienstplan sehen darf; Serien daraus anlegen nur, wer den Dienstplan bearbeiten darf, und eine Teamleitung nur mit Betreuungskräften ihres Teams. Eine Kundin SHALL ihren eigenen Bedarf sehen, aber nicht ändern dürfen.

#### Scenario: Teamleitung pflegt den Bedarf

- **WHEN** Nicole bei Renate Lange die Dauer auf 120 Minuten ändert
- **THEN** speichert Nahbar die Änderung, obwohl Nicole die übrigen Kundendaten nicht bearbeiten darf

#### Scenario: Betreuungskraft ohne Zugriff

- **WHEN** Petra den offenen Bedarf abruft oder den Bedarf von Frau Meier ändern will
- **THEN** lehnt Nahbar beides ab

#### Scenario: Kundin sieht ihren Bedarf

- **WHEN** Frau Meier ihre Kundendaten abruft und danach ihren Bedarf ändern will
- **THEN** enthalten ihre Kundendaten ihren Bedarf, und die Änderung lehnt Nahbar ab

#### Scenario: Teamleitung plant nur ihr Team ein

- **WHEN** Nicole im offenen Bedarf eine Betreuungskraft aus einem anderen Team wählt
- **THEN** fehlt diese Betreuungskraft schon in den Vorschlägen, und das Anlegen lehnt Nahbar ab

### Requirement: Leistungsart am Betreuungsbedarf

Der Betreuungsbedarf eines Kunden SHALL eine optionale Leistungsart aus dem Leistungskatalog des Mandanten haben können. Beim Speichern MUST die Leistungsart eine aktive Leistung des Mandanten sein. Die Kundenseite MUST sie mit dem Bedarf zeigen, etwa „wöchentlich 2x, je 90 Minuten, Alltagsbegleitung“; ist die Leistung inzwischen inaktiv, MUST sie mit dem Zusatz „inaktiv“ erscheinen. Der Kundenimport SHALL das Feld „Leistungsart“ anbieten und Spalten namens „Leistungsart“, „Leistung“, „Betreuungsart“ oder „Art der Betreuung“ von selbst zuordnen; er MUST Name oder Kürzel einer Leistung ohne Rücksicht auf Groß- und Kleinschreibung erkennen, eine unbekannte Leistungsart als Fehler der Zeile melden und dann nichts anlegen, und eine leere Zelle als „nicht erfasst“ lesen. Serien, die aus dem Bedarf entstehen, MUST die Leistungsart des Bedarfs übernehmen, wenn Nicole keine andere wählt; fehlt sie am Bedarf oder ist sie inaktiv, MUST Nicole eine aktive Leistung wählen. Eine spätere Änderung der Leistungsart am Bedarf MUST bestehende Serien nicht ändern. Jede Änderung SHALL im Änderungsverlauf des Kunden stehen.

#### Scenario: Leistungsart erfassen

- **WHEN** Matthias bei Frau Meier zum Bedarf „wöchentlich 2x, je 90 Minuten“ die Leistungsart „Alltagsbegleitung“ wählt und speichert
- **THEN** zeigt ihre Kundenseite „wöchentlich 2x, je 90 Minuten, Alltagsbegleitung“, und der Änderungsverlauf nennt die neue Leistungsart

#### Scenario: Leistungsart nachpflegen und entfernen

- **WHEN** Nicole bei Renate Lange, deren Bedarf ohne Leistungsart importiert wurde, „Hauswirtschaft“ nachträgt und die Leistungsart später wieder leert
- **THEN** zeigt die Kundenseite zuerst „…, Hauswirtschaft“ und danach den Bedarf ohne Leistungsart, Rhythmus und Dauer bleiben unverändert

#### Scenario: Nur Leistungen des Katalogs

- **WHEN** Matthias für Frau Meier eine inaktive Leistung oder die Leistung eines anderen Mandanten als Leistungsart speichern will
- **THEN** lehnt Nahbar die Eingabe mit dem Hinweis „Bitte eine aktive Leistung aus dem Katalog wählen“ ab und behält den bisherigen Bedarf

#### Scenario: Leistungsart importieren

- **WHEN** Matthias eine Kundenliste mit den Spalten „Besuchsrhythmus“, „Dauer je Besuch (Minuten)“ und „Leistung“ importiert, in der Zeilen „Alltagsbegleitung“, „hauswirtschaft“, das Kürzel „EB“ und eine leere Zelle stehen
- **THEN** ordnet die Vorschau „Leistung“ dem Feld „Leistungsart“ zu, und die Kunden erhalten der Reihe nach Alltagsbegleitung, Hauswirtschaft, Einzelbetreuung und keine Leistungsart

#### Scenario: Unbekannte Leistungsart im Import

- **WHEN** Matthias eine Kundenliste hochlädt, in der Zeile 5 die Leistungsart „Gartenpflege“ trägt, die der Katalog nicht kennt
- **THEN** meldet die Vorschau für Zeile 5 in der Spalte „Leistungsart“ den Fehler „Leistungsart „Gartenpflege“ nicht gefunden“, und der Import legt keinen Kunden an

#### Scenario: Serien übernehmen die Leistungsart

- **WHEN** Nicole für Renate Lange („wöchentlich 2x, je 90 Minuten, Alltagsbegleitung“) im offenen Bedarf Petra, Montag und Donnerstag 10:00 wählt, ohne die Leistung anzufassen
- **THEN** ist „Alltagsbegleitung“ vorausgewählt, und beide Serien tragen die Leistung Alltagsbegleitung

#### Scenario: Abweichende Leistung beim Einplanen

- **WHEN** Nicole für Renate Lange mit Bedarf „Alltagsbegleitung“ den Montag mit der Leistung „Hauswirtschaft“ einplant
- **THEN** trägt die Serie am Montag Hauswirtschaft, der Bedarf bleibt bei Alltagsbegleitung, und Renate Lange fehlt danach noch ein Besuch je Woche

#### Scenario: Einplanen ohne Leistungsart am Bedarf

- **WHEN** Nicole für Helga Schneider, deren Bedarf keine Leistungsart hat, einen Wochentag einplanen will, ohne eine Leistung zu wählen
- **THEN** lehnt Nahbar das mit dem Hinweis „Bitte eine Leistung wählen“ ab und legt keine Serie an

#### Scenario: Inaktive Leistungsart am Bedarf

- **WHEN** Matthias die Leistung „Alltagsbegleitung“ im Katalog deaktiviert und Nicole danach den Bedarf von Renate Lange öffnet und einplant
- **THEN** zeigt die Kundenseite „Alltagsbegleitung (inaktiv)“, die Planungsseite wählt keine Leistung vor, und Nicole muss eine aktive Leistung wählen

#### Scenario: Leistungsart im offenen Bedarf

- **WHEN** Nicole den offenen Bedarf öffnet und nach der Leistungsart „Alltagsbegleitung“ filtert
- **THEN** zeigt die Tabelle nur offene Kunden mit dieser Leistungsart, und der Export enthält die Spalte „Leistungsart“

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
