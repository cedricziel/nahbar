# Spec Delta

## Purpose

Das Mahnwesen rechnet mit dem offenen Betrag nach Zahlungen und Kürzungen.

## MODIFIED Requirements

### Requirement: Überfällige Rechnungen

Das System SHALL eine Rechnung als überfällig führen, wenn sie ausgestellt, nicht vollständig bezahlt und nicht storniert ist, einen positiven offenen Betrag hat und ihr Fälligkeitsdatum vor dem heutigen Tag liegt. Für jede überfällige Rechnung MUST das System Tage überfällig, aktuelle Mahnstufe, bisherige Mahngebühren und den offenen Betrag einschließlich Gebühren liefern, wobei Zahlungen und Kürzungen abgezogen sind.

#### Scenario: Rechnung wird überfällig

- **WHEN** das Fälligkeitsdatum einer ausgestellten Rechnung 20 Tage zurückliegt
- **THEN** erscheint sie in der Mahnliste mit 20 Tagen überfällig und Mahnstufe 0

#### Scenario: Gutschrift

- **WHEN** eine Stornorechnung mit negativem Betrag überfällig wäre
- **THEN** erscheint sie nicht in der Mahnliste

#### Scenario: Teilzahlung

- **WHEN** auf eine überfällige Rechnung über 393,00 € 200,00 € gezahlt wurden
- **THEN** zeigt die Mahnliste 193,00 € zuzüglich Gebühren als offen

### Requirement: Mahnung nur bei offener Forderung

Das System MUST Mahnungen für Rechnungen ablehnen, die bezahlt, storniert, Entwurf, noch nicht fällig oder Gutschriften sind oder keinen offenen Betrag haben. Mit dem vollständigen Ausgleich einer Rechnung durch Zahlungen und Kürzungen SHALL das Mahnwesen enden: die Rechnung erscheint nicht mehr in der Mahnliste, der Verlauf bleibt abrufbar.

#### Scenario: Bezahlte Rechnung

- **WHEN** eine gemahnte Rechnung als bezahlt gebucht wird
- **THEN** verschwindet sie aus der Mahnliste und weitere Mahnungen werden abgelehnt
- **AND** der bisherige Mahnverlauf bleibt einsehbar

#### Scenario: Ausgleich durch Kürzung

- **WHEN** der Rest einer teilweise bezahlten Rechnung als Kürzung gebucht wird
- **THEN** verschwindet sie aus der Mahnliste

## ADDED Requirements

### Requirement: Teilzahlungen im Mahnschreiben

Das Mahnschreiben SHALL bereits gezahlte und gekürzte Beträge nennen, wenn es welche gibt, und den offenen Betrag aus Rechnungssumme abzüglich dieser Beträge zuzüglich Gebühren berechnen.

#### Scenario: Mahnung nach Teilzahlung

- **WHEN** zu einer Rechnung über 393,00 € mit 200,00 € Zahlung Stufe 1 ohne Gebühr erfasst ist
- **THEN** nennt das Schreiben 200,00 € bereits gezahlt und 193,00 € offen
