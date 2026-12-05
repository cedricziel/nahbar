# Proposal

## Why

Eine Betreuungskraft beendet den Einsatz per Tipp, und die Zeit geht in die Abrechnung. Heute rechnet das System die Ist-Zeit minutengenau ab, summiert sie über alle Einsätze und rundet erst am Ende. Die Boardstory S5 verlangt anderes: Abgerechnet wird je angefangene Viertelstunde, die tatsächliche Zeit bleibt gespeichert, und die Betreuungskraft begründet beim Stopp jede Abweichung von mehr als 30 Minuten von der Planzeit. Einen Pflichtkommentar gibt es heute nicht; Notizen beim Check-out sind freiwillig. Zugleich soll der Bericht zu Besonderheiten (S6) freiwillig bleiben, damit die neue Pflicht ihn nicht verdrängt.

## What Changes

- **Takt:** Die abrechenbare Dauer eines Einsatzes ist die Ist-Dauer, aufgerundet auf volle 15 Minuten. Der Takt gilt je Einsatz, nicht je Monat oder Rechnung. Er gilt gleichermaßen für Einsätze mit Check-out, mit korrigierten Zeiten und für nachgetragene Einsätze (`einsatzkorrekturen`). Beginn und Ende der Ist-Zeit bleiben unverändert gespeichert und erscheinen weiter im Einsatz und im Leistungsnachweis; Rechnung und Abrechnungsvorschau nennen die abgerechneten Minuten.
- **Einsatz beenden:** Der Check-out per Tipp auf „Einsatz beenden“ schließt den Einsatz ab (bestehendes Verhalten, jetzt als Szenario beschrieben).
- **Kommentar bei Abweichung:** Weicht die Ist-Dauer beim Check-out um mehr als 30 Minuten von der Plandauer ab, nach oben oder nach unten, verlangt das System einen Kommentar zur Abweichung. Er ist getrennt vom freiwilligen Bericht und für Teamleitung und Büro sichtbar. Die App fragt ihn beim Stopp ab, bevor sie den Check-out in die Offline-Warteschlange legt.
- **Bericht bleibt freiwillig:** Der Check-out gelingt ohne Notiz und ohne Sprachmemo, solange keine Abweichung über 30 Minuten vorliegt.

Nicht-Ziele:

- Keine Pflichtkommentare bei Absage oder Ausfall. Diese Regel gehört zu `einsatzkorrekturen` (Boardstory S12 AK1, Absage mit Pflichtgrund) und wird dort nicht dupliziert.
- Keine Sprach-zu-Text-Umwandlung; das Sprachmemo bleibt eine Audioaufnahme.
- Keine Änderung der Preise, des Entlastungsbetrags oder der Fahrtkosten. Fahrtkosten bleiben kilometerbasiert und nehmen am Takt nicht teil.
- Keine nachträgliche Neuberechnung bereits ausgestellter Rechnungen.
- Keine Vorschau der Abweichung für die Teamleitung (Boardstory S8 AK2, Hervorhebung von Abweichungen und Pflichtkommentaren); die Daten dafür liefert diese Änderung.

## Capabilities

### New Capabilities

- `abrechnungstakt`: Abrechnung der Einsatzzeit je angefangene Viertelstunde bei unveränderter Ist-Zeit.

### Modified Capabilities

- `feldapp`: Einsatz beenden, Kommentar bei Abweichung von der Planzeit und freiwilliger Bericht (als ergänzende Anforderungen in diesem Change).

## Impact

- **Backend:** Check-out (Prüfung und Speicherung des Abweichungskommentars), Abrechnungsvorschau und Rechnungserzeugung (Takt je Einsatz), Leistungsnachweis (Ist-Zeit unverändert), deutsche Meldungen. Eine Migration für den Kommentar am Einsatz.
- **Frontend:** Dialog „Einsatz beenden“ mit Kommentarfeld bei Abweichung, Anzeige abgerechneter Minuten in Rechnung und Vorschau.
- **Bestehende Tests:** Tests, die Rechnungsminuten oder Check-outs mit großer Abweichung prüfen, passen sich an Takt und Kommentarpflicht an.
- **Deployment:** nur die Migration; der Hive-Compose-Stack bleibt unverändert.
- **Datenschutz:** Der Kommentar ist Freitext der Betreuungskraft und gehört zur Einsatzdokumentation mit deren Aufbewahrung. Es entstehen keine neuen Standortdaten.
