# Spec Delta

## Purpose

Bestandsdaten aus dem Altsystem ohne Handarbeit übernehmen: Kunden, Mitarbeitende und laufende Einsatzserien per CSV, mit Zuordnung der Spalten, Vorschau, wiederverwendbaren Zuordnungen und einer Prüfung, die nie einen halben Import hinterlässt.

## ADDED Requirements

### Requirement: CSV-Import von Kunden, Mitarbeitenden und Serien

Das System SHALL Benutzern mit der Berechtigung, die Datensätze anzulegen, erlauben, eine CSV-Datei für eine der Arten Kunden, Mitarbeitende oder laufende Einsatzserien zu importieren. Kunden verlangen `klienten.bearbeiten`, Mitarbeitende `mitarbeitende.bearbeiten` und `zugaenge.verwalten`, Serien `dienstplan.bearbeiten` mit der Reichweite `alle`. Die Datei MUST eine Kopfzeile haben, Semikolon oder Komma trennen, UTF-8 (mit oder ohne BOM) oder Windows-1252 kodiert sein, deutsche Daten (TT.MM.JJJJ) und Dezimalkommas lesen und höchstens 5 MB und 5.000 Zeilen umfassen. Importierte Datensätze MUST wie manuell angelegte entstehen: gleiche Regeln, gleiche Normalisierung, Mandant aus der Sitzung, Eintrag im Änderungsprotokoll. Das System MUST bestehende Datensätze nie ändern.

#### Scenario: Kunden importieren

- **Story:** S19 AK1
- **WHEN** Matthias eine Datei mit 40 Kunden aus dem Altsystem importiert
- **THEN** zeigt die Kundenliste 40 neue Kunden, deren Versichertennummern wie bei der Eingabe von Hand normalisiert sind

#### Scenario: Mitarbeitende importieren

- **Story:** S14 AK1
- **WHEN** Matthias eine Datei mit 12 Mitarbeitenden mit Team und Wochenstunden importiert
- **THEN** zeigt die Mitarbeiterliste 12 neue Mitarbeitende mit diesen Angaben

#### Scenario: Laufende Serien importieren

- **Story:** S19 AK2
- **WHEN** Matthias eine Datei mit 25 laufenden Serien (Kunde, Mitarbeiter, Wochentag, Uhrzeiten, gültig ab) importiert, deren Kunden und Mitarbeitende schon im System sind
- **THEN** zeigt der Wochenplan die Serien am jeweiligen Wochentag, und für künftige Tage entstehen die Termine wie bei von Hand angelegten Serien

#### Scenario: Ohne Berechtigung

- **WHEN** Petra (Betreuungskraft) einen Import aufruft
- **THEN** antwortet das System mit 403 und legt nichts an

### Requirement: Feld-Mapping und Vorschau

Das System SHALL die Person jede Spalte der Datei einem Zielfeld zuordnen lassen oder sie auslassen. Spaltenüberschriften, die dem Namen eines Zielfelds gleichen, MUST als Zuordnung vorgeschlagen werden. Vor dem Import MUST das System eine Vorschau liefern: die ersten 20 Zeilen so, wie sie gespeichert würden, die Zahl der Zeilen und die Zahl der fehlerhaften. Die Vorschau MUST nichts speichern, auch nicht die Datei. Ist ein Pflichtfeld des Zielobjekts keiner Spalte zugeordnet, MUST die Vorschau das nennen und der Import MUST abgelehnt werden.

#### Scenario: Spalten zuordnen und Vorschau

- **Story:** S19 AK1
- **WHEN** Matthias eine Datei mit den Spalten „Nachname;Vorname;Geb.-Datum;Straße;PLZ;Ort;Vers.-Nr“ hochlädt und die Spalten den Kundenfeldern zuordnet
- **THEN** zeigt die Vorschau 20 Zeilen mit umgewandelten Daten (aus 01.02.1940 wird 1940-02-01), und die Kundenliste ist danach unverändert

#### Scenario: Pflichtfeld ohne Spalte

- **Story:** S19 AK1
- **WHEN** Matthias keiner Spalte das Feld Nachname zuordnet
- **THEN** meldet die Vorschau „Nachname ist keiner Spalte zugeordnet“, und der Import wird abgelehnt

### Requirement: Budgets und Abtretung im Kundenimport

Der Kundenimport SHALL zusätzlich diese optionalen Felder annehmen: „Pflegegrad seit“, „Restbudget § 45b aus 2026“, „Verhinderungspflege genutzt“, „Umwandlungsanspruch genutzt“, „Verhinderungspflege 2027 verbraucht“, „Pflegedienst rechnet Sachleistung ab“ und je Budget „Abtretung gültig ab“. Leere Zellen und „0,00“ MUST bei Beträgen „kein Betrag“ heißen. Der verbrauchte Betrag MUST als Fremdnutzung ins Konto 2027 eingehen. Rechnet ein Pflegedienst ab, MUST der Umwandlungsanspruch abgeschaltet sein; steht in derselben Zeile „Umwandlungsanspruch genutzt: ja“, MUST die Zeile als Fehler gelten. Ein Datum bei „Abtretung gültig ab“ MUST eine auf Papier vorliegende Erklärung für dieses Budget anlegen, gekennzeichnet als „aus Import, Dokument fehlt“, und bei einem Kunden mit Pflegekasse die Abrechnungsart „Abtretung“ setzen. Ohne ein solches Datum MUST die Abrechnungsart „Privatrechnung“ bleiben.

#### Scenario: Budgets aus der Datei

- **WHEN** in der Zeile von Frau Meier „Verhinderungspflege genutzt: ja“ und „Verhinderungspflege 2027 verbraucht: 300,00“ stehen und sie Pflegegrad 2 hat
- **THEN** ist die Verhinderungspflege gewählt, und ihr Konto 2027 zeigt 800,00 € verfügbar

#### Scenario: Abtretung aus der Datei

- **WHEN** bei Frau Meier „Abtretung § 45b gültig ab: 01.03.2025“ und eine Pflegekasse stehen
- **THEN** wird sie per Abtretung abgerechnet, der Abtretungstext steht auf ihrem Leistungsnachweis, und die Kundenseite zeigt „Dokument fehlt“, bis die Erklärung hochgeladen oder digital unterschrieben ist

#### Scenario: Widerspruch beim Umwandlungsanspruch

- **WHEN** eine Zeile „Umwandlungsanspruch genutzt: ja“ und „Pflegedienst rechnet Sachleistung ab: ja“ enthält
- **THEN** meldet die Vorschau die Zeile mit deutschem Grund, und nichts wird importiert

### Requirement: Zuordnungen als Preset speichern

Das System SHALL Zuordnungen unter einem Namen je Mandant und Art speichern, auflisten, auf eine neue Datei anwenden und löschen lassen. Ein Preset MUST nur Spaltenüberschriften und Zielfelder enthalten, keine Datenzeilen. Ein vorhandener Name MUST nur nach ausdrücklicher Bestätigung überschrieben werden. Fehlt beim Anwenden eine Spalte des Presets in der Datei, MUST das System sie nennen und die Zuordnung der übrigen Spalten beibehalten, statt zu raten. Presets anderer Mandanten MUST unauffindbar sein.

#### Scenario: Preset speichern und wiederverwenden

- **Story:** S19 AK3
- **WHEN** Matthias die Zuordnung als „Altsystem Kunden“ speichert und eine Woche später eine zweite Datei mit denselben Spalten mit diesem Preset öffnet
- **THEN** zeigt die Vorschau die Zuordnung ohne weitere Eingabe, und die Presetliste nennt „Altsystem Kunden“

#### Scenario: Preset mit fehlender Spalte

- **Story:** S19 AK3
- **WHEN** Matthias das Preset „Altsystem Kunden“ auf eine Datei ohne die Spalte „PLZ“ anwendet
- **THEN** meldet das System „Spalte PLZ fehlt in der Datei“, und die übrigen Zuordnungen bleiben erhalten

#### Scenario: Preset eines anderen Mandanten

- **WHEN** ein Benutzer eines anderen Trägers das Preset „Altsystem Kunden“ aufruft
- **THEN** antwortet das System mit 404

### Requirement: Plausibilitätsprüfung und alles oder nichts

Das System MUST jede Zeile vor dem Speichern mit denselben Regeln prüfen wie die manuelle Eingabe, dazu Dubletten in der Datei und im Bestand und Verweise von Serien auf Kunden und Mitarbeitende. Eine Dublette ist bei Kunden dieselbe Versichertennummer oder derselbe Name mit gleichem Geburtsdatum, bei Mitarbeitenden dieselbe E-Mail-Adresse. Serien MUST auf genau einen Kunden und genau einen Mitarbeiter des Bestands zeigen und die Konfliktregeln der Planung einhalten. Das System MUST alle Fehler auf einmal melden, je Fehler mit Zeilennummer, Spalte und deutschem Grund. Enthält die Datei mindestens einen Fehler oder misslingt das Speichern, MUST das System nichts speichern, auch keine Zugänge.

#### Scenario: Eine fehlerhafte Zeile verhindert den Import

- **Story:** S19 AK4
- **WHEN** Matthias eine Datei mit 40 Kunden importiert, in der Zeile 17 die Versichertennummer „12345“ hat
- **THEN** antwortet das System mit 422 und nennt Zeile 17, die Spalte Versichertennummer und den Grund, und die Kundenliste hat danach keinen der 40 Kunden

#### Scenario: Bestehender Kunde in der Datei

- **Story:** S19 AK4
- **WHEN** Zeile 5 der Datei einen Kunden mit der Versichertennummer eines Bestandskunden enthält
- **THEN** meldet das System für Zeile 5 „Kunde existiert bereits“, und es entsteht kein Kunde aus der Datei

#### Scenario: Serie mit unbekanntem Kunden

- **Story:** S19 AK4
- **WHEN** eine Zeile der Serien-Datei einen Kunden nennt, den es im Bestand nicht gibt
- **THEN** meldet das System die Zeile mit dem Grund „Kunde nicht gefunden“, und keine Serie der Datei wird angelegt

### Requirement: Zugangsdaten für importierte Mitarbeitende

Das System SHALL für jede importierte Mitarbeiterin und jeden importierten Mitarbeiter einen Zugang der Rolle `betreuungskraft` ohne Passwort anlegen und den Einladungslink über den Versand der Capability `zugangsversand` zustellen. Jede Zeile der Datei MUST eine E-Mail-Adresse enthalten, die systemweit noch nicht vergeben ist. Einladungslinks, die das System nicht zustellen konnte, MUST es einmalig in der Antwort des Imports und in einer herunterladbaren Liste mit Name, E-Mail-Adresse und Link ausgeben; danach MUST sie nicht mehr abrufbar sein. Das System MUST kein Passwort erzeugen oder anzeigen.

#### Scenario: Zugänge für alle importierten Mitarbeitenden

- **Story:** S14 AK2
- **WHEN** Matthias 12 Mitarbeitende importiert
- **THEN** zeigt „Benutzer & Zugänge“ 12 neue Zugänge der Rolle Betreuungskraft ohne Passwort, und für jeden wurde eine Einladung versendet oder in der Antwort ausgegeben

#### Scenario: Einladungslinks nur einmal

- **Story:** S14 AK2
- **WHEN** Matthias die Antwort des Imports geschlossen hat und die Links der nicht zugestellten Einladungen noch einmal abrufen will
- **THEN** sind sie nicht mehr abrufbar, und er sendet die Einladung je Zugang erneut

#### Scenario: Vergebene E-Mail-Adresse

- **Story:** S14 AK2
- **WHEN** die E-Mail-Adresse in Zeile 3 der Mitarbeiterdatei zu einem bestehenden Zugang gehört
- **THEN** meldet das System Zeile 3 mit dem Grund „E-Mail-Adresse schon vergeben“, und weder Mitarbeitende noch Zugänge der Datei entstehen

### Requirement: Protokoll und Mandantentrennung

Das System MUST jeden erfolgreichen Import als einen Vorgang im Änderungsprotokoll festhalten, mit handelnder Person, Art, Dateiname und Zahl der Zeilen. Das Protokoll MUST weder Dateiinhalte noch Links enthalten. Importierte Datensätze MUST dem Mandanten der Sitzung gehören; Verweise auf Datensätze anderer Mandanten MUST als nicht gefunden gelten.

#### Scenario: Import im Änderungsprotokoll

- **WHEN** Matthias 40 Kunden aus der Datei „kunden-altsystem.csv“ importiert
- **THEN** nennt das Änderungsprotokoll einen Vorgang „Import Kunden“ mit Matthias, dem Dateinamen und 40 Zeilen, aber ohne Namen oder Versichertennummern der Kunden im Vorgangstext
