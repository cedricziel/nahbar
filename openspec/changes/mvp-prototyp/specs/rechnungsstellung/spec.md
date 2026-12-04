# Spec Delta

## Purpose

Rechnungen für erbrachte Betreuungsleistungen je Kostenträger erstellen: aus abgeschlossenen Einsätzen, mit fortlaufender Nummer, PDF und nachvollziehbarem Storno.

## ADDED Requirements

### Requirement: Rechnung je Kostenträger

Das System SHALL Rechnungen für einen Kunden, einen Kostenträger und einen Abrechnungszeitraum erstellen. Bei mehreren Kostenträgern MUST je Kostenträger eine eigene Rechnung entstehen; eine automatische Aufteilung auf mehrere Empfänger erfolgt nicht.

#### Scenario: Rechnung an Pflegekasse

- **WHEN** ein Benutzer für einen Kunden mit Abtretung eine Rechnung für den Vormonat erstellt
- **THEN** wird die Pflegekasse als Rechnungsempfänger verwendet

#### Scenario: Rechnung an Selbstzahler

- **WHEN** ein Kunde die Abrechnungsart `private` hat
- **THEN** wird der Kunde als Rechnungsempfänger verwendet

### Requirement: Positionen aus Einsätzen

Das System SHALL abgeschlossene, noch nicht abgerechnete Einsätze des Zeitraums nach Leistungsart gruppieren und als Rechnungspositionen übernehmen. Menge MUST in Stunden mit zwei Nachkommastellen, Preis als damals gültiger Stundensatz und Betrag als gerundete Summe ausgewiesen werden.

#### Scenario: Zwei Leistungsarten abrechnen

- **WHEN** im Zeitraum Einzelbetreuung und Hauswirtschaft abgeschlossen wurden
- **THEN** enthält die Rechnung zwei Positionen mit getrennten Mengen und Preisen

#### Scenario: Bereits abgerechneter Einsatz

- **WHEN** ein Einsatz bereits in einer Rechnung enthalten ist
- **THEN** wird er bei einer neuen Rechnung nicht erneut berücksichtigt

### Requirement: Nummernkreis und Unveränderlichkeit

Das System SHALL je Mandant und Kalenderjahr einen lückenlosen, fortlaufenden Rechnungsnummernkreis führen. Eine ausgestellte Rechnung MUST unveränderbar sein; Korrekturen MUST ausschließlich über Storno und neue Rechnung erfolgen.

#### Scenario: Erste Rechnung im Jahr

- **WHEN** im Jahr 2026 die erste Rechnung ausgestellt wird
- **THEN** lautet die Nummer `RE-2026-0001`

#### Scenario: Ausgestellte Rechnung ändern

- **WHEN** ein Benutzer eine ausgestellte Rechnung bearbeiten will
- **THEN** bietet das System nur Storno und Neuausstellung an

### Requirement: Rechnungsdaten des Mandanten

Das System SHALL je Mandant Kontoinhaber, IBAN, BIC, Bankname, Steuernummer, IK-Nummer und einen Fußtext für Rechnungen und Mahnschreiben (höchstens 500 Zeichen) speichern. Nur die Rolle `office` MUST diese Angaben ändern dürfen; alle Rollen des Mandanten dürfen sie lesen. Das System MUST die IBAN nach Format, Länge und Prüfsumme (Modulo 97) sowie die BIC nach Format prüfen und Fehler mit `422` und einer deutschen Meldung je Feld zurückweisen. Kontoinhaber MUST angegeben sein, sobald eine IBAN gespeichert wird.

#### Scenario: Gültige Bankverbindung speichern

- **WHEN** ein Benutzer der Rolle `office` die IBAN `DE89 3704 0044 0532 0130 00` mit Kontoinhaber speichert
- **THEN** speichert das System die IBAN ohne Leerzeichen und liefert sie beim Lesen des Mandanten zurück

#### Scenario: IBAN mit falscher Prüfsumme

- **WHEN** ein Benutzer der Rolle `office` eine IBAN mit falscher Prüfsumme speichert
- **THEN** antwortet das System mit `422` und der Meldung, dass die IBAN ungültig ist, und ändert nichts

#### Scenario: Änderung ohne Büro-Rolle

- **WHEN** ein Benutzer der Rolle `pdl` die Rechnungsdaten ändern will
- **THEN** antwortet das System mit `403 Forbidden`

### Requirement: PDF-Pflichtangaben

Das System SHALL zu jeder Rechnung ein PDF mit Name und Anschrift des Leistungserbringers, Rechnungsempfänger, Steuernummer, IK-Nummer, Rechnungsnummer, Rechnungsdatum, Leistungszeitraum, Positionen, Gesamtbetrag, Zahlungsziel, Bankverbindung und Hinweis auf die Umsatzsteuerfreiheit nach § 4 Nr. 16g UStG erzeugen. Die Bankverbindung und der Fußtext MUST aus den Rechnungsdaten des Mandanten stammen. Fehlt die Bankverbindung, MUST das PDF „Bankverbindung nicht hinterlegt" ausweisen und keine Platzhalterdaten enthalten.

#### Scenario: PDF herunterladen

- **WHEN** ein Benutzer eine ausgestellte Rechnung als PDF herunterlädt
- **THEN** enthält das PDF alle Pflichtangaben und die Positionen des Abrechnungszeitraums

#### Scenario: Entwurf ohne Bankverbindung

- **WHEN** ein Benutzer das PDF eines Entwurfs abruft und der Mandant keine Bankverbindung hinterlegt hat
- **THEN** weist das PDF „Bankverbindung nicht hinterlegt" aus

### Requirement: Versicherte Person auf Rechnungen an Kostenträger

Das System SHALL auf Rechnungen an einen Kostenträger einen Block „Versicherte Person“ mit Name, Geburtsdatum, Versichertennummer und Pflegegrad des Kunden sowie den Hinweis „Abrechnung nach § 45b SGB XI aufgrund Abtretungserklärung“ drucken. Ohne Versichertennummer MUST das Ausstellen scheitern. Privatrechnungen MUST unverändert bleiben.

#### Scenario: Rechnung an die Pflegekasse

- **WHEN** ein Benutzer das PDF einer Rechnung an einen Kostenträger abruft
- **THEN** nennt das PDF Name, Geburtsdatum, Versichertennummer und Pflegegrad des Kunden

#### Scenario: Versichertennummer fehlt

- **WHEN** ein Benutzer eine Rechnung an einen Kostenträger für einen Kunden ohne Versichertennummer ausstellt
- **THEN** lehnt das System mit `422`, dem Grund `insurance_number_missing` und einem Feldhinweis auf `insuranceNumber` ab
- **AND** die App zeigt die deutsche Meldung des Servers

#### Scenario: Privatrechnung

- **WHEN** ein Benutzer das PDF einer Privatrechnung abruft
- **THEN** enthält es keinen Block „Versicherte Person“

### Requirement: Rechnungsstatus

Das System SHALL die Status `draft`, `issued`, `paid` und `cancelled` führen. Der Übergang nach `issued` MUST die Rechnungsnummer vergeben und das PDF erzeugen; `paid` MUST Zahlungsdatum und Zahlungsart erfassen.

#### Scenario: Rechnung ausstellen

- **WHEN** ein Benutzer eine Rechnung freigibt
- **THEN** erhält sie eine fortlaufende Nummer, ein PDF und den Status `issued`

#### Scenario: Ausstellen ohne Bankverbindung

- **WHEN** ein Benutzer einen Entwurf freigibt, obwohl der Mandant weder Kontoinhaber noch IBAN hinterlegt hat
- **THEN** antwortet das System mit `422` und der Meldung, die Bankverbindung unter den Rechnungsdaten zu ergänzen, und der Entwurf bleibt unverändert

#### Scenario: Zahlung erfassen

- **WHEN** das Büro den Zahlungseingang erfasst
- **THEN** wechselt der Status auf `paid` und das Zahlungsdatum wird gespeichert

### Requirement: Storno

Das System SHALL ausgestellte Rechnungen stornieren können, ohne sie zu löschen. Ein Storno MUST eine Gegenrechnung mit Bezug auf die Originalrechnung erzeugen und den Grund protokollieren.

#### Scenario: Rechnung stornieren

- **WHEN** eine Rechnung wegen falscher Leistungsart storniert wird
- **THEN** entsteht eine Stornorechnung mit negativem Betrag und Verweis auf die Originalrechnung

### Requirement: Budgetprüfung vor Rechnung

Das System SHALL vor dem Ausstellen prüfen, ob der Rechnungsbetrag das Monatsbudget des Kunden überschreitet. Bei Überschreitung MUST die API das Ausstellen mit `409 Conflict`, `reason: "budget_exceeded"` sowie `totalCents` und `budgetCents` ablehnen. Die App MUST daraufhin eine Warnung mit Freigabeoption zeigen. Eine Freigabe (`overrideBudget: true`) MUST eine Begründung (`overrideReason`) enthalten und wird mit Benutzer, Begründung, Rechnungsbetrag und Budget im Audit-Trail protokolliert.

#### Scenario: Budgetüberschreitung in Rechnung

- **WHEN** der Rechnungsbetrag das Monatsbudget um 12,00 € überschreitet
- **THEN** zeigt das System eine Warnung und verlangt eine Freigabe durch PDL oder Büro

#### Scenario: Freigabe mit Begründung

- **WHEN** das Büro die Warnung mit einer Begründung bestätigt
- **THEN** stellt das System die Rechnung aus und protokolliert die Freigabe mit Benutzer und Begründung im Audit-Trail

#### Scenario: Freigabe ohne Begründung

- **WHEN** eine Freigabe ohne Begründung gesendet wird
- **THEN** lehnt die API das Ausstellen mit `400 Bad Request` ab

### Requirement: Leistungsnachweis

Das System SHALL je Rechnung (`GET /invoices/{id}/proof.pdf`) und je Kunde und Monat (`GET /clients/{id}/proof.pdf?month=YYYY-MM`) einen Leistungsnachweis als PDF erzeugen. Im Kopf MUST der Träger mit IK-Nummer, die versicherte Person mit Geburtsdatum, Versichertennummer und Pflegegrad, der Kostenträger und der Zeitraum stehen. Je abgeschlossenem Einsatz MUST das Dokument Datum, Beginn, Ende, Dauer, Leistung, Mitarbeitende und die beim Check-out erfasste Unterschrift als Bild zeigen, ohne Unterschrift den Vermerk „nicht unterschrieben“. Darunter MUST die Summe der Einsätze und Stunden sowie Platz für eine Sammelunterschrift auf Papier stehen. Abrufen dürfen office, pdl und die eigene Kundin bzw. der eigene Kunde.

#### Scenario: Leistungsnachweis zur Rechnung

- **WHEN** das Büro den Leistungsnachweis einer Rechnung herunterlädt
- **THEN** listet das PDF genau die Einsätze dieser Rechnung mit ihren Unterschriften

#### Scenario: Leistungsnachweis für einen Monat

- **WHEN** das Büro den Leistungsnachweis eines Kunden für März 2026 herunterlädt
- **THEN** listet das PDF die abgeschlossenen Einsätze im März, unabhängig davon, ob sie schon abgerechnet sind

#### Scenario: Fremder Leistungsnachweis

- **WHEN** ein Kundenzugang den Leistungsnachweis einer anderen Kundin oder einer fremden Rechnung abruft, oder eine Teamleitung bzw. Feldkraft ihn abruft
- **THEN** antwortet die API mit `404` bzw. `403`

### Requirement: Unterschriftsprüfung vor dem Ausstellen

Das System SHALL in der Rechnungsvorschau, am neuen Entwurf und in der Rechnungsdetailansicht die Zahl der Einsätze ohne Unterschrift ausweisen (`unsignedVisitCount`). Enthält eine Rechnung solche Einsätze, MUST das Ausstellen mit `409 Conflict`, dem Grund `unsigned_visits`, der Anzahl (`unsignedCount`) und einer deutschen Meldung scheitern, bis die Anfrage `confirmUnsigned: true` mitsendet. Die Bestätigung MUST mit der Anzahl im Audit-Trail stehen.

#### Scenario: Einsätze ohne Unterschrift

- **WHEN** das Büro eine Rechnung mit zwei nicht unterschriebenen Einsätzen ausstellen will
- **THEN** warnt die App „2 Einsätze ohne Unterschrift“ und stellt erst nach Bestätigung aus

### Requirement: Export

Das System SHALL Rechnungslisten und einzelne Rechnungen als CSV sowie PDF exportieren. Der Export MUST den aktiven Mandanten und die gewählten Filter respektieren.

#### Scenario: Monatsliste exportieren

- **WHEN** das Büro die Rechnungsliste eines Monats als CSV exportiert
- **THEN** enthält die Datei ausschließlich Rechnungen des aktiven Mandanten und Monats

### Requirement: Lesezugriff auf Rechnungen

Das System SHALL Rechnungsliste, Rechnungsdetails und Rechnungs-PDF nur den Rollen `office` und `pdl` sowie dem jeweiligen Kunden für seine eigenen Rechnungen freigeben. Alle anderen Rollen, auch `teamlead` und `field`, MUST `403 Forbidden` erhalten. Das gilt ebenso für die Werkzeuge des Assistenten und der MCP-Schnittstelle.

#### Scenario: Teamleitung ruft Rechnungs-PDF ab

- **WHEN** eine Teamleitung das PDF einer Rechnung ihres Mandanten abruft
- **THEN** antwortet die API mit `403 Forbidden`

#### Scenario: Kunde ruft eigene Rechnung ab

- **WHEN** ein Kundenbenutzer eine eigene Rechnung oder deren PDF abruft
- **THEN** liefert die API die Rechnung
