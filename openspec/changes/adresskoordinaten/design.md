# Design

## Datenquelle

„Gebäudereferenzen“ von Geobasis NRW, `gebref_EPSG25832_ASCII.zip`, Lizenz dl-de/zero-2-0. Geprüft am 28.12.2026 mit dem Stand 01.10.2026:

| Merkmal | Wert |
| --- | --- |
| Datei | 90 MB gepackt, 686 MB entpackt, UTF-8, 21 Felder je Zeile |
| Zeilen | 4.513.544 |
| Gemeinden | 396, also alle in NRW |
| Verschiedene Adressen (Gemeinde, Straße, Hausnummer, Zusatz) | 4.506.387 |
| Davon mehrdeutig mit mehr als 100 m Abstand | 5.975 (0,13 %), davon 5.183 in Duisburg |
| Zeilen ohne Straße, Hausnummer oder Koordinate | 0 |

Postleitzahl und Ortsteil fehlen. Die Gemeinde ergibt sich deshalb aus dem Ort der Adresse und aus der eingebauten Liste der Postleitzahlen. Beide zusammen erreichen alle 396 Gemeinden.

## Entscheidungen

- **Ablage in Postgres.** Eine Zeile je Gemeinde und Straße mit allen Hausnummern, dazu eine Zeile mit Stand und Umfang. Die Tabellen haben keinen Mandanten, die App-Rolle darf sie nur lesen. Die Sicherung lässt ihren Inhalt aus, weil er jederzeit neu geladen werden kann.
- **Laden als eigener Befehl.** `/app/addresses` lädt die Datei, rechnet nach WGS84 um und ersetzt das Verzeichnis in einer Transaktion. Auf Hive läuft er bei jedem Deploy als eigener Dienst und tut nichts, solange der Bestand jünger als 90 Tage ist. Die API wartet nicht darauf. An die Quelle geht nur der Abruf der Datei.
- **Strenge Suche.** Schreibweisen wie „Str.“ und „Straße“, Bindestriche und Umlaute werden angeglichen. Eine unbekannte Hausnummer wird nicht durch eine benachbarte ersetzt. Liegen die Treffer mehr als 100 m auseinander, ist die Adresse mehrdeutig.
- **Postleitzahl vor Ortsname.** Eine Postleitzahl außerhalb der NRW-Bereiche schließt die Suche aus. Sonst fände „06108 Halle“ das westfälische Halle.
- **Unbekannt heißt überall 0,0.** `geo_status` steht neben den Koordinaten und nennt den Grund: `open`, `found`, `manual`, `not_found`, `ambiguous` oder `outside`. Bei `found` und `manual` stehen echte Koordinaten, bei jedem anderen Stand steht 0,0. Fahrten und Planungstafel werten 0,0 schon heute als unbekannt und brauchen keine zweite Prüfung.
- **Migration.** Die alte Vorgabe in Düsseldorf wird zu 0,0 mit dem Stand `open`. Koordinaten anonymisierter Personen werden gelöscht. Alle übrigen Koordinaten hat jemand ausdrücklich gesetzt; sie erhalten `manual`. Keine gespeicherte Fahrt ändert sich.
- **Wohnort nur als Stand.** Die API nennt bei Mitarbeitenden den Stand der Position, nicht die Koordinaten. Diese verrieten die private Anschrift auch Personen ohne Leserecht für die Personalakte.
- **Adresse der Mitarbeitenden.** Maßgeblich ist die private Anschrift aus der Personalakte. Fehlt sie, gilt das ältere Freitextfeld.
- **Adresse des Büros.** Maßgeblich ist die Anschrift in den Stammdaten des Trägers.

## Nur eine Position bekannt

Ist nur der Wohnort oder nur das Büro bekannt, ist die erste oder letzte Fahrt unvollständig. Abgerechnet wird die kürzere der beiden Strecken. Welche das ist, lässt sich mit einer Position nicht sagen, und die bekannte Strecke könnte zu lang sein. Das Büro ergänzt die fehlende Position oder korrigiert die Fahrt.

## Check-in-Position ohne Kundenposition

Ohne Position der Kundenadresse lässt sich ein Check-in nicht prüfen. Die Fahrt ist dann unvollständig. Die gespeicherte Check-in-Position selbst bleibt unverändert.

## Datenschutz

- Die Suche läuft vollständig in der eigenen Datenbank. Adressen stehen in keinem Log.
- Koordinaten und ihr Stand bleiben aus Änderungsprotokoll und Webhooks heraus. Setzt jemand eine Position von Hand, nennt der Audit-Trail Person, Zeitpunkt und Datensatz, nicht die Koordinaten.
- Koordinaten einer Adresse haben dieselbe Aufbewahrung wie die Adresse. Die Anonymisierung löscht sie, statt sie auf das Büro zu setzen.

## Bestand und offene Fahrten

Freigegeben am 28.12.2026. Der Befehl `/app/positions` zeigt nur die Wirkung, `/app/positions -apply` schreibt sie.

- **Gleicher Weg für beide.** Der Probelauf erledigt dieselbe Arbeit in einer Transaktion je Mandant und rollt sie zurück. Seine Zahlen sind deshalb die der Übernahme, solange sich die Daten dazwischen nicht ändern.
- **Fahrtenkette je Arbeitstag.** Neu berechnet wird jeder Arbeitstag mit mindestens einer offenen, automatisch ermittelten Fahrt, mit derselben Logik wie beim Check-out. Dabei können an diesem Tag Fahrten hinzukommen oder entfallen. Es gelten die heutigen Adressen, auch wenn jemand inzwischen umgezogen ist.
- **Unverändert** bleiben Fahrten in jeder Abrechnung (auch im Entwurf), von Hand korrigierte und verworfene Fahrten sowie Arbeitstage mit anonymisierten Personen.
- **Nur gemeldet** werden Arbeitstage mit Einsatz, aber ohne Fahrt. Lagen Wohnort, Büro und Kundschaft auf demselben Vorgabepunkt, war die Strecke 0 km, und es entstand keine Fahrt.
- **Ohne Verzeichnis kein Lauf.** Sonst fiele jede offene Fahrt auf 0 km.
- **Aufbewahrung.** Fahrten jenseits der Aufbewahrungsfrist für Standortdaten bekämen Beschriftung und Koordinaten zurück. Die Bereinigung läuft deshalb in derselben Transaktion.
- **Nach dem Routing.** Kommt OSRM später hinzu, berechnet ein weiterer Lauf die offenen Fahrten auf der Straße.

## Auswirkung auf Hive

Ein zusätzlicher einmaliger Dienst `addresses`. Er braucht beim Laden ausgehenden Zugriff auf `www.opengeodata.nrw.de`.
