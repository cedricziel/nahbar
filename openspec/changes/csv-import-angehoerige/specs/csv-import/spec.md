# Spec Delta

## ADDED Requirements

### Requirement: Angehörige beim Kunden-Import

Das System SHALL beim Kunden-Import die Felder Kontakt (Name), Kontakt (Beziehung), Kontakt (Telefon) und Kontakt (E-Mail) anbieten und aus ihnen einen Kontakt des Kunden anlegen, mit denselben Regeln und derselben Normalisierung wie bei der Eingabe von Hand. Spalten wie „Angehöriger“, „Beziehung“, „Telefon Angehöriger“ und „E-Mail Angehöriger“ MUST als Zuordnung vorgeschlagen werden. Ohne Namen MUST kein Kontakt entstehen; nennt die Zeile ohne Namen Beziehung, Telefon oder E-Mail-Adresse, MUST das System sie mit dem Grund „Name des Kontakts fehlt“ melden. Der importierte Kontakt MUST nicht bevollmächtigt sein. Er MUST nur dort sichtbar sein, wo Kontakte von Hand angelegter Kunden sichtbar sind, in der Feldansicht nur bei eigenen Kunden.

#### Scenario: Angehöriger wird Kontakt des Kunden

- **Story:** S19 AK1
- **WHEN** Matthias eine Kundendatei mit den Spalten „Angehöriger“, „Beziehung“, „Telefon Angehöriger“ und „E-Mail Angehöriger“ importiert
- **THEN** hat jeder Kunde mit Angehörigem genau einen Kontakt mit Name, Beziehung, Telefon und E-Mail-Adresse, der nicht bevollmächtigt ist, und ein Kunde ohne Angehörigen hat keinen

#### Scenario: Kontakt ohne Namen

- **Story:** S19 AK4
- **WHEN** Zeile 1 der Datei eine Beziehung oder Telefonnummer, aber keinen Namen des Angehörigen nennt
- **THEN** meldet das System Zeile 1 mit der Spalte des Namens und dem Grund „Name des Kontakts fehlt“, und es entsteht kein Kunde der Datei
