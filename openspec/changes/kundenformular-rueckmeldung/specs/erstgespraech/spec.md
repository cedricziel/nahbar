## ADDED Requirements

### Requirement: Stammdaten aus dem Erstgespräch oben im Kundendialog

Der Kundendialog MUST „E-Mail für Rechnungen“ nach „Telefon“ bei den Stammdaten und „Versicherungsart“ nach „Versichertennummer“ zeigen, nicht im Abschnitt „Erstgespräch“. Beide MUST auch dann sichtbar sein, wenn der Abschnitt auf schmalen Bildschirmen eingeklappt ist. Eine Ablehnung des Servers MUST am jeweiligen Feld erscheinen. Die Karte „Erstgespräch“ der Kundenseite zeigt beide Angaben weiterhin.

#### Scenario: Rechnungs-E-Mail und Versicherungsart bei den Stammdaten

- **WHEN** Matthias „Neuen Kunden anlegen“ öffnet
- **THEN** stehen beide Felder über dem Abschnitt „Erstgespräch“, und eine dort eingegebene E-Mail wird gespeichert

#### Scenario: Abgelehnte Angaben bei den Stammdaten

- **WHEN** der Server „E-Mail für Rechnungen“ oder „Versicherungsart“ ablehnt
- **THEN** zeigt der Dialog die Meldung am jeweiligen Feld
