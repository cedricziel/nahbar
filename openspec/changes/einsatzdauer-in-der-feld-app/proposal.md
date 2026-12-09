# Einsatzdauer in der Feld-App

## Warum

Petra plant ihren Tag nach der Länge der Besuche. Matthias will, dass sie Beginn, Ende und Dauer jedes geplanten Einsatzes in der Feld-App sieht („ja, unbedingt“).

Die Feld-App zeigt das heute nur teilweise:

| Ort                                  | Beginn und Ende | Dauer                 |
| ------------------------------------ | --------------- | --------------------- |
| Reiter „Woche“, Zeile je Einsatz     | ja              | ja, etwa „90 Min.“    |
| Reiter „Heute“, Karte je Einsatz     | ja              | nein                  |
| Einsatzdetail, Zeile „Zeitfenster“   | ja, aber „9:00“ statt „09:00“ | nein    |

Die API liefert geplanten Beginn und geplantes Ende schon. Es fehlt nur die Anzeige der Dauer an zwei Stellen und eine einheitliche Uhrzeit im Detail.

## Was sich ändert

- **Heute:** Die Karte eines Einsatzes zeigt neben „09:00 – 10:30“ die geplante Dauer „90 Min.“.
- **Einsatzdetail:** Die Zeile „Zeitfenster“ zeigt Datum, Beginn und Ende im Format der übrigen App („09:00 – 10:30“) und die geplante Dauer.
- **Woche:** bleibt wie sie ist; sie zeigt die Dauer schon.
- Die Dauer ist immer die geplante Dauer (Ende minus Beginn), auch während des Einsatzes und danach. Die tatsächliche Zeit zeigt weiter der laufende Timer und nach dem Check-out die Korrekturzeile.

## Szenarien

Capability `feldapp` (neue Anforderung „Geplante Dauer im Tagesplan und im Einsatzdetail“):

1. Dauer im Tagesplan
2. Dauer im Einsatzdetail
3. Geplante Dauer nach einer Verschiebung
4. Geplante Dauer bleibt beim Check-in

## Nicht-Ziele

- Keine API-Änderung und keine Migration; die Felder `plannedStart` und `plannedEnd` reichen.
- Keine Anzeige von Pausen, Fahrzeiten oder der Summe der Arbeitszeit des Tages.
- Keine Umrechnung in Stunden („1,5 Std.“): Die Feld-App zeigt Minuten wie die Wochenübersicht schon heute.
- Keine Änderung am Abrechnungstakt oder an der Abweichungsbegründung beim Check-out (`abrechnungstakt`).

## Offene Fragen

- Reicht die Dauer in Minuten („150 Min.“), oder will Petra ab einer Stunde „2 Std. 30 Min.“ lesen? Die Spec folgt der Wochenübersicht, die heute Minuten zeigt.

## Auswirkungen

- **App:** `screens/field.dart` (Karte im Reiter „Heute“, Zeile „Zeitfenster“ im Einsatzdetail) und ein Formatierer für die Dauer in `models.dart`, den auch die Wochenzeile nutzt.
- **API, Daten, Betrieb:** keine.
