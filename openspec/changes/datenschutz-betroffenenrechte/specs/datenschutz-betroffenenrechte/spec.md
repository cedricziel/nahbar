# Spec Delta

## Purpose

Betroffenenrechte nach DSGVO für Kundinnen, Kunden und Mitarbeitende: Auskunft über alle gespeicherten Daten, Löschung oder Archivierung unter Wahrung der gesetzlichen Aufbewahrungspflichten und Anonymisierung nach Ablauf der Fristen.

## ADDED Requirements

### Requirement: Datenauskunft

Das System SHALL Benutzern der Rollen `office` und `pdl` erlauben, alle zu einer Kundin, einem Kunden oder einer Mitarbeiter:in ihres Mandanten gespeicherten Daten als ZIP-Datei herunterzuladen. Die Datei MUST Stammdaten, Kontakte, Zuordnungen, Einsätze, Rechnungen mit Positionen und Mahnungen beziehungsweise Abwesenheiten, Fahrten und Reisekostenabrechnungen, die Zugänge der Person und die Audit-Einträge zu ihr als JSON enthalten, dazu Vertragsdokumente, Fotos, Sprachmemos und Unterschriften als Dateien. Die Datei MUST NOT Passwort-Hashes, Schlüssel-Hashes oder Einladungslinks enthalten. Die Auskunft über eine Mitarbeiter:in MUST NOT Einsatznotizen, Unterschriften oder Dateien der Kundinnen und Kunden enthalten. Jeder Abruf MUST im Audit-Trail stehen.

Die eigenen Chat-Nachrichten einer Mitarbeiter:in gehören nach den Regeln des Changes `chat` dazu.

#### Scenario: Auskunft über einen Kunden

- **WHEN** ein Benutzer der Rolle `pdl` die Datenauskunft eines Kunden mit Einsätzen, Rechnung, Foto und Vertragsdokument abruft
- **THEN** erhält er eine ZIP-Datei mit diesen Daten und Dateien, und der Audit-Trail enthält den Abruf

#### Scenario: Auskunft ohne Geheimnisse

- **WHEN** die Person einen Zugang mit Passwort und API-Schlüssel hat
- **THEN** enthält die Auskunft E-Mail-Adresse, Rolle und Zeitpunkte des Zugangs, aber weder Passwort-Hash noch Schlüssel-Hash

#### Scenario: Andere Rollen und Mandanten

- **WHEN** ein Benutzer der Rolle `teamlead`, `field` oder `client` oder eines anderen Mandanten die Datenauskunft abruft
- **THEN** verweigert das System den Zugriff und liefert keine Daten

### Requirement: Aufbewahrungsfristen je Mandant

Das System SHALL je Mandant eine Frist für die Pflegedokumentation (Einsatznotizen, Unterschriften, Fotos, Sprachmemos) mit Standard 3 Jahre und eine Frist für Rechnungen und Abrechnungsunterlagen mit Standard 8 Jahre führen. Die Frist für Abrechnungsunterlagen MUST mindestens 8 Jahre betragen. Beide Fristen MUST am Ende des Kalenderjahres des letzten Belegs ihrer Art beginnen. Nur Benutzer der Rolle `office` dürfen die Fristen ändern; die Änderung MUST im Audit-Trail stehen.

Für Chat-Nachrichten gilt eine eigene, standardmäßig unbefristete Frist nach dem Change `chat`; Beginn und Mindestdauer der beiden anderen Fristen gelten für sie nicht.

#### Scenario: Standardfristen

- **WHEN** ein Mandant keine Fristen eingestellt hat
- **THEN** zeigt das System 3 Jahre für die Pflegedokumentation und 8 Jahre für Abrechnungsunterlagen

#### Scenario: Zu kurze Abrechnungsfrist

- **WHEN** die Büroleitung die Frist für Abrechnungsunterlagen auf 5 Jahre setzen will
- **THEN** lehnt das System die Änderung ab

### Requirement: Löschen oder Archivieren

Das System SHALL Benutzern der Rollen `office` und `pdl` erlauben, eine Kundin, einen Kunden oder eine Mitarbeiter:in zu löschen. Vor der Ausführung MUST das System anzeigen, ob der Datensatz gelöscht oder archiviert wird und bis wann welche Daten aufbewahrt werden. Ein Datensatz ohne Belege MUST endgültig gelöscht werden. Ein Datensatz mit Belegen MUST archiviert werden: Er erscheint nicht mehr in Listen und Planung, ist nur noch lesbar, und alle Daten ohne Aufbewahrungspflicht MUST sofort entfernt werden. Rechnungen, Mahnungen und Beträge MUST unverändert bleiben. Der Zugang der Person MUST gesperrt und pseudonymisiert werden. Das System MUST die Ausführung ablehnen, solange geplante Einsätze ab jetzt oder laufende Zuordnungen bestehen, und MUST die Eingabe des vollständigen Namens als Bestätigung verlangen. Jede Löschung und Archivierung MUST im Audit-Trail stehen.

Freitext in Chat-Nachrichten anderer ist von der sofortigen Entfernung ausgenommen, weil er keinem Datensatz zugeordnet ist; für ihn gilt die Suche nach „Aufbewahrung und Betroffenenrechte“ im Change `chat`.

#### Scenario: Kunde ohne Belege

- **WHEN** die Büroleitung einen Kunden ohne Rechnungen und ohne dokumentierte Einsätze mit seinem Namen bestätigt löscht
- **THEN** entfernt das System den Kunden endgültig

#### Scenario: Kunde mit Rechnung

- **WHEN** die Büroleitung einen Kunden mit ausgestellter Rechnung löschen will
- **THEN** archiviert das System den Kunden, entfernt Telefon, E-Mail, Notizen, Kennung und Kontakte, sperrt seinen Zugang und lässt die Rechnung unverändert

#### Scenario: Archivierter Kunde ist nur lesbar

- **WHEN** ein Benutzer einen archivierten Kunden ändern oder für ihn eine Zuordnung oder Rechnung anlegen will
- **THEN** lehnt das System die Anfrage ab

#### Scenario: Offene Planung

- **WHEN** für den Datensatz noch geplante Einsätze ab heute oder laufende Zuordnungen bestehen
- **THEN** lehnt das System die Ausführung ab und nennt den Grund

#### Scenario: Falsche Bestätigung

- **WHEN** der mitgeschickte Name nicht dem vollständigen Namen des Datensatzes entspricht
- **THEN** lehnt das System die Ausführung ab und ändert nichts

### Requirement: Anonymisierung nach Fristablauf

Das System SHALL archivierte Datensätze täglich prüfen. Nach Ablauf der Frist für die Pflegedokumentation MUST das System Einsatznotizen, Unterschriften, Fotos und Sprachmemos archivierter Kunden löschen. Nach Ablauf aller Fristen MUST das System Name, Geburtsdatum, Anschrift, Koordinaten, Pflegegrad und Versichertennummer ersetzen, Vertragsdokumente löschen, Fahrtbezeichnungen verallgemeinern und die Datenkopien im Audit-Trail leeren. Beträge, Zeiten und Rechnungen MUST erhalten bleiben. Jeder Schritt MUST im Audit-Trail stehen. Der Lauf MUST sich auch von Hand starten lassen und MUST idempotent sein.

#### Scenario: Pflegefrist abgelaufen

- **WHEN** der letzte Einsatz eines archivierten Kunden länger zurückliegt als die Pflegefrist, seine Abrechnungsfrist aber noch läuft
- **THEN** löscht der Lauf Notizen, Unterschriften, Fotos und Sprachmemos und lässt Name und Rechnungen bestehen

#### Scenario: Alle Fristen abgelaufen

- **WHEN** die Abrechnungsfrist eines archivierten Kunden abgelaufen ist
- **THEN** ersetzt der Lauf Name und Anschrift durch ein Pseudonym, und die Rechnungsbeträge bleiben gleich

#### Scenario: Andere Mandanten bleiben unberührt

- **WHEN** der Lauf die Datensätze eines Mandanten anonymisiert
- **THEN** ändert er keine Daten eines anderen Mandanten
