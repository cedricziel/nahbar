# Spec Delta

## ADDED Requirements

### Requirement: Prognose je Quartal ab 2027

Das System SHALL die Prognose ab 2027 je Quartal rechnen: Ein Quartal MUST NOT mit dem Betrag eines anderen Quartals ausgeglichen werden. Reicht der Betrag in einem Quartal nicht für erbrachte und geplante Einsätze, MUST der Rest negativ sein und der Tag des Einsatzes genannt werden, der das Quartal übersteigt. Sonst MUST der Rest der des vierten Quartals sein. Bereits abgerechnete Überschreitungen MUST NOT erneut zählen.

#### Scenario: Quartal reicht nicht

- **WHEN** Frau Meier 2027 einen eigenen Betrag von 100,00 € je Monat hat und ihre Serie im ersten Quartal 13 Einsätze zu je 45,00 € vorsieht
- **THEN** zeigt die Prognose minus 285,00 € und als Tag der Erschöpfung den 16. Februar 2027, obwohl die späteren Quartale frei sind
