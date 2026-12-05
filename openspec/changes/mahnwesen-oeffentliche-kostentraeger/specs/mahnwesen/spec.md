# Spec Delta

## ADDED Requirements

### Requirement: Öffentliche Kostenträger ohne Mahngebühren

Ist eine Rechnung an einen öffentlichen Kostenträger gerichtet (Typ `pflegekasse`, `social_welfare` oder `municipality`), MUST das System jede Stufe abweichend von den Gebühren des Mandanten mit 0 EUR erfassen, und die Mahnliste MUST die Rechnung als `publicPayer` kennzeichnen. Für alle anderen Kostenträger und Rechnungen ohne Kostenträger gelten die Gebühren des Mandanten.

#### Scenario: Pflegekasse

- **WHEN** eine überfällige Rechnung an eine Pflegekasse oder das Sozialamt dreimal gemahnt wird
- **THEN** erfasst das System alle drei Stufen mit 0 EUR, auch wenn der Mandant Gebühren hinterlegt hat
- **AND** die Mahnliste nennt für die nächste Stufe 0 EUR

#### Scenario: Private Versicherung

- **WHEN** eine überfällige Rechnung an eine private Versicherung oder einen Selbstzahler gemahnt wird
- **THEN** gelten die Gebühren des Mandanten

### Requirement: Zahlungserinnerungen an öffentliche Kostenträger

Das Schreiben an einen öffentlichen Kostenträger MUST abweichend von den Mahnschreiben die Überschrift „Zahlungserinnerung", „2. Zahlungserinnerung" oder „3. Zahlungserinnerung" tragen. Es MUST weder „Mahnung" noch Mahngebühren nennen und keine weiteren Schritte ankündigen; Briefkopf, Beträge, Zahlungsfrist und Bankverbindung bleiben wie beim Mahnschreiben.

#### Scenario: Schreiben an eine Pflegekasse

- **WHEN** Stufe 2 einer Rechnung an eine Pflegekasse erfasst wurde und das Schreiben abgerufen wird
- **THEN** trägt es die Überschrift „2. Zahlungserinnerung" und enthält weder „Mahnung" noch „Mahngebühren"

### Requirement: Öffentliche Kostenträger in der App

Die App SHALL Rechnungen an öffentliche Kostenträger in der Mahnliste mit „ohne Gebühren" kennzeichnen und ihre Stufen als „Erinnerung", „2. Erinnerung" und „3. Erinnerung" bezeichnen. Der Dialog MUST für diese Rechnungen „Zahlungserinnerung" statt „Mahnung" nennen und keine Gebühr ausweisen.

#### Scenario: Erinnerung an die Pflegekasse

- **WHEN** ein Büro-Benutzer bei einer überfälligen Rechnung an eine Pflegekasse auf Stufe 1 „Erinnern" wählt
- **THEN** zeigt der Dialog „Zahlungserinnerung zu" mit der Rechnungsnummer und „Nächste Stufe: 2. Erinnerung · ohne Gebühr"
