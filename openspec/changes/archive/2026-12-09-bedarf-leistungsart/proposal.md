# Leistungsart am Betreuungsbedarf

## Warum

Matthias weiß bei jedem Kunden nicht nur, wie oft und wie lange betreut wird, sondern auch was: Alltagsbegleitung, Hauswirtschaft oder Einzelbetreuung. Nahbar kennt am Bedarf heute nur Rhythmus und Dauer. Wer den Bedarf einplant, wählt die Leistung jedes Mal neu, und die Planungsseite schlägt einfach die erste aktive Leistung des Katalogs vor. Matthias will die Leistungsart am Bedarf führen, aus der Kundenliste importieren oder von Hand nachpflegen („ja, alternativ pflege ich das nach“).

## Was sich ändert

- **Bedarf:** Der Betreuungsbedarf bekommt eine optionale Leistungsart aus dem bestehenden Leistungskatalog. Die Kundenseite zeigt sie, etwa „wöchentlich 2x, je 90 Minuten, Alltagsbegleitung“.
- **Pflegen:** Der Bedarfsdialog bekommt ein Auswahlfeld „Leistungsart“ mit den aktiven Leistungen; leer heißt „nicht erfasst“.
- **Import:** Die Kundenliste übernimmt eine Spalte „Leistungsart“ (Aliasse „Leistung“, „Betreuungsart“, „Art der Betreuung“). Nahbar erkennt Name oder Kürzel ohne Rücksicht auf Groß- und Kleinschreibung. Eine unbekannte Leistungsart ist ein Zeilenfehler; eine leere Zelle lässt die Leistungsart leer.
- **Einplanen:** Die Serien, die Nicole aus dem offenen Bedarf anlegt, übernehmen die Leistungsart des Bedarfs. Sie ist vorausgewählt und lässt sich für diese Serien ändern. Fehlt sie am Bedarf, muss Nicole eine Leistung wählen.
- **Offener Bedarf:** Die Tabelle zeigt die Leistungsart als Spalte mit Filter.

## Szenarien

Capability `betreuungsbedarf` (neue Anforderung „Leistungsart am Betreuungsbedarf“):

1. Leistungsart erfassen
2. Leistungsart nachpflegen und entfernen
3. Nur Leistungen des Katalogs
4. Leistungsart importieren
5. Unbekannte Leistungsart im Import
6. Serien übernehmen die Leistungsart
7. Abweichende Leistung beim Einplanen
8. Einplanen ohne Leistungsart am Bedarf
9. Inaktive Leistungsart am Bedarf
10. Leistungsart im offenen Bedarf

## Nicht-Ziele

- **Kein Bedarf je Leistungsart:** Ein Kunde hat weiter höchstens einen Bedarf. Wer Alltagsbegleitung und Hauswirtschaft getrennt braucht, bekommt keine zwei Bedarfe; das bleibt das Nicht-Ziel aus `betreuungsbedarf`.
- Die Deckung im offenen Bedarf rechnet weiter über alle Serien des Kunden, gleich welcher Leistung. Eine Serie mit anderer Leistung deckt den Bedarf trotzdem.
- Keine Änderung bestehender Serien, wenn sich die Leistungsart am Bedarf ändert.
- Keine neuen Leistungen im Katalog; Matthias legt „Alltagsbegleitung“ selbst an, wenn sie fehlt. Der Import legt keine Leistungen an.
- Kein Preis am Bedarf; der Preis kommt weiter aus der Leistung der Serie.

## Offene Fragen

- ~~Soll eine Serie mit anderer Leistung als der des Bedarfs den Bedarf decken? Die Spec sagt ja, weil der Bedarf Besuche zählt und die Leistung im Einzelfall wechseln darf.~~ Beantwortet am 10.12.2026 (A32/R5): Es gibt praktisch nur eine Zeitleistung, „Unterstützung im Alltag“. Das Verhalten bleibt.

## Auswirkungen

- **API:** eine Spalte an `clients` (Migration 063), `careDemand.serviceTypeId` und `careDemand.serviceTypeName`, ein Importfeld, Vorgabe in `POST /clients/{id}/care-demand/series`, Feld in `GET /care-demand/open`.
- **App:** Auswahl im Bedarfsdialog, Anzeige auf der Kundenseite, Vorauswahl auf der Planungsseite, Spalte im offenen Bedarf.
- **Daten:** Planungsdatum ohne Gesundheitsbezug; Datenauskunft und Löschung wie die übrigen Bedarfsspalten.
- **Betrieb:** keine neuen Dienste oder Umgebungsvariablen.
