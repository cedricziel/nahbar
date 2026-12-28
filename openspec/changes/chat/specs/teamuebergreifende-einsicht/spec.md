# Spec Delta

## MODIFIED Requirements

### Requirement: Rollenebenen des Betriebs

Die Ebenen des Betriebs MUST sich so auf die Systemrollen abbilden: Geschäftsführung auf `geschaeftsfuehrung` und `buero` („Admin“), PDL auf `pdl`, Teamleitung auf `teamleitung`, ausführende Mitarbeitende auf `betreuungskraft`. `geschaeftsfuehrung`, `buero` und `pdl` MUST alle Teams sehen und ändern dürfen. `teamleitung` MUST alle Teams sehen und nur das eigene ändern dürfen. `betreuungskraft` MUST weiterhin nur die eigenen veröffentlichten Einsätze, Abwesenheiten und Fahrten sehen. Ausnahme: Verknüpft jemand einen veröffentlichten Einsatz mit einer Nachricht im Chat, MUST eine Betreuungskraft als Mitglied des Raums dessen Tag, Uhrzeit und Leistung sehen, aber weder Kunde noch Anschrift.

#### Scenario: PDL sieht und plant alle Teams

- **WHEN** die PDL eine Serie für Sandra aus Team Süd anlegt und den Dienstplan von Team Nord öffnet
- **THEN** legt Nahbar die Serie an, und der Dienstplan zeigt Team Nord

#### Scenario: Betreuungskraft sieht nur Eigenes

- **WHEN** Petra die Einsatzliste der Woche und den Urlaubskalender abruft
- **THEN** enthalten beide nur ihre eigenen veröffentlichten Einsätze und Abwesenheiten, und der Dienstplan antwortet mit 403

#### Scenario: Fremder Einsatz im Chat

- **WHEN** Aylin ihren veröffentlichten Einsatz in einem Raum verknüpft und Petra die Nachricht liest
- **THEN** sieht Petra Tag, Uhrzeit und Leistung, aber weder Kunde noch Anschrift, und ihre Einsatzliste bleibt unverändert
