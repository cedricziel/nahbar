# 14-tägige Serien im Serienimport

## Warum

Serien laufen seit `betreuungsbedarf` wöchentlich oder 14-tägig, aber der Serienimport kennt nur wöchentliche Serien. Matthias' Einsatzpläne enthalten 14-tägige Kunden. Heute muss er sie nach dem Import einzeln im Seriendialog umstellen und die Startwoche nachtragen. Das Nicht-Ziel „Der Einsatzplan-Import liest in dieser Änderung keinen Rhythmus“ aus `betreuungsbedarf` wird damit aufgehoben.

## Was sich ändert

- **Rhythmus:** Der Serienimport bietet das Feld „Besuchsrhythmus“ mit denselben Aliassen wie der Kundenimport („Rhythmus“, „Turnus“, „Häufigkeit“). Er versteht dieselben Schreibweisen für „wöchentlich“ und „14-tägig“ wie der Bedarf, zum Beispiel „wöchentlich“, „1x wöchentlich“, „14-tägig“, „alle 14 Tage“, „zweiwöchentlich“. Eine leere Zelle heißt wöchentlich.
- **Startwoche:** Ein Feld „Startwoche“ (Aliasse „Erste Woche“, „Ab Woche“) legt fest, in welchen Wochen eine 14-tägige Serie läuft. Jedes Datum zählt für den Montag seiner Woche. Fehlt die Startwoche, gilt wie im Seriendialog die Woche von „gültig ab“. Bei wöchentlichen Zeilen bleibt die Startwoche ohne Wirkung.
- **Eine Zeile, ein Wochentag:** Eine Zeile beschreibt weiter eine Serie an einem Wochentag. „wöchentlich 2x“ und andere Mehrfach-Rhythmen sind in einer Serienzeile ein Zeilenfehler mit dem Hinweis, je Wochentag eine Zeile anzulegen.
- **Prüfung:** Die Prüfung auf Überschneidungen in der Datei und die Konfliktprüfung kennen den Rhythmus. Zwei 14-tägige Serien derselben Kraft am selben Platz in wechselnden Wochen sind kein Konflikt.

Die Felder nutzen die bestehenden Spalten `assignments.interval_weeks` und `assignments.anchor_week`; es gibt keine Migration.

## Szenarien

Capability `vierzehntaegige-serien` (neue Anforderung „14-tägige Serien importieren“):

1. 14-tägige Serien importieren
2. Schreibweisen im Serienimport
3. Startwoche aus einem beliebigen Tag
4. Startwoche fehlt
5. Leerer Rhythmus bleibt wöchentlich
6. Mehrere Besuche in einer Serienzeile
7. Unbekannter Rhythmus im Serienimport
8. Abwechselnde Serien in einer Datei
9. Überschneidung in derselben Woche

## Nicht-Ziele

- Keine Rhythmen außer wöchentlich und 14-tägig. Weitere Rhythmen erklärt Matthias noch; diese Änderung legt dafür nichts fest.
- Keine Kalenderwochen-Angaben wie „KW 2/2027“ als Startwoche; nur Datumsangaben.
- Kein Ausfächern einer Zeile „wöchentlich 2x“ in mehrere Serien; der Import kennt in der Zeile nur einen Wochentag.
- Keine Änderung am Kundenimport und am Bedarf.

## Auswirkungen

- **API:** zwei Felder der Art `assignments` in `import_fields.go`, Rhythmus und Startwoche in `planAssignment`, rhythmusbewusste `slotOverlaps`.
- **App:** keine eigene Änderung; der Import-Assistent zeigt die neuen Felder aus der Feldliste der API.
- **Daten und Betrieb:** keine Migration, kein neuer Dienst, keine Umgebungsvariable.
