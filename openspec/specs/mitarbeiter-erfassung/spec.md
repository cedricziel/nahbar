# mitarbeiter-erfassung Specification

## Purpose

Matthias erfasst eine neue Kraft so, wie sein Personalbogen sie abfragt, ohne Angaben zu wählen, die sich aus anderen ergeben.

## Requirements

### Requirement: Beschäftigung aus Ehrenamt, Minijob und Wochenstunden

Der Mitarbeiterdialog SHALL statt einer Auswahl der Beschäftigungsart die Kontrollkästchen „Ehrenamt“ und „Minijob“ zeigen. Das System MUST die Beschäftigungsart beim Speichern ableiten: Ehrenamt ergibt Ehrenamt, Minijob ergibt Minijob, sonst Vollzeit, wenn die Wochenstunden die Vollzeit-Wochenstunden des Betriebs erreichen, und Teilzeit, wenn sie darunter liegen. Beide Kästchen zugleich MUST abgelehnt werden. Ehrenamtliche Kräfte MUST 0 Wochenstunden haben dürfen; alle anderen MUST mindestens 1 und höchstens 60 Wochenstunden haben. Die Mitarbeiterliste und die Auslastung MUST die abgeleitete Beschäftigungsart zeigen und nach ihr filtern. Ein Import oder Werkzeug, das weiter eine Beschäftigungsart schickt, MUST gültig bleiben: Ehrenamt und Minijob setzen das jeweilige Kästchen, Vollzeit und Teilzeit werden aus den Wochenstunden neu abgeleitet.

#### Scenario: Ehrenamtliche Kraft ohne Stunden

- **WHEN** Matthias eine neue Kraft mit dem Kästchen „Ehrenamt“ und 0 Wochenstunden anlegt
- **THEN** speichert Nahbar sie als ehrenamtlich, und ihr Monats-Sollwert ist 0

#### Scenario: Teilzeit ergibt sich aus den Stunden

- **WHEN** Matthias bei Vollzeit-Wochenstunden von 40 eine Kraft ohne Kästchen mit 20 Wochenstunden anlegt und eine zweite mit 40
- **THEN** führt Nahbar die erste als Teilzeit und die zweite als Vollzeit

#### Scenario: Minijob

- **WHEN** Matthias eine Kraft mit dem Kästchen „Minijob“ und 6 Wochenstunden anlegt
- **THEN** führt Nahbar sie als Minijob, und der Auslastungsfilter „Minijob“ zeigt sie

#### Scenario: Ehrenamt und Minijob zugleich

- **WHEN** Matthias beide Kästchen ankreuzt und speichert
- **THEN** lehnt Nahbar mit dem Hinweis „Eine Kraft ist entweder ehrenamtlich oder im Minijob tätig“ ab und speichert nichts

#### Scenario: Import mit alter Beschäftigungsart

- **WHEN** Matthias bei Vollzeit-Wochenstunden von 40 eine Mitarbeiterliste importiert, deren Spalte „Beschäftigungsart“ einmal „Teilzeit“ bei 40 Wochenstunden und einmal „Ehrenamt“ bei 0 Wochenstunden trägt
- **THEN** ist die erste Kraft Vollzeit und die zweite ehrenamtlich

### Requirement: Vollzeit-Wochenstunden des Betriebs

Jeder Mandant SHALL in den Betriebsdaten die Vollzeit-Wochenstunden einstellen können, vorgegeben 40, zulässig von 10 bis 48 Stunden. Nur Zugänge mit dem Recht, die Betriebsdaten zu pflegen, MUST sie ändern dürfen. Die Einstellung MUST die Ableitung von Voll- und Teilzeit und die Umrechnung von Prozent in Stunden bestimmen. Bestehende Kräfte MUST beim nächsten Speichern neu eingestuft werden, nicht beim Ändern der Einstellung.

#### Scenario: Vollzeit auf 39 Stunden stellen

- **WHEN** Matthias die Vollzeit-Wochenstunden auf 39 stellt und danach eine Kraft ohne Kästchen mit 39 Wochenstunden speichert
- **THEN** führt Nahbar sie als Vollzeit

#### Scenario: Unzulässige Vollzeit

- **WHEN** Matthias die Vollzeit-Wochenstunden auf 60 stellt
- **THEN** lehnt Nahbar mit dem Hinweis „Vollzeit liegt zwischen 10 und 48 Wochenstunden“ ab und behält den bisherigen Wert

### Requirement: Wochenstunden in Stunden oder Prozent

Das Feld „Wochenstunden“ SHALL einen Umschalter „Stunden | Prozent“ haben. Bei „Prozent“ MUST die App die Eingabe als Anteil der Vollzeit-Wochenstunden lesen und als Stunden mit höchstens zwei Nachkommastellen speichern. Beim Öffnen MUST das Feld in Stunden stehen; der Wechsel MUST den Wert umrechnen und den jeweils anderen Wert daneben anzeigen, etwa „50 % = 20 h“. Die Mitarbeiterseite MUST die Wochenstunden mit dem Anteil zeigen.

#### Scenario: Halbe Stelle in Prozent

- **WHEN** Matthias bei Vollzeit-Wochenstunden von 40 auf „Prozent“ umschaltet, 50 eingibt und speichert
- **THEN** speichert Nahbar 20 Wochenstunden, und die Mitarbeiterseite zeigt „20 h (50 %)“

#### Scenario: Krummer Anteil

- **WHEN** Matthias bei Vollzeit-Wochenstunden von 39 den Anteil 30 % eingibt und speichert
- **THEN** speichert Nahbar 11,70 Wochenstunden

### Requirement: Basisqualifikation als Kontrollkästchen

Der Mitarbeiterdialog SHALL ein Kontrollkästchen „Basisqualifikation (§ 53b oder vergleichbar)“ zeigen. Angekreuzt MUST die Kraft die Qualifikation mit genau diesem Namen haben, ohne Kreuz MUST sie fehlen. Weitere Qualifikationen MUST als eigene Liste erhalten bleiben. Vertretungsvorschlag und Ablaufwarnung MUST die Basisqualifikation wie jede andere Qualifikation behandeln.

#### Scenario: Basisqualifikation ankreuzen

- **WHEN** Matthias bei Petra, die die Qualifikation „Erste Hilfe“ hat, „Basisqualifikation (§ 53b oder vergleichbar)“ ankreuzt und speichert
- **THEN** zeigt Petras Mitarbeiterseite beide Qualifikationen

#### Scenario: Basisqualifikation entfernen

- **WHEN** Matthias das Kreuz bei Petra wieder entfernt und Nicole Petra als Vertretung für einen Einsatz von Frau Meier vorschlagen lässt, deren Stammkraft die Basisqualifikation hat
- **THEN** fehlt bei Petra die Basisqualifikation, und der Vorschlag nennt sie als fehlende Qualifikation

### Requirement: Personalangaben

Die Mitarbeiterseite SHALL einen Abschnitt „Personalangaben“ haben mit Geburtsname, Geschlecht, Familienstand, Geburtsdatum, Geburtsort, Staatsangehörigkeit, privater Anschrift, privatem Telefon und privater E-Mail, Notfallkontakt (Name, Beziehung, Telefon), Schwerbehinderung (ja/nein, bei ja mit Grad der Behinderung), früherer Beschäftigung im Betrieb (ja/nein, optional bis wann), Krankenkasse, Sozialversicherungsnummer, Steuer-ID, IBAN und Kontoinhaber. Bei Minijob MUST der Abschnitt zusätzlich „Weiterer Minijob“ und „Befreiung von der Rentenversicherung“ (je ja/nein) zeigen. Alle Felder MUST optional sein. Das System MUST die Sozialversicherungsnummer auf ihr Format, die Steuer-ID auf elf Ziffern mit Prüfziffer, die IBAN auf ihre Prüfsumme und den Grad der Behinderung auf 20 bis 100 in Zehnerschritten prüfen und einen ungültigen Wert mit einem Feldfehler ablehnen.

#### Scenario: Personalbogen erfassen

- **WHEN** Matthias für Petra Geburtsname, Familienstand „verheiratet“, Krankenkasse, eine gültige Sozialversicherungsnummer und eine gültige IBAN speichert
- **THEN** zeigt Petras Mitarbeiterseite die Angaben im Abschnitt „Personalangaben“, die IBAN in Viererblöcken

#### Scenario: Falsche IBAN

- **WHEN** Matthias eine IBAN mit falscher Prüfsumme speichert
- **THEN** lehnt Nahbar mit einem Feldfehler an der IBAN ab und behält die bisherigen Angaben

#### Scenario: Falsche Steuer-ID

- **WHEN** Matthias eine Steuer-ID mit zehn Ziffern oder mit falscher Prüfziffer speichert
- **THEN** lehnt Nahbar mit einem Feldfehler an der Steuer-ID ab

#### Scenario: Minijob-Angaben nur bei Minijob

- **WHEN** Matthias den Abschnitt bei einer Teilzeitkraft und danach bei einer Kraft im Minijob öffnet
- **THEN** fehlen „Weiterer Minijob“ und „Befreiung von der Rentenversicherung“ bei der Teilzeitkraft und erscheinen bei der Kraft im Minijob

### Requirement: Schutz der Personalangaben

Personalangaben MUST nur Zugänge mit der Berechtigung `personalakte.lesen` sehen und nur Zugänge mit `personalakte.bearbeiten` ändern. Alle anderen MUST die Kraft ohne Personalangaben erhalten, in der Liste, im Detail, im Export und im Assistenten. Eine Änderung ohne `personalakte.bearbeiten`, die Personalangaben enthält, MUST mit `403` abgelehnt werden; eine Änderung ohne Personalangaben MUST sie unverändert lassen. Die Rollenvorlage Büro MUST beide Berechtigungen haben, die Vorlage PDL nur `personalakte.lesen`, alle übrigen Vorlagen keine.

#### Scenario: Teamleitung sieht keine Personalangaben

- **WHEN** eine Teamleitung ohne `personalakte.lesen` Petras Mitarbeiterseite öffnet
- **THEN** sieht sie Name, Team und Wochenstunden, aber keinen Abschnitt „Personalangaben“, und die API-Antwort enthält keine Bankverbindung

#### Scenario: Änderung ohne Recht

- **WHEN** ein Zugang mit `mitarbeitende.bearbeiten`, aber ohne `personalakte.bearbeiten` Petras IBAN ändern will
- **THEN** antwortet die API mit `403`, und die IBAN bleibt unverändert

### Requirement: Personalangaben in Verlauf, Auskunft und Löschung

Jede Änderung der Personalangaben SHALL im Änderungsverlauf der Kraft stehen. Der Verlauf MUST für jede Rolle nur nennen, wer wann welches Feld geändert hat, nie den alten oder neuen Wert; das gilt auch für den Vergleich zweier Stände. Die Personalangaben MUST zur Datenauskunft und zur Löschung der Kraft gehören.

#### Scenario: Maskierter Änderungsverlauf

- **WHEN** Matthias Petras Steuer-ID ändert und eine Teamleitung mit `aenderungen.lesen`, aber ohne `personalakte.lesen` den Änderungsverlauf öffnet
- **THEN** zeigt der Verlauf „Steuer-ID geändert“ ohne alten und neuen Wert

#### Scenario: Verlauf ohne Werte auch für das Büro

- **WHEN** Matthias Petras IBAN ändert und danach selbst im Änderungsverlauf die beiden Stände von Petra vergleicht
- **THEN** nennt der Verlauf „IBAN geändert“, und weder Verlauf noch Vergleich enthalten die alte oder die neue IBAN

#### Scenario: Personalangaben in der Datenauskunft

- **WHEN** Matthias für Petra eine Datenauskunft erstellt
- **THEN** enthält sie ihre Personalangaben

### Requirement: Personalangaben verlassen Nahbar nicht über Schnittstellen

Webhooks, Assistent und MCP-Werkzeuge MUST Personalangaben für keine Rolle ausgeben, auch nicht für Büro und PDL mit `personalakte.lesen`. Ereignisse zu Mitarbeitenden MUST ohne Personalangaben ausgeliefert werden, auch wenn eine Änderung sie betrifft.

#### Scenario: Webhook ohne Personalangaben

- **WHEN** ein Mandant das Ereignis „Mitarbeiter geändert“ abonniert hat und Matthias bei Petra zuerst die Wochenstunden und dann die IBAN ändert
- **THEN** enthält das Ereignis zu den Wochenstunden weder IBAN noch Steuer-ID, Sozialversicherungsnummer oder Schwerbehinderung, und die Änderung der IBAN löst kein Ereignis mit ihrem Wert aus

#### Scenario: MCP-Werkzeuge des Büros ohne Personalangaben

- **WHEN** Matthias als Büro mit `personalakte.lesen` über einen MCP-Client Petras Mitarbeiterdaten, ihre Änderungen und einen früheren Stand abruft
- **THEN** enthalten die Antworten keine Personalangaben, und die Änderung der IBAN erscheint nur als „IBAN geändert“

### Requirement: Warnung vor der Minijob-Grenze

Nahbar SHALL bei einer Kraft im Minijob den voraussichtlichen Monatsverdienst aus geplanten und geleisteten Stunden, Stundenlohn und Zulage mit der Minijob-Grenze vergleichen. Die Grenze MUST ein Betrag mit Gültigkeitsdatum sein. Überschreitet ein Einsatz oder eine Serie sie, MUST Nahbar beim Planen warnen; das Speichern MUST möglich bleiben. Wer Löhne nicht sehen darf, MUST nur die Warnung ohne Betrag sehen.

#### Scenario: Warnung beim Planen

- **WHEN** Nicole einer Kraft im Minijob einen Einsatz zuteilt, mit dem ihr Monatsverdienst über der Grenze läge
- **THEN** warnt Nahbar „Minijob-Grenze überschritten“, und Nicole kann den Einsatz trotzdem speichern
