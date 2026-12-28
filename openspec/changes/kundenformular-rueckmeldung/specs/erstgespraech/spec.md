## ADDED Requirements

### Requirement: Stammdaten aus dem Erstgespräch oben im Kundendialog

Der Kundendialog MUST „E-Mail für Rechnungen“ nach „Telefon“ bei den Stammdaten und die Angaben zur Abrechnung in der Reihenfolge Kostenträger, Versichertennummer, Abrechnungsart zeigen, nicht im Abschnitt „Erstgespräch“. Die Versicherungsart MUST aus dem Kostenträger folgen und änderbar bleiben. Beide MUST auch dann sichtbar sein, wenn der Abschnitt auf schmalen Bildschirmen eingeklappt ist. Eine Ablehnung des Servers MUST am jeweiligen Feld erscheinen. Die Karte „Erstgespräch“ der Kundenseite zeigt beide Angaben weiterhin.

#### Scenario: Rechnungs-E-Mail und Versicherungsart bei den Stammdaten

- **WHEN** Matthias „Neuen Kunden anlegen“ öffnet
- **THEN** stehen beide Felder über dem Abschnitt „Erstgespräch“, und eine dort eingegebene E-Mail wird gespeichert

#### Scenario: Versicherungsart aus dem Kostenträger

- **WHEN** Matthias als Kostenträger eine Pflegekasse und danach eine private Versicherung wählt
- **THEN** steht die Versicherungsart erst auf „gesetzlich“, dann auf „privat“

#### Scenario: Abgelehnte Angaben bei den Stammdaten

- **WHEN** der Server „E-Mail für Rechnungen“ oder „Versicherungsart“ ablehnt
- **THEN** zeigt der Dialog die Meldung am jeweiligen Feld
