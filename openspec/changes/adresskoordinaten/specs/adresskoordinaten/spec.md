# Spec Delta

## Purpose

Adressen von Kundschaft, Mitarbeitenden und Büro eine nachvollziehbare Position geben, damit Entfernungen stimmen und Lücken sichtbar sind.

## ADDED Requirements

### Requirement: Adresssuche im eigenen System

Das System SHALL die Position einer Adresse in einem eigenen Verzeichnis der Hausadressen in Nordrhein-Westfalen suchen. Adressen von Kundschaft und Mitarbeitenden MUST NOT an einen fremden Dienst gehen. Die Suche MUST übliche Schreibweisen derselben Straße gleich behandeln und MUST NOT eine unbekannte Hausnummer durch eine andere ersetzen.

#### Scenario: Adresse gefunden

- **WHEN** das Büro eine Kundin mit „Musterstr. 12a“ und dem passenden Ort anlegt und das Verzeichnis „Musterstraße 12 a“ kennt
- **THEN** speichert das System die Koordinaten dieses Hauses mit dem Stand „gefunden“

#### Scenario: Hausnummer unbekannt

- **WHEN** das Verzeichnis die Straße kennt, aber nicht die Hausnummer
- **THEN** ist der Stand „nicht gefunden“, und es wird keine benachbarte Hausnummer verwendet

#### Scenario: Adresse mehrdeutig

- **WHEN** dieselbe Straße mit derselben Hausnummer in einer Gemeinde an zwei mehr als 100 m entfernten Stellen vorkommt
- **THEN** ist der Stand „mehrdeutig“, und es wird keine der Stellen verwendet

#### Scenario: Adresse außerhalb von NRW

- **WHEN** die Postleitzahl oder der Ort nicht zu Nordrhein-Westfalen gehört
- **THEN** ist der Stand „außerhalb“, auch wenn es in NRW einen gleichnamigen Ort gibt

#### Scenario: Verzeichnis nicht geladen

- **WHEN** das Verzeichnis leer ist und das Büro einen Kunden speichert
- **THEN** gelingt das Speichern, und der Stand ist „offen“

### Requirement: Position beim Speichern ermitteln

Das System SHALL die Position beim Anlegen, bei jeder Änderung der Adresse und beim Import von Kundschaft und Mitarbeitenden sowie beim Speichern der Anschrift des Trägers ermitteln. Bleibt die Adresse gleich, MUST die Position erhalten bleiben.

#### Scenario: Kundenimport ermittelt Positionen

- **WHEN** das Büro Kundinnen mit Adressen aus dem Verzeichnis importiert
- **THEN** hat jede importierte Kundin die Koordinaten ihrer Adresse, nicht 0,0

#### Scenario: Private Anschrift der Mitarbeitenden

- **WHEN** das Büro die private Anschrift in den Personalangaben ändert
- **THEN** ermittelt das System daraus den Wohnort für die Fahrten

#### Scenario: Anschrift des Trägers

- **WHEN** das Büro die Anschrift in den Stammdaten des Trägers speichert
- **THEN** ermittelt das System daraus die Position des Büros

#### Scenario: Umzug hebt die Position von Hand auf

- **WHEN** die Position einer Kundin von Hand gesetzt ist und das Büro ihre Straße ändert
- **THEN** ermittelt das System die Position für die neue Adresse neu

#### Scenario: Andere Änderung lässt die Position stehen

- **WHEN** die Position einer Kundin von Hand gesetzt ist und das Büro nur ihre Telefonnummer ändert
- **THEN** bleiben Koordinaten und Stand unverändert

### Requirement: Stand der Position sichtbar und von Hand setzbar

Das System SHALL dem Büro an Kundschaft, Mitarbeitenden und Träger zeigen, ob die Position der Adresse bekannt ist und warum nicht. Berechtigte MUST die Position von Hand setzen können, entweder mit Koordinaten oder mit einer nahen Adresse aus dem Verzeichnis, und MUST zur automatischen Ermittlung zurückkehren können.

#### Scenario: Fehlende Position fällt auf

- **WHEN** das Büro die Akte einer Kundin öffnet, deren Adresse nicht gefunden wurde
- **THEN** steht bei der Anschrift „Position nicht gefunden“ mit der Folge für Fahrten und einer Aktion zum Setzen

#### Scenario: Position mit Koordinaten setzen

- **WHEN** das Büro gültige Koordinaten eingibt
- **THEN** gelten sie mit dem Stand „von Hand gesetzt“, und der Audit-Trail nennt Person und Datensatz ohne Koordinaten

#### Scenario: Position über eine nahe Adresse setzen

- **WHEN** das Büro statt der mehrdeutigen Adresse eine eindeutige Adresse in der Nähe angibt
- **THEN** gilt deren Position mit dem Stand „von Hand gesetzt“, und die Anschrift bleibt unverändert

#### Scenario: Ungültige Koordinaten

- **WHEN** jemand 0,0 oder Werte außerhalb des Wertebereichs eingibt
- **THEN** lehnt das System die Eingabe ab und behält die bisherige Position

#### Scenario: Ohne Recht

- **WHEN** eine Feldkraft eine Position setzen will
- **THEN** antwortet das System mit `403`

### Requirement: Fahrten nur mit bekannten Positionen

Das System MUST NOT eine unbekannte Position durch einen Vorgabepunkt ersetzen. Für die erste und die letzte Fahrt des Tages MUST die Position von Wohnort und Büro bekannt sein, weil die kürzere der beiden Strecken zählt. Eine Check-in- oder Check-out-Position MUST nur gelten, wenn sie sich gegen die Position der Kundenadresse prüfen lässt.

#### Scenario: Büro ohne Position

- **WHEN** das Büro keine bekannte Position hat und eine Feldkraft den ersten Einsatz beginnt
- **THEN** ist die erste Fahrt unvollständig mit 0 km

#### Scenario: Wohnort ohne Position

- **WHEN** nur das Büro eine bekannte Position hat
- **THEN** sind die erste und die letzte Fahrt des Tages unvollständig, und Fahrten zwischen Kundinnen werden berechnet

#### Scenario: Kundenadresse ohne Position

- **WHEN** die Kundenadresse keine bekannte Position hat und die Feldkraft mit Standort eincheckt
- **THEN** ist die Fahrt unvollständig

### Requirement: Bestand und offene Fahrten übernehmen

Das System SHALL der Betreiberin einen Befehl bieten, der die Position aller Adressen mit dem Stand „offen“ ermittelt und danach die offenen, automatisch ermittelten Fahrten neu berechnet. Ohne ausdrückliche Freigabe MUST der Befehl nur die Wirkung zeigen. Seine Ausgabe MUST NOT Namen, Adressen oder Koordinaten enthalten.

#### Scenario: Probelauf zeigt die Wirkung

- **WHEN** die Betreiberin den Befehl ohne Freigabe startet
- **THEN** nennt er je Mandant die Anzahl der Positionen nach Stand sowie Anzahl, Kilometer und Betrag der offenen Fahrten bisher und neu, und kein Datensatz ändert sich

#### Scenario: Bestand übernehmen

- **WHEN** die Betreiberin den Befehl mit Freigabe startet
- **THEN** erhalten Adressen aus dem Verzeichnis ihre Position, von Hand gesetzte Positionen bleiben, und ein zweiter Lauf ändert nichts

#### Scenario: Offene Fahrten neu berechnen

- **WHEN** eine automatisch ermittelte Fahrt in keiner Abrechnung steht und die Positionen bekannt sind
- **THEN** erhält sie Strecke und Betrag nach den ermittelten Positionen, und das Änderungsprotokoll nennt den Lauf als Urheber

#### Scenario: Abgerechnete und bearbeitete Fahrten bleiben

- **WHEN** eine Fahrt in einer Abrechnung steht, auch im Entwurf, oder von Hand korrigiert oder verworfen wurde
- **THEN** bleibt sie unverändert

#### Scenario: Fahrten anonymisierter Personen

- **WHEN** an einem Arbeitstag eine anonymisierte Person beteiligt ist
- **THEN** bleiben die Fahrten dieses Tages unverändert, und die Ausgabe zählt den Tag als übersprungen

#### Scenario: Alte Fahrten bleiben verallgemeinert

- **WHEN** eine neu berechnete Fahrt älter ist als die Aufbewahrungsfrist für Standortdaten
- **THEN** erhält sie die neue Strecke, aber weder Adressen noch Koordinaten, auch nicht im Änderungsprotokoll

#### Scenario: Bestand ohne Verzeichnis

- **WHEN** das Adressverzeichnis leer ist
- **THEN** bricht der Befehl ab, ohne einen Datensatz zu ändern

### Requirement: Koordinaten bleiben vertraulich

Koordinaten von Adressen und ihr Stand MUST NOT im Änderungsprotokoll oder in Webhooks erscheinen. Die Anonymisierung MUST sie löschen.

#### Scenario: Protokoll ohne Koordinaten

- **WHEN** eine Adresse geändert und ihre Position neu ermittelt wird
- **THEN** enthalten Änderungsprotokoll und Webhook die neue Adresse, aber weder Koordinaten noch Stand

#### Scenario: Anonymisierte Kundin

- **WHEN** das System eine archivierte Kundin nach Ablauf der Fristen anonymisiert
- **THEN** hat der Datensatz keine Koordinaten mehr und den Stand „offen“
