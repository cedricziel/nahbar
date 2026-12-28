## ADDED Requirements

### Requirement: Kundenseite in Reitern

Die Kundenseite SHALL die Reiter Übersicht, Stammdaten, Kontakte, Budgets, Dokumente und Verlauf zeigen. Ein Reiter, dessen Inhalt die Rolle nicht sehen darf, MUST fehlen: Dokumente ohne das Recht auf Kundendokumente, Verlauf ohne das Recht auf das Änderungsprotokoll.

#### Scenario: Reiter der Kundenakte

- **WHEN** das Büro einen Kunden öffnet
- **THEN** ist die Übersicht offen und die übrigen Reiter zeigen Stammdaten mit Erstgespräch, Kontakte, Budgets und Dokumente

#### Scenario: Reiter ohne Berechtigung fehlen

- **WHEN** eine Person ohne Recht auf das Änderungsprotokoll die Kundenseite mit dem Reiter Verlauf aufruft
- **THEN** fehlt der Reiter Verlauf und die Übersicht ist offen

### Requirement: Das Wichtigste auf einen Blick

Die Übersicht SHALL die Besonderheiten des Kunden zuoberst, die Eckdaten, das Budget in Kurzform, die nächsten geplanten und die letzten Einsätze zeigen.

#### Scenario: Übersicht zeigt das Wichtigste

- **WHEN** das Büro einen Kunden öffnet
- **THEN** stehen Besonderheiten, Eckdaten, Budget, „Nächste Einsätze“ und „Letzte Einsätze“ auf der Übersicht

#### Scenario: Kontakte mit Bevollmächtigung

- **WHEN** das Büro den Reiter Kontakte öffnet
- **THEN** stehen die Angehörigen mit Beziehung, Telefon und E-Mail da, Bevollmächtigte sind gekennzeichnet, und ein erfasster Hausarzt steht darunter

### Requirement: Reiter in der Adresse

Der offene Reiter MUST Teil der Adresse der Kundenseite sein, damit er das Neuladen übersteht und verlinkt werden kann. Eine Adresse ohne Reiter SHALL die Übersicht öffnen.

#### Scenario: Reiter ist verlinkbar

- **WHEN** das Büro den Reiter Budgets wählt
- **THEN** nennt die Adresse diesen Reiter

#### Scenario: Reiterleiste auf schmalen Bildschirmen

- **WHEN** die Kundenseite 320 Pixel breit ist, hell oder dunkel
- **THEN** lässt sich die Reiterleiste verschieben und jeder Reiter ohne Überlauf öffnen

### Requirement: Budget dort, wo geplant wird

Der Dialog „Einsatz planen“ SHALL das verfügbare Budget und den Verbrauch des gewählten Kunden zeigen. Die Budget-Warnungen SHALL am Ende des Dashboards stehen.

#### Scenario: Budgethinweis beim Einsatz planen

- **WHEN** die Planung den Dialog „Einsatz planen“ öffnet
- **THEN** steht beim Kunden sein Budget mit dem verbrauchten Anteil

#### Scenario: Budget-Warnungen am Ende des Dashboards

- **WHEN** die Leitung das Dashboard öffnet
- **THEN** stehen die Budget-Warnungen unter den übrigen Karten
