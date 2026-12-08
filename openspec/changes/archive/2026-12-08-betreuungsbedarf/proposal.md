# Betreuungsbedarf erfassen und in Serien planen

## Warum

Matthias führt in seiner Kundenliste je Kunde, wie oft und wie lange betreut wird: „wöchentlich 1x“, „wöchentlich 2x“ oder „14-tägig“, dazu die Dauer je Besuch in Minuten. Nahbar kennt diese Angaben heute nicht. Der Import verwirft die Spalten, und Nicole muss den Bedarf aus der Excel-Liste abschreiben, wenn sie Serien anlegt. Ob jeder Kunde so oft geplant ist, wie vereinbart, sieht niemand.

Dazu kommt eine Lücke im Dienstplan: Serien laufen nur wöchentlich. Kunden mit 14-täglicher Betreuung lassen sich nur mit einer wöchentlichen Serie und vielen einzelnen Absagen abbilden.

## Was sich ändert

- **Betreuungsbedarf am Kunden:** Rhythmus (wöchentlich mit 1 bis 7 Besuchen oder 14-tägig mit einem Besuch) und Dauer je Besuch (15 bis 600 Minuten). Beide Angaben sind optional, sichtbar auf der Kundenseite und bearbeitbar.
- **Import:** Die Kundenliste übernimmt „Besuchsrhythmus“ und „Dauer je Besuch (Minuten)“. Der Import versteht die üblichen deutschen Schreibweisen, meldet unbekannte Texte als Zeilenfehler und bleibt bei „alles oder nichts“.
- **14-tägige Serien:** Eine Serie läuft wöchentlich oder 14-tägig. Eine Startwoche legt fest, in welchen Wochen die Besuche liegen. Bearbeiten, Konfliktprüfung, Veröffentlichung und Vertretung arbeiten wie bei wöchentlichen Serien.
- **Offener Bedarf in der Planung:** Eine Liste zeigt die aktiven Kunden, deren Serien weniger Besuche oder Minuten je Woche ergeben als ihr Bedarf. Eine 14-tägige Serie zählt halb.
- **Bedarf einplanen:** Nicole wählt im offenen Bedarf eine Betreuungskraft, die Wochentage und die Uhrzeit. Nahbar legt daraus die Serien an. Das Ende ergibt sich aus der Dauer, Vorschläge helfen bei der Wahl der Betreuungskraft.

## Nicht-Ziele

- Keine automatische Planung: Nahbar legt nie selbst Wochentag, Uhrzeit oder Betreuungskraft fest und erzeugt keine Serien ohne Nicoles Bestätigung.
- Keine Tourenplanung und keine Optimierung von Fahrwegen.
- Keine Rhythmen außer wöchentlich und 14-tägig, also weder monatlich noch „alle 3 Wochen“ noch „2x alle 14 Tage“.
- Kein Bedarf je Leistungsart: Der Bedarf gilt für den Kunden als Ganzes.
- Kein Abgleich mit dem Budget: Ob der Entlastungsbetrag den Bedarf deckt, bleibt Sache der bestehenden Budgetanzeige.
- Der Einsatzplan-Import liest in dieser Änderung keinen Rhythmus. Importierte Serien bleiben wöchentlich.

## Auswirkungen

- **API:** neue Spalten an `clients` und `assignments`, eine Migration, Endpunkte für Bedarf, offenen Bedarf, Vorschläge und das Anlegen der Serien; Visit-Erzeugung, Wochenansicht und Konfliktprüfung kennen den Serienrhythmus.
- **Import:** zwei neue Felder der Kundenliste und ein Parser für Rhythmustexte.
- **App:** Bedarf auf der Kundenseite und im Kundendialog, Rhythmus im Seriendialog, neue Seite „Offener Bedarf“ unter der Planung.
- **Daten:** Der Bedarf ist Planungsdatum ohne Gesundheitsbezug über den Pflegegrad hinaus. Er erscheint in der Datenauskunft und wird bei der Löschung eines Kunden geleert.
- **Betrieb:** keine neuen Dienste, Umgebungsvariablen oder Volumes im Hive-Compose-Stack.
