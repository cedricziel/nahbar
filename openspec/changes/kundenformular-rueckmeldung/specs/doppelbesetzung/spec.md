## ADDED Requirements

### Requirement: Zwei Kräfte nicht beim Anlegen

Der Dialog für neue Kunden MUST NOT nach zwei Kräften fragen; ein neuer Kunde SHALL mit einer Kraft beginnen. Der Bedarfsdialog der Kundenseite und das Planen eines Besuchs mit zweiter Kraft bleiben unverändert.

#### Scenario: Neuer Kunde beginnt mit einer Kraft

- **WHEN** Matthias beim Anlegen eines Kunden einen wöchentlichen Rhythmus wählt
- **THEN** wird keine Angabe „Braucht 2 Kräfte“ angeboten
