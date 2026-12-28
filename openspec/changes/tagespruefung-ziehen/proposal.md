## Why

Beim Prüfen eines Tages sieht Nicole im Zeitstrahl sofort, welche Ist-Zeit nicht stimmt, muss sie aber im Dialog Feld für Feld eintippen. Matthias möchte die Balken ziehen wie Termine in Outlook (Gespräch vom 11.12.2026).

## What Changes

- Ist-Balken im Zeitstrahl der Tagesprüfung lassen sich verschieben (Beginn und Ende) und an beiden Rändern ändern, in Schritten von 5 Minuten, mit Anzeige der neuen Zeiten.
- Loslassen öffnet den vorhandenen Dialog „Zeiten korrigieren“ mit den neuen Zeiten. Begründung, Prüfungen und Änderungsprotokoll bleiben; „Abbrechen“ stellt den Balken zurück.
- Mit der Maus wird direkt gezogen, auf Touch nach langem Druck, damit Wischen weiter scrollt.

## Nicht-Ziele

- Keine neue oder geänderte API.
- Soll-Balken und Arbeitstage sind nicht ziehbar. Eine Korrektur des tatsächlichen Arbeitstags ist ein eigener Schritt.
- Kein Ziehen in eine andere Zeile, auf einen anderen Tag oder über die angezeigte Stundenachse hinaus; dafür bleibt der Dialog.
- Die App weiß in der Tagesprüfung nicht vorab, ob ein Einsatz abgerechnet ist; die Ablehnung zeigt wie bisher der Dialog.
- Kein Ziehen per Tastatur; der Dialog ist der gleichwertige Weg.

## Capabilities

### Modified Capabilities

- `tagespruefung-zeitstrahl`: Ist-Zeiten durch Ziehen der Balken korrigieren.

## Impact

Nur `apps/app` (Zeitstrahl, Tagesprüfung), Widgetbook und Oberflächen-Doku.
