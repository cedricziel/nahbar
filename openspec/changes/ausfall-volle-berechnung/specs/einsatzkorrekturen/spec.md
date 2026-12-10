## MODIFIED Requirements

### Requirement: Kurzfristige Absage durch den Kunden ist ein Ausfall

Das System SHALL eine Absage durch den Kunden, deren Zeitpunkt auf den Kalendertag des geplanten Einsatzbeginns in der Zeitzone des Servers (`TZ`) fällt, als kurzfristig erkennen und den Einsatz als Ausfall führen. Ob eine Absage kurzfristig ist, MUST das System aus Absagezeitpunkt und Einsatztag ableiten; das Büro setzt das Kennzeichen nicht von Hand. Ein Ausfall MUST voll abgerechnet werden: mit der geplanten Dauer der geplanten Leistung, auf angefangene Viertelstunden gerundet, zum Preis des Einsatztags. Eine Absage durch den Dienst oder an einem früheren Kalendertag ist kein Ausfall. Jeder Ausfall MUST eine eigene Rechnungsposition „Ausfall am TT.MM.JJJJ (N Minuten)“ mit der berechneten Dauer erhalten. Ein Ausfall MUST dem Kunden privat in Rechnung gestellt werden und nie dem Kostenträger, auch nicht bei Abrechnung per Abtretung; er MUST den Entlastungsbetrag nicht mindern. Der Leistungsnachweis des Monats MUST den Ausfall mitzählen: Ein Monat mit Ausfall gilt erst als freigegeben, wenn die Kundin den Monat unterschrieben hat oder der Papiervermerk gesetzt ist.

#### Scenario: Kundin sagt am Einsatztag ab

- **Story:** S12 AK2
- **GIVEN** ein geplanter Einsatz von Frau Meier bei Petra heute von 10:00 bis 11:30 Uhr, Leistung Einzelbetreuung zu 35,00 EUR je Stunde
- **WHEN** Nicole um 08:15 Uhr eine Absage durch den Kunden mit Grund „Arzttermin“ erfasst
- **THEN** ist der Einsatz ein Ausfall (`cancelled`, kurzfristig)
- **AND** die Abrechnungsvorschau enthält für ihn 90 Minuten Einzelbetreuung, also 52,50 EUR

#### Scenario: Ausfall zählt eine Stunde auch bei kürzerem Einsatz

- **Story:** S12 AK2
- **GIVEN** ein geplanter Einsatz von 30 Minuten
- **WHEN** der Kunde am Einsatztag absagt
- **THEN** rechnet das System den Ausfall mit 30 Minuten ab, der geplanten Dauer

#### Scenario: Dienst sagt am Einsatztag ab

- **Story:** S12 AK2
- **WHEN** Nicole am Einsatztag eine Absage durch den Dienst erfasst
- **THEN** ist der Einsatz `cancelled`, aber kein Ausfall, und er erscheint nicht in der Abrechnungsvorschau

#### Scenario: Ausfall steht in der Rechnung

- **Story:** S12 AK2
- **WHEN** das Büro nach einem Ausfall die Rechnung für den Monat erzeugt
- **THEN** enthält sie eine Position über die geplante Dauer der geplanten Leistung für diesen Tag
- **AND** jeder Ausfall hat eine eigene Position „Ausfall am TT.MM.JJJJ (N Minuten)“, bei einem Einsatz von 90 Minuten „(90 Minuten)“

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
- **THEN** steht bei einem geplanten Einsatz von 90 Minuten „Ausfall (90 Minuten)“ statt der geplanten Zeit
