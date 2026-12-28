# Spec Delta

## Purpose

Jede Seite, Person, Rechnung und häufige Aktion ist mit wenigen Tasten erreichbar, ohne dass die Palette Daten zeigt, die die Rolle nicht sehen darf.

## ADDED Requirements

### Requirement: Unscharfe Suche mit Rangfolge

Die Suche SHALL Einträge nach ihrer Trefferqualität ordnen: ein exakter Treffer vor einem Treffer am Anfang, vor einem Treffer am Wortanfang, vor einem Teilstring, vor einer Buchstabenfolge. Bei gleicher Qualität MUST die Reihenfolge stabil und alphabetisch sein. Die Rangfolge SHALL innerhalb jeder Gruppe gelten; die Gruppen SHALL nach ihrem besten Treffer geordnet sein, Vorschläge stehen davor. Groß- und Kleinschreibung, Akzente sowie Umlaute und ß SHALL keinen Unterschied machen: „koeln“ und „koln“ finden „Köln“, „mueller“ und „muller“ finden „Müller“, „strasse“ findet „Straße“.

#### Scenario: Rangfolge

- **WHEN** zwei Kunden „Berger“ und „Hohenberger“ heißen und „berger“ eingegeben wird
- **THEN** steht „Berger“ vor „Hohenberger“

#### Scenario: Rangfolge über Gruppen

- **WHEN** ein Mitarbeiter „Berger“ und ein Kunde „Hohenberger“ heißen und „berger“ eingegeben wird
- **THEN** steht die Gruppe der Mitarbeitenden vor der Gruppe der Kunden, und innerhalb jeder Gruppe gilt die Rangfolge

#### Scenario: Umlaute

- **WHEN** „koeln“ oder „koln“ eingegeben wird und ein Eintrag „Köln“ enthält
- **THEN** wird der Eintrag gefunden

#### Scenario: Mehrere Suchbegriffe

- **WHEN** „berger köln“ eingegeben wird
- **THEN** zeigt die Suche nur Einträge, die beide Begriffe in Titel, Detailzeile oder Stichwörtern tragen, in beliebiger Reihenfolge

#### Scenario: Trefferpositionen

- **WHEN** ein Eintrag gefunden wird
- **THEN** liefert die Suche die Zeichenbereiche von Titel und Detailzeile, die zum Suchbegriff passen, damit die Oberfläche sie hervorheben kann

### Requirement: Palette öffnen

Die App SHALL auf jeder Seite des Büro-Bereichs, auch auf Detailseiten, eine Palette als Überlagerung öffnen, wenn ⌘K (macOS), Strg+K oder „/“ gedrückt wird. „/“ MUST nur wirken, wenn kein Textfeld den Fokus hat. Hat die sichtbare Seite eine Tabelle mit Suchfeld, SHALL „/“ statt der Palette dieses Suchfeld fokussieren; ⌘F und Strg+F SHALL es ebenfalls fokussieren und seinen Text markieren. ⌘K und Strg+K öffnen immer die Palette. Das Suchfeld der Kopfzeile SHALL dieselbe Palette öffnen; auf kleinen Bildschirmen SHALL dort ein Such-Symbol mit Beschriftung stehen.

#### Scenario: Kürzel auf einer Detailseite

- **WHEN** eine Bürokraft auf einer Kundenseite Strg+K drückt
- **THEN** öffnet sich die Palette mit fokussiertem Suchfeld

#### Scenario: Tabellensuche fokussieren

- **WHEN** eine Bürokraft in der Kundenliste „/“ drückt und kein Textfeld den Fokus hat
- **THEN** hat das Suchfeld der Tabelle den Fokus und die Palette bleibt geschlossen

#### Scenario: Schrägstrich beim Tippen

- **WHEN** ein Textfeld den Fokus hat und „/“ getippt wird
- **THEN** erscheint das Zeichen im Textfeld und die Palette bleibt geschlossen

### Requirement: Bedienung der Palette

Die Palette SHALL Treffer nach Bereichen gruppieren (Seiten, Aktionen, Kunden, Mitarbeitende, Rechnungen, Termine), Treffer im Titel und in der Detailzeile hervorheben und eine Fußzeile mit den Tastenkürzeln zeigen. Sie MUST sich mit ↑ und ↓ durch die Treffer bewegen lassen, mit Pos1 und Ende zum ersten und letzten, mit Enter den gewählten Eintrag ausführen und mit Esc schließen. Mit Maus und Touch SHALL jeder Eintrag ebenfalls wählbar sein. Jeder Eintrag MUST eine Screenreader-Beschriftung mit Bereich und Titel tragen. Ohne Treffer SHALL die Palette dies sagen.

#### Scenario: Mit der Tastatur öffnen

- **WHEN** eine Bürokraft „berger“ eingibt, ↓ drückt und Enter
- **THEN** schließt die Palette und die App zeigt den zweiten Treffer

#### Scenario: Keine Treffer

- **WHEN** nichts zum Suchbegriff passt
- **THEN** zeigt die Palette „Keine Treffer“ und den Suchbegriff

### Requirement: Rollenbezogene Befehle

Die Palette SHALL Befehle zum Öffnen jeder Seite anbieten, die die Rolle öffnen darf, und Aktionen („Neuer Kunde“, „Neue Rechnung“, „Einsatz planen“, „Urlaub eintragen“, „Passwort ändern“, „Abmelden“), die dieselben Dialoge und Seiten öffnen wie die vorhandenen Schaltflächen. Befehle und Treffer für Bereiche, die die Rolle nicht öffnen darf, MUST fehlen. Die Palette SHALL keine Aktion anbieten, die nichts tut.

#### Scenario: Teamleitung

- **WHEN** eine Teamleitung die Palette öffnet
- **THEN** bietet sie weder „Rechnungen“ noch „Neue Rechnung“ an

#### Scenario: Aktion ausführen

- **WHEN** eine Bürokraft „Neuer Kunde“ wählt
- **THEN** öffnet sich der Dialog zum Anlegen eines Kunden

### Requirement: Suchbereiche per Präfix

Die Palette SHALL durch ein führendes Zeichen den Suchbereich einschränken: „>“ nur Befehle, „@“ Kunden und Mitarbeitende, „#“ Rechnungen nach Nummer. Die Palette MUST diese Präfixe als Hinweis anzeigen.

#### Scenario: Nur Befehle

- **WHEN** „>“ gefolgt von „kunde“ eingegeben wird
- **THEN** zeigt die Palette nur Befehle und keine Kunden

### Requirement: Kontextaktionen

Die Palette SHALL zu einem Treffer Kontextaktionen anbieten, erreichbar mit → oder Tab: bei Kunden „Öffnen“, „Einsatz planen“ und „Rechnungen“, bei Mitarbeitenden „Öffnen“, „Einsatz zuweisen“ und „Urlaub eintragen“, bei Rechnungen „Öffnen“. Aktionen für Bereiche, die die Rolle nicht öffnen darf, MUST fehlen.

#### Scenario: Einsatz für einen Kunden planen

- **WHEN** eine Bürokraft bei einem Kunden → drückt und „Einsatz planen“ wählt
- **THEN** öffnet die App den Dienstplan, gefiltert auf diesen Kunden

### Requirement: Zuletzt geöffnet

Bei leerer Eingabe SHALL die Palette die zuletzt geöffneten Einträge und Befehle zeigen, je Nutzer:in lokal gespeichert. Die Liste MUST bei der Abmeldung gelöscht werden und nur Einträge enthalten, die die Rolle noch öffnen darf.

#### Scenario: Zuletzt geöffneten Kunden wiederfinden

- **WHEN** eine Bürokraft einen Kunden über die Palette öffnet und die Palette später leer öffnet
- **THEN** steht der Kunde oben unter „Zuletzt geöffnet“

#### Scenario: Abmelden

- **WHEN** sich eine Person abmeldet und die nächste anmeldet
- **THEN** zeigt die Palette keine Einträge der vorigen Person

### Requirement: Intelligente Anfragen

Die Palette SHALL deutsche Datumsangaben („heute“, „morgen“, „12.12.“) als Befehl „Dienstplan für diesen Tag“ anbieten und Statuswörter („offen“, „überfällig“) als Befehl „Rechnungen: Status“ mit gefilterter Liste, sofern die Rolle die Seite öffnen darf.

#### Scenario: Morgen im Dienstplan

- **WHEN** „morgen“ eingegeben und der Befehl gewählt wird
- **THEN** öffnet die App den Dienstplan mit dem morgigen Tag

#### Scenario: Überfällige Rechnungen

- **WHEN** eine Bürokraft „überfällig“ eingibt und den Befehl wählt
- **THEN** öffnet die App die Rechnungsliste, gefiltert auf überfällige Rechnungen
