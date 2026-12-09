# entlastungsbetrag-nutzung Specification

## Purpose

Anspruch auf den Entlastungsbetrag nach § 45b SGB XI und seine Nutzung beim Kunden sichtbar machen, pflegen und importieren.

## Requirements

### Requirement: Anspruch und Nutzung des Entlastungsbetrags

Die Kundenseite MUST den Anspruch auf den Entlastungsbetrag zeigen: ab Pflegegrad 1 den Monatsbetrag, der für den Kunden gilt (sein abweichender Monatsbetrag oder der gültige Budgetsatz des Mandanten), bei Pflegegrad 0 „kein Anspruch“. Je Kunde SHALL Nahbar festhalten, ob er seinen Entlastungsbetrag für Leistungen dieses Dienstes nutzt: „genutzt“, „nicht genutzt“ oder „nicht erfasst“, vorgegeben „nicht erfasst“. Die Nutzung MUST ändern dürfen, wer Kunden bearbeiten darf, und jede Änderung SHALL im Änderungsverlauf stehen. Die Kundenliste MUST nach der Nutzung filterbar sein. Der Kundenimport SHALL die Felder „Entlastungsbetrag genutzt“ (Aliasse „45b genutzt“, „Nutzt Entlastungsbetrag“) mit „ja“, „nein“, „x“ oder leer und „Entlastungsbetrag (€/Monat)“ (Aliasse „Entlastungsbetrag €“, „Betrag 45b“) für einen abweichenden Monatsbetrag anbieten. Ein Monatsbetrag gleich dem gültigen Budgetsatz MUST als „kein abweichender Betrag“ gespeichert werden. Ein unlesbarer Wert MUST ein Fehler der Zeile sein.

#### Scenario: Anspruch aus dem Pflegegrad

- **WHEN** Matthias die Kundenseiten von Frau Meier mit Pflegegrad 2 und von Herrn Krause ohne Pflegegrad öffnet und der Budgetsatz 131,00 € beträgt
- **THEN** zeigt Frau Meiers Seite „Entlastungsbetrag: Anspruch 131,00 €/Monat“, Herrn Krauses Seite „Entlastungsbetrag: kein Anspruch“

#### Scenario: Nutzung erfassen

- **WHEN** Matthias bei Frau Meier „Entlastungsbetrag genutzt: nicht genutzt“ speichert
- **THEN** zeigt ihre Kundenseite „Anspruch 131,00 €/Monat, nicht genutzt“, und der Änderungsverlauf nennt Matthias und die Änderung

#### Scenario: Kunden nach Nutzung filtern

- **WHEN** Matthias die Kundenliste nach „nicht genutzt“ filtert
- **THEN** zeigt sie nur Kunden mit „nicht genutzt“, und Kunden mit „nicht erfasst“ erscheinen erst mit dem Filter „nicht erfasst“

#### Scenario: Entlastungsbetrag importieren

- **WHEN** Matthias eine Kundenliste mit den Spalten „Entlastungsbetrag genutzt“ und „Entlastungsbetrag (€/Monat)“ importiert, in der Frau Meier „ja“ und „131,00“, Herr Krause „nein“ und eine leere Zelle und Frau Lange „x“ und „100,00“ trägt
- **THEN** ist Frau Meier „genutzt“ ohne abweichenden Betrag, Herr Krause „nicht genutzt“ und Frau Lange „genutzt“ mit einem Anspruch von 100,00 €/Monat

#### Scenario: Unlesbare Nutzung im Import

- **WHEN** Matthias eine Kundenliste hochlädt, in der Zeile 7 bei „Entlastungsbetrag genutzt“ „vielleicht“ steht
- **THEN** meldet die Vorschau für Zeile 7 den Fehler „Bitte ja oder nein angeben“, und der Import legt keinen Kunden an
