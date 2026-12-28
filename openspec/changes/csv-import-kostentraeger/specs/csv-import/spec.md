# Spec Delta

## ADDED Requirements

### Requirement: Kostenträger beim Kunden-Import

Das System SHALL beim Kunden-Import das Feld Kostenträger anbieten, das der Spalte „Krankenkasse“ oder „Kostenträger“ zugeordnet vorgeschlagen wird. Das System MUST den Namen einem aktiven Kostenträger des Mandanten zuordnen und ihn als Kostenträger des Kunden speichern. Die Zuordnung MUST Groß- und Kleinschreibung, Leerzeichen, Bindestriche und Umlautschreibung übergehen und MUST nicht unscharf raten. Nennt eine Zeile einen Kostenträger, den es im Mandanten nicht gibt, MUST das System die Zeile mit dem Grund „Kostenträger nicht gefunden“ melden, bei zwei gleich benannten Kostenträgern mit „Kostenträger nicht eindeutig“. Der Kundenimport MUST keinen Kostenträger anlegen; dafür gibt es den Import der Kassenstammdaten. Die Einträge „Privatversichert“, „Selbstzahler“ und eine leere Zelle MUST einen Selbstzahler ohne Kostenträger ergeben. Die Abrechnungsart des importierten Kunden MUST `private` bleiben.

#### Scenario: Kostenträger wird zugeordnet

- **Story:** S19 AK1
- **WHEN** Matthias eine Kundendatei importiert, deren Spalte „Krankenkasse“ „techniker krankenkasse“ und „DAK Gesundheit“ nennt und die Kostenträger „Techniker Krankenkasse“ und „DAK-Gesundheit“ im Mandanten angelegt sind
- **THEN** zeigt die Vorschau den Kostenträger je Zeile, und die importierten Kunden haben diese Kostenträger

#### Scenario: Privatversichert ist Selbstzahler

- **Story:** S19 AK1
- **WHEN** die Krankenkasse einer Zeile „Privatversichert“ lautet oder leer ist
- **THEN** hat der importierte Kunde keinen Kostenträger und die Abrechnungsart Selbstzahler, und es entsteht kein Kostenträger „Privatversichert“

#### Scenario: Unbekannter Kostenträger

- **Story:** S19 AK4
- **WHEN** Zeile 2 der Datei einen Kostenträger nennt, den es im Mandanten nicht gibt, etwa „TK“
- **THEN** meldet das System Zeile 2 mit der Spalte Krankenkasse und dem Grund „Kostenträger nicht gefunden“, es entsteht kein Kunde der Datei und kein Kostenträger

### Requirement: Import der Kassenstammdaten

Das System SHALL Kostenträger wie Kunden aus CSV oder Excel importieren, mit Zuordnung, Vorschau, Presets und der Regel alles oder nichts. Felder: Name und Art (Pflicht), IK-Nummer, Straße, PLZ, Ort, Telefon, E-Mail für Rechnungen, Versandweg und Ansprechpartner. Rechnungswege je Budget pflegt das Büro in der Maske (Capability `kassenstammdaten`). Für den Import MUST die Berechtigung `kataloge.bearbeiten` nötig sein. Die Regeln der manuellen Eingabe MUST gelten. Gibt es einen Kostenträger mit derselben IK-Nummer oder, ohne IK-Nummer, mit demselben Namen, MUST die Vorschau ihn als „wird aktualisiert“ zeigen und der Import seine Angaben übernehmen, ohne vorhandene Werte mit leeren Zellen zu überschreiben. Ein inaktiver Kostenträger MUST dabei inaktiv bleiben. Der Versandweg der Datei MUST für jedes Budget gelten, dessen Rechnung nicht an eine andere Stelle geht. Trifft eine Zeile mehrere Kostenträger oder steht ein Kostenträger zweimal in der Datei, MUST das ein Fehler der Zeile sein. Importierte Kostenträger MUST danach in den Stammdaten änderbar und deaktivierbar sein.

#### Scenario: Kassen vor den Kunden importieren

- **WHEN** Matthias eine Datei mit zwölf Kassen importiert und danach die Kundendatei, die nur diese Kassen nennt
- **THEN** sind zwölf Kostenträger angelegt, und jeder Kunde hat seinen Kostenträger

#### Scenario: Kasse gibt es schon

- **WHEN** die Datei eine Kasse mit der IK-Nummer eines vorhandenen Kostenträgers und einer neuen E-Mail, aber leerer Telefonnummer nennt
- **THEN** zeigt die Vorschau „wird aktualisiert“, und nach dem Import ist die E-Mail neu und die Telefonnummer unverändert

#### Scenario: Unbekannte Art

- **WHEN** eine Zeile als Art „Verein“ nennt
- **THEN** nennt die Vorschau Zeile, Spalte und die erlaubten Arten, und nichts wird importiert

#### Scenario: Ohne Berechtigung

- **WHEN** Petra die Kassendatei importieren will
- **THEN** antwortet das System mit `403`
