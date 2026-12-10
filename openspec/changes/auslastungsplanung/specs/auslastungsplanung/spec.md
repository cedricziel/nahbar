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
