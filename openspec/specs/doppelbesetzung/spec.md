# doppelbesetzung Specification

## Purpose

Ein Besuch oder eine Serie kann zwei Betreuungskräfte zugleich brauchen. Beide werden geplant, geprüft, informiert, abgerechnet und erstattet, jede für sich.

## Requirements

### Requirement: Bedarf mit zwei Kräften

Der Betreuungsbedarf eines Kunden SHALL die Angabe „braucht 2 Kräfte“ haben können, vorgegeben ist eine Kraft. Die Kundenseite MUST sie mit dem Bedarf zeigen, etwa „wöchentlich 1x, je 120 Minuten, 2 Kräfte“. Ändern darf sie, wer den Bedarf ändern darf, und jede Änderung SHALL im Änderungsverlauf stehen.

#### Scenario: Bedarf mit zwei Kräften erfassen

- **WHEN** Matthias bei Herrn Krause zum Bedarf „wöchentlich 1x, je 120 Minuten“ „braucht 2 Kräfte“ anhakt und speichert
- **THEN** zeigt die Kundenseite „wöchentlich 1x, je 120 Minuten, 2 Kräfte“, und der Änderungsverlauf nennt die Änderung

### Requirement: Doppelbesetzte Serien

Eine Serie SHALL mit zwei verschiedenen Betreuungskräften angelegt werden können (Doppelbesetzung). Kunde, Leistung, Wochentag, Uhrzeit, Rhythmus, Startwoche und Gültigkeit MUST für beide Kräfte gleich sein; eine Änderung dieser Angaben MUST für beide gelten. Die Kraft MUST je Platz einzeln tauschbar sein. Die Konfliktprüfung MUST für jede Kraft einzeln laufen: Ein harter Konflikt einer Kraft MUST das Anlegen oder Ändern für beide verhindern und die betroffene Kraft nennen; weiche Warnungen MUST je Kraft genannt werden. Fällt eine Kraft weg, MUST die verbleibende Serie als „2. Kraft fehlt“ gekennzeichnet bleiben, bis eine zweite Kraft eingetragen oder die Doppelbesetzung aufgehoben ist. Wochenstunden und Auslastung MUST jeder Kraft die volle Dauer anrechnen.

#### Scenario: Serie mit zwei Kräften anlegen

- **WHEN** Nicole für Herrn Krause montags 10:00–12:00 ab 4. Januar 2027 eine Serie mit Petra und Sandra anlegt
- **THEN** steht die Serie im Dienstplan in Petras und in Sandras Zeile mit „2 Kräfte“ und dem Namen der jeweils anderen, und für beide entstehen am 4. Januar 2027 Einsätze von 10:00 bis 12:00

#### Scenario: Zweimal dieselbe Kraft

- **WHEN** Nicole für Herrn Krause eine Serie mit Petra als erster und zweiter Kraft anlegen will
- **THEN** lehnt Nahbar das mit dem Hinweis „Bitte zwei verschiedene Betreuungskräfte wählen“ ab

#### Scenario: Konfliktprüfung je Kraft

- **WHEN** Nicole für Herrn Krause montags 10:00–12:00 Petra und Sandra wählt und Sandra montags 11:00–12:00 schon eine Serie hat
- **THEN** legt Nahbar keine der beiden Serien an und nennt den Konflikt bei Sandra; Petra erhält keine Serie

#### Scenario: Gemeinsame Angaben ändern

- **WHEN** Nicole die Doppelbesetzung von Herrn Krause bei Petra auf 14:00–16:00 verlegt
- **THEN** läuft die Serie für Petra und für Sandra ab dann von 14:00 bis 16:00, und die künftigen Einsätze beider folgen

#### Scenario: Kraft einer Doppelbesetzung tauschen

- **WHEN** Nicole in der Doppelbesetzung von Herrn Krause Sandra durch Claudia ersetzt
- **THEN** führt die Serie Petra und Claudia, Petras Serie und Einsätze bleiben unverändert, und Claudia wird auf Konflikte geprüft

#### Scenario: Zweite Kraft fehlt

- **WHEN** Nicole Sandras Platz in der Doppelbesetzung von Herrn Krause beendet
- **THEN** bleibt Petras Serie mit der Kennzeichnung „2. Kraft fehlt“ im Dienstplan, und Herr Krause steht wieder im offenen Bedarf

#### Scenario: Arbeitszeit beider Kräfte

- **WHEN** Petra und Sandra die Doppelbesetzung von Herrn Krause montags 10:00–12:00 im Januar 2027 viermal leisten
- **THEN** rechnet die Auslastung Petra und Sandra je 8 Stunden an

### Requirement: Doppelbesetzung im Dienstplan

Der Dienstplan MUST eine doppelbesetzte Serie und ihre Einsätze bei jeder der beiden Kräfte mit dem Hinweis „2 Kräfte“ und dem Namen der anderen Kraft zeigen. Eine Doppelbesetzung mit nur einer Kraft MUST als „2. Kraft fehlt“ hervorgehoben sein.

#### Scenario: Doppelbesetzung im Dienstplan

- **WHEN** Nicole die Woche ab 4. Januar 2027 öffnet und Sandras Platz bei Herrn Krause am Donnerstag offen ist
- **THEN** zeigen Petras und Sandras Zeile am Montag „2 Kräfte“ mit dem Namen der anderen, und Petras Zeile am Donnerstag „2. Kraft fehlt“

### Requirement: Doppelbesetzten Bedarf einplanen

Braucht ein Kunde zwei Kräfte, MUST Nicole beim Einplanen aus dem offenen Bedarf zwei verschiedene Betreuungskräfte wählen; Nahbar MUST für beide Plätze Vorschläge nach denselben Regeln zeigen und die gewählte erste Kraft aus den Vorschlägen für die zweite herausnehmen. Nahbar MUST alle Serien beider Kräfte gemeinsam anlegen oder bei einem harten Konflikt keine.

#### Scenario: Doppelbesetzten Bedarf einplanen

- **WHEN** Nicole für Herrn Krause („wöchentlich 1x, je 120 Minuten, 2 Kräfte“) Petra und Sandra, Montag, Beginn 10:00 ab 4. Januar 2027 wählt
- **THEN** legt Nahbar eine doppelbesetzte Serie montags 10:00–12:00 mit Petra und Sandra an, und Herr Krause verschwindet aus dem offenen Bedarf

#### Scenario: Doppelbesetzter Bedarf mit nur einer Kraft

- **WHEN** Herr Krause zwei Kräfte braucht und nur eine wöchentliche Serie über 120 Minuten mit Petra allein hat
- **THEN** steht er im offenen Bedarf mit „0 von 1 Besuch mit 2 Kräften“

#### Scenario: Doppelbesetzung zählt einmal

- **WHEN** Frau Meier „wöchentlich 2x, je 90 Minuten“ mit einer Kraft braucht und eine doppelbesetzte Serie über 90 Minuten mit Petra und Sandra hat
- **THEN** steht sie im offenen Bedarf mit „1 von 2 Besuchen, 90 von 180 Minuten je Woche“

### Requirement: Doppelbesetzte Einsätze

Jede Kraft einer Doppelbesetzung MUST einen eigenen Einsatz haben, den sie selbst ein- und auscheckt und dokumentiert. Auch ein einzelner Einsatz SHALL nachträglich eine zweite Kraft bekommen können. Eine Vertretung oder Absage einer Kraft MUST nur ihren eigenen Einsatz betreffen; die andere Kraft MUST NOT als Vertretung vorgeschlagen werden. Eine Verschiebung MUST beide Einsätze gemeinsam verlegen. Eine Absage des Besuchs durch Kunde oder Büro MUST beide Einsätze absagen und beide Kräfte benachrichtigen.

#### Scenario: Zweite Kraft für einen einzelnen Einsatz

- **WHEN** Nicole dem Einsatz von Petra bei Herrn Krause am 7. Januar 2027 10:00–12:00 Sandra als zweite Kraft hinzufügt
- **THEN** hat Sandra am 7. Januar 2027 einen eigenen Einsatz 10:00–12:00 bei Herrn Krause, und beide Einsätze tragen „2 Kräfte“

#### Scenario: Vertretung für eine Kraft

- **WHEN** Sandra für den 11. Januar 2027 Urlaub hat und Nicole für ihren Einsatz bei Herrn Krause eine Vertretung sucht
- **THEN** fehlt Petra in den Vorschlägen, nach der Wahl von Claudia führt Claudia Sandras Einsatz, und Petras Einsatz bleibt unverändert

#### Scenario: Doppelbesetzten Einsatz verschieben

- **WHEN** Nicole den Einsatz von Petra bei Herrn Krause am 11. Januar 2027 auf 14:00–16:00 verschiebt
- **THEN** liegen Petras und Sandras Einsatz an diesem Tag von 14:00 bis 16:00, und beide Kräfte werden benachrichtigt

#### Scenario: Doppelbesetzten Einsatz absagen

- **WHEN** Herr Krause den Besuch am 18. Januar 2027 absagt und Nicole die Absage erfasst
- **THEN** sind Petras und Sandras Einsatz an diesem Tag abgesagt, und beide erhalten eine Benachrichtigung

### Requirement: Doppelbesetzung in der Feld-App

Die Feld-App MUST bei einem doppelbesetzten Einsatz im Tagesplan, in der Wochenübersicht und im Einsatzdetail die andere Kraft mit Namen zeigen, etwa „mit Sandra Koch“. Fehlt die zweite Kraft, MUST sie „2. Kraft fehlt“ zeigen. Check-in, Check-out, Unterschrift und Dokumentation MUST je Kraft unabhängig sein.

#### Scenario: Kollegin in der Feld-App

- **WHEN** Petra am 4. Januar 2027 ihren Tagesplan und den Einsatz bei Herrn Krause öffnet
- **THEN** zeigen Karte und Einsatzdetail „mit Sandra Koch“, und Sandra sieht an ihrem Einsatz „mit Petra Schulz“

#### Scenario: Jede Kraft checkt selbst ein

- **WHEN** Petra beim Einsatz bei Herrn Krause um 10:02 eincheckt und Sandra um 10:10
- **THEN** hat jeder der beiden Einsätze seine eigene Check-in-Zeit, und Sandras Einsatz bleibt bis 10:10 ungestartet

### Requirement: Abrechnung der Doppelbesetzung

Ein doppelbesetzter Besuch MUST dem Kunden für jede Kraft mit ihrer eigenen abrechenbaren Zeit berechnet werden, also bei zwei vollen Einsätzen mit der doppelten Zeit. Die Rechnung MUST doppelbesetzte Einsätze in einer eigenen Position mit dem Zusatz „2 Kräfte“ ausweisen. Der Verbrauch des Entlastungsbetrags MUST beide Einsätze zählen. Der Leistungsnachweis MUST beide Einsätze mit der jeweiligen Kraft und dem Hinweis „Doppelbesetzung“ zeigen. Jede Kraft MUST ihre eigenen Fahrten und ihr eigenes Kilometergeld erhalten.

#### Scenario: Doppelte Zeit auf der Rechnung

- **WHEN** Petra und Sandra die Doppelbesetzung bei Herrn Krause am 4. Januar 2027 von 10:00 bis 12:00 leisten und Matthias die Januarrechnung erstellt
- **THEN** enthält die Rechnung eine Position „Einzelbetreuung, 2 Kräfte“ über 240 Minuten, und das Budget von Herrn Krause sinkt um den Betrag dieser 240 Minuten

#### Scenario: Leistungsnachweis mit zwei Kräften

- **WHEN** Matthias den Leistungsnachweis von Herrn Krause für Januar 2027 öffnet
- **THEN** stehen für den 4. Januar zwei Zeilen von 10:00 bis 12:00, eine mit Petra und eine mit Sandra, beide mit „Doppelbesetzung“

#### Scenario: Fahrten beider Kräfte

- **WHEN** Petra und Sandra am 4. Januar 2027 getrennt zu Herrn Krause fahren und dort ein- und auschecken
- **THEN** hat jede der beiden eine eigene Fahrt zu Herrn Krause mit Kilometergeld in ihrer Fahrtkostenabrechnung
