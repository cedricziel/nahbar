# Spec Delta

## Purpose

Der Kunde nutzt mehrere Budgets mit einem Leistungsnachweis. Welcher Betrag aus welchem Budget kommt, entscheidet erst die Abrechnung.

## ADDED Requirements

### Requirement: Budgets je Kunde

Das System SHALL je Kunde festhalten, welche Budgets er nutzt: Entlastungsbetrag (§ 45b), Verhinderungspflege und Umwandlungsanspruch (§ 45a). Das Budget MUST NOT von der Leistungsart des Einsatzes abhängen. Bei privat Versicherten MUST die Abrechnungsart „Privatrechnung“ fest eingestellt sein.

#### Scenario: Zwei Budgets gewählt

- **WHEN** Nicole bei Frau Meier Entlastungsbetrag und Verhinderungspflege wählt
- **THEN** plant und dokumentiert Petra alle Einsätze mit derselben Leistung „Unterstützung im Alltag“

#### Scenario: Privat versichert

- **WHEN** Matthias für Herrn Schulz einen privaten Kostenträger wählt
- **THEN** ist „Privatrechnung“ eingestellt, eine Abtretung lässt sich nicht wählen, und die Rechnung geht an Herrn Schulz

### Requirement: Umwandlungsanspruch als Budget

Das System SHALL für Kunden ab Pflegegrad 2 den Umwandlungsanspruch je Monat mit 40 % des Höchstbetrags der ambulanten Pflegesachleistung ihres Pflegegrads führen. Ab 01.01.2027 MUST das sein: Pflegegrad 2 318,40 €, Pflegegrad 3 598,80 €, Pflegegrad 4 743,60 €, Pflegegrad 5 919,60 €. Die Beträge MUST Daten mit Gültigkeitsdatum sein. Ungenutztes MUST am Monatsende verfallen.

#### Scenario: Umwandlungsanspruch im Konto

- **WHEN** Frau Meier mit Pflegegrad 3 den Umwandlungsanspruch nutzt und Matthias ihr Budget für März 2027 öffnet
- **THEN** zeigt es 598,80 € für den Monat und den noch freien Betrag

### Requirement: Umwandlungsanspruch und Pflegedienst schließen sich aus

Rechnet ein Pflegedienst die Pflegesachleistung des Kunden ab, MUST das Büro den Umwandlungsanspruch dieses Kunden ab einem Datum abschalten können. Ab dann MUST NOT ein Betrag auf dieses Budget entfallen; die Abrechnung MUST auf die übrigen gewählten Budgets verteilen. Eine Aufteilung der Sachleistung zwischen Pflegedienst und Betreuungsdienst MUST NOT möglich sein. Das Abschalten MUST protokolliert werden.

#### Scenario: Pflegedienst rechnet ab

- **WHEN** Nicole erfährt, dass ein Pflegedienst seit dem 1. März die Sachleistung von Frau Meier abrechnet, und das Budget zu diesem Tag abschaltet
- **THEN** verteilt die Märzabrechnung nur auf Entlastungsbetrag und Verhinderungspflege, und der Februar bleibt unverändert

### Requirement: Reihenfolge der Budgets

Das System SHALL gewählte Budgets in dieser Reihenfolge verbrauchen: Entlastungsbetrag, Verhinderungspflege, Umwandlungsanspruch. Die Reihenfolge MUST je Mandant und je Kunde änderbar sein. Eine Änderung MUST protokolliert werden und MUST NOT ausgestellte Rechnungen ändern.

#### Scenario: Standardreihenfolge

- **WHEN** für Frau Meier keine eigene Reihenfolge gesetzt ist
- **THEN** verbraucht die Abrechnung zuerst den Entlastungsbetrag, dann Verhinderungspflege, dann den Umwandlungsanspruch

#### Scenario: Reihenfolge je Kunde

- **WHEN** Matthias bei Frau Meier Verhinderungspflege an die erste Stelle setzt
- **THEN** gilt das für ihre nächste Abrechnung, und andere Kunden behalten den Standard

### Requirement: Verteilung in der Abrechnung

Beim Abrechnen eines Monats SHALL das System den Betrag nach der Reihenfolge auf die gewählten Budgets verteilen, je Budget höchstens den verfügbaren Betrag. Für jedes belastete Budget MUST eine eigene Rechnung mit eigener Nummer entstehen, weil die Pflegekassen je Kunde und Budget eine Rechnung verlangen. Die Einsätze MUST in zeitlicher Reihenfolge verteilt werden; ein Einsatz, der auf zwei Budgets fällt, MUST mit seinem Teilbetrag auf beiden Rechnungen stehen. Die Vorschau MUST den Betrag je Budget nennen. Reichen alle gewählten Budgets nicht, MUST für den Rest die Aufteilung nach `budgetueberschreitung` gelten. Nicht gewählte Budgets MUST NOT belastet werden. Ein gewähltes Budget, das der Kostenträger laut `kassenstammdaten` nicht zahlt, MUST wie ein aufgebrauchtes Budget behandelt werden: Die Verteilung MUST mit dem nächsten gewählten Budget weitergehen.

#### Scenario: Monat über zwei Budgets

- **WHEN** Frau Meier Entlastungsbetrag und Verhinderungspflege nutzt, im März 162,00 € Entlastungsbetrag frei sind und der März 300,00 € kostet
- **THEN** entstehen zwei Rechnungen an ihre Pflegekasse: 162,00 € Entlastungsbetrag und 138,00 € Verhinderungspflege
- **AND** beiden liegt derselbe Leistungsnachweis für März bei

#### Scenario: Einsatz auf zwei Budgets

- **WHEN** ein Einsatz zu 72,00 € beginnt, als vom Entlastungsbetrag noch 30,00 € frei sind, und Verhinderungspflege folgt
- **THEN** steht er mit 30,00 € auf der Rechnung zum Entlastungsbetrag und mit 42,00 € auf der zur Verhinderungspflege, je mit dem Zusatz „Teilbetrag“

#### Scenario: Kasse zahlt ein Budget nicht

- **WHEN** Frau Meier alle drei Budgets nutzt, ihre Kasse Verhinderungspflege nicht zahlt, im März 162,00 € Entlastungsbetrag frei sind und der März 300,00 € kostet
- **THEN** entfallen 162,00 € auf den Entlastungsbetrag und 138,00 € auf den Umwandlungsanspruch, und die Verhinderungspflege bleibt unverändert

#### Scenario: Alle Budgets ausgeschöpft

- **WHEN** der Monat 40,00 € mehr kostet, als die gewählten Budgets hergeben
- **THEN** bietet das System an, 40,00 € privat zu berechnen

### Requirement: Budget ohne gültige Abtretung

Liegt für ein belastetes Budget keine Abtretungserklärung vor, die den Rechnungszeitraum abdeckt, MUST das System vor dem Ausstellen nachfragen und das Büro je Budget wählen lassen: über das Budget an den Kostenträger oder privat an den Kunden. Ohne diese Wahl MUST NOT eine Rechnung über diesen Betrag ausgestellt werden. Bei „über das Budget“ MUST die Rechnung ohne den Satz zur Abtretungserklärung an den Kostenträger gehen. Bei „privat“ MUST der Betrag als Privatrechnung an den Kunden gehen und MUST NOT das Budget belasten. Die Wahl MUST protokolliert werden.

#### Scenario: Ohne Abtretung über das Budget

- **WHEN** Frau Meier nur für den Entlastungsbetrag eine gültige Abtretung hat, 138,00 € auf die Verhinderungspflege fallen und Matthias auf die Nachfrage „über das Budget“ wählt
- **THEN** geht die Rechnung über 138,00 € ohne „Abrechnung aufgrund Abtretungserklärung“ an ihre Pflegekasse

#### Scenario: Ohne Abtretung privat

- **WHEN** Matthias im selben Fall „privat“ wählt
- **THEN** erhält Frau Meier eine Privatrechnung über 138,00 €, und ihre Verhinderungspflege bleibt unverändert

### Requirement: Ein Leistungsnachweis je Monat

Das System MUST je Kunde und Monat genau einen Leistungsnachweis führen, den der Kunde einmal unterschreibt. Er MUST alle gewählten Budgets als Vertragsgrundlage nennen, unabhängig davon, wie die Abrechnung später verteilt, und MUST NOT Beträge je Budget nennen.

#### Scenario: Beide Budgets auf dem Nachweis

- **WHEN** Frau Meier Entlastungsbetrag und Verhinderungspflege nutzt und den März unterschreibt
- **THEN** nennt ihr einziger Leistungsnachweis für März beide Budgets, auch wenn der Monat ganz aus dem Entlastungsbetrag bezahlt wird
