## MODIFIED Requirements

### Requirement: Unterschrift in PDF und CSV

Das PDF einer genehmigten Abrechnung MUST unter den Summen eine Bestätigung der Kraft enthalten: den Satz „Ich bestätige, dass ich die aufgeführten Fahrten dienstlich durchgeführt habe.“, bei unterschriebenen Abrechnungen das Bild der Unterschrift mit Name und Datum, sonst eine leere Unterschriftszeile. Einzel-CSV und Lohnexport MUST als letzte Spalte „Unterschrieben am“ enthalten, die Einzel-CSV mit dem Datum oder leer. Der Lohnexport MUST nur genehmigte und unterschriebene Abrechnungen enthalten; genehmigte Abrechnungen ohne Unterschrift MUST fehlen, und Nahbar MUST sie vor dem Herunterladen mit Name und Monat nennen.

#### Scenario: PDF mit Unterschrift

- **WHEN** Matthias das PDF von Petras unterschriebener Abrechnung für November 2026 herunterlädt
- **THEN** enthält es den Bestätigungssatz, Petras Namen, das Datum der Unterschrift und ihre Unterschrift

#### Scenario: PDF vor der Unterschrift

- **WHEN** Matthias das PDF einer genehmigten, nicht unterschriebenen Abrechnung herunterlädt
- **THEN** enthält es den Bestätigungssatz und eine leere Unterschriftszeile

#### Scenario: Lohnexport mit Unterschriftsdatum

- **WHEN** Matthias den Lohnexport für November 2026 mit Petras unterschriebener und Peters nicht unterschriebener Abrechnung herunterlädt
- **THEN** enthält er Petras Abrechnung mit dem Datum in der letzten Spalte „Unterschrieben am“, Peters Abrechnung fehlt, und der Export meldet eine Abrechnung ohne Unterschrift

#### Scenario: Hinweis auf fehlende Unterschriften

- **WHEN** Matthias auf der Fahrtkostenseite den Lohnexport für November 2026 öffnet und Peters genehmigte Abrechnung noch nicht unterschrieben ist
- **THEN** zeigt die Seite vor dem Herunterladen „Nicht im Lohnexport, weil die Unterschrift fehlt: Peter (November 2026)“ mit einem Link auf den Filter „Unterschrift offen“

#### Scenario: Nach der Unterschrift im Export

- **WHEN** Peter seine Abrechnung für November 2026 unterschreibt und Matthias den Lohnexport danach erneut herunterlädt
- **THEN** enthält der Export Peters Abrechnung mit dem Datum der Unterschrift, und der Export meldet keine Abrechnung ohne Unterschrift
