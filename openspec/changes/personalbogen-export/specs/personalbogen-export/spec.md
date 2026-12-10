## ADDED Requirements

### Requirement: Personalbogen einer Kraft als PDF

Die Mitarbeiterseite SHALL „Personalbogen exportieren“ anbieten und ein PDF mit den Abschnitten Stammdaten, Vertrag, Personalangaben und Lohn erzeugen, mit dem Exportdatum als Stand. Der Abschnitt Personalangaben MUST alle Felder des Personalbogens aus `mitarbeiter-erfassung` enthalten, bei Minijob auch „Weiterer Minijob“ und „Befreiung von der Rentenversicherung“. Der Abschnitt Lohn MUST den heute gültigen Lohn und die Historie enthalten. Leere Felder MUST als „–“ erscheinen.

#### Scenario: Petras Personalbogen

- **WHEN** Matthias für Petra Personalangaben mit Sozialversicherungsnummer, Steuer-ID und IBAN, einen Stundenlohn von 15,00 € ab 01.01.2027 und eine Befristung bis 31.12.2027 gespeichert hat und am 15.01.2027 „Personalbogen exportieren“ wählt
- **THEN** lädt die App ein PDF „Personalbogen“ mit Stand 15.01.2027, das Petras Sozialversicherungsnummer, Steuer-ID, IBAN, „befristet bis 31.12.2027“ und „15,00 €/Std. seit 01.01.2027“ enthält

#### Scenario: Minijob-Angaben im Personalbogen

- **WHEN** Matthias den Personalbogen von Andrea im Minijob und den von Petra in Teilzeit exportiert
- **THEN** enthält Andreas PDF „Weiterer Minijob“ und „Befreiung von der Rentenversicherung“, Petras nicht

### Requirement: Personalbögen mehrerer Kräfte als CSV

Die Mitarbeiterliste SHALL „Personalbögen (CSV)“ anbieten und die Kräfte der aktuellen Filterung in eine CSV-Datei mit einer Zeile je Kraft schreiben. Die Spalten MUST dieselben Felder wie das PDF haben, beim Lohn nur den heute gültigen Eintrag, dazu eine Spalte „Stand“. Die Datei MUST UTF-8 mit BOM und Semikolon nutzen, Beträge mit Dezimalkomma und Daten als TT.MM.JJJJ.

#### Scenario: Team A für die Steuerberatung

- **WHEN** Matthias die Mitarbeiterliste auf Team A filtert und „Personalbögen (CSV)“ wählt
- **THEN** enthält die Datei genau eine Zeile je Kraft aus Team A mit Sozialversicherungsnummer, Steuer-ID, IBAN, Vertragsdaten und gültigem Stundenlohn, und keine Kraft aus Team B

### Requirement: Export nur für Berechtigte

Personalbögen MUST nur Zugänge mit `personalbogen.exportieren` exportieren, die zugleich `personalakte.lesen` und `verguetung.lesen` für jede exportierte Kraft haben; alle anderen MUST `403` erhalten und keine Schaltfläche sehen. Die Vorlagen Büro, Geschäftsführung und Verwaltung MUST `personalbogen.exportieren` haben, alle übrigen nicht. Assistent, MCP-Werkzeuge und Webhooks MUST keinen Personalbogen ausgeben.

#### Scenario: PDL und Teamleitung ohne Export

- **WHEN** die PDL und Nicole als Teamleitung Petras Mitarbeiterseite öffnen und Petras Personalbogen über die API abrufen
- **THEN** sehen beide keine Schaltfläche „Personalbogen exportieren“, und die API antwortet beiden mit 403

### Requirement: Export im Zugriffsprotokoll

Jeder Export und jeder abgelehnte Versuch MUST im Zugriffsprotokoll stehen, mit Person, Zeitpunkt, Format und den exportierten Kräften. Nahbar MUST erzeugte Dateien nicht speichern.

#### Scenario: Export nachvollziehen

- **WHEN** Matthias Petras Personalbogen als PDF und Team A als CSV exportiert und danach das Zugriffsprotokoll nach „Personalbogen“ filtert
- **THEN** zeigt es zwei Einträge mit Matthias und Zeitpunkt, einen mit Format PDF und Petra, einen mit Format CSV und allen Kräften aus Team A

#### Scenario: Abgelehnter Versuch im Protokoll

- **WHEN** die PDL Petras Personalbogen abrufen will und Matthias danach das Zugriffsprotokoll nach „Personalbogen“ filtert
- **THEN** zeigt es den Versuch der PDL mit Status 403 und Petra
