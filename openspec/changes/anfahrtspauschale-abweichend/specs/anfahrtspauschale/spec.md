## MODIFIED Requirements

### Requirement: Zusatzleistung automatisch abrechnen

Eine Leistung „nach Zeit“ SHALL eine aktive pauschale Leistung als Zusatzleistung nennen können. Eine pauschale Leistung MUST keine Zusatzleistung haben. Beim Erzeugen einer Rechnung MUST das System für jeden abgerechneten Einsatz der Hauptleistung die Zusatzleistung genau einmal je eingesetzter Kraft berechnen, zu dem Betrag, der am Einsatztag für den Kunden gilt: dem Betrag seiner abweichenden Vereinbarung, sonst dem Katalogpreis. Je Betrag MUST eine Position mit Anzahl, Einzelpreis und Betrag entstehen. Ein Einsatz in Doppelbesetzung MUST die Zusatzleistung je Kraft auslösen, also zweimal, weil beide Kräfte anfahren. Ein Ausfall MUST die Zusatzleistung nur je Kraft auslösen, die bei der Absage schon losgefahren war; beim Erfassen einer Kundenabsage am Einsatztag MUST das Büro das je Kraft mit „schon losgefahren: ja/nein“ angeben. Ist die Kraft noch nicht losgefahren, MUST NOT eine Zusatzleistung entstehen. Die Zusatzleistung MUST wie der Ausfall dem Kunden privat berechnet werden und MUST den Entlastungsbetrag nicht mindern. Wird die Rechnung storniert, MUST die Zusatzleistung mit den Einsätzen wieder frei werden und bei der nächsten Rechnung zum dann geltenden Betrag neu entstehen. Rechnungen, die vor dem Festlegen der Zusatzleistung oder vor einer Änderung ihres Betrags erzeugt wurden, MUST unverändert bleiben.

#### Scenario: Anfahrtspauschale zu jedem Einsatz

- **WHEN** „Unterstützung im Alltag“ zu 30,00 € je Stunde die Zusatzleistung „Anfahrtspauschale“ zu 5,00 € nennt und für Frau Meier im März vier Einsätze zu je 90 Minuten abgerechnet werden
- **THEN** enthält die Rechnung die Position „Unterstützung im Alltag“ mit 6:00 Stunden und 180,00 € und die Position „Anfahrtspauschale“ mit Anzahl 4 und 20,00 €, zusammen 200,00 €

#### Scenario: Doppelbesetzung mit einer Pauschale

- **WHEN** Petra und eine Kollegin am 10. März gemeinsam einen Einsatz „Unterstützung im Alltag“ bei Frau Meier leisten und der März abgerechnet wird
- **THEN** enthält die Rechnung für diesen Tag zwei Anfahrtspauschalen zu je 5,00 €, eine je Kraft

#### Scenario: Ausfall ohne Pauschale

- **WHEN** Frau Meier im März einen Einsatz „Unterstützung im Alltag“ bei Petra an der Tür absagt, Petra also schon losgefahren war, und der Ausfall abgerechnet wird
- **THEN** enthält die Ausfallrechnung an Frau Meier neben dem Ausfall die Position „Anfahrtspauschale“ mit Anzahl 1 und 5,00 €, und ihr Entlastungsbetrag sinkt dadurch nicht

#### Scenario: Absage vor der Abfahrt

- **WHEN** Frau Meier den Einsatz am Einsatztag absagt und Nicole „schon losgefahren: nein“ angibt
- **THEN** enthält die Ausfallrechnung den Ausfall, aber keine Anfahrtspauschale

#### Scenario: Preisänderung im Monat

- **WHEN** die Anfahrtspauschale bis 14. März 5,00 € und ab 15. März 6,00 € kostet und Frau Meier je zwei Einsätze vor und nach dem 15. März hat
- **THEN** enthält die Märzrechnung zwei Positionen „Anfahrtspauschale“: Anzahl 2 zu 5,00 € und Anzahl 2 zu 6,00 €

#### Scenario: Storno gibt die Pauschale frei

- **WHEN** Nicole die Märzrechnung von Frau Meier storniert und neu erzeugt
- **THEN** enthält die neue Rechnung die Anfahrtspauschale wieder mit derselben Anzahl, und keine Pauschale ist doppelt berechnet

#### Scenario: Unzulässige Zusatzleistung

- **WHEN** Matthias der „Anfahrtspauschale“ selbst eine Zusatzleistung geben oder einer Leistung eine zeitbasierte Leistung als Zusatzleistung zuordnen will
- **THEN** lehnt das System die Änderung mit `422` und einer deutschen Meldung am Feld „Zusatzleistung“ ab

## ADDED Requirements

### Requirement: Abweichende Vereinbarung je Kunde

Das Büro SHALL für einen Kunden und eine pauschale Leistung eine abweichende Vereinbarung festlegen können: einen Betrag je Einsatz von 0,00 € oder mehr, ein Datum „Gültig ab“, optional ein Datum „Gültig bis“ und optional eine Notiz. Für Einsätze des Kunden, deren Tag im Gültigkeitszeitraum liegt, MUST der vereinbarte Betrag den Katalogpreis der Zusatzleistung ersetzen, auch je Kraft bei Doppelbesetzung und bei einem Ausfall. Eine Preisänderung im Katalog MUST den vereinbarten Betrag nicht ändern. Bei 0,00 € MUST keine Position und kein Budgetverbrauch für die Zusatzleistung entstehen. Zeiträume derselben Leistung beim selben Kunden MUST sich nicht überschneiden. Ein negativer Betrag, ein „Gültig bis“ vor „Gültig ab“, eine Überschneidung oder eine Leistung, die nicht „pauschal je Einsatz“ ist, MUST mit `422` und einer deutschen Meldung am betroffenen Feld abgelehnt werden. Die Position einer Vereinbarung MUST „Anfahrtspauschale (abweichende Vereinbarung)“ heißen.

#### Scenario: Zweiter Kunde im Haushalt zahlt den vereinbarten Betrag

- **WHEN** Matthias für Herrn Meier, der mit Frau Meier in einem Haushalt lebt, die Anfahrtspauschale ab 1. März auf 2,50 € mit der Notiz „gleicher Haushalt wie Frau Meier“ festlegt und Petra im März bei beiden je vier Einsätze „Unterstützung im Alltag“ nacheinander leistet
- **THEN** enthält die Märzrechnung von Frau Meier „Anfahrtspauschale“ mit Anzahl 4 zu 5,00 € und 20,00 €, und die von Herrn Meier „Anfahrtspauschale (abweichende Vereinbarung)“ mit Anzahl 4 zu 2,50 € und 10,00 €

#### Scenario: Vereinbarung über 0,00 € ohne Position

- **WHEN** Matthias für Herrn Meier ab 1. März 0,00 € vereinbart und der März mit vier Einsätzen abgerechnet wird
- **THEN** enthält die Rechnung von Herrn Meier keine Position „Anfahrtspauschale“, sein Budgetkonto zählt keine Anfahrtspauschale, und sein Leistungsnachweis zeigt keine Zeile „Anfahrt“

#### Scenario: Vereinbarung ab Monatsmitte

- **WHEN** Herr Meier ab 15. März 2,50 € vereinbart hat und im März je zwei Einsätze vor und ab dem 15. März hat
- **THEN** enthält seine Märzrechnung „Anfahrtspauschale“ mit Anzahl 2 zu 5,00 € und „Anfahrtspauschale (abweichende Vereinbarung)“ mit Anzahl 2 zu 2,50 €

#### Scenario: Vereinbarung endet

- **WHEN** Herrn Meiers Vereinbarung über 2,50 € bis 31. März gilt und er im April zwei Einsätze hat
- **THEN** enthält seine Aprilrechnung „Anfahrtspauschale“ mit Anzahl 2 zu 5,00 €

#### Scenario: Katalogpreis ändert die Vereinbarung nicht

- **WHEN** Matthias die Anfahrtspauschale im Katalog ab 1. April auf 6,00 € setzt und Herr Meier seit 1. März unbefristet 2,50 € vereinbart hat
- **THEN** berechnet die Aprilrechnung von Herrn Meier 2,50 € je Einsatz und die von Frau Meier 6,00 €

#### Scenario: Vereinbarung bei Doppelbesetzung und Ausfall

- **WHEN** Herr Meier 2,50 € vereinbart hat, Petra und eine Kollegin am 10. März gemeinsam bei ihm sind und er den Einsatz am 17. März absagt, als Petra schon losgefahren ist
- **THEN** berechnet die Märzrechnung für den 10. März zweimal 2,50 €, und die Ausfallrechnung für den 17. März einmal 2,50 €

#### Scenario: Ausgestellte Rechnung bleibt

- **WHEN** die Märzrechnung von Herrn Meier mit 4 × 5,00 € ausgestellt ist und Matthias danach 2,50 € ab 1. März vereinbart
- **THEN** bleibt die ausgestellte Rechnung bei 20,00 € Anfahrtspauschale, und erst nach Storno und neuem Erzeugen stehen dort 4 × 2,50 €

#### Scenario: Überschneidende Vereinbarung

- **WHEN** Herr Meier ab 1. März unbefristet 2,50 € vereinbart hat und Matthias eine zweite Vereinbarung ab 1. Juni über 3,00 € anlegt
- **THEN** lehnt das System sie mit `422` und der Meldung „Der Zeitraum überschneidet sich mit einer bestehenden Vereinbarung.“ am Feld „Gültig ab“ ab

### Requirement: Vereinbarter Betrag in Budget und Nachweisen

Budgetkonto, Budgetprüfung beim Ausstellen, Aufteilung bei Überschreitung und Budgetwarnungen MUST den vereinbarten Betrag zählen, für erbrachte, noch nicht abgerechnete Einsätze bereits vor der Rechnung. Das Rechnungs-PDF MUST die Position mit ihrer Bezeichnung, Anzahl, Einzelpreis und Betrag zeigen. Der Leistungsnachweis MUST in der Zeile „Anfahrt“ die Zahl der berechneten Pauschalen zeigen und unter dem Raster je vereinbartem Betrag „Anfahrtspauschale abweichend vereinbart: 2,50 € je Einsatz“ nennen.

#### Scenario: Budget zählt den vereinbarten Betrag

- **WHEN** Herr Meier im März 131,00 € Entlastungsbetrag hat, 2,50 € vereinbart sind und vier Einsätze zu 30,00 € erbracht, aber noch nicht abgerechnet sind
- **THEN** zeigt sein Budgetkonto für März 130,00 € verbraucht und 1,00 € verfügbar

#### Scenario: Vereinbarung im PDF und im Leistungsnachweis

- **WHEN** Nicole das PDF der Märzrechnung von Herrn Meier mit vier Einsätzen bei 2,50 € Vereinbarung und seinen Leistungsnachweis öffnet
- **THEN** steht im PDF „Anfahrtspauschale (abweichende Vereinbarung)“, „4 Einsätze“, „2,50 €“ und „10,00 €“, und der Leistungsnachweis zeigt in der Zeile „Anfahrt“ die Summe 4 und darunter „Anfahrtspauschale abweichend vereinbart: 2,50 € je Einsatz“

### Requirement: Rechte und Historie der Vereinbarung

Nur Zugänge mit den Rollen Büro oder Geschäftsführung MUST Vereinbarungen anlegen, ändern und löschen dürfen; alle anderen MUST `403` erhalten. Lesen MUST jeder Zugang mit dem Recht, Rechnungen zu lesen. Jede Anlage, Änderung und Löschung MUST in der Änderungshistorie mit altem und neuem Wert, Zeitpunkt und handelnder Person stehen.

#### Scenario: Teamleitung darf keine Vereinbarung festlegen

- **WHEN** Nicole für Herrn Meier eine Anfahrtspauschale von 2,50 € anlegen will
- **THEN** antwortet das System mit `403`, und es entsteht keine Vereinbarung

#### Scenario: Änderung steht in der Historie

- **WHEN** Matthias die Vereinbarung von Herrn Meier von 2,50 € auf 3,00 € ändert
- **THEN** zeigt die Historie der Vereinbarung zwei Versionen, 2,50 € und 3,00 €, jeweils mit Matthias als handelnder Person, und das Änderungsprotokoll des Mandanten nennt die Änderung

### Requirement: Vereinbarung in der App

Die Kundenseite SHALL im Bereich „Abrechnung“ die Vereinbarungen des Kunden mit Leistung, Betrag, Zeitraum und Notiz zeigen. Mit dem Recht, Vereinbarungen festzulegen, MUST ein Dialog sie anlegen, ändern und löschen können; ohne das Recht MUST die Anzeige nur lesbar sein. Der Dialog MUST bei 320 px und 1280 px bedienbar sein.

#### Scenario: Vereinbarung in der Kundenseite anlegen

- **WHEN** Matthias auf der Kundenseite von Herrn Meier im Bereich „Abrechnung“ eine Vereinbarung „Anfahrtspauschale“, 2,50 €, gültig ab 01.03.2027, Notiz „gleicher Haushalt wie Frau Meier“ anlegt
- **THEN** zeigt die Kundenseite „Anfahrtspauschale · 2,50 € je Einsatz · ab 01.03.2027 · gleicher Haushalt wie Frau Meier“

#### Scenario: Verwaltung sieht die Vereinbarung nur

- **WHEN** ein Zugang mit der Rolle Verwaltung die Kundenseite von Herrn Meier öffnet
- **THEN** sieht er die Vereinbarung, aber keine Schaltflächen zum Anlegen, Ändern oder Löschen

### Requirement: Vereinbarungen folgen den Betroffenenrechten

Das System MUST die Vereinbarungen eines Kunden mit ihrer Notiz in seine Datenauskunft aufnehmen (`vereinbarungen.json`; die Audit-Einträge der Vereinbarungen, auch der gelöschten, in `protokoll.json`). Beim Anonymisieren des Kunden MUST das System die Notiz seiner Vereinbarungen in der Tabelle und in deren Änderungsverlauf leeren; Betrag und Zeitraum MUST für die Rechnungen bleiben. Beim Löschen des Kunden MUST das System seine Vereinbarungen und deren Änderungsverlauf löschen.

#### Scenario: Datenauskunft nennt die Vereinbarungen

- **GIVEN** Herr Meier hat eine Vereinbarung über 2,50 € mit der Notiz „gleicher Haushalt wie Frau Meier“ und hatte eine gelöschte
- **WHEN** das Büro die Datenauskunft für Herrn Meier abruft
- **THEN** enthält sie `vereinbarungen.json` mit der Vereinbarung samt Notiz und in `protokoll.json` die Audit-Einträge der Vereinbarungen, auch der gelöschten

#### Scenario: Anonymisierung leert die Notiz

- **GIVEN** Herr Meier hat eine Vereinbarung über 3,00 € mit einer Notiz und eine Rechnung, die aufbewahrt werden muss
- **WHEN** er anonymisiert wird
- **THEN** ist die Notiz der Vereinbarung und ihres Änderungsverlaufs leer, und Betrag und Zeitraum bleiben

#### Scenario: Löschen nimmt die Vereinbarungen mit

- **GIVEN** Herr Meier hat eine Vereinbarung und keine aufbewahrungspflichtigen Belege
- **WHEN** er gelöscht wird
- **THEN** sind seine Vereinbarungen und deren Änderungsverlauf gelöscht
