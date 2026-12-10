# Proposal

## Why

Cedric (Produktverantwortung) am 10.12.2026: „Am Einsatz sollen Besonderheiten (z. B. ‚heute Arztfahrt‘) festgehalten werden können … oder halt das Büro vorher.“ Gemeint sind zwei Richtungen: Das Büro merkt vorab etwas für einen Termin vor, und die Betreuungskraft meldet nach dem Einsatz, was anders war („Arztfahrt gemacht“, „Arzttermin verschoben, nur Apotheke“). Boardstory S6 AK1 verlangt genau diesen Bericht: „Optional kurzer Bericht zu Besonderheiten, am besten per Spracheingabe, kein Zwang.“

Heute gibt es dafür drei getrennte Felder, die sich nicht als ein Begriff lesen:

- Der **Kundenhinweis** (`care_hints`) am Kunden steht dauerhaft („Hund im Haus“, die Grundbotschaft für die Betreuung). Petra sieht ihn vor dem Start des Einsatzes (`field.dart`, `_VisitHints`).
- Der **Einsatzhinweis** (`team_hint`, `PUT /visits/{id}/hint`) gilt für einen Termin und wird vom Büro gepflegt. Er deckt das Vorab-Vermerken schon ab.
- Die **Notizen zum Einsatz** (`visits.notes`) erfasst Petra beim Check-out, auch offline. Der Platzhalter lautet schon „Beobachtungen, Stimmung, Besonderheiten …“. Das Büro sieht sie aber nirgends: weder im Einsatz noch in der Tagesprüfung.

Der Change `einsatzhinweise-und-kontakte` hat den Bericht der Betreuungskraft ausdrücklich ausgeklammert („Kein Hinweis der Betreuungskraft an die Teamleitung (Boardstory S6, Bericht zum Einsatz)“). Dieser Change schließt die Lücke, ohne ein viertes Feld anzulegen.

## What Changes

- **Ein Begriff, drei Ebenen.** Die Oberfläche spricht überall von „Besonderheiten“:
  1. „Besonderheiten des Kunden“: der bisherige Kundenhinweis, dauerhaft am Kunden;
  2. „Besonderheit vom Büro“: der bisherige Einsatzhinweis, vorab für diesen Termin;
  3. „Besonderheit von <Vorname>“: der Bericht der Betreuungskraft zu diesem Termin.

  Die Datenfelder `care_hints`, `team_hint` und `notes` bleiben. Nur die Beschriftungen ändern sich, dazu kommen Autor und Zeitpunkt.

- **Petra erfasst ihre Besonderheit** (höchstens 500 Zeichen) am laufenden Einsatz, beim Check-out und danach, bis Nicole den Einsatz in der Tagesprüfung freigibt. Danach ist sie gesperrt. Die Eingabe ist freiwillig. Für häufige Fälle gibt es Schnellwahl-Chips („Arztfahrt“, „Einkauf“, „Begleitung“), die nur Text einfügen. Offline läuft die Besonderheit über dieselbe Warteschlange wie der Check-out.
- **Petra ergänzt die Besonderheit vom Büro.** Steht am Einsatz „Arztfahrt“ vom Büro, schreibt Petra ihre eigene Besonderheit dazu. Der Text des Büros bleibt unverändert.
- **Das Büro sieht beide.** Im Einsatzdetail stehen die Besonderheiten getrennt mit Autor und Zeitpunkt. Die Tagesprüfung markiert Einsätze mit Besonderheit in Liste, Zeitstrahl und Tabelle und lässt sich auf „Nur mit Besonderheit“ filtern. Ein Einsatz gilt als „mit Besonderheit“, wenn eines der beiden einsatzbezogenen Felder gefüllt ist.
- **Umbenennung:** „Kundenhinweis“ wird zu „Besonderheiten des Kunden“, „Einsatzhinweis bearbeiten“ zu „Besonderheit bearbeiten“. Das gilt in der Kundenmaske, in der Kundenakte, in der Feld-App, im Dienstplan und im Änderungsverlauf. Bestehende Szenario-Titel bleiben.

## Nicht-Ziele

- Keine Auswirkung auf Abrechnung, Kilometer oder Fahrtkosten. „Arztfahrt“ ist Text, keine Leistung.
- Die Besonderheit steht nicht auf dem Leistungsnachweis und nicht auf der Rechnung. Das wäre ein möglicher späterer Schritt, wenn Kostenträger die Begleitfahrt belegt sehen wollen.
- Kundinnen und Kunden sehen keine Besonderheit, auch nicht ihre eigene.
- Kein Hinweis (Glocke) an die Teamleitung bei einer neuen Besonderheit; die Begründung steht in `design.md`.
- Keine eigene Liste „Einsätze mit Besonderheit“ über mehrere Tage und keine Auswertung nach Chips. Die Tagesprüfung filtert je Tag.
- Keine Spracherkennung in Nahbar. Die Diktierfunktion der Tastatur reicht für S6 AK1, das Sprachmemo bleibt getrennt.
- Keine neuen MCP-Werkzeuge für Besonderheiten.
- Die API des Einsatzhinweises (`PUT /visits/{id}/hint`, Berechtigung `einsaetze.hinweisen`) bleibt unverändert.

## Capabilities

### New Capabilities

- `einsatz-besonderheit`: die Besonderheiten am Einsatz (vom Büro und von der Betreuungskraft), ihre Anzeige in Feld-App, Einsatzdetail und Tagesprüfung sowie die einheitliche Benennung.

### Modified Capabilities

- `tagespruefung-zeitstrahl`: Die Tabelle Soll und Ist bekommt die Spalte „Besonderheit“.

## Impact

- **Backend:** Migration 089 (Autor und Zeitpunkt für `notes` und `team_hint`); `PUT /visits/{id}/notes`; Längenprüfung beim Check-out; Einsatzantwort mit Autor und Zeitpunkt.
- **Frontend:** Feld-App (Einsatzansicht, Chips, Warteschlange), Einsatzdetail im Büro, Tagesprüfung (Liste, Zeitstrahl, Tabelle), Kundenmaske, Kundenakte, Dienstplan-Dialog, Änderungsverlauf.
- **Deployment:** nur die Migration; der Hive-Compose-Stack bleibt unverändert.
- **Datenschutz:** Eine Besonderheit kann Gesundheitsdaten enthalten („Arztfahrt“). Sie gilt deshalb als Betreuungsdokumentation, mit deren Aufbewahrung, Löschung und Zugriffsprotokoll.
