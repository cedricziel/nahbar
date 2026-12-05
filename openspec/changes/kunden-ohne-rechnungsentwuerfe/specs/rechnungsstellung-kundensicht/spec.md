# Spec Delta

## Purpose

Kundinnen und Kunden sehen ihre Rechnungen erst, wenn das Büro sie ausgestellt hat.

## ADDED Requirements

### Requirement: Entwürfe bleiben intern

Das System MUST Benutzern der Rolle `client` ausschließlich Rechnungen der eigenen Kundin oder des eigenen Kunden im Status `issued`, `paid` oder `cancelled` zeigen. Rechnungen im Status `draft` MUST für diese Rolle in der Liste fehlen, auch mit dem Filter `status=draft`, und Detailansicht, PDF und Leistungsnachweis eines Entwurfs MUST mit `404` antworten. Für `office` und `pdl` ändert sich nichts.

#### Scenario: Liste ohne Entwürfe

- **GIVEN** eine Kundin hat eine ausgestellte Rechnung und einen Entwurf
- **WHEN** ihr Zugang die Rechnungsliste abruft
- **THEN** enthält die Liste nur die ausgestellte Rechnung

#### Scenario: Entwurf direkt aufrufen

- **WHEN** der Zugang der Kundin Detail, PDF oder Leistungsnachweis des Entwurfs abruft
- **THEN** antwortet das System mit `404`, während `office` dieselben Aufrufe mit `200` erhält

#### Scenario: Ausgestellte Rechnung bleibt sichtbar

- **WHEN** das Büro den Entwurf ausstellt
- **THEN** erscheint die Rechnung in der Liste der Kundin und ihre Detailansicht antwortet mit `200`
