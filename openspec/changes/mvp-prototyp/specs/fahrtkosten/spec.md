# Spec Delta

## Purpose

Fahrtkosten der Mitarbeitenden transparent und prüfbar erstatten: Kilometerpauschale, automatische Fahrtenermittlung per Geotagging und Routing, Freigabe und Lohnexport.

## ADDED Requirements

### Requirement: Kilometerpauschale

Das System SHALL je Mandant einen Fahrtkostensatz pro Kilometer mit Gültigkeitsdatum verwalten. Der Standardwert MUST 0,30 € betragen; Änderungen MUST nur für Fahrten ab dem Gültigkeitsdatum gelten.

#### Scenario: Standardpauschale anwenden

- **WHEN** ein Mandant keinen eigenen Satz hinterlegt hat
- **THEN** rechnet das System mit 0,30 € je Kilometer

#### Scenario: Satz erhöhen

- **WHEN** der Satz zum 1. Juli auf 0,35 € erhöht wird
- **THEN** bleiben Fahrten bis 30. Juni bei 0,30 € und ab 1. Juli bei 0,35 €

#### Scenario: Satz verwalten

- **WHEN** das Büro (`office` oder `pdl`) einen Satz mit Gültigkeitsdatum festlegt
- **THEN** speichert die API ihn je Mandant und protokolliert die Änderung im Audit-Trail; Teamleitung, Feldkraft und Kunden dürfen ihn nicht ändern (`403`), Sätze außerhalb von 0,01 € bis 5,00 € oder ein ungültiges Datum führen zu `400`

#### Scenario: Satz in den Einstellungen pflegen

- **WHEN** das Büro in den Einstellungen unter „Fahrtkosten“ einen neuen Satz mit Gültigkeitsdatum speichert
- **THEN** zeigt die App den Satzverlauf und den aktuell gültigen Satz auch in der Fahrtkostenansicht; ein ungültiges Datum oder ein Satz außerhalb von 0,01 € bis 5,00 € wird vor dem Speichern abgewiesen, und Teamleitung und Feldkräfte sehen den Satz nur lesend

#### Scenario: Satzwechsel mitten im Monat

- **WHEN** der Satz zum 15. Mai auf 0,35 € steigt und die Monatsabrechnung Fahrten vom 10. und vom 20. Mai (je 10 km) enthält
- **THEN** werden die Fahrten mit 3,00 € und 3,50 € abgerechnet, und Export und PDF weisen den Kilometersatz als „gemischt“ aus

#### Scenario: Bestehende Abrechnungen bleiben unverändert

- **WHEN** ein Satz rückwirkend für einen Zeitraum festgelegt wird, für den bereits eine Monatsabrechnung existiert
- **THEN** behalten die Fahrten dieser Abrechnung ihren Satz und Betrag, während noch nicht abgerechnete Fahrten ab dem Gültigkeitsdatum neu bewertet werden

### Requirement: Fahrtenlogik

Das System SHALL je Arbeitstag die Fahrt vom Wohnort oder Büro zum ersten Kunden, die Fahrten zwischen Kunden und die Fahrt vom letzten Kunden zurück zum Wohnort oder Büro ermitteln. Für die erste und letzte Fahrt MUST jeweils die kürzere der beiden Varianten – Büro oder Wohnort – abgerechnet werden.

#### Scenario: Büro liegt näher

- **Story:** S3 AK3
- **WHEN** die Strecke Büro → erster Kunde 4 km und Wohnort → erster Kunde 9 km beträgt
- **THEN** rechnet das System 4 km für die erste Fahrt ab

#### Scenario: Wohnort liegt näher

- **Story:** S3 AK3
- **WHEN** die Strecke Wohnort → erster Kunde 3 km und Büro → erster Kunde 7 km beträgt
- **THEN** rechnet das System 3 km für die erste Fahrt ab

#### Scenario: Rückfahrt

- **WHEN** der letzte Kunde 5 km vom Büro und 11 km vom Wohnort entfernt ist
- **THEN** rechnet das System 5 km für die Rückfahrt ab

#### Scenario: Fahrt zwischen zwei Kunden

- **WHEN** zwei Einsätze mit unterschiedlichen Kunden am selben Tag abgeschlossen werden
- **THEN** wird die direkte Strecke zwischen den beiden Kunden abgerechnet

#### Scenario: Fahrtenkette wird bei jedem Check-in und Check-out neu ermittelt

- **WHEN** eine Feldkraft nach dem Check-out des ersten Einsatzes den zweiten Einsatz beginnt
- **THEN** ersetzt die Fahrt zwischen den Kunden die zuvor ermittelte Rückfahrt, ohne dass Fahrten doppelt erscheinen, und manuell korrigierte Fahrten bleiben unverändert

### Requirement: Geotagging nur bei Check-in und Check-out

Das System SHALL die Geoposition ausschließlich beim Check-in und Check-out eines Einsatzes erfassen. Eine dauerhafte oder fahrtbegleitende Standortaufzeichnung MUST NOT erfolgen.

#### Scenario: Position bei Einsatzbeginn

- **WHEN** eine Feldkraft den Einsatz startet
- **THEN** speichert das System Breiten- und Längengrad, Genauigkeit und Zeitpunkt als Startposition

#### Scenario: Unplausible Position

- **WHEN** der Geotag mehr als 1 km von den Koordinaten der Kundenadresse entfernt liegt
- **THEN** verwendet das System stattdessen die Koordinaten der Kundenadresse

#### Scenario: Zeitstempel eines anderen Tages

- **WHEN** der übermittelte Zeitpunkt von Check-in oder Check-out nicht am geplanten Tag des Einsatzes liegt
- **THEN** verwendet das System die Serverzeit

#### Scenario: Keine Daueraufzeichnung

- **WHEN** sich die Feldkraft zwischen zwei Einsätzen bewegt
- **THEN** werden außerhalb von Check-in und Check-out keine Standortpunkte gespeichert

### Requirement: Distanzberechnung

Das System SHALL die Fahrdistanz über einen Routing-Dienst auf Basis der gespeicherten Start- und Endpunkte berechnen. Ist der Dienst nicht verfügbar, MUST die Luftlinie mit einem konfigurierbaren Umwegfaktor als Ersatzwert verwendet und als solche gekennzeichnet werden.

#### Scenario: Routing erfolgreich

- **WHEN** Start- und Endpunkt vorliegen und der Routing-Dienst antwortet
- **THEN** speichert das System die geroutete Distanz in Kilometern mit einer Nachkommastelle

#### Scenario: Routing nicht verfügbar

- **WHEN** der Routing-Dienst nicht erreichbar ist
- **THEN** verwendet das System die Luftlinie mal Umwegfaktor und markiert den Wert als Schätzung

#### Scenario: Fehlende Position

- **WHEN** für eine Fahrt die Koordinaten der Kundenadresse fehlen, mit oder ohne Geotag
- **THEN** erscheint die Fahrt als unvollständig und muss manuell ergänzt oder mit Begründung verworfen werden

#### Scenario: Sehr lange automatische Fahrt

- **WHEN** eine automatisch ermittelte Fahrt länger als 300 km ist
- **THEN** erscheint sie als unvollständig und wird erst nach manueller Bestätigung abgerechnet

#### Scenario: Geotag fehlt

- **WHEN** bei Check-in oder Check-out kein Geotag übermittelt wurde, die Kundenadresse aber Koordinaten hat
- **THEN** verwendet das System die Koordinaten der Kundenadresse als Position

### Requirement: Manuelle Korrektur

Das System SHALL es berechtigten Benutzern ermöglichen, eine automatisch ermittelte Fahrt zu korrigieren. Jede Korrektur MUST Grund, Benutzer und alten sowie neuen Wert protokollieren.

#### Scenario: Fahrt korrigieren

- **WHEN** eine Teamleitung die Kilometer einer Fahrt von 4,2 auf 3,8 korrigiert und einen Grund angibt
- **THEN** wird die Fahrt mit dem neuen Wert gespeichert und die Korrektur im Audit-Trail festgehalten

#### Scenario: Korrekturhistorie einsehen

- **WHEN** die Teamleitung die Korrekturen einer Fahrt abruft
- **THEN** sieht sie je Korrektur Zeitpunkt, Benutzer, alten und neuen Kilometerwert und den Grund

#### Scenario: Korrektur in der App

- **WHEN** Büro oder Teamleitung in der Fahrtenliste „Korrigieren“ wählt
- **THEN** zeigt die App einen Dialog mit Kilometern, Pflichtfeld Grund und der bisherigen Korrekturhistorie; ohne gültige Kilometer (0 bis 5000) oder ohne Grund wird nicht gespeichert, und eine gesperrte Abrechnung wird mit einem Hinweis abgewiesen; Feldkräfte sehen die Aktion nicht

### Requirement: Monatsabrechnung

Das System SHALL je Mitarbeiter und Monat eine Fahrtkostenabrechnung mit allen Fahrten, Summe der Kilometer und Erstattungsbetrag erzeugen. Die Abrechnung MUST die Status `draft`, `submitted`, `approved` und `rejected` unterstützen.

#### Scenario: Monatsabrechnung erstellen

- **WHEN** das Büro die Fahrtkosten für einen Mitarbeiter für den Vormonat erzeugt
- **THEN** enthält die Abrechnung alle vollständigen Fahrten und den berechneten Betrag

#### Scenario: Abrechnung einreichen

- **WHEN** der Mitarbeiter die Monatsabrechnung einreicht
- **THEN** wechselt der Status auf `submitted` und die Abrechnung ist für Korrekturen gesperrt

#### Scenario: Fahrtenliste mit ungültigem Filter

- **WHEN** die Fahrtenliste mit einem `month`, der kein Monat im Format JJJJ-MM ist, einer `employeeId` oder `statementId`, die keine ID ist, oder einem `status` außerhalb von `planned`, `complete`, `incomplete`, `discarded` und `all` abgerufen wird
- **THEN** antwortet die API mit `400 Bad Request` und einer deutschen Meldung, statt die ungefilterte Liste zu liefern

#### Scenario: Abrechnungsliste mit ungültigem Filter

- **WHEN** die Abrechnungsliste mit einem `month`, der kein Monat im Format JJJJ-MM ist, einem `status` außerhalb von `draft`, `submitted`, `approved`, `rejected` und `all` oder einem unbekannten Filter abgerufen wird
- **THEN** antwortet die API mit `400 Bad Request` und einer deutschen Meldung, statt die ungefilterte Liste zu liefern

### Requirement: Freigabe

Das System SHALL Fahrtkostenabrechnungen durch `teamlead`, `pdl` oder `office` genehmigen oder mit Begründung ablehnen. Nur genehmigte Abrechnungen MUST exportiert werden dürfen.

#### Scenario: Abrechnung genehmigen

- **WHEN** eine Teamleitung eine eingereichte Abrechnung prüft und genehmigt
- **THEN** wechselt der Status auf `approved` und die Abrechnung wird für den Lohnexport freigegeben

#### Scenario: Abrechnung ablehnen

- **WHEN** eine Teamleitung eine Abrechnung mit Begründung ablehnt
- **THEN** wechselt der Status auf `rejected` und der Mitarbeiter kann die Fahrtkosten korrigieren und erneut einreichen

#### Scenario: Ablehnung ohne Begründung

- **WHEN** eine Teamleitung eine Abrechnung ohne Begründung ablehnt
- **THEN** antwortet die API mit `400 Bad Request` und der Status bleibt `submitted`

#### Scenario: Erneut einreichen nach Korrektur

- **WHEN** der Mitarbeiter nach einer Ablehnung eine Fahrt korrigiert und die Abrechnung erneut einreicht
- **THEN** werden Kilometer und Erstattungsbetrag der Abrechnung aus den aktuellen Fahrten neu berechnet

#### Scenario: Ungültiger Statuswechsel

- **WHEN** eine Abrechnung genehmigt wird, die nicht eingereicht ist, oder eine genehmigte Abrechnung erneut eingereicht wird
- **THEN** antwortet die API mit `409 Conflict`

### Requirement: Lohnexport

Das System SHALL genehmigte Fahrtkostenabrechnungen als CSV und PDF exportieren. Der Export MUST Mitarbeiter, Zeitraum, Kilometer, Kilometersatz, Betrag und Freigabedatum enthalten und im Audit-Trail vermerkt werden.

#### Scenario: CSV für die Lohnabrechnung

- **WHEN** das Büro genehmigte Abrechnungen eines Monats als CSV exportiert
- **THEN** enthält die Datei je Mitarbeiter eine Zeile mit Summen und Kostenstelle; als Kostenstelle dient bis zu einer eigenen Kostenstellenverwaltung das Team des Mitarbeiters

#### Scenario: PDF einer Abrechnung

- **WHEN** der Mitarbeiter oder das Büro eine genehmigte Abrechnung als PDF exportiert
- **THEN** enthält das PDF Mitarbeiter, Kostenstelle, Zeitraum, Kilometersatz, Freigabedatum, alle Fahrten und die Summen, und der Export wird im Audit-Trail vermerkt

#### Scenario: Download in der App

- **WHEN** das Büro in der App den Lohnexport eines Monats oder ein Benutzer das PDF oder die CSV einer genehmigten Abrechnung wählt
- **THEN** lädt die App die Datei mit dem Anmeldetoken der Sitzung von der API und speichert sie (Web: Browser-Download, Mobil: Teilen-Dialog); lehnt die API ab, zeigt die App die Fehlermeldung statt einer leeren Datei

#### Scenario: Export nicht genehmigter Abrechnungen

- **WHEN** eine Abrechnung exportiert wird, die nicht genehmigt ist
- **THEN** antwortet die API mit `409 Conflict`

### Requirement: Nur interne Erstattung

Das System SHALL Fahrtkosten ausschließlich intern gegenüber Mitarbeitenden erstatten. Fahrtkosten MUST nicht automatisch in Kunden- oder Kostenträgerrechnungen übernommen werden.

#### Scenario: Rechnung ohne Fahrtkosten

- **WHEN** eine Kundenrechnung aus abgeschlossenen Einsätzen erstellt wird
- **THEN** enthält sie keine Fahrtkostenposition

### Requirement: Datenschutz und Aufbewahrung

Das System SHALL Standortdaten zweckgebunden speichern, nur autorisierten Rollen anzeigen und nach Ablauf der konfigurierten Frist löschen. Rohstandortpunkte MUST spätestens 90 Tage nach Freigabe der Abrechnung gelöscht werden, sofern keine gesetzliche Aufbewahrungspflicht entgegensteht.

#### Scenario: Standortdaten löschen

- **WHEN** eine Fahrtkostenabrechnung freigegeben und die 90-Tage-Frist überschritten ist
- **THEN** löscht das System die Rohkoordinaten und behält nur Distanz und Betrag

#### Scenario: Täglicher Löschjob

- **WHEN** der Löschjob läuft (täglich in der API, einmalig über `cmd/retention`) und Einsätze oder Fahrten älter als `RETENTION_LOCATION_DAYS` (Standard 90, `0` deaktiviert) sind
- **THEN** setzt er Check-in-/Check-out-Position samt Genauigkeit der Einsätze und Koordinaten der Fahrten auf leer, während Zeiten, Status, Preise, Distanz, Betrag, Abrechnungen und Rechnungen unverändert bleiben
- **AND** ein zweiter Lauf ändert keine Zeilen mehr

#### Scenario: Fahrtbezeichnungen verallgemeinern

- **WHEN** der Löschjob läuft und eine Fahrt älter als `RETENTION_LOCATION_DAYS` ist, die zu keiner eingereichten (`submitted`) oder genehmigten (`approved`) Abrechnung gehört
- **THEN** ersetzt er ihre Bezeichnungen `from_label` und `to_label`: die Privatanschrift des Mitarbeiters durch „Wohnung“, die Anschrift des Trägers durch „Büro“, jede andere Bezeichnung (Kundenname oder -adresse) durch „Kunde“
- **AND** Distanz, Betrag und Abrechnungszuordnung bleiben, und ein zweiter Lauf ändert keine Zeilen mehr

#### Scenario: Bezeichnungen einer laufenden oder genehmigten Abrechnung bleiben

- **WHEN** der Löschjob läuft und eine alte Fahrt zu einer eingereichten oder genehmigten Abrechnung gehört
- **THEN** behält sie ihre Bezeichnungen als Prüf- und Lohnbeleg, während ihre Koordinaten gelöscht werden

#### Scenario: Unbefugter Zugriff

- **WHEN** eine Feldkraft eine Fahrt oder Abrechnung einer Kollegin über ihre ID aufruft, ihre Korrekturhistorie, ihr PDF oder ihre CSV abruft oder die Abrechnung freigeben will
- **THEN** antwortet die API mit `403 Forbidden`
- **AND** die Fahrtenliste und die Abrechnungsliste enthalten auch bei einem Filter auf die Kollegin nur eigene Einträge; eine Liste antwortet nicht mit 403, sie filtert

### Requirement: Nachvollziehbarkeit

Das System SHALL jede Fahrt mit Start-, Endpunkt, Distanz, Berechnungsart, Kilometersatz und Status speichern. Die Daten MUST für autorisierte Rollen prüfbar bleiben, auch nachdem Rohkoordinaten gelöscht wurden.

#### Scenario: Fahrt prüfen

- **WHEN** die Teamleitung eine Fahrt öffnet
- **THEN** sieht sie Datum, Von, Nach, Distanz, Berechnungsart, Betrag und Korrekturhistorie
