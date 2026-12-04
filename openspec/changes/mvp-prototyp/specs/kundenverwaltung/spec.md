# Spec Delta

## Purpose

Kundenstammdaten und die abrechnungsrelevanten Rahmenbedingungen eines niedrigschwelligen Betreuungsangebots: Pflegegrad, Kostenträger, Abtretung, Vertrag und Budget.

## ADDED Requirements

### Requirement: Kundenstammdaten

Das System SHALL Kunden mit Vor- und Nachname, Geburtsdatum, Anschrift, Telefon, E-Mail, Pflegegrad, Status und Beginndatum verwalten. Der Status MUST `active`, `paused` oder `ended` sein.

#### Scenario: Kunden anlegen

- **WHEN** ein Benutzer der Rolle `office` einen Kunden mit gültigen Pflichtfeldern anlegt
- **THEN** erscheint der Kunde in der Kundenliste des eigenen Mandanten

#### Scenario: Pflichtfeld fehlt

- **WHEN** ein Benutzer einen Kunden ohne Nachnamen anlegt
- **THEN** lehnt das System die Anlage mit einer Feldvalidierung ab

### Requirement: Pflegegrad und Entlastungsbetrag

Das System SHALL Pflegegrade 0 bis 5 unterstützen und je Kunde den monatlichen Entlastungsbetrag nach § 45b SGB XI hinterlegen. Der Standardwert MUST 131,00 € betragen und pro Kunde überschreibbar sein.

#### Scenario: Standardbudget übernehmen

- **WHEN** ein Kunde mit Pflegegrad 2 ohne individuelles Budget angelegt wird
- **THEN** beträgt sein monatliches Entlastungsbudget 131,00 €

#### Scenario: Individuelles Budget setzen

- **WHEN** die Büroleitung für einen Kunden ein monatliches Budget von 160,00 € einträgt
- **THEN** verwendet das System für diesen Kunden 160,00 € statt des Standardwerts

### Requirement: Kostenträger und Abtretung

Das System SHALL je Kunde mindestens einen Kostenträger mit Art, IK-Nummer, Abrechnungsart (`assignment` oder `private`) und Gültigkeitszeitraum erfassen. Bei `assignment` MUST eine Abtretungserklärung mit Gültigkeitsdatum hinterlegt sein.

#### Scenario: Abtretung ohne Erklärung

- **WHEN** ein Benutzer die Abrechnungsart `assignment` wählt, aber keine Abtretungserklärung hinterlegt
- **THEN** verhindert das System das Speichern und fordert die Erklärung an

#### Scenario: Gültigkeit der Abtretung

- **WHEN** ein Benutzer für die Abtretungserklärung „gültig ab“ und optional „gültig bis“ einträgt
- **THEN** speichert das System den Zeitraum, und ein Ende vor dem Beginn wird mit einer Feldvalidierung abgelehnt

#### Scenario: Rechnung außerhalb der Abtretung

- **WHEN** eine Rechnung an die Pflegekasse für einen Zeitraum ausgestellt wird, den die Abtretungserklärung nicht vollständig abdeckt
- **THEN** lehnt das System das Ausstellen mit einem deutschen Hinweis ab, bis der Benutzer bestätigt, dass die Rechnung trotzdem an die Pflegekasse geht
- **AND** die Bestätigung wird mit Gültigkeit und Rechnungszeitraum im Audit-Trail protokolliert

#### Scenario: Privatrechnung

- **WHEN** ein Kunde die Abrechnungsart `private` hat
- **THEN** wird eine Rechnung an den Kunden und nicht an die Pflegekasse adressiert

### Requirement: Versichertennummer

Das System SHALL je Kunde die Krankenversichertennummer (Versichertennummer) erfassen und in der Kundenakte anzeigen. Sie MUST aus einem Großbuchstaben und neun Ziffern bestehen; Kleinbuchstaben und umgebende Leerzeichen MUST beim Speichern normalisiert werden. Für Selbstzahler ist sie optional.

#### Scenario: Ungültige Versichertennummer

- **WHEN** ein Benutzer die Versichertennummer `12345` speichert
- **THEN** lehnt das System das Speichern mit einer Feldvalidierung für die Versichertennummer ab

#### Scenario: Versichertennummer normalisieren

- **WHEN** ein Benutzer die Versichertennummer ` a123456780 ` speichert
- **THEN** speichert das System `A123456780`

### Requirement: Budgetverbrauch und Warnschwellen

Das System SHALL den Verbrauch des Monatsbudgets aus abgeschlossenen Einsätzen berechnen und Restbudget sowie Verbrauchsprozent anzeigen. Bei 80 % MUST eine Warnung, bei 100 % MUST eine Sperre mit Freigabemöglichkeit greifen.

#### Scenario: Warnung bei 80 Prozent

- **WHEN** der Monatsverbrauch eines Kunden 80 % des Budgets erreicht
- **THEN** markiert das System den Kunden in Liste und Detailansicht als „Budget fast ausgeschöpft"

#### Scenario: Überschreitung freigeben

- **WHEN** ein Einsatz das Monatsbudget überschreiten würde und die PDL die Überschreitung mit Begründung freigibt
- **THEN** wird der Einsatz gespeichert und die Freigabe im Audit-Trail protokolliert

### Requirement: Vertrag und Dokumente

Das System SHALL je Kunde Vertragsbeginn, Vertragsende, Vertragsstatus und Dokumente (Betreuungsvertrag, Abtretung, Vollmacht, Datenschutzeinwilligung, Sonstiges) verwalten. Dokumente MUST einem Kunden zugeordnet und für autorisierte Rollen abrufbar sein.

#### Scenario: Vertragsdokument hochladen

- **WHEN** die Büroleitung oder PDL in der Kundenakte ein PDF oder einen JPEG- oder PNG-Scan bis 10 MB als Vertragsdokument einer Art hochlädt
- **THEN** speichert das System das Dokument beim Kunden, listet es mit Art, Dateiname und Datum und stellt es zum Herunterladen bereit

#### Scenario: Unzulässiges Dokument

- **WHEN** ein Benutzer eine Datei eines anderen Typs, über 10 MB oder mit unbekannter Art hochlädt
- **THEN** lehnt das System das Hochladen ab

#### Scenario: Dokumente nur für Büro und PDL

- **WHEN** eine Teamleitung, Pflegekraft, ein Kundenlogin oder ein anderer Mandant die Dokumente eines Kunden abruft
- **THEN** verweigert das System den Zugriff

#### Scenario: Vertrag beenden

- **WHEN** ein Benutzer das Vertragsende auf den heutigen Tag oder ein Datum in der Vergangenheit setzt
- **THEN** setzt das System den Kundenstatus auf `ended` und beendet laufende Einsätze zum Vertragsende

#### Scenario: Planung zum Vertragsende beenden

- **WHEN** ein Benutzer das Vertragsende eines Kunden setzt oder verschiebt
- **THEN** enden alle Serien des Kunden spätestens an diesem Tag, Serien mit Beginn danach werden deaktiviert, unveränderte geplante Einsätze danach entfallen, und bereits begonnene, abgerechnete oder einzeln geänderte Einsätze bleiben erhalten
- **AND** die Antwort listet die entfallenen Einsätze und die einzeln geänderten Einsätze, die das Büro klären muss

#### Scenario: Betroffene Einsätze vor dem Speichern zeigen

- **WHEN** ein Benutzer im Kundendialog ein Vertragsende einträgt und speichert
- **THEN** zeigt die App vorher, wie viele Serien enden und welche Einsätze entfallen oder zu klären sind, und speichert erst nach Bestätigung

#### Scenario: Beendeter Kunde ohne Datum

- **WHEN** ein Benutzer den Status eines Kunden ohne Vertragsende auf `ended` setzt
- **THEN** setzt das System das Vertragsende auf den heutigen Tag

### Requirement: Kontakte und Angehörige

Das System SHALL zu jedem Kunden Kontaktpersonen mit Name, Beziehung, Telefon, E-Mail und Vollmachtstatus erfassen. Als bevollmächtigt markierte Personen MUST in Rechnungs- und Dokumentenansichten als Ansprechpartner erscheinen.

#### Scenario: Bevollmächtigte Angehörige

- **WHEN** eine Tochter als bevollmächtigt hinterlegt ist
- **THEN** zeigt die Rechnungsansicht sie als empfangsberechtigte Kontaktperson an

### Requirement: Suche und Filter

Das System SHALL Kunden nach Name, Pflegegrad, Kostenträger, Status und Team filtern und durchsuchen. Die Suche MUST innerhalb des aktiven Mandanten bleiben.

#### Scenario: Nach Pflegegrad filtern

- **WHEN** ein Benutzer nach Pflegegrad 3 filtert
- **THEN** zeigt die Liste ausschließlich aktive und pausierte Kunden mit Pflegegrad 3

### Requirement: Löschung und Aufbewahrung

Das System SHALL Kunden mit abrechnungsrelevanten Belegen nicht löschen, sondern archivieren. Eine endgültige Löschung oder Anonymisierung MUST erst nach Ablauf der gesetzlichen Aufbewahrungsfrist möglich sein.

#### Scenario: Kunde mit Rechnung löschen

- **WHEN** ein Benutzer einen Kunden mit ausgestellten Rechnungen löschen will
- **THEN** bietet das System ausschließlich die Archivierung an
