# Design

## Kundennummer

Je Mandant gibt es Vorsatz, Mindeststellen und die nächste Zahl. Je Vorsatz merkt sich das System die höchste vergebene Zahl. Die Datenbank vergibt die Nummer beim Anlegen, damit Formular, Import und Assistent gleich zählen. Die Vergabe geschieht in derselben Transaktion wie das Anlegen des Kunden, damit zwei gleichzeitige Anlagen nie dieselbe Nummer erhalten. Die nächste Zahl steigt nur; so bleibt eine gelöschte Nummer verbraucht.

Bestehende Kunden bekommen ihre Nummer in der Migration, in der Reihenfolge ihrer Anlage. Wer die Nummern des Altsystems behalten will, importiert die Kunden mit dieser Spalte.

## Pflegegradverlauf

Ein Eintrag besteht aus Pflegegrad und erstem Tag. Er gilt bis zum Tag vor dem nächsten Eintrag. Der heutige Pflegegrad und „Pflegegrad seit“ ergeben sich aus dem Verlauf. Kunden ohne bekanntes Datum behalten einen Eintrag ohne Beginn.

Budget, Liste und Akte lesen den Pflegegrad nach Datum, damit ein künftiger Eintrag ohne Zutun an seinem ersten Tag gilt. Rechnung und Leistungsnachweis nennen den Pflegegrad am Ende ihres Zeitraums. Beginnt der Verlauf später, nennen sie den heutigen. Schickt eine Schnittstelle Pflegegrad und Beginn mit den Stammdaten, wird ein anderer Pflegegrad mit späterem Beginn ein neuer Eintrag; alles andere berichtigt den heutigen.

## Datenschutz

- Die Kundennummer ist ein Pseudonym der Person. Beim Archivieren bleibt sie, weil Belege und Rückfragen sie brauchen. Bei der Anonymisierung wird sie samt Verlauf entfernt.
- Der Pflegegrad ist ein Gesundheitsdatum. Der Verlauf folgt den Fristen des Pflegegrads und wird mit ihm entfernt.

## Deployment

Kein neuer Dienst und keine neue Umgebungsvariable im Hive-Compose-Stack. Die Migration läuft wie bisher beim Start der neuen Version.
