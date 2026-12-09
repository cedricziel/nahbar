# Spec Delta

## ADDED Requirements

### Requirement: Leistungsart am Betreuungsbedarf

Der Betreuungsbedarf eines Kunden SHALL eine optionale Leistungsart aus dem Leistungskatalog des Mandanten haben können. Beim Speichern MUST die Leistungsart eine aktive Leistung des Mandanten sein. Die Kundenseite MUST sie mit dem Bedarf zeigen, etwa „wöchentlich 2x, je 90 Minuten, Alltagsbegleitung“; ist die Leistung inzwischen inaktiv, MUST sie mit dem Zusatz „inaktiv“ erscheinen. Der Kundenimport SHALL das Feld „Leistungsart“ anbieten und Spalten namens „Leistungsart“, „Leistung“, „Betreuungsart“ oder „Art der Betreuung“ von selbst zuordnen; er MUST Name oder Kürzel einer Leistung ohne Rücksicht auf Groß- und Kleinschreibung erkennen, eine unbekannte Leistungsart als Fehler der Zeile melden und dann nichts anlegen, und eine leere Zelle als „nicht erfasst“ lesen. Serien, die aus dem Bedarf entstehen, MUST die Leistungsart des Bedarfs übernehmen, wenn Nicole keine andere wählt; fehlt sie am Bedarf oder ist sie inaktiv, MUST Nicole eine aktive Leistung wählen. Eine spätere Änderung der Leistungsart am Bedarf MUST bestehende Serien nicht ändern. Jede Änderung SHALL im Änderungsverlauf des Kunden stehen.

#### Scenario: Leistungsart erfassen

- **WHEN** Matthias bei Frau Meier zum Bedarf „wöchentlich 2x, je 90 Minuten“ die Leistungsart „Alltagsbegleitung“ wählt und speichert
- **THEN** zeigt ihre Kundenseite „wöchentlich 2x, je 90 Minuten, Alltagsbegleitung“, und der Änderungsverlauf nennt die neue Leistungsart

#### Scenario: Leistungsart nachpflegen und entfernen

- **WHEN** Nicole bei Renate Lange, deren Bedarf ohne Leistungsart importiert wurde, „Hauswirtschaft“ nachträgt und die Leistungsart später wieder leert
- **THEN** zeigt die Kundenseite zuerst „…, Hauswirtschaft“ und danach den Bedarf ohne Leistungsart, Rhythmus und Dauer bleiben unverändert

#### Scenario: Nur Leistungen des Katalogs

- **WHEN** Matthias für Frau Meier eine inaktive Leistung oder die Leistung eines anderen Mandanten als Leistungsart speichern will
- **THEN** lehnt Nahbar die Eingabe mit dem Hinweis „Bitte eine aktive Leistung aus dem Katalog wählen“ ab und behält den bisherigen Bedarf

#### Scenario: Leistungsart importieren

- **WHEN** Matthias eine Kundenliste mit den Spalten „Besuchsrhythmus“, „Dauer je Besuch (Minuten)“ und „Leistung“ importiert, in der Zeilen „Alltagsbegleitung“, „hauswirtschaft“, das Kürzel „EB“ und eine leere Zelle stehen
- **THEN** ordnet die Vorschau „Leistung“ dem Feld „Leistungsart“ zu, und die Kunden erhalten der Reihe nach Alltagsbegleitung, Hauswirtschaft, Einzelbetreuung und keine Leistungsart

#### Scenario: Unbekannte Leistungsart im Import

- **WHEN** Matthias eine Kundenliste hochlädt, in der Zeile 5 die Leistungsart „Gartenpflege“ trägt, die der Katalog nicht kennt
- **THEN** meldet die Vorschau für Zeile 5 in der Spalte „Leistungsart“ den Fehler „Leistungsart „Gartenpflege“ nicht gefunden“, und der Import legt keinen Kunden an

#### Scenario: Serien übernehmen die Leistungsart

- **WHEN** Nicole für Renate Lange („wöchentlich 2x, je 90 Minuten, Alltagsbegleitung“) im offenen Bedarf Petra, Montag und Donnerstag 10:00 wählt, ohne die Leistung anzufassen
- **THEN** ist „Alltagsbegleitung“ vorausgewählt, und beide Serien tragen die Leistung Alltagsbegleitung

#### Scenario: Abweichende Leistung beim Einplanen

- **WHEN** Nicole für Renate Lange mit Bedarf „Alltagsbegleitung“ den Montag mit der Leistung „Hauswirtschaft“ einplant
- **THEN** trägt die Serie am Montag Hauswirtschaft, der Bedarf bleibt bei Alltagsbegleitung, und Renate Lange fehlt danach noch ein Besuch je Woche

#### Scenario: Einplanen ohne Leistungsart am Bedarf

- **WHEN** Nicole für Helga Schneider, deren Bedarf keine Leistungsart hat, einen Wochentag einplanen will, ohne eine Leistung zu wählen
- **THEN** lehnt Nahbar das mit dem Hinweis „Bitte eine Leistung wählen“ ab und legt keine Serie an

#### Scenario: Inaktive Leistungsart am Bedarf

- **WHEN** Matthias die Leistung „Alltagsbegleitung“ im Katalog deaktiviert und Nicole danach den Bedarf von Renate Lange öffnet und einplant
- **THEN** zeigt die Kundenseite „Alltagsbegleitung (inaktiv)“, die Planungsseite wählt keine Leistung vor, und Nicole muss eine aktive Leistung wählen

#### Scenario: Leistungsart im offenen Bedarf

- **WHEN** Nicole den offenen Bedarf öffnet und nach der Leistungsart „Alltagsbegleitung“ filtert
- **THEN** zeigt die Tabelle nur offene Kunden mit dieser Leistungsart, und der Export enthält die Spalte „Leistungsart“
