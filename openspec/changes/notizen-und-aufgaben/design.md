# Design

## Berechtigungen

| Berechtigung | buero, geschaeftsfuehrung, verwaltung | pdl | teamleitung | betreuungskraft, kunde |
| --- | --- | --- | --- | --- |
| `kundennotizen.lesen` | ja | ja | ja | nein |
| `kundennotizen.schreiben` | ja | ja | ja | nein |
| `kundenaufgaben.lesen` | ja | ja | ja | nein |
| `kundenaufgaben.bearbeiten` | ja | ja | ja | nein |

Die Berechtigungen haben keine eigene Reichweite. Sie gelten für die Kunden, die der Zugang nach `klienten.lesen` sehen darf. Systemrollen bleiben fest; ein Betrieb mit anderen Wünschen legt eine eigene Rolle an. Alle vier gehören zum Modul `kern`.

## Bestehendes Notizfeld

Das Feld „Notizen“ der Stammdaten bleibt. Es beschreibt den Kunden dauerhaft; eine Notiz im Verlauf hält einen Vorgang fest.

Das Änderungsprotokoll ist ein zweiter Weg zu denselben Inhalten. Deshalb gilt dort zusätzlich zu `aenderungen.lesen` das Leserecht des jeweiligen Inhalts samt Reichweite der Kunden, in der App, der API und den Werkzeugen des Assistenten. So behandelt Nahbar heute schon Vergütung und Personalakte.

## Datenschutz und Aufbewahrung

- Notizen enthalten Gesundheitsdaten und Angaben über Angehörige. Das Formular weist darauf hin, nur Nötiges zu erfassen.
- Die neue Frist „Schriftverkehr“ gilt je Mandant: Standard 6 Jahre, erlaubt 1 bis 30. Sie läuft ab dem Ende des Kalenderjahres der Notiz oder der Erledigung.
- Der Löschjob entfernt abgelaufene Einträge auch bei laufenden Kunden, samt ihrer Kopien im Änderungsprotokoll.
- Archivieren löscht offene Aufgaben sofort. Notizen und erledigte Aufgaben bleiben bis zum Ende der Frist. Die Anonymisierung wartet auf diese Frist.
- Hinweise nennen Kunde und Titel der Aufgabe und folgen den Regeln aus `hinweise-in-der-app`.

## Deployment

Kein neuer Dienst und keine neue Umgebungsvariable im Hive-Compose-Stack. Die Migration läuft wie bisher beim Start der neuen Version.
