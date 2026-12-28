## ADDED Requirements

### Requirement: Spalten der Kundenliste

Die Kundenliste SHALL je Kunde Name, Kennung, Pflegegrad, Telefon, Versichertennummer, Kostenträger und Status zeigen. Sie MUST NOT Spalten für Budget und Entlastungsbetrag zeigen. Der CSV-Export MUST Kennung, Telefon und Versichertennummer enthalten.

#### Scenario: Spalten der Kundenliste

- **WHEN** Matthias die Kundenliste öffnet
- **THEN** sieht er bei Frau Meier Kennung, Telefon und Versichertennummer, aber kein Budget und keinen Entlastungsbetrag

### Requirement: Kennung des Kunden

Wer Kunden bearbeiten darf, SHALL je Kunde eine Kennung als Freitext mit höchstens 100 Zeichen festhalten können. Die Kennung MUST freiwillig sein und MUST NOT auf Eindeutigkeit geprüft werden. Jede Änderung SHALL im Änderungsverlauf stehen. Der eigene Zugang des Kunden MUST die Kennung nicht erhalten. Beim Archivieren MUST die Kennung gelöscht werden, auch im Änderungsverlauf.

#### Scenario: Kennung erfassen

- **WHEN** Matthias bei Frau Meier die Kennung „Tour Süd / 17“ speichert
- **THEN** steht „Tour Süd / 17“ in der Kundenliste und in der Kundenakte

#### Scenario: Kennung zu lang

- **WHEN** Matthias eine Kennung mit 101 Zeichen speichert
- **THEN** lehnt Nahbar sie am Feld mit „Die Kennung darf höchstens 100 Zeichen lang sein“ ab

#### Scenario: Kennung bleibt im Büro

- **WHEN** Frau Meier mit ihrem eigenen Zugang ihre Daten abruft
- **THEN** enthält die Antwort die Kennung nicht
