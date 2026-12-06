# Spec Delta

## Purpose

Nicole sieht nach Petras Krankmeldung sofort, welche Einsätze fehlen, bekommt für jeden eine begründete Rangliste möglicher Vertretungen und informiert danach Mitarbeitende und Kunden.

## ADDED Requirements

### Requirement: Betroffene Einsätze einer Krankmeldung

Das System SHALL nach dem Erfassen einer Krankmeldung sofort alle betroffenen Einsätze liefern: die geplanten und laufenden Einsätze der kranken Mitarbeiter:in im Zeitraum, nach Beginn sortiert, je mit Datum, Uhrzeit, Kunde und Leistung. Abgesagte, nicht stattgefundene und abgeschlossene Einsätze MUST nicht enthalten sein.

#### Scenario: Betroffene Einsätze sofort sichtbar

- **Story:** S13 AK2
- **GIVEN** Petra hat am Dienstag Einsätze um 08:00, 09:00 und 10:00 Uhr, der Einsatz um 10:00 Uhr ist abgesagt
- **WHEN** Nicole für Petra eine Krankmeldung für den Dienstag erfasst
- **THEN** liefert das System sofort die Einsätze von 08:00 und 09:00 Uhr in dieser Reihenfolge, je mit Datum, Uhrzeit, Kunde und Leistung

### Requirement: Vertretungswünsche am Kunden

Das System SHALL am Kunden drei Angaben führen: „Vertretung gewünscht“ (ja oder nein, Standard ja), bevorzugte Mitarbeitende und ausgeschlossene Mitarbeitende. Dieselbe Mitarbeiter:in MUST nicht zugleich bevorzugt und ausgeschlossen sein; das System MUST das mit `422` und einer deutschen Meldung am Feld ablehnen. Nur Zugänge mit dem Recht, Kunden zu bearbeiten, MUST die Angaben ändern; Betreuungskräfte MUST sie nicht sehen.

#### Scenario: Wünsche am Kunden speichern

- **Story:** S13 AK3
- **WHEN** Nicole bei Frau Meier „Vertretung gewünscht: ja“, Anna als bevorzugte und Ben als ausgeschlossene Betreuungskraft einträgt
- **THEN** speichert das System die Angaben, und das Kundendetail zeigt sie

#### Scenario: Bevorzugt und ausgeschlossen zugleich

- **Story:** S13 AK3
- **WHEN** Nicole Anna bei Frau Meier als bevorzugt und zugleich als ausgeschlossen einträgt
- **THEN** antwortet das System mit `422` und einer deutschen Meldung, und die Angaben bleiben unverändert

#### Scenario: Betreuungskräfte sehen die Wünsche nicht

- **WHEN** Petra den Kunden Frau Meier abruft
- **THEN** enthält die Antwort weder bevorzugte noch ausgeschlossene Mitarbeitende noch „Vertretung gewünscht“

### Requirement: Vertretungsvorschlag je Einsatz

Das System SHALL für einen betroffenen Einsatz eine Rangliste möglicher Vertretungen liefern. Kandidaten sind aktive Mitarbeitende ohne Austritt vor dem Einsatztag, die zur Einsatzzeit keinen anderen Einsatz und keine genehmigte Abwesenheit haben und nicht die ersetzte Mitarbeiter:in sind. Ausgeschlossene Mitarbeitende des Kunden MUST nie in der Liste stehen. Die Reihenfolge MUST lauten: erstens bevorzugte Mitarbeitende des Kunden, zweitens Mitarbeitende, die schon bei diesem Kunden abgeschlossene Einsätze hatten (mehr Einsätze zuerst), drittens die übrigen. Innerhalb dieser Gruppen MUST Kandidaten ohne Warnung vor Kandidaten mit Warnung stehen (fehlende Qualifikation, überschrittene Wochenstunden, offener Abwesenheitsantrag), danach nach Name. Jeder Eintrag MUST seine Gründe („bevorzugt“, „war 5-mal bei diesem Kunden“) und Warnungen nennen. Teamleitungen MUST nur Mitarbeitende ihres Teams vorgeschlagen bekommen. Hat der Kunde „Vertretung gewünscht: nein“, MUST die Liste leer sein und den Hinweis „Kunde wünscht keine Vertretung“ tragen.

#### Scenario: Nur verfügbare Vertretungen

- **Story:** S13 AK3
- **GIVEN** Petra ist krank, ihr Einsatz bei Frau Meier ist am Dienstag um 09:00 Uhr; Anna ist frei, Ben hat zur selben Zeit einen Einsatz, Clara hat genehmigten Urlaub, und Dora ist zum Vormonat ausgetreten
- **WHEN** Nicole die Vertretungen für den Einsatz abruft
- **THEN** enthält die Liste nur Anna

#### Scenario: Bevorzugte Vertretung steht oben

- **Story:** S13 AK3
- **GIVEN** Frau Meier bevorzugt Emil, und Fiona war schon fünfmal bei ihr
- **WHEN** Nicole die Vertretungen abruft
- **THEN** steht Emil an erster Stelle mit dem Grund „bevorzugt“ und Fiona an zweiter

#### Scenario: Bekannte Betreuungskraft steht vor Unbekannten

- **Story:** S13 AK3
- **GIVEN** niemand ist bevorzugt, Gerda hatte 5 abgeschlossene Einsätze bei Frau Meier, Hans 2 und Ines keinen
- **WHEN** Nicole die Vertretungen abruft
- **THEN** lautet die Reihenfolge Gerda („war 5-mal bei diesem Kunden“), Hans („war 2-mal bei diesem Kunden“), Ines

#### Scenario: Ausgeschlossene werden nie vorgeschlagen

- **Story:** S13 AK3
- **GIVEN** Frau Meier schließt Ben aus, und Ben ist die einzige Betreuungskraft, die zur Einsatzzeit frei ist
- **WHEN** Nicole die Vertretungen abruft
- **THEN** ist die Liste leer und sagt „Keine Vertretung verfügbar“

#### Scenario: Ausgeschlossene manuell zuweisen

- **Story:** S13 AK3
- **GIVEN** Frau Meier schließt Ben aus
- **WHEN** Nicole ihm den Einsatz trotzdem zuweist
- **THEN** weist das System ihn zu und gibt die Warnung „Der Kunde möchte diese Betreuungskraft nicht“ zurück

#### Scenario: Vertretung nicht gewünscht

- **Story:** S13 AK3
- **GIVEN** Frau Meier hat „Vertretung gewünscht: nein“
- **WHEN** Nicole die Vertretungen für ihren Einsatz abruft
- **THEN** ist die Liste leer und trägt den Hinweis „Kunde wünscht keine Vertretung“

### Requirement: Nach der Umplanung werden Mitarbeitende und Kunden informiert

Das System MUST nach der Zuweisung einer Vertretung zu einem veröffentlichten Einsatz sofort Hinweise (Capability `hinweise`) erzeugen: für die Vertretung („neuer Einsatz“ mit Kunde, Tag und Uhrzeit), für die bisherige Betreuungskraft („Einsatz entfällt“) und, wenn der Kunde einen App-Zugang hat, für diesen mit Tag, Uhrzeit und dem Vornamen der Vertretung. Für einen Kunden ohne App-Zugang MUST die Umplanung „Kunde bitte telefonisch informieren“ mit der Telefonnummer anzeigen, bis Nicole „Kunde informiert“ setzt. Für Entwürfe MUST kein Hinweis entstehen.

#### Scenario: Vertretung informiert die Mitarbeitenden

- **Story:** S13 AK4
- **GIVEN** der veröffentlichte Einsatz von Petra bei Frau Meier am Dienstag um 09:00 Uhr
- **WHEN** Nicole ihn Anna als Vertretung zuweist
- **THEN** hat Anna einen ungelesenen Hinweis „Neuer Einsatz bei Frau Meier, Dienstag, 09:00 Uhr“ und Petra einen Hinweis „Einsatz bei Frau Meier am Dienstag entfällt“

#### Scenario: Vertretung informiert die Kundin in der App

- **Story:** S13 AK4
- **GIVEN** Frau Meier hat einen App-Zugang
- **WHEN** Nicole den Einsatz am Dienstag um 09:00 Uhr Anna zuweist
- **THEN** hat Frau Meier einen ungelesenen Hinweis „Ihr Termin am Dienstag um 09:00 Uhr wird von Anna übernommen“, ohne Nachnamen der Vertretung

#### Scenario: Kunde ohne App-Zugang

- **Story:** S13 AK4
- **GIVEN** ein Kunde hat keinen App-Zugang, aber die Telefonnummer 0211 3000021
- **WHEN** Nicole seinen Einsatz einer Vertretung zuweist
- **THEN** zeigt die Umplanung „Kunde bitte telefonisch informieren: 0211 3000021“, bis Nicole „Kunde informiert“ setzt

#### Scenario: Zuweisung im Entwurf

- **Story:** S13 AK4
- **GIVEN** ein Einsatz von Petra im Entwurf der Folgewoche
- **WHEN** Nicole ihn Anna zuweist
- **THEN** erhalten weder Anna noch Petra noch der Kunde einen Hinweis
