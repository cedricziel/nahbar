# Proposal

## Why

Matthias legt im Erstgespräch neue Kunden an und hat dabei zwei Bremsen gezeigt (Video-Feedback vom 09.12.2026):

- **Geburtsdatum:** Der Kalender öffnet im Januar 1950. Fast alle Kundinnen und Kunden sind vor 1970 geboren, viele um 1935. Wer das Datum aus dem Pflegegrad-Bescheid abschreibt, blättert Jahrzehnte zurück. Er will `12011936` tippen und 12.01.1936 erhalten.
- **Postleitzahl und Ort:** Beide Felder werden von Hand gefüllt. Nach der Postleitzahl soll der Ort von selbst erscheinen.

## What Changes

- Das gemeinsame Datumsfeld der App bekommt eine Variante mit Tippeingabe. Akzeptiert werden acht Ziffern ohne Trennzeichen (`TTMMJJJJ`) und die Schreibweise `TT.MM.JJJJ`. Ungültige Daten und Daten in der Zukunft werden mit einer deutschen Meldung am Feld abgelehnt. Der Kalender bleibt als Alternative.
- Im Kundendialog nutzt das Geburtsdatum diese Variante; der Kalender öffnet bei leerem Feld im Jahr 1940.
- Neue Capability **PLZ-Ortsauskunft**: Nahbar hält eine Liste der deutschen Postleitzahlen mit ihren Orten vor. Nach Eingabe einer fünfstelligen Postleitzahl füllt der Kundendialog den Ort, wenn die Postleitzahl genau einen Ort hat. Bei mehreren Orten wählt man aus. Bei einer unbekannten Postleitzahl bleibt das Feld frei.

Nicht-Ziele: Ort → Postleitzahl (umgekehrte Suche), Straßenverzeichnis oder Adressprüfung, Geokodierung der Anschrift, Postleitzahlen außerhalb Deutschlands, Tippeingabe in anderen Datumsfeldern als dem Geburtsdatum (die Variante steht ihnen offen, wird aber hier nicht eingeführt), Änderungen am Import.

## Capabilities

### New Capabilities

- `kunden-eingabehilfen`: Tippbares Geburtsdatum und Ortsvorschlag aus der Postleitzahl beim Anlegen und Bearbeiten von Kunden.

### Modified Capabilities

Keine.

## Impact

- **Backend:** Postleitzahlenliste als Datendatei im API-Image, schreibgeschützte Route zur Abfrage; Geburtsdatum in der Zukunft wird abgelehnt.
- **Frontend:** Variante des gemeinsamen `DateField` mit Tippeingabe; Kundendialog nutzt sie und die Ortsauskunft.
- **Deployment:** keine Migration, keine neue Umgebungsvariable; das API-Image wird um etwa 1 MB größer. Der Hive-Compose-Stack bleibt unverändert.
- **Datenschutz:** Die Abfrage verlässt Nahbar nicht; es wird kein externer Dienst angefragt und keine Eingabe protokolliert.
