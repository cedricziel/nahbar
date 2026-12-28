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

### Requirement: Monatsgrenze für Verhinderungspflege

Das System SHALL beim Anlegen und Ändern der Budgets eines Kunden für Verhinderungspflege eine Monatsgrenze mit drei Möglichkeiten anbieten: „gleichmäßig verteilen“ (Standard), „fester Höchstbetrag je Kalendermonat“ und „ohne Monatsgrenze“. Der Dialog MUST Jahresbetrag und Monatsgrenze getrennt nennen, etwa „1.100,00 € im Jahr“ und „höchstens je Monat“. Was über der Grenze liegt, MUST auf das nächste gewählte Budget in der Reihenfolge gehen. Der Jahresbetrag MUST immer die Obergrenze bleiben. Eine Änderung MUST protokolliert werden und MUST NOT ausgestellte Rechnungen ändern.

Bei „gleichmäßig verteilen“ MUST die Grenze eines Monats der zu Monatsbeginn noch verfügbare Jahresbetrag geteilt durch die verbleibenden Monate des Jahres einschließlich dieses Monats sein, auf Cent abgerundet. Nicht Genutztes verteilt sich damit auf alle folgenden Monate, und im Dezember ist der ganze Rest verfügbar. Beginnt die Betreuung im Jahr, MUST ab dem ersten Betreuungsmonat gerechnet werden. Ein fester Höchstbetrag MUST unverändert gelten, auch wenn Vormonate nicht ausgeschöpft wurden.

#### Scenario: Januar nicht genutzt

- **WHEN** Herr Schulz mit Pflegegrad 2 gleichmäßig verteilt und im Januar 2027 keine Verhinderungspflege nutzt
- **THEN** ist die Grenze im Januar 91,66 € (1.100,00 € durch 12) und im Februar 100,00 € (1.100,00 € durch 11)

#### Scenario: Monat teilweise genutzt

- **WHEN** Herr Schulz im Januar 2027 nur 55,00 € nutzt
- **THEN** ist die Grenze im Februar 95,00 € (1.045,00 € durch 11)

#### Scenario: Dezember

- **WHEN** Anfang Dezember noch 240,00 € Verhinderungspflege übrig sind
- **THEN** dürfen im Dezember 240,00 € genutzt werden

#### Scenario: Fester Höchstbetrag

- **WHEN** bei Frau Meier Verhinderungspflege an erster Stelle steht, 300,00 € fest eingetragen sind, der Entlastungsbetrag folgt, der Januar 2027 nichts und der Februar 400,00 € kostet
- **THEN** gehen im Februar 300,00 € auf Verhinderungspflege und 100,00 € auf den Entlastungsbetrag

#### Scenario: Ohne Monatsgrenze

- **WHEN** Matthias „ohne Monatsgrenze“ wählt
- **THEN** begrenzt nur der verfügbare Jahresbetrag die Verhinderungspflege

#### Scenario: Ungültige Grenze

- **WHEN** Nicole als festen Höchstbetrag 0,00 € oder einen negativen Betrag einträgt
- **THEN** speichert das System nicht und nennt das Feld in einer deutschen Meldung

### Requirement: Verteilung in der Abrechnung

Beim Abrechnen eines Monats SHALL das System den Betrag nach der Reihenfolge auf die gewählten Budgets verteilen, je Budget höchstens den verfügbaren Betrag und bei Verhinderungspflege höchstens die Monatsgrenze des Kunden. Für jedes belastete Budget MUST eine eigene Rechnung mit eigener Nummer entstehen, weil die Pflegekassen je Kunde und Budget eine Rechnung verlangen. Die Einsätze MUST in zeitlicher Reihenfolge verteilt werden; ein Einsatz, der auf zwei Budgets fällt, MUST mit seinem Teilbetrag auf beiden Rechnungen stehen. Die Vorschau MUST den Betrag je Budget nennen. Was die gewählten Budgets nicht decken, auch wegen der Monatsgrenze, MUST immer als eigene Privatrechnung an den Kunden gehen, ohne Rückfrage; der Dialog aus `budgetueberschreitung` MUST NOT erscheinen. Die Vorschau MUST den privaten Betrag nennen. Nicht gewählte Budgets MUST NOT belastet werden. Ein gewähltes Budget, das der Kostenträger laut `kassenstammdaten` nicht zahlt, MUST wie ein aufgebrauchtes übersprungen werden.

#### Scenario: Monat über zwei Budgets

- **WHEN** Frau Meier Entlastungsbetrag und Verhinderungspflege ohne Monatsgrenze nutzt, im März 162,00 € Entlastungsbetrag frei sind und der März 300,00 € kostet
- **THEN** entstehen zwei Rechnungen an ihre Pflegekasse: 162,00 € Entlastungsbetrag und 138,00 € Verhinderungspflege
- **AND** beiden liegt derselbe Leistungsnachweis für März bei

#### Scenario: Einsatz auf zwei Budgets

- **WHEN** ein Einsatz zu 72,00 € beginnt, als vom Entlastungsbetrag noch 30,00 € frei sind, und Verhinderungspflege folgt
- **THEN** steht er mit 30,00 € auf der Rechnung zum Entlastungsbetrag und mit 42,00 € auf der zur Verhinderungspflege, je mit dem Zusatz „Teilbetrag“

#### Scenario: Alle Budgets ausgeschöpft

- **WHEN** der Monat 40,00 € mehr kostet, als die gewählten Budgets hergeben
- **THEN** nennt die Vorschau 40,00 € privat, und beim Ausstellen entsteht darüber eine Privatrechnung an den Kunden

#### Scenario: Kasse zahlt ein Budget nicht

- **WHEN** Frau Meier den Entlastungsbetrag und Verhinderungspflege gewählt hat und ihre Kasse für Verhinderungspflege „Wird nicht gezahlt“ führt
- **THEN** geht nach dem Entlastungsbetrag der Rest privat an Frau Meier

#### Scenario: Kein Budget mehr frei

- **WHEN** im Monat aus keinem gewählten Budget mehr etwas frei ist
- **THEN** geht der ganze Monatsbetrag als Privatrechnung an den Kunden

### Requirement: Budget ohne gültige Abtretung

Liegt für ein belastetes Budget keine Abtretungserklärung vor, die den Rechnungszeitraum abdeckt, MUST das System vor dem Ausstellen nachfragen und das Büro je Budget wählen lassen: über das Budget an den Kostenträger oder privat an den Kunden. Ohne diese Wahl MUST NOT eine Rechnung über diesen Betrag ausgestellt werden. Bei „über das Budget“ MUST die Rechnung ohne den Satz zur Abtretungserklärung an den Kostenträger gehen. Bei „privat“ MUST der Betrag als Privatrechnung an den Kunden gehen und MUST NOT das Budget belasten. Die Wahl MUST protokolliert werden. Beträge, die kein gewähltes Budget deckt, gehen davon unabhängig ohne Rückfrage privat an den Kunden.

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

### Requirement: Budgetübersicht je Monat

Das System SHALL je Kunde für ein gewähltes Jahr eine Tabelle mit einer Zeile je Monat zeigen. Auf Monat und Rechnungsbetrag MUST der Anteil je gewähltem Budget folgen, dann „Privat“ mit dem Betrag, den die Budgets nicht decken, danach der Rest von Entlastungsbetrag und Verhinderungspflege. Anteile und Reste MUST in der Budgetreihenfolge des Kunden stehen. Spalten nicht gewählter Budgets MUST fehlen, auch ihre Restspalte; für den Umwandlungsanspruch MUST NOT eine Restspalte stehen.

Der Rechnungsbetrag MUST aus ausgestellten Rechnungen kommen, für noch nicht abgerechnete Leistungen aus erbrachten und geplanten Einsätzen einschließlich fortgeschriebener Serien, bewertet wie in `budgetprognose`. Monate mit nicht abgerechneten Beträgen MUST als „voraussichtlich“ gekennzeichnet sein. Die Verteilung MUST dieselbe Reihenfolge und dieselben Regeln wie die Abrechnung nutzen. Der Rest MUST der nach diesem Monat verfügbare Betrag sein, beim Entlastungsbetrag einschließlich des Rests aus 2026; verfällt davon etwas am Monatsende, MUST die Zelle Betrag und Verfallstag nennen. Die Anteile und „Privat“ MUST zusammen den Rechnungsbetrag ergeben. Gilt eine Monatsgrenze, MUST sie beim Anteil der Verhinderungspflege stehen. Büro, PDL und Teamleitung MUST die Tabelle lesen dürfen; Kundinnen und Kunden und Betreuungskräfte MUST NOT.

#### Scenario: Verteilung über mehrere Monate

- **WHEN** Frau Meier mit Pflegegrad 3 ab Januar 2027 alle drei Budgets in der Standardreihenfolge und ohne Monatsgrenze nutzt, keinen Rest aus 2026 hat und je Monat 700,00 € anfallen
- **THEN** zeigt der Januar 131,00 € Entlastungsbetrag, 569,00 € Verhinderungspflege und 1.081,00 € Rest Verhinderungspflege
- **AND** der März zeigt 131,00 € Entlastungsbetrag, 512,00 € Verhinderungspflege, 57,00 € Umwandlungsanspruch und 0,00 € Rest Verhinderungspflege

#### Scenario: Geplanter Monat

- **WHEN** der Januar abgerechnet ist und für März nur geplante Einsätze bestehen
- **THEN** zeigt der Januar den Rechnungsbetrag und der März den Betrag der geplanten Einsätze mit „voraussichtlich“

#### Scenario: Spalten in der Reihenfolge des Kunden

- **WHEN** Frau Meier zuerst den Entlastungsbetrag, dann den Umwandlungsanspruch und dann Verhinderungspflege nutzt
- **THEN** stehen die Anteile in genau dieser Reihenfolge, danach „Privat“, Rest Entlastungsbetrag und Rest Verhinderungspflege

#### Scenario: Nur zwei Budgets gewählt

- **WHEN** Herr Schulz zuerst Verhinderungspflege und dann den Entlastungsbetrag nutzt und den Umwandlungsanspruch nicht gewählt hat
- **THEN** steht Verhinderungspflege vor dem Entlastungsbetrag, und der Umwandlungsanspruch kommt in seiner Tabelle nicht vor

#### Scenario: Rest verfällt am Quartalsende

- **WHEN** im Juni 2027 nach der Verteilung 31,00 € Entlastungsbetrag übrig sind
- **THEN** zeigt die Zelle „31,00 €, verfällt am 30.06.2027“, und der Juli beginnt ohne diesen Betrag

#### Scenario: Budgets reichen nicht

- **WHEN** im Mai 800,00 € anfallen und die gewählten Budgets nur 729,80 € decken
- **THEN** stehen in der Spalte „Privat“ 70,20 €
