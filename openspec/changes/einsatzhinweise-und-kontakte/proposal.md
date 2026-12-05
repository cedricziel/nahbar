# Proposal

## Why

Bevor Petra bei Frau Meier klingelt, muss sie wissen, ob dort ein Hund im Haus ist, wo sie parkt und ob sie für den nächsten Termin einkaufen soll. Die Feld-App zeigt heute weder Kundenhinweise noch einsatzbezogene Hinweise der Teamleitung. Die Kontaktdaten der Angehörigen stehen nur im Büro; die Betreuungskraft sieht an einem Einsatz höchstens die Telefonnummer der Kundin, kann nicht direkt anrufen und greift deshalb auf die alte App zurück. Die Boardstories S4 AK2 und AK3 sowie S15 beschreiben das.

## What Changes

- **Kundenhinweise:** Das Büro und die Teamleitung pflegen je Kunde Hinweise für die Betreuung, zum Beispiel „Hund im Haus“, „Parken vor der Garage“ oder „Schlüssel beim Nachbarn“. Die Betreuungskraft sieht sie im Einsatz, bevor sie ihn startet. Kundinnen und Kunden sehen sie nicht.
- **Hinweise der Teamleitung je Einsatz:** Die Teamleitung (für ihr Team), das Büro und die Pflegedienstleitung hinterlegen an einem einzelnen Einsatz einen Hinweis, zum Beispiel „Einkaufsfahrt beim nächsten Termin“. Die Betreuungskraft sieht ihn ab der Veröffentlichung des Einsatzes in der Wochenübersicht und im Tagesplan, nicht erst am Einsatztag. Wird er nach der Veröffentlichung gesetzt oder geändert, trägt der Einsatz die Markierung „Geändert“.
- **Kontakte in der Feld-App:** Zu jedem eigenen Einsatz zeigt die App die Kontaktdaten der Kundin und ihrer Angehörigen (Name, Beziehung, Telefonnummer). Für Kunden, mit denen die Betreuungskraft keinen eigenen veröffentlichten Einsatz hat, liefert die API keine Kontakte.
- **Anruf per Tipp:** Ein Tipp auf eine Telefonnummer startet den Anruf mit unterdrückter Nummer, damit die private Nummer der Betreuungskraft nicht preisgegeben wird. Kann die Plattform die Nummer nicht unterdrücken, bietet die App keinen Anruf an, sondern zeigt die Nummer.
- **Ersatz der alten App:** Die Kontaktanzeige in der Feld-App deckt alles ab, was die alte App zeigte: Name, Beziehung, Telefonnummer und den Vermerk, ob die Person bevollmächtigt ist.

Nicht-Ziele:

- Keine Sprachnachrichten, SMS oder E-Mails aus der App und kein Gesprächsprotokoll.
- Keine Pflege der Kontakte durch Betreuungskräfte; sie bleibt im Büro.
- Keine Anrufe der Kundin an die Betreuungskraft.
- Kein Hinweis der Betreuungskraft an die Teamleitung (Boardstory S6, Bericht zum Einsatz).
- Keine Benachrichtigung der Betreuungskraft per Push bei neuen Hinweisen; die Markierung „Geändert“ der Wochenübersicht genügt. Die Benachrichtigung bei Planänderungen gehört zu Boardstory S1 AK4.

## Capabilities

### New Capabilities

- `einsatzhinweise`: Kundenhinweise und Hinweise der Teamleitung je Einsatz.
- `feldkontakte`: Kontakte von Kunde und Angehörigen in der Feld-App und Anruf mit unterdrückter Nummer.

### Modified Capabilities

Keine.

## Impact

- **Backend:** Feld für Kundenhinweise am Kunden und Feld für den Hinweis am Einsatz (je mit Änderungsverfolgung und Audit-Protokoll); Einsatzantwort für Betreuungskräfte um Hinweise und Kontakte erweitert; Berechtigung `einsaetze.hinweisen` (Teamleitung für das Team, Büro und Pflegedienstleitung für alle); deutsche Meldungen.
- **Frontend:** Einsatzdetail, Tagesplan und Wochenübersicht der Feld-App; Hinweisfeld im Dienstplan und in der Kundenmaske.
- **Deployment:** nur die Migration; der Hive-Compose-Stack bleibt unverändert.
- **Datenschutz:** Kontakte von Angehörigen und Hinweise sind personenbezogen. Die API liefert sie nur für eigene, veröffentlichte Einsätze der Betreuungskraft und nie an Kundenzugänge. Die Anruf-Unterdrückung schützt die private Nummer der Betreuungskraft. Aufbewahrung wie die übrigen Kundenstammdaten.
