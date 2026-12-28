## ADDED Requirements

### Requirement: Vertragsgrundlage auf der Rechnung

Jede Rechnung MUST ihre Vertragsgrundlage im PDF und im Rechnungsdetail der App zeigen, als „Vertragsgrundlage: …“ nach der Verteilung in der Abrechnung (siehe `budgetkaskade`): genau eines von „§ 45b SGB XI“, „Verhinderungspflege § 39 SGB XI“ und „Umwandlungsanspruch § 45a SGB XI“ bei Rechnungen an einen Kostenträger, weil jede Rechnung nur ein Budget belastet, „Privat“ bei Rechnungen an die Kundin selbst. Rechnungen an einen Kostenträger MUST zusätzlich „Abrechnung aufgrund Abtretungserklärung“ tragen, wenn für ihr Budget eine gültige Abtretungserklärung vorliegt, und MUST NOT den Satz ohne eine solche tragen. Ausgestellte Rechnungen mit gespeichertem PDF MUST unverändert bleiben.

#### Scenario: Kassenrechnung nach § 45b

- **WHEN** Nicole die Märzrechnung von Frau Meier an die AOK Musterland über „Unterstützung im Alltag“ und die Anfahrtspauschale als PDF öffnet
- **THEN** steht dort „Vertragsgrundlage: § 45b SGB XI“ und „Abrechnung aufgrund Abtretungserklärung“

#### Scenario: Kassenrechnung über Verhinderungspflege

- **WHEN** die Märzrechnung von Frau Meier an die AOK Musterland ganz aus der Verhinderungspflege bezahlt wird
- **THEN** steht im PDF „Vertragsgrundlage: Verhinderungspflege § 39 SGB XI“ und nirgends „§ 45b SGB XI“

#### Scenario: Privatrechnung

- **WHEN** Nicole die private Märzrechnung von Frau Meier als PDF öffnet
- **THEN** steht dort „Vertragsgrundlage: Privat“ und weder „Abtretungserklärung“ noch „§ 45b SGB XI“

#### Scenario: Vertragsgrundlage im Rechnungsdetail

- **WHEN** Matthias in der App die Märzrechnung von Frau Meier an die AOK Musterland öffnet
- **THEN** zeigt der Kopf des Rechnungsdetails „Vertragsgrundlage“ mit „§ 45b SGB XI“, und die API liefert dafür `contractBasis` mit genau diesem Wert

#### Scenario: Festgeschriebene Rechnung bleibt

- **WHEN** Nicole das PDF einer Rechnung abruft, die vor dieser Änderung ausgestellt und festgeschrieben wurde
- **THEN** ist das PDF byte-gleich mit dem gespeicherten, auch wenn es keine Zeile „Vertragsgrundlage“ enthält
