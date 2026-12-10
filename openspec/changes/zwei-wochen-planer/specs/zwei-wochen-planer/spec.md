## ADDED Requirements

### Requirement: Woche A und Woche B nebeneinander

Die Auslastung SHALL eine Ansicht „Zwei Wochen“ haben, die je Kraft Woche A (ungerade Kalenderwoche) und Woche B (die folgende Woche) nebeneinander zeigt, je Woche mit Soll-, geplanten und erbrachten Stunden. Eine gewählte gerade Woche MUST als Woche B ihres Paares erscheinen. Soll, geplante und erbrachte Stunden MUST nach denselben Regeln wie in der Auslastung entstehen, nur für die sieben Tage der Woche. Die Ansicht MUST dieselben Rechte und Filter wie die Auslastung haben.

#### Scenario: Wöchentliche und 14-tägige Serie

- **WHEN** Petra 20 Wochenstunden hat, montags eine wöchentliche Serie über 4 Stunden und dienstags eine 14-tägige Serie über 3 Stunden mit Startwoche ab 4. Januar 2027, und Nicole die Ansicht „Zwei Wochen“ für die Woche ab 4. Januar 2027 öffnet
- **THEN** zeigt sie für Petra in Woche A (KW 1, ungerade) Soll 20, geplant 7 und in Woche B (KW 2, gerade) Soll 20, geplant 4

#### Scenario: Gerade Woche gewählt

- **WHEN** Nicole die Ansicht „Zwei Wochen“ für Mittwoch, 13. Januar 2027 (KW 2) öffnet
- **THEN** zeigt sie Woche A ab 4. Januar 2027 (KW 1) und Woche B ab 11. Januar 2027 (KW 2)

#### Scenario: Urlaub mindert das Soll einer Woche

- **WHEN** Petra mit 20 Wochenstunden vom 11. bis 15. Januar 2027 genehmigten Urlaub hat und Nicole das Paar KW 1 und KW 2 öffnet
- **THEN** ist Petras Soll in Woche A 20 und in Woche B 0

#### Scenario: Erbrachte Stunden

- **WHEN** Petra ihren Einsatz am Montag, 4. Januar 2027 über 4 Stunden abgeschlossen hat und die übrigen Einsätze des Paares noch offen sind
- **THEN** zeigt die Ansicht für Petra in Woche A erbracht 4 und in Woche B erbracht 0

#### Scenario: Betreuungskraft ohne Zugriff

- **WHEN** Petra als Betreuungskraft die Ansicht „Zwei Wochen“ über die API abruft
- **THEN** antwortet die API mit 403, wie bei der Auslastung

### Requirement: Ungleich verteilte Wochen markieren

Die Ansicht SHALL je Kraft den Unterschied der geplanten Stunden zwischen Woche A und Woche B zeigen und eine Kraft als „ungleich verteilt“ markieren, wenn der Betrag des Unterschieds größer als 2 Stunden ist. Eine Summenzeile MUST Soll, geplante und erbrachte Stunden beider Wochen über die gefilterten Kräfte und die Zahl der ungleich verteilten Kräfte zeigen.

#### Scenario: Ungleich verteilt

- **WHEN** Petra in Woche A 7 und in Woche B 4 Stunden geplant hat
- **THEN** zeigt die Ansicht für Petra den Unterschied „+3,0 Std.“ und die Markierung „ungleich verteilt“

#### Scenario: Gleichmäßig verteilt

- **WHEN** Sandra zwei 14-tägige Serien über je 3 Stunden hat, eine mit Startwoche in Woche A und eine in Woche B
- **THEN** zeigt die Ansicht für Sandra in beiden Wochen geplant 3, den Unterschied „0,0 Std.“ und keine Markierung

#### Scenario: Grenze von 2 Stunden

- **WHEN** Melanie in Woche A 10 und in Woche B 8 Stunden geplant hat
- **THEN** zeigt die Ansicht den Unterschied „+2,0 Std.“ ohne Markierung

#### Scenario: Summenzeile über den Filter

- **WHEN** Nicole die Ansicht auf Team A filtert, in dem Petra ungleich verteilt ist und Sandra nicht
- **THEN** zeigt die Summenzeile die Summen von Soll, geplant und erbracht beider Wochen nur über die Kräfte aus Team A und „1 ungleich verteilt“
