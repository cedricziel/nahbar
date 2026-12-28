## MODIFIED Requirements

### Requirement: Kostenträger mit Vertragsart

Der Kopf des Monatsblatts SHALL die Einrichtung mit Name, Anschrift und IK-Nummer, die versicherte Person mit Name, Geburtsdatum, Versichertennummer und Pflegegrad, den Zeitraum und den Kostenträger mit Vertragsgrundlage zeigen. Die Vertragsgrundlage MUST sich aus Empfänger und gewählten Budgets des Kunden ergeben (siehe `budgetkaskade`): Bei Abrechnung an einen Kostenträger „§ 45b SGB XI“, „Verhinderungspflege § 39 SGB XI“ und „Umwandlungsanspruch § 45a SGB XI“, je gewähltem Budget; bei Abrechnung an die Kundin selbst „Privat“. Umfasst der Nachweis beides, MUST er alle Grundlagen nennen. Hat die Kundin eine Pflegekasse als Kostenträger, MUST diese genannt werden, auch wenn privat abgerechnet wird. Der Text „Selbstzahler“ MUST nur bei einer Kundin ohne Pflegekasse und ohne Versichertennummer stehen.

#### Scenario: Vertragsart nach § 45b

- **WHEN** Frau Meier bei der Pflegekasse „AOK Musterland“ versichert ist und nur den Entlastungsbetrag nutzt
- **THEN** steht im Kopf „Kostenträger: AOK Musterland – § 45b SGB XI“ und ihre Versichertennummer

#### Scenario: Kein Selbstzahler bei Versicherten

- **WHEN** Frau Meier eine Versichertennummer und die Pflegekasse „AOK Musterland“ hat, ihr März aber privat abgerechnet wird
- **THEN** steht im Kopf „AOK Musterland – Privat“, nirgends „Selbstzahler“ und nirgends „§ 45b SGB XI“

#### Scenario: Verhinderungspflege im selben Monat

- **WHEN** Frau Meier Entlastungsbetrag und Verhinderungspflege nutzt und im März „Unterstützung im Alltag“ bekam
- **THEN** nennt der Kopf „§ 45b SGB XI, Verhinderungspflege § 39 SGB XI“, und das Raster hat eine Zeile für die Leistung

#### Scenario: Kasse und Privat im selben Monat

- **WHEN** Frau Meiers März zum Teil an die AOK Musterland und der Rest privat abgerechnet wird und Nicole den Leistungsnachweis für März ohne Rechnungsbezug öffnet
- **THEN** nennt der Kopf „AOK Musterland – § 45b SGB XI, Privat“
