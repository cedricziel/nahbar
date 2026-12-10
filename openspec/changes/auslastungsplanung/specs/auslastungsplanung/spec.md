## ADDED Requirements

### Requirement: Planungstafel je Kraft und Tag

Die Auslastung SHALL eine Planungstafel für das Wochenpaar A und B aus `zwei-wochen-planer` haben, mit einer Zeile je Kraft und je Woche einer Spalte je Tag von Montag bis Freitag. Jede Zelle MUST die Tour des Tages zeigen: die nicht abgesagten Einsätze nach Beginn, je mit Kunde, Dauer in Stunden und Uhrzeit. Ein 14-täglicher Einsatz MUST nur in der Woche stehen, in der er stattfindet. Tage mit genehmigter Abwesenheit MUST „abwesend“ ohne Grund zeigen, nicht verfügbare Wochentage „nicht verfügbar“.

#### Scenario: Tour eines Tages

- **WHEN** Petra montags eine wöchentliche Serie bei Frau Meier 10:15–12:15 und eine 14-tägige Serie bei Ilse Vogt 08:00–10:00 mit Startwoche ab 4. Januar 2027 hat und Nicole die Tafel für die Woche ab 4. Januar 2027 öffnet
- **THEN** zeigt Montag in Woche A (KW 1) „Ilse Vogt · 2,0 · 08:00–10:00“ vor „Frau Meier · 2,0 · 10:15–12:15“, und Montag in Woche B (KW 2) zeigt nur Frau Meier

#### Scenario: Abwesend und nicht verfügbar

- **WHEN** Petra vom 11. bis 15. Januar 2027 genehmigten Urlaub hat, Melanie freitags nicht verfügbar ist und den Planungshinweis „ganzer Tag“ trägt
- **THEN** sind Petras Tage in Woche B als „abwesend“ ohne Urlaubsangabe markiert, Melanies Freitage in beiden Wochen als „nicht verfügbar“, und Melanies Zeile zeigt „ganzer Tag“

### Requirement: Soll, Ist und Plus- und Minusstunden je Kraft

Jede Zeile der Tafel MUST das Soll (Wochenstunden der Kraft), das Ist je Woche als Summe der Stunden ihrer nicht abgesagten Einsätze dieser Woche und die Plus- und Minusstunden als (Ist A + Ist B) − 2 × Soll mit Vorzeichen zeigen, gefärbt als Ampel: grün von −1,0 bis +1,0 Stunden, gelb über +1,0 Stunden (Überstunden) und rot unter −1,0 Stunden (Minusstunden). Besuche am Samstag und Sonntag MUST im Ist und in den Plus- und Minusstunden zählen, auch wenn das Wochenende ausgeblendet ist.

#### Scenario: Plus- und Minusstunden über zwei Wochen

- **WHEN** Petra 20 Wochenstunden hat und in Woche A 18 und in Woche B 16 Stunden eingeplant sind, Sandra 10 Wochenstunden mit 11 und 10 eingeplanten Stunden hat und Jana 10 Wochenstunden mit 12 und 10 eingeplanten Stunden
- **THEN** zeigt die Tafel für Petra Soll 20, Ist A 18, Ist B 16 und „−6,0 Std.“ in Rot, und für Sandra Soll 10, Ist A 11, Ist B 10 und „+1,0 Std.“ in Grün, und für Jana „+2,0 Std.“ in Gelb

#### Scenario: Wochenendbesuche zählen mit

- **WHEN** Melanie 10 Wochenstunden hat, in Woche A von Montag bis Freitag 8 Stunden und am Samstag eine Serie über 3 Stunden, in Woche B 9 Stunden, und das Wochenende ausgeblendet ist
- **THEN** zeigt die Tafel für Melanie Ist A 11, Ist B 9 und „0,0 Std.“, und sie meldet „1 Besuch am Wochenende ausgeblendet“

### Requirement: Verfügbarkeit und Höchststunden je Kraft

Nahbar SHALL je Kraft die Wochentage führen, an denen sie nicht verfügbar ist, dazu einen Planungshinweis mit höchstens 80 Zeichen und optional Höchststunden je Woche. Ändern darf sie nur, wer Mitarbeitende bearbeiten darf. Höchststunden unter den Wochenstunden MUST Nahbar mit dem Hinweis „Höchststunden dürfen nicht unter den Wochenstunden liegen“ ablehnen. Liegt das Ist einer Woche über den Höchststunden, MUST die Tafel diese Woche mit „über Höchststunden“ kennzeichnen.

#### Scenario: Verfügbarkeit erfassen

- **WHEN** Matthias bei Melanie (10 Wochenstunden) „nicht verfügbar: Freitag“, den Hinweis „ganzer Tag“ und Höchststunden 12 speichert
- **THEN** zeigt Melanies Seite die drei Angaben, der Änderungsverlauf nennt Matthias und die geänderten Werte, und die Tafel markiert Melanies Freitage als „nicht verfügbar“

#### Scenario: Höchststunden unter den Wochenstunden

- **WHEN** Matthias bei Melanie (10 Wochenstunden) Höchststunden 8 speichern will
- **THEN** lehnt Nahbar das mit dem Hinweis „Höchststunden dürfen nicht unter den Wochenstunden liegen“ ab, und die Angaben bleiben unverändert

#### Scenario: Über Höchststunden

- **WHEN** Melanie Höchststunden 12 hat und in Woche A 13 Stunden eingeplant sind
- **THEN** kennzeichnet die Tafel Melanies Woche A mit „über Höchststunden“ und Woche B nicht

### Requirement: Offener Bedarf als Karten

Die Tafel SHALL links je ungedecktem Bedarfseinsatz aus dem offenen Bedarf eine Karte zeigen, mit Kunde, Bezeichnung des Bedarfseinsatzes, Rhythmus, Dauer, Wunschzeit, Stammkraft und Ort des Kunden. Gedeckt und ungedeckt MUST nach den Regeln aus `betreuungsbedarf` für Woche A gelten. Karten mit Rhythmus „wöchentlich“ oder „14-tägig“ MUST sich ziehen lassen. Karten mit anderem Rhythmus MUST statt dessen „Einplanen“ anbieten, das die bestehende Planung des Bedarfseinsatzes öffnet.

#### Scenario: Karte eines offenen Bedarfseinsatzes

- **WHEN** Helga Schneider aus Neuss den Bedarfseinsatz „vormittags“ hat (wöchentlich 1x, 120 Minuten, 10:00–13:00, ohne Stammkraft) und noch keine Serie
- **THEN** zeigt die Tafel die ziehbare Karte „Helga Schneider · vormittags · wöchentlich 1x · 2,0 Std. · 10:00–13:00 · Neuss“ mit „0 von 1 Besuchen“

#### Scenario: Täglicher Bedarf wird nicht gezogen

- **WHEN** Frau Meier den offenen Bedarfseinsatz „abends“ mit „täglich“ hat
- **THEN** ist ihre Karte nicht ziehbar und bietet „Einplanen“, das die Planung für „abends“ öffnet

### Requirement: Karte in eine Zelle ziehen legt eine Serie an

Legt Nicole eine Bedarfskarte in einer Zelle ab, SHALL Nahbar nach Bestätigung eine Serie dieser Kraft an diesem Wochentag für den Bedarfseinsatz anlegen. Der Rhythmus MUST wählbar und aus dem Bedarf vorgewählt sein: „Woche A+B“ ist wöchentlich, „nur diese Woche“ 14-tägig mit der Woche der Zelle als Startwoche. Die Uhrzeit MUST der feste Beginn des Bedarfseinsatzes sein, sonst die früheste Lücke der Tour im Zeitfenster (ohne Zeit 08:00–18:00), die samt Fahrweg passt. Ist, Plus- und Minusstunden und offener Bedarf MUST sich ohne Neuladen der Tafel ändern.

#### Scenario: Wöchentlich in Woche A und B

- **WHEN** Petra (20 Wochenstunden, Ist A und B je 17) dienstags 08:00–10:00 bei Frau Meier ist, Frau Meier 15 Fahrminuten von Helga Schneider entfernt wohnt und Nicole am 4. Januar 2027 die Karte „Helga Schneider · vormittags“ auf Petras Dienstag in Woche A legt, „Woche A+B“ belässt und bestätigt
- **THEN** legt Nahbar eine wöchentliche Serie dienstags 10:15–12:15 mit Petra ab 5. Januar 2027 an, die „vormittags“ zugeordnet ist, die Karte verschwindet, und Petras Zeile zeigt Ist A 19, Ist B 19 und „−2,0 Std.“ statt „−6,0 Std.“

#### Scenario: 14-tägig in der gewählten Woche

- **WHEN** Otto Brandt den Bedarfseinsatz „Einsatz 1“ (14-tägig, 180 Minuten, ohne Zeit) hat, Sandras Donnerstag leer ist und Nicole die Karte auf Sandras Donnerstag in Woche B legt und bestätigt
- **THEN** legt Nahbar eine 14-tägige Serie donnerstags 08:00–11:00 mit Startwoche ab 11. Januar 2027 an, Sandras Ist B steigt um 3,0, Ist A bleibt gleich, und die Karte verschwindet

#### Scenario: Wöchentlicher Bedarf nur in einer Woche

- **WHEN** Nicole die Karte „Helga Schneider · vormittags“ (wöchentlich 1x) auf Petras Dienstag in Woche A legt, „nur diese Woche“ wählt und bestätigt
- **THEN** legt Nahbar eine 14-tägige Serie mit Startwoche ab 4. Januar 2027 an, und die Karte bleibt mit „0,5 von 1 Besuchen“ stehen

### Requirement: Konfliktprüfung beim Ablegen

Eine Überschneidung mit einem Einsatz der Kraft, ein Austritt oder ein nicht aktiver Kunde MUST das Ablegen einer Karte verhindern. Ein Ausschluss beim Kunden, eine Abwesenheit, das Ende einer Befristung, eine fehlende Verfügbarkeit, überschrittene Wochen- oder Höchststunden und eine fehlende Qualifikation MUST als Warnung erscheinen; dann legt erst „Trotzdem anlegen“ die Serie an.

#### Scenario: Überschneidung verhindert das Anlegen

- **WHEN** Otto Brandt den Bedarfseinsatz „morgens“ mit Beginn 09:00 und 60 Minuten hat, Petra mittwochs 08:30–10:00 schon eingeplant ist und Nicole die Karte auf Petras Mittwoch legt
- **THEN** ist das Ablegen gesperrt mit „Petra ist um 09:00 schon eingeplant“, Nahbar legt keine Serie an, und die Karte bleibt stehen

#### Scenario: Ausgeschlossene Kraft

- **WHEN** Helga Schneider Kathrin ausschließt und Nicole die Karte „Helga Schneider · vormittags“ auf Kathrins Dienstag legt
- **THEN** zeigt die Bestätigung die Warnung „Der Kunde möchte diese Betreuungskraft nicht“ und legt erst nach „Trotzdem anlegen“ die Serie an

#### Scenario: Befristung und Abwesenheit

- **WHEN** Sandras Befristung am 31. März 2027 endet, sie vom 11. bis 15. Januar 2027 genehmigten Urlaub hat und Nicole eine Karte auf Sandras Dienstag in Woche A mit „Woche A+B“ legt
- **THEN** zeigt die Bestätigung die Warnungen „Die Befristung von Sandra endet am 31.03.2027“ und „Sandra ist vom 11.01. bis 15.01.2027 abwesend“, und erst „Trotzdem anlegen“ legt die Serie an

### Requirement: Eintrag einer Serie verschieben

Zieht Nicole einen Einsatz einer Serie in eine andere Zelle, SHALL Nahbar die Serie ab einem gewählten Datum umplanen: Die bisherige Serie endet am Vortag, eine neue mit Kraft, Wochentag und Woche der Zielzelle beginnt an diesem Datum, sonst unverändert. Das Datum MUST frühestens heute sein, und Einsätze davor MUST unverändert bleiben. Für das Ziel MUST die Konfliktprüfung beim Ablegen gelten. Einzeleinsätze ohne Serie MUST sich auf der Tafel nicht verschieben lassen.

#### Scenario: Ab einem Datum zu einer anderen Kraft

- **WHEN** Petra dienstags eine wöchentliche Serie bei Frau Meier 08:00–10:00 hat, ihr Einsatz am 5. Januar 2027 abgeschlossen ist und Nicole am 10. Januar 2027 den Eintrag auf Sandras Mittwoch zieht und „ab 18. Januar 2027“ bestätigt
- **THEN** endet Petras Serie am 17. Januar 2027, Sandra hat ab 18. Januar 2027 eine wöchentliche Serie mittwochs 08:00–10:00 bei Frau Meier, und die Einsätze vom 5. und 12. Januar 2027 gehören unverändert Petra

#### Scenario: 14-tägig in die andere Woche

- **WHEN** Nicole am 6. Januar 2027 Petras 14-tägigen Eintrag bei Ilse Vogt (Startwoche ab 4. Januar 2027) von Montag in Woche A auf Montag in Woche B zieht, „ab 11. Januar 2027“ bestätigt und danach das Wochenpaar ab 18. Januar 2027 öffnet
- **THEN** bleibt der Einsatz vom 4. Januar 2027 bei Petra, die Serie läuft ab 11. Januar 2027 mit Startwoche KW 2, und im Paar KW 3/KW 4 steht der Eintrag nur im Montag von Woche B, mit 2,0 weniger in Ist A und 2,0 mehr in Ist B bei gleichen Plus- und Minusstunden

#### Scenario: Datum in der Vergangenheit

- **WHEN** Nicole am 10. Januar 2027 einen Eintrag verschieben will und „ab 4. Januar 2027“ wählt
- **THEN** lehnt Nahbar das mit dem Hinweis „Das Datum muss nach dem Beginn der aktiven Serie, innerhalb ihrer Laufzeit und nicht in der Vergangenheit liegen.“ ab, und die Serie bleibt unverändert

### Requirement: Vorschläge nach Zeit und Weg

Nimmt Nicole eine Bedarfskarte auf, SHALL Nahbar jede Zelle der Tafel bewerten. Jede vorgeschlagene Zelle MUST ihre Gründe nennen: Stammkraft, bevorzugt, die passende Uhrzeit („passt 10:15–12:15“), den Umweg („+4 km Umweg“), die Reststunden bis zum Soll („3 Std. bis Soll“) und frühere Einsätze beim Kunden. Der Umweg ist die Mehrstrecke zwischen vorigem und nächstem Halt der Tour. Fehlt eine Position, MUST der Grund „Weg unbekannt“ lauten. Ausgeschlossene Kräfte, nicht verfügbare Wochentage, Zellen mit Konflikt und Zellen ohne passende Lücke MUST NOT vorgeschlagen werden.

#### Scenario: Vorschläge mit Gründen

- **WHEN** Petra (20 Wochenstunden, Ist A und B je 17) dienstags 08:00–10:00 bei Frau Meier ist, die Strecken Frau Meier–Helga Schneider 6 km, Helga Schneider–Petras Wohnort 5 km und Frau Meier–Petras Wohnort 7 km betragen, Sandras dienstags freier Tag 14 km Umweg bedeutet und Nicole die Karte „Helga Schneider · vormittags“ aufnimmt
- **THEN** sind die ersten beiden Vorschläge Petras Dienstag in Woche A und in Woche B, je mit „passt 10:15–12:15“, „+4 km Umweg“ und „3 Std. bis Soll“, und Sandras Dienstag steht dahinter mit „+14 km Umweg“

#### Scenario: Weg unbekannt

- **WHEN** für Helga Schneider keine Position gespeichert ist und Nicole ihre Karte aufnimmt
- **THEN** nennen die Vorschläge statt eines Umwegs „Weg unbekannt“ und sind nach Reststunden bis Soll geordnet

#### Scenario: Ausgeschlossen, nicht verfügbar oder belegt

- **WHEN** Helga Schneider Kathrin ausschließt, Melanie freitags nicht verfügbar ist, Claudia mittwochs von 08:00 bis 18:00 eingeplant ist und Matthias die Karte „Helga Schneider · vormittags“ aufnimmt
- **THEN** enthalten die Vorschläge keine Zelle von Kathrin, keinen Freitag von Melanie und keinen Mittwoch von Claudia, und Claudias Mittwoch nennt als Grund der Sperre „kein freies Zeitfenster zwischen 10:00 und 13:00“

### Requirement: Reihenfolge der Vorschläge

Die Vorschläge MUST so geordnet sein: Stammkraft, dann bevorzugte Kräfte, dann die übrigen; innerhalb dieser Gruppen Zellen ohne Warnung vor Zellen mit Warnung, dann weniger Umweg, dann mehr Reststunden bis Soll, dann mehr frühere Einsätze beim Kunden. Teamleitungen MUST nur Kräfte ihres Teams vorgeschlagen bekommen. Die Vorschläge MUST bei 30 Kräften und zehn Tagen in unter einer Sekunde vorliegen.

#### Scenario: Stammkraft zuerst

- **WHEN** der Bedarfseinsatz „vormittags“ von Helga Schneider die Stammkraft Sandra hat und Petra den kleineren Umweg hätte
- **THEN** steht Sandras beste Zelle an erster Stelle mit dem Grund „Stammkraft“, vor Petras Zellen

#### Scenario: Über dem Soll nachrangig

- **WHEN** Claudia (20 Wochenstunden) in beiden Wochen 20 Stunden eingeplant hat, dienstags eine passende Lücke mit 2 km Umweg hat, Petras Dienstag 4 km Umweg bedeutet und Matthias die Karte „Helga Schneider · vormittags“ aufnimmt
- **THEN** steht Petras Dienstag vor Claudias Dienstag, und Claudias Zelle trägt eine Warnung zu den Wochenstunden

#### Scenario: Teamleitung bekommt ihr Team vorgeschlagen

- **WHEN** Petra und Sandra in Nicoles Team A sind, Claudia in Team B, und zuerst Nicole, dann Matthias die Karte „Helga Schneider · vormittags“ aufnimmt
- **THEN** nennen Nicoles Vorschläge nur Zellen von Petra und Sandra, und Matthias' Vorschläge auch Zellen von Claudia

#### Scenario: Antwortzeit bei voller Tafel

- **WHEN** die Tafel 30 Kräfte mit je drei Einsätzen an jedem der zehn Werktage zeigt und Nicole eine Karte aufnimmt
- **THEN** liegen die Vorschläge für alle Zellen in unter einer Sekunde vor

### Requirement: Rechte auf der Planungstafel

Die Planungstafel SHALL sehen, wer den Dienstplan sehen darf. Planen auf der Tafel MUST nur, wer den Dienstplan bearbeiten darf, und eine Teamleitung MUST nur in Zeilen der Kräfte ihres Teams Karten ablegen oder Einträge verschieben. Betreuungskräfte MUST die Tafel weder in der Navigation sehen noch über die API abrufen.

#### Scenario: Betreuungskraft ohne Zugriff

- **WHEN** Petra als Betreuungskraft die Planungstafel oder ihre Vorschläge über die API abruft
- **THEN** antwortet die API mit 403, und Petras Navigation enthält keine Planungstafel

#### Scenario: Teamleitung plant nur ihr Team

- **WHEN** Nicole (Team A) eine Karte auf Claudias Dienstag (Team B) ablegen will
- **THEN** ist Claudias Zeile für Nicole nicht als Ziel markiert, die API lehnt das Anlegen mit 403 ab, und es entsteht keine Serie

#### Scenario: Matthias plant alle Teams

- **WHEN** Matthias die Karte „Helga Schneider · vormittags“ auf Claudias Dienstag (Team B) legt und bestätigt
- **THEN** legt Nahbar die Serie mit Claudia an

### Requirement: Bedienung der Tafel

Die Tafel SHALL eine eigene Seite unter der Auslastung sein und ab 1280 Pixeln Breite Bedarfsliste und Tafel nebeneinander zeigen. Samstag und Sonntag MUST erst nach dem Schalter „Wochenende anzeigen“ erscheinen, der anfangs aus ist. Beim Aufnehmen einer Karte MUST die Tafel die besten fünf Zellen nummeriert hervorheben und ihre Gründe zeigen. Karten und Zellen MUST sich auch ohne Ziehen auswählen lassen.

#### Scenario: Karte in die vorgeschlagene Zelle ziehen

- **WHEN** Nicole bei 1280 Pixeln Breite die Karte „Helga Schneider · vormittags“ aufnimmt, auf die mit „1“ markierte Zelle Petra, Dienstag, Woche A zieht und bestätigt
- **THEN** steht „Helga Schneider · 2,0 · 10:15–12:15“ in Petras Dienstag in Woche A und B, die Karte ist aus der Liste verschwunden, und Petras Ist und Plus- und Minusstunden zeigen die neuen Werte

#### Scenario: Wochenende einblenden

- **WHEN** Melanie samstags einen Einsatz hat und Nicole die Tafel öffnet und danach „Wochenende anzeigen“ einschaltet
- **THEN** zeigt die Tafel zuerst nur Montag bis Freitag mit dem Hinweis „1 Besuch am Wochenende ausgeblendet“ und danach die Spalten Samstag und Sonntag mit Melanies Einsatz

### Requirement: Listenmodus auf schmalen Bildschirmen

Unter 1280 Pixeln Breite MUST die Seite einen Listenmodus ohne Ziehen zeigen: je Kraft eine Karte mit Soll, Ist, Plus- und Minusstunden und den Touren der gewählten Woche, und je Bedarfskarte „Einplanen“ mit den besten fünf Vorschlägen.

#### Scenario: Listenmodus auf schmalem Bildschirm

- **WHEN** Nicole die Tafel bei 1024 Pixeln Breite öffnet und bei „Helga Schneider · vormittags“ auf „Einplanen“ tippt
- **THEN** zeigt die Seite die Reiter „Kräfte“ und „Offener Bedarf“ ohne ziehbare Elemente, dazu die besten fünf Vorschläge wie „Petra · Di A · 10:15–12:15 · +4 km · 3 Std. bis Soll“, und ein Tipp auf einen Vorschlag führt zur Bestätigung
