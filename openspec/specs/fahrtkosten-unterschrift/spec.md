# fahrtkosten-unterschrift Specification

## Purpose

Petra bestätigt ihre genehmigte Fahrtkostenabrechnung mit ihrer Unterschrift in der Feld-App, damit Matthias sie ohne Papier auszahlen kann.

## Requirements

### Requirement: Genehmigte Abrechnung zur Unterschrift

Nach der Genehmigung einer Fahrtkostenabrechnung SHALL die Kraft einen Hinweis in der App erhalten, dass ihre Abrechnung des Monats auf ihre Unterschrift wartet. Die Feld-App MUST jede genehmigte, nicht unterschriebene Abrechnung der Kraft als Karte zeigen, mit Zeitraum, allen Fahrten (Datum, Von, Nach, Kilometer), Kilometersatz, Kilometersumme und Betrag. Abgelehnte, eingereichte und Entwurfsabrechnungen MUST dort nicht zur Unterschrift erscheinen.

#### Scenario: Petra erfährt von der Genehmigung

- **WHEN** Nicole Petras eingereichte Fahrtkostenabrechnung für November 2026 genehmigt
- **THEN** erhält Petra den Hinweis „Deine Fahrtkostenabrechnung November 2026 ist genehmigt und wartet auf deine Unterschrift“, und ihre Feld-App zeigt die Karte mit allen Fahrten und dem Betrag

#### Scenario: Eingereichte Abrechnung

- **WHEN** Petras Abrechnung für November 2026 eingereicht, aber noch nicht genehmigt ist
- **THEN** zeigt die Feld-App keine Karte zur Unterschrift

### Requirement: Abrechnung unterschreiben

Die Kraft SHALL eine genehmigte Abrechnung in der Feld-App mit dem Finger unterschreiben können. Nur der Zugang der Kraft, der die Abrechnung gehört, MUST unterschreiben dürfen; alle anderen Zugänge, auch das Büro, MUST `403` erhalten. Eine Abrechnung, die nicht genehmigt oder schon unterschrieben ist, MUST mit `409` abgelehnt werden, eine leere Unterschrift mit `422`. Nach der Unterschrift MUST die Abrechnung „unterschrieben am“ mit Datum tragen und unveränderlich sein. Ohne Verbindung MUST die Feld-App die Unterschrift vormerken und senden, sobald eine Verbindung besteht.

#### Scenario: Petra unterschreibt

- **WHEN** Petra in der Feld-App ihre genehmigte Abrechnung für November 2026 öffnet, unterschreibt und bestätigt
- **THEN** trägt die Abrechnung „unterschrieben am“ mit dem heutigen Datum, und die Karte verschwindet aus der Feld-App

#### Scenario: Büro unterschreibt nicht für Petra

- **WHEN** Matthias Petras genehmigte Abrechnung mit seinem Zugang unterschreiben will
- **THEN** antwortet die API mit `403`, und die Abrechnung bleibt ohne Unterschrift

#### Scenario: Zweite Unterschrift

- **WHEN** Petra eine bereits unterschriebene Abrechnung erneut unterschreiben will
- **THEN** antwortet die API mit `409`, und Datum und Unterschrift bleiben unverändert

#### Scenario: Unterschrift ohne Netz

- **WHEN** Petra ihre Abrechnung ohne Verbindung unterschreibt und später wieder online ist
- **THEN** sendet die Feld-App die Unterschrift nach, und die Abrechnung trägt „unterschrieben am“ mit dem Tag der Unterschrift

### Requirement: Unterschrift in PDF und CSV

Das PDF einer genehmigten Abrechnung MUST unter den Summen eine Bestätigung der Kraft enthalten: den Satz „Ich bestätige, dass ich die aufgeführten Fahrten dienstlich durchgeführt habe.“, bei unterschriebenen Abrechnungen das Bild der Unterschrift mit Name und Datum, sonst eine leere Unterschriftszeile. Einzel-CSV und Lohnexport MUST als letzte Spalte „Unterschrieben am“ mit dem Datum oder leer enthalten.

#### Scenario: PDF mit Unterschrift

- **WHEN** Matthias das PDF von Petras unterschriebener Abrechnung für November 2026 herunterlädt
- **THEN** enthält es den Bestätigungssatz, Petras Namen, das Datum der Unterschrift und ihre Unterschrift

#### Scenario: PDF vor der Unterschrift

- **WHEN** Matthias das PDF einer genehmigten, nicht unterschriebenen Abrechnung herunterlädt
- **THEN** enthält es den Bestätigungssatz und eine leere Unterschriftszeile

#### Scenario: Lohnexport mit Unterschriftsdatum

- **WHEN** Matthias den Lohnexport für November 2026 mit Petras unterschriebener und Peters nicht unterschriebener Abrechnung herunterlädt
- **THEN** hat die letzte Spalte „Unterschrieben am“ bei Petra das Datum und bei Peter keinen Wert

### Requirement: Offene Unterschriften im Büro

Die Fahrtkostenseite SHALL bei jeder genehmigten Abrechnung zeigen, ob sie unterschrieben ist, und sich auf „Unterschrift offen“ filtern lassen. Die Abrechnungsliste der API MUST den Filter `signature` mit den Werten `open`, `signed` und `all` annehmen und andere Werte mit `400` und einer deutschen Meldung ablehnen.

#### Scenario: Offene Unterschriften finden

- **WHEN** Matthias auf der Fahrtkostenseite den Filter „Unterschrift offen“ wählt
- **THEN** sieht er nur genehmigte Abrechnungen ohne Unterschrift, darunter Peters, aber nicht Petras unterschriebene

#### Scenario: Ungültiger Filter

- **WHEN** die Abrechnungsliste mit `signature=vielleicht` abgerufen wird
- **THEN** antwortet die API mit `400 Bad Request` und einer deutschen Meldung
