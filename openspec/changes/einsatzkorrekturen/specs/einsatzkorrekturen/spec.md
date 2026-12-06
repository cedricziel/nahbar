# Spec Delta

## Purpose

Das Büro bringt Einsätze in Ordnung, die anders liefen als geplant, damit nur tatsächlich geleistete Einsätze abgerechnet werden und keiner verloren geht.

## ADDED Requirements

### Requirement: Nur berechtigte Zugänge korrigieren Einsätze

Das System MUST Absagen, Zeitkorrekturen und Nachträge nur Zugängen mit der Berechtigung `einsaetze.korrigieren` erlauben. Ein Zugang mit Team-Umfang MUST nur Einsätze von Mitarbeitenden des eigenen Teams korrigieren. Allen anderen MUST das System mit `403` antworten.

#### Scenario: Betreuungskraft darf nicht korrigieren

- **WHEN** eine Betreuungskraft die Zeiten ihres eigenen Einsatzes korrigieren will
- **THEN** antwortet das System mit `403` und der Einsatz bleibt unverändert

#### Scenario: Büro darf korrigieren

- **WHEN** das Büro die Zeiten eines Einsatzes mit Grund korrigiert
- **THEN** speichert das System die neuen Zeiten

### Requirement: Einsatz absagen oder als nicht stattgefunden markieren

Das System SHALL einen geplanten oder laufenden Einsatz auf `cancelled` (Absage) oder `missed` (nicht stattgefunden) setzen. Bei einer Absage MUST das Büro den Zeitpunkt der Absage (Datum und Uhrzeit, Standard: jetzt), den Grund als Pflichtkommentar und angeben, wer abgesagt hat: der Kunde (`client`) oder der Dienst (`service`). Bei „nicht stattgefunden“ genügt der Grund. Der Absagezeitpunkt MUST in der Vergangenheit liegen und vor dem geplanten Ende des Einsatzes; die Uhr eines Geräts darf bis zu fünf Minuten vorgehen, ein solcher Zeitpunkt gilt als jetzt. Den Grund MUST das System Betreuungskräften nicht ausliefern, weil er Gesundheitsdaten enthalten kann. Ein abgeschlossener, abgesagter oder nicht stattgefundener Einsatz MUST mit `409` abgelehnt werden. Abgesagte Einsätze, die kein Ausfall sind, und nicht stattgefundene Einsätze MUST NOT abgerechnet werden.

#### Scenario: Kunde sagt ab

- **Story:** S12 AK1
- **GIVEN** ein geplanter Einsatz von Frau Meier bei Petra am Donnerstag um 10:00 Uhr
- **WHEN** Nicole am Mittwoch um 16:30 Uhr eine Absage durch den Kunden mit Grund „Arzttermin“ erfasst
- **THEN** hat der Einsatz den Status `cancelled`, und Absagezeitpunkt, Grund und „Kunde hat abgesagt“ sind gespeichert
- **AND** das Audit-Protokoll enthält die Absage mit Grund und Absagendem

#### Scenario: Dienst sagt ab

- **Story:** S12 AK1
- **GIVEN** ein geplanter Einsatz, für den keine Vertretung gefunden wurde
- **WHEN** Nicole eine Absage durch den Dienst mit Grund „Keine Vertretung verfügbar“ erfasst
- **THEN** hat der Einsatz den Status `cancelled` und „Dienst hat abgesagt“ ist gespeichert

#### Scenario: Ohne Grund

- **Story:** S12 AK1
- **WHEN** das Büro einen Einsatz ohne Grund absagen will
- **THEN** antwortet das System mit `400` und einer deutschen Meldung

#### Scenario: Ohne Angabe, wer abgesagt hat

- **Story:** S12 AK1
- **WHEN** Nicole eine Absage mit Grund, aber ohne Angabe von Kunde oder Dienst erfasst
- **THEN** antwortet das System mit `400` und einer deutschen Meldung, und der Einsatz bleibt `planned`

#### Scenario: Absagezeitpunkt liegt in der Zukunft

- **Story:** S12 AK1
- **WHEN** Nicole einen Absagezeitpunkt eingibt, der nach dem aktuellen Zeitpunkt liegt
- **THEN** antwortet das System mit `400` und der Einsatz bleibt unverändert

#### Scenario: Abgesagt wird nicht abgerechnet

- **WHEN** das Büro für den Zeitraum eines abgesagten Einsatzes, der kein Ausfall ist, eine Rechnung erzeugt
- **THEN** enthält sie den Einsatz nicht

### Requirement: Kurzfristige Absage durch den Kunden ist ein Ausfall

Das System SHALL eine Absage durch den Kunden, deren Zeitpunkt auf den Kalendertag des geplanten Einsatzbeginns in der Zeitzone des Servers (`TZ`) fällt, als kurzfristig erkennen und den Einsatz als Ausfall führen. Ob eine Absage kurzfristig ist, MUST das System aus Absagezeitpunkt und Einsatztag ableiten; das Büro setzt das Kennzeichen nicht von Hand. Ein Ausfall MUST mit einer Stunde der geplanten Leistung zum Preis des Einsatztags abgerechnet werden, unabhängig von der geplanten Dauer. Eine Absage durch den Dienst oder an einem früheren Kalendertag ist kein Ausfall. Jeder Ausfall MUST eine eigene Rechnungsposition „Ausfall am TT.MM.JJJJ (1 Stunde)“ erhalten. Ein Ausfall MUST dem Kunden privat in Rechnung gestellt werden und nie dem Kostenträger, auch nicht bei Abrechnung per Abtretung; er MUST den Entlastungsbetrag nicht mindern. Der Leistungsnachweis des Monats MUST den Ausfall mitzählen: Ein Monat mit Ausfall gilt erst als freigegeben, wenn die Kundin den Monat unterschrieben hat oder der Papiervermerk gesetzt ist.

#### Scenario: Kundin sagt am Einsatztag ab

- **Story:** S12 AK2
- **GIVEN** ein geplanter Einsatz von Frau Meier bei Petra heute von 10:00 bis 11:30 Uhr, Leistung Einzelbetreuung zu 35,00 EUR je Stunde
- **WHEN** Nicole um 08:15 Uhr eine Absage durch den Kunden mit Grund „Arzttermin“ erfasst
- **THEN** ist der Einsatz ein Ausfall (`cancelled`, kurzfristig)
- **AND** die Abrechnungsvorschau enthält für ihn 60 Minuten Einzelbetreuung, also 35,00 EUR

#### Scenario: Ausfall zählt eine Stunde auch bei kürzerem Einsatz

- **Story:** S12 AK2
- **GIVEN** ein geplanter Einsatz von 30 Minuten
- **WHEN** der Kunde am Einsatztag absagt
- **THEN** rechnet das System den Ausfall mit 60 Minuten ab

#### Scenario: Dienst sagt am Einsatztag ab

- **Story:** S12 AK2
- **WHEN** Nicole am Einsatztag eine Absage durch den Dienst erfasst
- **THEN** ist der Einsatz `cancelled`, aber kein Ausfall, und er erscheint nicht in der Abrechnungsvorschau

#### Scenario: Ausfall steht in der Rechnung

- **Story:** S12 AK2
- **WHEN** das Büro nach einem Ausfall die Rechnung für den Monat erzeugt
- **THEN** enthält sie eine Position über 60 Minuten der geplanten Leistung für diesen Tag
- **AND** jeder Ausfall hat eine eigene Position „Ausfall am TT.MM.JJJJ (1 Stunde)“

#### Scenario: Ausfall geht an den Kunden und nicht an den Kostenträger

- **GIVEN** Frau Meier wird per Abtretung an die Pflegekasse abgerechnet und hat einen Ausfall und einen geleisteten Einsatz im Monat
- **WHEN** das Büro die Rechnungen des Monats erzeugt
- **THEN** enthält die Rechnung an die Pflegekasse nur den geleisteten Einsatz
- **AND** der Ausfall steht allein auf einer Rechnung an Frau Meier ohne Kostenträger

#### Scenario: Ausfall mindert den Entlastungsbetrag nicht

- **GIVEN** Frau Meier hat einen Ausfall im laufenden Monat
- **WHEN** das Büro ihr Budget abruft
- **THEN** zählt der Ausfall nicht zum vorgemerkten Betrag

#### Scenario: Monat mit nur einem Ausfall braucht die Unterschrift

- **GIVEN** Frau Meier hat im vergangenen Monat nur einen Ausfall
- **WHEN** die Teamleitung den Monat freigeben will, ohne dass Frau Meier unterschrieben hat
- **THEN** bleibt der Monat offen, und sein Leistungsnachweis zählt einen Einsatz

#### Scenario: Ausfall im Leistungsnachweis

- **WHEN** der Leistungsnachweis einen Ausfall enthält
- **THEN** steht bei diesem Einsatz „Ausfall (1 Stunde)“ statt der geplanten Zeit

### Requirement: Frühere Absage streicht den Einsatz

Das System SHALL eine Absage durch den Kunden, die vor dem Kalendertag des Einsatzes erfolgt, als gestrichen führen: Der Einsatz hat den Status `cancelled`, ist kein Ausfall und wird nicht abgerechnet. Die Betreuungskraft sieht ihn weiter als abgesagt, damit sie nicht vergeblich losfährt.

#### Scenario: Kundin sagt am Vortag ab

- **Story:** S12 AK4
- **GIVEN** ein geplanter Einsatz von Frau Meier am Donnerstag um 10:00 Uhr
- **WHEN** Nicole am Mittwoch um 16:30 Uhr eine Absage durch den Kunden erfasst
- **THEN** ist der Einsatz `cancelled` und kein Ausfall, und die Abrechnungsvorschau enthält ihn nicht

#### Scenario: Gestrichener Einsatz bleibt sichtbar

- **Story:** S12 AK4
- **GIVEN** der abgesagte Einsatz war veröffentlicht
- **WHEN** Petra ihre Einsätze der Woche öffnet
- **THEN** erscheint er mit dem Status `cancelled` und der Kennzeichnung „abgesagt“

### Requirement: Absage und Ausfall lösen einen Hinweis aus

Das System MUST bei Absage oder Ausfall eines veröffentlichten Einsatzes sofort einen Hinweis in der App (siehe Capability `hinweise`) an die zugeordnete Betreuungskraft erzeugen. Der Hinweis nennt Kunde, Tag, Uhrzeit, wer abgesagt hat und ob der Einsatz als Ausfall gilt. Der Grund MUST nicht im Hinweis stehen, weil er Gesundheitsdaten enthalten kann. Für einen Entwurf MUST kein Hinweis entstehen, weil die Betreuungskraft ihn nicht sieht.

#### Scenario: Petra erfährt von der Absage

- **Story:** S12 AK3
- **GIVEN** ein veröffentlichter Einsatz von Petra bei Frau Meier am Donnerstag um 10:00 Uhr
- **WHEN** Nicole am Mittwoch eine Absage durch den Kunden erfasst
- **THEN** hat Petra sofort einen ungelesenen Hinweis „Einsatz bei Frau Meier am Donnerstag, 10:00 Uhr, wurde vom Kunden abgesagt“
- **AND** der Hinweis nennt den Grund nicht

#### Scenario: Absage eines Entwurfs

- **Story:** S12 AK3
- **GIVEN** ein Einsatz von Petra im Entwurf der Folgewoche
- **WHEN** Nicole ihn absagt
- **THEN** erhält Petra keinen Hinweis

### Requirement: Tatsächliche Zeiten korrigieren

Das System SHALL die tatsächlichen Zeiten eines geplanten, laufenden oder abgeschlossenen Einsatzes auf Beginn und Ende setzen, die das Büro angibt, und den Einsatz dabei abschließen. Ein Grund MUST angegeben sein und wird am Einsatz und im Audit-Protokoll gespeichert. Ein abgesagter oder nicht stattgefundener Einsatz MUST mit `409` abgelehnt werden.

#### Scenario: Vergessener Check-out

- **GIVEN** ein Einsatz steht seit gestern auf `in_progress`
- **WHEN** das Büro Beginn 09:00 und Ende 10:30 mit Grund „Check-out vergessen“ einträgt
- **THEN** ist der Einsatz `completed` mit diesen Zeiten und erscheint in der Abrechnungsvorschau mit 90 Minuten

#### Scenario: Zeiten eines abgeschlossenen Einsatzes

- **WHEN** das Büro die Zeiten eines abgeschlossenen Einsatzes korrigiert
- **THEN** gelten die neuen Zeiten für Abrechnung und Leistungsnachweis, und der Änderungsverlauf zeigt alte und neue Zeiten

### Requirement: Einsatz nachtragen

Das System SHALL einen vergangenen Einsatz mit Kunde, Mitarbeiter:in, Leistung, Beginn, Ende und Grund anlegen. Er MUST sofort abgeschlossen, als nachgetragen gekennzeichnet und wie jeder abgeschlossene Einsatz abrechenbar sein.

#### Scenario: Nachtrag wird abgerechnet

- **WHEN** das Büro einen Einsatz von gestern 14:00 bis 15:00 nachträgt und danach die Rechnung für den Monat erzeugt
- **THEN** enthält die Rechnung 60 Minuten der gewählten Leistung

### Requirement: Plausible Zeiten

Das System MUST Korrekturen und Nachträge ablehnen, deren Ende nicht nach dem Beginn liegt, deren Ende in der Zukunft liegt oder die länger als 24 Stunden dauern, jeweils mit `400` und einer deutschen Meldung.

#### Scenario: Ende in der Zukunft

- **WHEN** das Büro ein Ende einträgt, das nach dem aktuellen Zeitpunkt liegt
- **THEN** antwortet das System mit `400` und der Einsatz bleibt unverändert

### Requirement: Abgerechnete Einsätze bleiben unverändert

Das System MUST Absage und Zeitkorrektur eines Einsatzes, der auf einer Rechnung oder einem Rechnungsentwurf steht, mit `409` und einer deutschen Meldung ablehnen.

#### Scenario: Einsatz auf ausgestellter Rechnung

- **GIVEN** ein Einsatz steht auf einer ausgestellten Rechnung
- **WHEN** das Büro seine Zeiten korrigieren will
- **THEN** antwortet das System mit `409` und der Meldung, dass der Einsatz bereits abgerechnet ist

### Requirement: Leistungsnachweis kennzeichnet Korrekturen

Der Leistungsnachweis MUST die korrigierten Zeiten zeigen und korrigierte sowie nachgetragene Einsätze als solche kennzeichnen.

#### Scenario: Nachgetragener Einsatz im Nachweis

- **WHEN** der Leistungsnachweis einen nachgetragenen Einsatz enthält
- **THEN** steht bei diesem Einsatz der Hinweis „nachgetragen“
