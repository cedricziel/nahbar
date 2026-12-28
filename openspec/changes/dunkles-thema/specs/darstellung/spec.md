## ADDED Requirements

### Requirement: Dunkles Thema aus denselben Farbrollen

Die App MUST ein helles und ein dunkles Thema anbieten. Beide Themen MUST dieselben benannten Farbrollen festlegen: Hintergrund, Fläche, Papier, Rahmen, Text, gedämpfter Text, Akzent, Text auf Akzent und die Statusfarben Erfolg, Warnung, Fehler, Information und Hervorhebung, jede mit weicher Hintergrundvariante. Eine Rolle MUST in beiden Themen dieselbe Bedeutung haben.

#### Scenario: Kundenliste im dunklen Thema

- **WHEN** Nicole die Darstellung „Dunkel“ gewählt hat und die Kundenliste öffnet
- **THEN** sind Seitenhintergrund, Tabellenfläche und Summenzeile dunkel, der Text ist hell, und der Chip „PG 3“ erscheint in der Warnfarbe des dunklen Themas

#### Scenario: Statuschip in beiden Themen

- **WHEN** ein Einsatz den Status „Nicht stattgefunden“ hat und Nicole ihn einmal im hellen und einmal im dunklen Thema ansieht
- **THEN** trägt der Chip in beiden Themen die Fehlerfarbe des jeweiligen Themas und den Text „Nicht stattgefunden“

### Requirement: Farbrollen für Komponenten

Beide Themen MUST außerdem Farbrollen für KPI-Karten, Diagrammreihen, Tabellenzeilen und Summenzeile, Seitenleiste, Planungs- und Ampelmarken und die Unterschriftsfläche festlegen. Jede Farbe, die ein Bildschirm zeigt, MUST aus einer Rolle des aktiven Themas stammen. Die Seitenleiste der Verwaltung und der Rahmen der Feld-App in der Desktop-Ansicht SHALL in beiden Themen dunkel bleiben. Diagramme MUST dem Thema folgen.

#### Scenario: Seitenleiste bleibt dunkel

- **WHEN** Nicole zwischen „Hell“ und „Dunkel“ wechselt
- **THEN** bleibt die Seitenleiste dunkel mit hellen Einträgen, und nur der Inhaltsbereich wechselt das Thema

#### Scenario: Diagramm folgt dem Thema

- **WHEN** Nicole im dunklen Thema die Auslastung öffnet
- **THEN** stehen Balken, Achsenbeschriftung und Legende in den Diagrammfarben des dunklen Themas auf dunkler Fläche, und keine Fläche des Diagramms bleibt weiß

### Requirement: Kontrast der Statusfarben

In beiden Themen MUST jede Statusfarbe als Textfarbe ein Kontrastverhältnis von mindestens 4,5 : 1 nach WCAG 2.1 gegen Hintergrund, Fläche und ihre eigene weiche Hintergrundvariante erreichen. Symbole, Balken, Rahmen und Ampelmarken, die einen Zustand tragen, MUST mindestens 3 : 1 gegen ihre Fläche erreichen. Text und gedämpfter Text MUST mindestens 4,5 : 1 gegen Hintergrund, Fläche und Papier erreichen.

#### Scenario: Warnung auf weichem Grund im hellen Thema

- **WHEN** der Kontrasttest das Paar Warnfarbe auf weicher Warnfläche im hellen Thema prüft
- **THEN** beträgt das Verhältnis mindestens 4,5 : 1 (heute 4,30 : 1 mit `#B45309` auf `#FBEBD7`, nach der Änderung zum Beispiel 5,14 : 1 mit `#A14A06`)

#### Scenario: Gedämpfter Text im dunklen Thema

- **WHEN** der Kontrasttest gedämpften Text auf der Fläche des dunklen Themas prüft
- **THEN** beträgt das Verhältnis mindestens 4,5 : 1

### Requirement: Kontrastprüfung und Zustand ohne Farbe

Ein automatischer Test MUST alle Kontrastpaare beider Themen prüfen und bei einem Unterschreiten scheitern. Ein Zustand MUST zusätzlich zur Farbe durch Text, Vorzeichen oder Symbol erkennbar sein.

#### Scenario: Zu schwache neue Farbe

- **WHEN** ein PR die Erfolgsfarbe des dunklen Themas so ändert, dass sie auf der Fläche nur 3,8 : 1 erreicht
- **THEN** scheitert der Kontrasttest in CI und nennt Rolle, Thema, Hintergrund und gemessenes Verhältnis

#### Scenario: Ampel ohne Farbsehen

- **WHEN** die Auslastung bei einer Mitarbeiterin eine positive Abweichung in der Fehlerfarbe zeigt
- **THEN** trägt die Zahl ein Vorzeichen wie „+12 h“, sodass der Zustand auch ohne Farbe lesbar ist

### Requirement: Wahl der Darstellung

Jede angemeldete Person MUST die Darstellung zwischen „System“, „Hell“ und „Dunkel“ wählen können: in der Verwaltung im Kontobereich, in der Feld-App im Profil und in der Betreuungsansicht im Menü neben „Abmelden“. „System“ MUST voreingestellt sein und dem Hell- oder Dunkelmodus des Betriebssystems oder Browsers folgen, auch wenn dieser bei offener App wechselt. Die Wahl MUST sofort ohne Neuladen wirken.

#### Scenario: Voreinstellung folgt dem System

- **WHEN** Petra sich zum ersten Mal auf ihrem Telefon anmeldet, das im Dunkelmodus läuft
- **THEN** zeigt die Feld-App das dunkle Thema, und im Profil ist „System“ gewählt

#### Scenario: Wahl wirkt sofort

- **WHEN** Nicole im Kontobereich „Hell“ wählt, während ihr Rechner im Dunkelmodus läuft
- **THEN** wechselt die geöffnete Seite ohne Neuladen ins helle Thema, und Filter, Sortierung und Scrollposition bleiben erhalten

#### Scenario: Systemwechsel bei offener App

- **WHEN** „System“ gewählt ist und das Telefon abends in den Dunkelmodus schaltet, während die Feld-App offen ist
- **THEN** wechselt die Feld-App ins dunkle Thema, ohne einen begonnenen Check-in oder eine Unterschrift zu verlieren

#### Scenario: Darstellung im Profil

- **WHEN** Petra in der Feld-App das Profil öffnet
- **THEN** findet sie „Darstellung“ mit „System“, „Hell“ und „Dunkel“, und ihre Wahl gilt sofort für Heute und Woche

### Requirement: Speicherung der Darstellung auf dem Gerät

Die App MUST die Wahl je Person auf dem Gerät speichern und nach dem nächsten Anmelden derselben Person auf diesem Gerät wiederherstellen. Die App MUST die Wahl nicht an den Server senden. Vor dem Anmelden MUST die App „System“ verwenden. Eine Person auf einem geteilten Gerät MUST nicht die Wahl einer anderen Person übernehmen.

#### Scenario: Wahl bleibt nach dem Abmelden

- **WHEN** Nicole „Dunkel“ gewählt hat, sich abmeldet und am nächsten Tag am selben Rechner wieder anmeldet
- **THEN** zeigt die App nach dem Anmelden das dunkle Thema

#### Scenario: Anmeldeseite folgt dem System

- **WHEN** Nicole „Dunkel“ gewählt hat, sich abmeldet und ihr Rechner im Hellmodus läuft
- **THEN** zeigt die Anmeldeseite das helle Thema

#### Scenario: Geteiltes Tablet

- **WHEN** Petra auf dem Team-Tablet „Dunkel“ gewählt hat, sich abmeldet und Jana sich dort zum ersten Mal anmeldet
- **THEN** zeigt die App für Jana die Voreinstellung „System“, und nach Janas Abmelden und Petras erneutem Anmelden wieder „Dunkel“

#### Scenario: Anderes Gerät

- **WHEN** Petra auf ihrem Telefon „Dunkel“ gewählt hat und sich am Büro-Rechner anmeldet
- **THEN** gilt am Büro-Rechner die Voreinstellung „System“, und keine Anfrage an die API enthält die Darstellung

### Requirement: Dokumente bleiben hell

PDFs der App, nämlich Leistungsnachweis und Vordruck, Rechnung, Mahnung und Fahrtkostennachweis, MUST unabhängig von der gewählten Darstellung mit dunkler Schrift auf weißem Grund entstehen. Druck und Exporte MUST ebenso unabhängig von der Darstellung sein.

#### Scenario: Rechnung aus dem dunklen Thema

- **WHEN** Nicole im dunklen Thema eine Rechnung als PDF herunterlädt
- **THEN** ist das PDF byte-gleich zu dem, das sie im hellen Thema für dieselbe Rechnung erhält

#### Scenario: CSV-Export

- **WHEN** Nicole im dunklen Thema die gefilterte Rechnungsliste als CSV exportiert
- **THEN** enthält die Datei dieselben Zeilen wie im hellen Thema und keine Farbangaben

### Requirement: Unterschrift bleibt dunkel auf hell

Die Unterschriftsfläche MUST in beiden Themen dunkle Tinte auf hellem Grund zeigen. Die gespeicherte Unterschrift MUST dunkle Striche auf transparentem oder weißem Grund enthalten. Rahmen und Knöpfe um die Unterschriftsfläche SHALL dem Thema folgen.

#### Scenario: Unterschrift im dunklen Thema

- **WHEN** Frau Meier auf Petras Telefon im dunklen Thema unterschreibt
- **THEN** sieht sie dunkle Striche auf heller Fläche, und der Leistungsnachweis zeigt die Unterschrift dunkel auf Weiß

### Requirement: Lesbare Bildschirme im dunklen Thema

Die Kernbildschirme MUST im dunklen Thema bei 320 px und bei 1280 px Breite ohne Überlauf rendern, und jeder sichtbare Text MUST gegen die Fläche unter ihm mindestens 3 : 1 erreichen. Kernbildschirme sind Anmeldung, Dashboard, Termine, Dienstplan, Kundenliste, Kundendetail, Mitarbeitende, Auslastung, Rechnungen, Mahnwesen, Einstellungen, Betreuungsansicht sowie Heute, Woche, Chat und Profil der Feld-App und der Chat der Büro-App. Ein automatischer Test MUST das in CI prüfen.

#### Scenario: Dashboard schmal und dunkel

- **WHEN** der Test das Dashboard mit Demo-Daten im dunklen Thema bei 320 × 640 px rendert
- **THEN** meldet Flutter keinen Überlauf, und jeder Text erreicht mindestens 3 : 1 gegen seine Fläche

#### Scenario: Weißer Text auf weißer Karte

- **WHEN** ein Bildschirm im dunklen Thema eine Karte mit fester weißer Fläche zeigt, deren Text der hellen Textfarbe des dunklen Themas folgt
- **THEN** scheitert der Rendertest und nennt Bildschirm, Breite und den betroffenen Text

### Requirement: Keine Farben am Thema vorbei

Bildschirme und Komponenten MUST Farben aus den Farbrollen des aktiven Themas lesen. Feste Farbkonstanten, Material-Farbkonstanten außer „transparent“ und Farbliterale MUST nur in der Themendatei stehen. Eine Prüfung in CI MUST jede dieser Formen außerhalb der Themendatei zählen, MUST bei Überschreiten ihres Budgets scheitern und MUST ein Senken des Budgets verlangen, sobald die Zahl sinkt. Am Ende der Umstellung MUST jedes Budget null sein.

#### Scenario: Neue feste Farbe

- **WHEN** ein PR in `screens/budgets.dart` `Colors.white` als Kartenfarbe einsetzt
- **THEN** scheitert der Lint-Test „material colour constants“ und verweist auf die Farbrollen des Themas

#### Scenario: Aufgeräumte Datei

- **WHEN** ein Slice alle 58 festen Farben in `screens/schedule.dart` auf Farbrollen umstellt, das Budget aber nicht senkt
- **THEN** scheitert der Lint-Test und nennt die neue, niedrigere Zahl

### Requirement: Feld-App im dunklen Thema

Die Feld-App MUST im dunklen Thema auf Telefonen ab 320 px Breite voll bedienbar sein. Check-in, Check-out, Unterschrift, Fotos, Sprachmemo, Offline-Hinweis und Synchronisationsstatus MUST im dunklen Thema sichtbar sein und die Kontrastregeln dieser Spezifikation erfüllen. Die Knöpfe „Einsatz starten“ und „Einsatz beenden“ SHALL im dunklen Thema mindestens 7 : 1 zwischen Beschriftung und Knopffläche erreichen, weil Betreuungskräfte sie draußen und im Gehen bedienen.

#### Scenario: Check-in abends

- **WHEN** Petra um 18:30 im dunklen Thema bei Herrn Schulz eincheckt
- **THEN** sind Knopf „Einsatz starten“, Adresse und Zeitfenster lesbar, und die Beschriftung des Knopfs erreicht mindestens 7 : 1 gegen die Knopffläche

#### Scenario: Offline im dunklen Thema

- **WHEN** Petra im dunklen Thema ohne Netz auscheckt
- **THEN** zeigt die Feld-App den Hinweis auf die Offline-Warteschlange in der Warnfarbe des dunklen Themas mit Text, und nach der Verbindung den Synchronisationsstatus
