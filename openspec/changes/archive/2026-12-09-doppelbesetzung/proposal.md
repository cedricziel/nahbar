# Doppelbesetzung: zwei Kräfte für einen Besuch

## Warum

Manche Kunden brauchen zwei Betreuungskräfte zugleich, etwa beim Transfer oder bei herausforderndem Verhalten. Das ist selten, kommt bei Matthias aber vor. Nahbar kennt je Einsatz genau eine Kraft. Heute legt Nicole zwei getrennte Serien an; nichts verbindet sie, die Deckung im offenen Bedarf zählt sie als zwei Besuche, und Verschiebungen oder Absagen muss sie doppelt machen.

Matthias' Antworten: Der Kunde zahlt „doppelte Zeit und doppelte Anfahrt“, und am Betreuungsbedarf soll ein Merkmal „braucht 2 Kräfte“ stehen. Außerdem bestätigt er: „Jeder Besuch muss einzeln geplant werden“, also deckt 1×180 Minuten keinen Bedarf von 2×90 Minuten.

## Was sich ändert

- **Bedarf:** „braucht 2 Kräfte“ als Angabe am Betreuungsbedarf, auf der Kundenseite und im Bedarfsdialog.
- **Serien:** Eine Serie lässt sich mit zwei Kräften anlegen. Technisch sind es zwei verbundene Serien, eine je Kraft; gemeinsame Angaben ändern sich gemeinsam, die Kraft je Platz einzeln. Die Konfliktprüfung läuft je Kraft; ein harter Konflikt einer Kraft verhindert beide Plätze.
- **Einsätze:** Jede Kraft hat ihren eigenen Einsatz. Vertretung betrifft eine Kraft, Verschiebung und Absage des Besuchs beide. Ein einzelner Einsatz kann nachträglich eine zweite Kraft bekommen.
- **Deckung:** Eine Doppelbesetzung zählt als ein Besuch. Braucht der Kunde zwei Kräfte, zählt nur eine vollständige Doppelbesetzung. Jeder Besuch muss einzeln geplant sein; die Spec sagt das jetzt ausdrücklich.
- **Dienstplan:** Hinweis „2 Kräfte“ mit dem Namen der anderen Kraft in beiden Zeilen, „2. Kraft fehlt“, wenn ein Platz frei ist.
- **Feld-App:** Jede Kraft sieht die Kollegin am Einsatz und checkt selbst ein und aus.
- **Abrechnung:** Jede Kraft wird mit ihrer Zeit berechnet, also doppelte Zeit, in einer eigenen Rechnungsposition „…, 2 Kräfte“; der Leistungsnachweis zeigt beide Zeilen; Budgetverbrauch zählt beide. Jede Kraft erhält ihre eigenen Fahrten und ihr Kilometergeld.

## Szenarien

Capability `doppelbesetzung` (neu):

1. Bedarf mit zwei Kräften erfassen
2. Serie mit zwei Kräften anlegen
3. Zweimal dieselbe Kraft
4. Konfliktprüfung je Kraft
5. Gemeinsame Angaben ändern
6. Kraft einer Doppelbesetzung tauschen
7. Zweite Kraft fehlt
8. Arbeitszeit beider Kräfte
9. Doppelbesetzung im Dienstplan
10. Doppelbesetzten Bedarf einplanen
11. Doppelbesetzter Bedarf mit nur einer Kraft
12. Doppelbesetzung zählt einmal
13. Zweite Kraft für einen einzelnen Einsatz
14. Vertretung für eine Kraft
15. Doppelbesetzten Einsatz verschieben
16. Doppelbesetzten Einsatz absagen
17. Kollegin in der Feld-App
18. Jede Kraft checkt selbst ein
19. Doppelte Zeit auf der Rechnung
20. Leistungsnachweis mit zwei Kräften
21. Fahrten beider Kräfte

Capability `betreuungsbedarf` (geänderte Anforderung „Offener Betreuungsbedarf in der Planung“; die sieben bestehenden Szenarien bleiben unverändert):

22. Eine lange Serie ersetzt keine zwei Besuche

## Nicht-Ziele

- **Keine Anfahrt auf der Kundenrechnung:** Nahbar berechnet Kunden heute keine Anfahrt; es gibt nur das Kilometergeld an die Kräfte. „Doppelte Anfahrt“ heißt in dieser Änderung: Jede Kraft hat ihre eigenen Fahrten und ihr eigenes Kilometergeld. Eine Anfahrtspauschale oder Kilometer auf der Kundenrechnung ist eine eigene Änderung (siehe Offene Fragen).
- Keine Besetzung mit mehr als zwei Kräften.
- Keine Doppelbesetzung im Serienimport und kein Importfeld „braucht 2 Kräfte“; Matthias' Listen enthalten das nicht, und der Fall ist selten.
- Keine reduzierte Vergütung oder Abrechnung für die zweite Kraft; beide zählen voll.
- Keine gemeinsame Unterschrift für beide Einsätze; jede Kraft holt ihre eigene ein.
- Assistent und MCP legen weiter nur Serien mit einer Kraft an; lesende Werkzeuge zeigen beide Einsätze.

## Offene Fragen

Annahmen, die Matthias bestätigen soll:

1. **Anfahrt auf der Rechnung:** Wie berechnest du die Anfahrt heute, als Pauschale je Besuch oder nach Kilometern? Bis das geklärt ist, verdoppelt Nahbar nur das Kilometergeld (je Kraft eine Fahrt) und berechnet dem Kunden keine Anfahrt.
2. **Unterschrift:** Unterschreibt der Kunde je Kraft einmal, oder reicht eine Unterschrift für beide Einsätze? Die Spec nimmt je Kraft eine an, weil jede Kraft ihren Einsatz einzeln dokumentiert.
3. **Abweichende Zeiten:** Bleibt eine Kraft kürzer, wird jede mit ihrer eigenen Zeit berechnet. Ist das richtig, oder gilt für beide die Zeit der länger anwesenden Kraft?
4. **Budget:** Beide Einsätze verbrauchen den Entlastungsbetrag. Bei teuren Doppelbesetzungen ist das Budget doppelt so schnell aufgebraucht; die bestehenden Budgetwarnungen greifen.
5. **Rechnungsposition:** Doppelbesetzte Einsätze stehen in einer eigenen Position „…, 2 Kräfte“. Reicht dir das, oder braucht der Kostenträger die Kräfte namentlich?

## Auswirkungen

- **API:** Migration 065 (`clients.care_staff`, `assignments.staffing_pair_id`, `visits.staffing_pair_key`), Paare in Serien-, Einsatz-, Bedarfs-, Rechnungs- und Nachweisendpunkten.
- **App:** Bedarfsdialog, Seriendialog mit zweiter Kraft, Hinweise im Dienstplan, Planungsseite mit zwei Plätzen, Kollegin in der Feld-App.
- **Daten:** keine neuen Personendaten außer dem Namen der Kollegin am Einsatz.
- **Betrieb:** keine neuen Dienste oder Umgebungsvariablen.
