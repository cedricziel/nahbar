# Proposal

## Why

Der Leistungsnachweis von Nahbar ist eine Liste: eine Zeile je Einsatz mit Datum, Zeiten, Dauer, Leistung, Mitarbeitender und Unterschrift. Die Pflegekassen kennen von Matthias einen anderen Vordruck. Im Altsystem ist das ein Monatsblatt mit einer Spalte je Tag und den Zeilen Anfahrt, Leistung in Minuten, Uhrzeit Beginn, Uhrzeit Ende und Handzeichen (Videofeedback vom 09.12.2026). Im Kopf steht der Kostenträger mit der Vertragsart, etwa „§ 45b SGB XI“. Bei einer versicherten Kundin darf dort nie „Selbstzahler“ stehen. Heute druckt Nahbar den Namen des Kostenträgers am Kunden. Ist dort ein Kostenträger „Selbstzahler“ hinterlegt, landet genau das auf dem Nachweis. Die Unterschrift der Kundin je Einsatz in der App bleibt, Matthias hält sie für besser als die Sammelunterschrift auf Papier.

## What Changes

- Der Leistungsnachweis je Kunde und Monat und je Rechnung beginnt mit einem **Monatsblatt**: Kopf mit Einrichtung (Name, Anschrift, IK-Nummer), versicherter Person mit Geburtsdatum, Versichertennummer und Pflegegrad, Kostenträger mit Vertragsart und Zeitraum; darunter ein Raster mit einer Spalte je Kalendertag.
- Zeilen des Rasters: „Anfahrt“ (Zahl der Anfahrtspauschalen, nur wenn im Zeitraum eine berechnet wird, siehe `anfahrtspauschale`), je Leistung die Minuten, „Uhrzeit Beginn“, „Uhrzeit Ende“ und „Handzeichen“ (Kürzel der Betreuungskraft). Mehrere Einsätze an einem Tag stehen untereinander in derselben Zelle.
- Eine Summenspalte nennt je Zeile die Summe; darunter stehen die abgerechneten Stunden nach angefangener Viertelstunde, die zur Rechnung passen.
- **Vertragsart** im Kopf: aus den Leistungen des Zeitraums, etwa „§ 45b SGB XI“ oder „Verhinderungspflege § 39 SGB XI“. Hat die Kundin eine Pflegekasse, steht diese als Kostenträger, auch bei Privatzahlung; „Selbstzahler“ steht nur bei einer Kundin ohne Pflegekasse.
- Die bisherige Einsatzliste mit der Unterschrift je Einsatz folgt als zweiter Teil desselben PDFs.
- Die Unterschriftszeile der Einrichtung bleibt. Matthias hat das am 10.12.2026 bestätigt (A11): Sie flankiert die Freigabe des Leistungsnachweises bei der Abrechnung.

Nicht-Ziele: ein frei gestaltbarer Vordruck je Kostenträger, Vordrucke nach Mandant, ein Raster je Woche, ICD- oder Pflegedaten im Nachweis, eine elektronische Übermittlung an die Pflegekasse, Änderungen an der Unterschrift in der Feld-App.

## Capabilities

### New Capabilities

- `leistungsnachweis-vordruck`: Monatsblatt des Leistungsnachweises mit Tagesraster, Vertragsart und Handzeichen.

### Modified Capabilities

Keine. Die Anforderung „Leistungsnachweis“ liegt noch in der Änderung `mvp-prototyp`; diese Änderung ergänzt sie, die Einsatzliste mit Unterschriften bleibt erhalten.

## Impact

- **Backend:** PDF-Erzeugung des Leistungsnachweises um das Monatsblatt erweitert (Querformat), Vertragsart aus den Leistungskategorien, Kürzel der Mitarbeitenden. Keine Migration.
- **Frontend:** keine Änderung; der Abruf bleibt derselbe.
- **Deployment:** keine Änderung am Hive-Compose-Stack.
- **Datenschutz:** keine neuen Daten. Das Kürzel ist aus dem Namen abgeleitet und steht nur dort, wo heute der Name der Mitarbeitenden steht.
