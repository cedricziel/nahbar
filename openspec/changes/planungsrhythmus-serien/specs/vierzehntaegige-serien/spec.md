## MODIFIED Requirements

### Requirement: Rhythmus einer Serie

Jede Serie MUST einen Rhythmus haben: eines der Muster aus `planungsrhythmus` (wöchentlich jede N. Woche an einem oder mehreren Wochentagen, täglich oder monatlich). „Wöchentlich“ bedeutet jede Woche, „14-tägig“ jede 2. Woche an einem Wochentag. Bestehende und importierte Serien SHALL wöchentlich oder 14-tägig an ihrem einen Wochentag sein, so wie vor der Änderung. Eine 14-tägige Serie MUST eine Startwoche haben; Besuche SHALL nur in der Startwoche und in jeder zweiten Woche danach entstehen, am Wochentag der Serie. Ohne Angabe SHALL die Startwoche die Woche sein, in der die Serie gilt. Der Dienstplan MUST den Rhythmus an der Serie anzeigen.

#### Scenario: 14-tägige Serie anlegen

- **WHEN** Nicole für Werner Müller eine 14-tägige Serie mit Petra dienstags 09:00–12:00 ab Montag, 4. Januar 2027 anlegt
- **THEN** entstehen Besuche am 5. und 19. Januar und am 2. Februar 2027, aber keine am 12. und 26. Januar, und die Serie trägt den Hinweis „alle 14 Tage“

#### Scenario: Startwoche bestimmt die Wochen

- **WHEN** Nicole eine 14-tägige Serie ab dem 4. Januar 2027 mit der Startwoche ab 11. Januar 2027 anlegt
- **THEN** liegt der erste Besuch am 12. Januar 2027 und danach jede zweite Woche, und die Woche ab 4. Januar bleibt für diese Serie leer

#### Scenario: Wochenansicht in der freien Woche

- **WHEN** Nicole die Woche ab 11. Januar 2027 öffnet, in der die 14-tägige Serie von Werner Müller nicht läuft
- **THEN** zeigt der Dienstplan für Werner Müller dienstags keinen Einsatz, und in der Woche ab 18. Januar steht er wieder dort

#### Scenario: Bestehende Serien bleiben wöchentlich

- **WHEN** die Änderung eingespielt wird und Nicole die Serie von Frau Meier öffnet, die vorher bestand
- **THEN** ist die Serie wöchentlich, und ihre Besuche liegen unverändert in jeder Woche

#### Scenario: Bestehende 14-tägige Serie bleibt jede 2. Woche

- **WHEN** die Änderung `planungsrhythmus-serien` eingespielt wird und Nicole die 14-tägige Serie von Werner Müller öffnet, die dienstags mit Startwoche ab 4. Januar 2027 läuft
- **THEN** zeigt der Dialog „Wöchentlich, jede 2. Woche, Dienstag“ mit derselben Startwoche, und die Besuche liegen unverändert am 5. und 19. Januar 2027
