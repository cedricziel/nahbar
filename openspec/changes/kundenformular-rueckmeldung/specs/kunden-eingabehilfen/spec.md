## ADDED Requirements

### Requirement: Anschrift der Kontakte

Ein Kontakt oder Angehöriger eines Kunden SHALL optional Straße, Postleitzahl und Ort haben können. Eine Postleitzahl MUST aus fünf Ziffern bestehen; eine Ablehnung MUST am Feld des betroffenen Kontakts erscheinen. Der Kundendialog MUST zur Postleitzahl eines Kontakts den Ort wie beim Kunden vorschlagen. Die Kundenseite MUST die Anschrift beim Kontakt zeigen. Kontakte ohne Anschrift MUST gültig bleiben. Die Datenauskunft eines Kunden MUST die Anschrift enthalten, Löschung oder Anonymisierung MUST sie entfernen. Die Feld-App MUST NOT die Anschrift eines Kontakts erhalten.

#### Scenario: Anschrift eines Angehörigen speichern

- **WHEN** Matthias beim Kontakt „Tochter Anna“ Straße, Postleitzahl und Ort erfasst und speichert
- **THEN** zeigt die Kundenseite die Anschrift beim Kontakt

#### Scenario: Kontakt ohne Anschrift bleibt gültig

- **WHEN** ein Kunde mit einem früher erfassten Kontakt ohne Anschrift gespeichert wird
- **THEN** nimmt Nahbar die Änderung an, und die Anschrift bleibt leer

#### Scenario: Unbrauchbare Postleitzahl eines Kontakts

- **WHEN** Matthias beim Kontakt die Postleitzahl „4146“ speichert
- **THEN** lehnt Nahbar die Eingabe mit `422` am Postleitzahlfeld dieses Kontakts ab

#### Scenario: Ort zur Postleitzahl eines Kontakts

- **WHEN** Matthias beim Kontakt eine Postleitzahl mit genau einem Ort eingibt und „Ort“ leer ist
- **THEN** füllt der Dialog den Ort des Kontakts und lässt die Anschrift des Kunden unverändert

#### Scenario: Anschrift eines Kontakts in Auskunft und Löschung

- **WHEN** das Büro die Datenauskunft eines Kunden erstellt und ihn später anonymisiert
- **THEN** enthält die Auskunft die Anschrift des Kontakts, und danach ist sie weder am Kunden noch im Änderungsverlauf vorhanden

#### Scenario: Keine Anschrift eines Angehörigen in der Feld-App

- **WHEN** Petra einen eigenen veröffentlichten Einsatz bei diesem Kunden öffnet
- **THEN** enthält die Antwort den Kontakt ohne seine Anschrift
