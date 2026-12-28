## ADDED Requirements

### Requirement: Anträge eines Kunden

Das System SHALL Anträge eines Kunden mit Art, Empfänger, Tag der Antragstellung, Status, optionaler Wiedervorlage und Bemerkung führen. Die Arten sind Verhinderungspflege, Höherstufung des Pflegegrads, Kostenübernahme durch das Sozialamt, Widerspruch und Sonstiges; bei Sonstiges MUST eine Bezeichnung stehen. Empfänger SHALL mit dem Kostenträger des Kunden vorbelegt sein.

#### Scenario: Antrag anlegen

- **WHEN** das Büro einen Antrag auf Verhinderungspflege mit Datum 04.01.2027 und Wiedervorlage 18.01.2027 anlegt
- **THEN** steht er mit dem Status „gestellt“ beim Kunden

#### Scenario: Sonstiger Antrag ohne Bezeichnung

- **WHEN** jemand einen Antrag der Art Sonstiges ohne Bezeichnung speichern will
- **THEN** lehnt das System ihn ab und nennt das fehlende Feld

### Requirement: Status und Bescheid

Ein Antrag SHALL von „gestellt“ nach „in Prüfung“, „bewilligt“, „abgelehnt“ oder „zurückgezogen“ wechseln und von „in Prüfung“ nach „bewilligt“, „abgelehnt“ oder „zurückgezogen“. Andere Wechsel MUST abgelehnt werden. Bei „bewilligt“ und „abgelehnt“ MUST das Datum des Bescheids stehen; bei „bewilligt“ SHALL Betrag und Zeitraum möglich sein. Ein bewilligter Betrag MUST NOT das Budget ändern. Jeder Wechsel MUST mit Person und Zeitpunkt im Änderungsprotokoll stehen.

#### Scenario: Antrag bewilligt

- **WHEN** das Büro einen Antrag in Prüfung mit Bescheid vom 25.01.2027 und Zeitraum bis 31.12.2027 bewilligt
- **THEN** ist der Antrag geschlossen und zeigt Datum, Betrag und Zeitraum des Bescheids

#### Scenario: Geschlossenen Antrag wieder öffnen

- **WHEN** jemand einen abgelehnten Antrag auf „in Prüfung“ setzen will
- **THEN** lehnt das System den Wechsel ab

#### Scenario: Bescheid als Dokument

- **WHEN** das Büro zum Antrag einen Bescheid hochlädt
- **THEN** liegt er bei den Dokumenten des Kunden und ist am Antrag verlinkt

### Requirement: Rechte für Anträge

Das System MUST das Lesen mit `antraege.lesen` und das Anlegen und Ändern mit `antraege.bearbeiten` schützen, jeweils nur für Kunden, die der Zugang sehen darf. `buero`, `geschaeftsfuehrung`, `verwaltung` und `pdl` SHALL beide Berechtigungen haben, `teamleitung`, `betreuungskraft` und `kunde` keine. Eigene Rollen SHALL sie einzeln erhalten können.

#### Scenario: Teamleitung öffnet die Kundenakte

- **WHEN** eine Teamleitung einen Kunden mit offenem Antrag öffnet
- **THEN** nennt weder die Kachel noch ein Reiter den Antrag, und die API antwortet auf die Abfrage mit 403

### Requirement: Wiedervorlage

Das System SHALL am Tag der Wiedervorlage eines offenen Antrags jedem Zugang mit `antraege.bearbeiten`, der den Kunden sehen darf, einen Hinweis geben. Je Antrag und Wiedervorlage MUST höchstens ein Hinweis je Zugang entstehen.

#### Scenario: Wiedervorlage erreicht

- **WHEN** ein Antrag am 18.01.2027 noch in Prüfung ist und an diesem Tag die Wiedervorlage steht
- **THEN** erhält die Verwaltung einen Hinweis, der zum Kunden führt

#### Scenario: Antrag vorher entschieden

- **WHEN** der Antrag am 15.01.2027 bewilligt wurde
- **THEN** entsteht am 18.01.2027 kein Hinweis

### Requirement: Offene Anträge und Fristen in der Übersicht

Die Kachel „Offene Anträge & Fristen“ SHALL offene Anträge mit Status und Wiedervorlage zusammen mit den Fristen der Akte zeigen, die nächste zuerst. Der Reiter „Dokumente & Anträge“ SHALL auch geschlossene Anträge zeigen. Bestehende Links auf den Reiter MUST weiter funktionieren.

#### Scenario: Antrag und Vertragsende in einer Liste

- **WHEN** ein Kunde einen Antrag mit Wiedervorlage am 18.01.2027 und ein Vertragsende am 31.03.2027 hat
- **THEN** nennt die Kachel zuerst den Antrag und dann das Vertragsende

### Requirement: Aufbewahrung von Anträgen

Geschlossene Anträge MUST der Frist „Schriftverkehr“ folgen. Sie MUST am Ende des Kalenderjahres beginnen, in dem der Antrag geschlossen wurde oder der bewilligte Zeitraum endete, je nachdem, was später ist. Offene Anträge MUST NOT gelöscht werden, solange der Kunde nicht archiviert ist. Die Datenauskunft MUST Anträge enthalten.

#### Scenario: Bewilligung bis Jahresende

- **WHEN** ein Antrag im Dezember 2026 bewilligt wurde und der Zeitraum am 31.12.2027 endete
- **THEN** löscht ihn der Löschjob ab dem 01.01.2034 und nicht früher

### Requirement: Anträge im Änderungsprotokoll schützen

Änderungsprotokoll, Versionen und Vergleiche MUST Inhalte eines Antrags nur zeigen, wenn der Zugang neben `aenderungen.lesen` auch `antraege.lesen` hat und den Kunden sehen darf. Das MUST auch für den Assistenten und API-Schlüssel gelten.

#### Scenario: Protokoll ohne Recht auf Anträge

- **WHEN** ein Zugang mit `aenderungen.lesen`, aber ohne `antraege.lesen`, die Versionen eines Antrags abruft
- **THEN** erhält er weder Art noch Status, Bemerkung oder Bescheid
