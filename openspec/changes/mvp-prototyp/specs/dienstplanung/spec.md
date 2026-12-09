# Spec Delta

## Purpose

Wiederkehrende Einsatzplanung für Betreuungskräfte: wer betreut welchen Kunden wann, mit Konfliktprüfung, Vertretung und veröffentlichtem Wochenplan.

## ADDED Requirements

### Requirement: Wiederkehrende Einsätze

Das System SHALL Einsätze als Serie mit Kunde, Mitarbeiter, Wochentag, Startzeit, Endzeit, Leistungsart, Gültigkeitszeitraum und Aktivstatus verwalten. Eine Serie MUST mehrere Wochentage umfassen können.

#### Scenario: Wöchentliche Betreuung anlegen

- **WHEN** ein Benutzer für einen Kunden montags und donnerstags von 09:00 bis 11:00 Uhr eine Einzelbetreuung anlegt
- **THEN** erscheinen beide Termine in jeder Woche des Gültigkeitszeitraums

#### Scenario: Serie beenden

- **WHEN** eine Serie zum 31. des Monats beendet wird
- **THEN** werden danach keine neuen Termine mehr erzeugt, bestehende Historieneinträge bleiben erhalten

#### Scenario: Serien nach Kunde oder Mitarbeiter filtern

- **WHEN** die Serienliste mit einem Kunden oder einem Mitarbeiter als Filter abgerufen wird
- **THEN** enthält sie nur die Serien dieses Kunden bzw. Mitarbeiters innerhalb der für den Aufrufer sichtbaren Teams
- **AND** ein unbekannter Filter oder ein ungültiger Filterwert wird mit einem Fehler abgelehnt, statt ignoriert zu werden

### Requirement: Wochenansicht

Das System SHALL eine Wochenansicht mit Mitarbeitern als Zeilen und Kalendertagen als Spalten bereitstellen. Einsätze MUST mit Kunde, Zeitraum und Leistungsart sichtbar sein, per Formular angelegt, geändert oder verschoben und nach Team, Mitarbeiter, Kunde, Leistungsart und Status (Entwurf, veröffentlicht, geändert) gefiltert werden können.

#### Scenario: Einsatz verschieben

- **WHEN** ein Benutzer einen Einsatz von 09:00 auf 10:00 Uhr verschiebt
- **THEN** wird die Änderung gespeichert und die Auslastung neu berechnet

#### Scenario: Einzelnen Termin verschieben

- **WHEN** ein Planer über `PUT /api/v1/visits/{id}/reschedule` einen einzelnen Termin auf einen anderen Tag derselben Kalenderwoche, eine andere Zeit oder einen anderen Mitarbeiter legt
- **THEN** ändert sich nur dieser Termin und die Serie bleibt unverändert; die Konfliktprüfung entspricht der Vertretung, harte Konflikte antworten mit `409 Conflict`, weiche Warnungen kommen mit dem Ergebnis zurück
- **AND** ein bereits veröffentlichter Termin gilt danach als geändert, ein Wechsel des Mitarbeiters erhält den ursprünglichen Mitarbeiter
- **AND** Teamleitungen verschieben nur Termine ihres Teams und nur auf Mitarbeiter ihres Teams

#### Scenario: Einsatz per Drag-and-drop verschieben

- **WHEN** ein Planer in der Wochenansicht ab 900 px Breite einen Einsatz auf einen anderen Tag oder eine andere Mitarbeiterzeile zieht
- **THEN** wird nur dieser Termin dorthin verschoben und behält seine Uhrzeit
- **AND** harte Konflikte werden als Fehlermeldung, weiche Warnungen in dem schließbaren Hinweis angezeigt

#### Scenario: Einsatz bearbeiten

- **WHEN** ein Planer auf einem Telefon oder Tablet einen Einsatz antippt und „Bearbeiten/Verschieben“ wählt
- **THEN** ändert ein Dialog Mitarbeiter, Wochentag und Uhrzeit und fragt, ob nur dieser Termin oder die ganze Serie ab jetzt betroffen ist; Letzteres erzeugt alle geplanten Termine ab jetzt neu, bereits gelaufene bleiben
- **AND** ein harter Konflikt bleibt im Dialog sichtbar, ohne zu speichern

#### Scenario: Serie mit einzeln geänderten Terminen bearbeiten

- **WHEN** ein Planer eine Serie ändert, kürzt oder beendet, deren künftige Termine teils einzeln verschoben, einer Vertretung übergeben, begonnen oder abgerechnet wurden
- **THEN** erzeugt das System nur die unveränderten geplanten Termine neu; die einzeln geänderten Termine bleiben mit Tag, Uhrzeit und Mitarbeiter erhalten, auch nach dem neuen Serienende
- **AND** eine Woche mit einem erhaltenen Termin bekommt keinen zweiten Termin der Serie, auch wenn die Serie auf einen anderen Wochentag wechselt
- **AND** Termine nach dem bisherigen Serienende, etwa die nach einem Austritt auf eine Vertretung wartenden, bleiben bestehen

#### Scenario: Serie löschen oder deaktivieren

- **WHEN** ein Planer eine Serie löscht oder auf inaktiv setzt
- **THEN** entfernt das System nur die unveränderten künftigen geplanten Termine; einzeln verschobene, vertretene, begonnene oder abgerechnete Termine bleiben erhalten
- **AND** die Wochenansicht zeigt die erhaltenen Termine weiterhin an

#### Scenario: Serie ab einem Datum ändern

- **WHEN** ein Planer im Seriendialog „Ab Datum ändern“ wählt und ein Datum nach dem Serienbeginn, innerhalb der Laufzeit und nicht in der Vergangenheit angibt
- **THEN** endet die bisherige Serie am Vortag, und eine neue Serie mit den geänderten Feldern beginnt an diesem Datum und läuft bis zum bisherigen Serienende
- **AND** die neue Serie übernimmt alle Termine ab dem Datum: unveränderte geplante Termine werden nach der neuen Serie neu erzeugt, einzeln geänderte Termine wechseln unverändert zur neuen Serie
- **AND** ein ungültiges Datum antwortet mit `400 Bad Request`, ein harter Konflikt der neuen Serie mit `409 Conflict`; Rechte und Teambeschränkung entsprechen dem Bearbeiten einer Serie

#### Scenario: Wochenansicht filtern

- **WHEN** ein Benutzer die Wochenansicht nach Team, Mitarbeiter, Kunde, Leistungsart oder Status filtert
- **THEN** zeigt sie nur passende Einsätze und blendet Mitarbeiterzeilen ohne Treffer aus
- **AND** der Filter steht in der URL (`/schedule?team=…&status=draft`) und überlebt ein Neuladen

#### Scenario: Einsatzliste mit ungültigem Filter

- **WHEN** die Einsatzliste mit einem Filter abgerufen wird, dessen Wert nicht passt: Mitarbeiter oder Kunde keine ID, `date`, `from` oder `to` kein Datum, `limit` keine ganze Zahl von 1 bis 2000 oder `status` kein bekannter Einsatzstatus
- **THEN** antwortet die API mit `400 Bad Request` und einer deutschen Meldung, statt den Filter zu ignorieren oder die Anfrage mit `500` scheitern zu lassen
- **AND** die Eigenbeschränkung auf eigene Einsätze bleibt auch bei einem ungültigen Filter unverändert

#### Scenario: Woche wechseln

- **WHEN** ein Benutzer zur nächsten Woche navigiert
- **THEN** zeigt die Ansicht die Einsätze der neuen Woche ohne Vermischung mit der alten

### Requirement: Konfliktprüfung

Das System SHALL vor dem Speichern eines Einsatzes auf Überschneidungen, Abwesenheiten, inaktive Kunden, Einsätze außerhalb des Kundenzeitraums, Einsätze nach dem Austritt des Mitarbeiters und überschrittene Wochenstunden prüfen; bei einer Vertretung zusätzlich auf fehlende Qualifikationen. Harte Konflikte MUST das Speichern blockieren; weiche Konflikte MUST als deutschsprachige Warnung zusammen mit dem gespeicherten Ergebnis zurückgegeben werden.

#### Scenario: Doppelbelegung

- **Story:** S2 AK2
- **WHEN** ein Mitarbeiter zur gleichen Zeit bereits einem anderen Kunden zugeordnet ist
- **THEN** blockiert das System den zweiten Einsatz mit einem Überschneidungshinweis

#### Scenario: Wochenstunden überschritten

- **WHEN** die geplanten Stunden eines Mitarbeiters in der ISO-Kalenderwoche seine vertraglichen Wochenstunden überschreiten
- **THEN** speichert das System den Einsatz und gibt eine weiche Warnung mit geplanten und vertraglichen Stunden zurück

#### Scenario: Wochenstunden deutlich überschritten

- **WHEN** die geplanten Stunden mehr als 120 % der vertraglichen Wochenstunden betragen
- **THEN** speichert das System den Einsatz weiterhin und gibt eine Warnung mit eigener, deutlicherer Formulierung und dem Prozentwert zurück

#### Scenario: Warnungen im Dienstplan anzeigen

- **WHEN** das Speichern eines Einsatzes oder einer Vertretung weiche Warnungen zurückgibt
- **THEN** zeigt der Dienstplan nach dem Speichern die Bestätigung zusammen mit allen deutschsprachigen Warnungen in einem schließbaren Hinweis an

#### Scenario: Inaktiver Kunde

- **WHEN** ein Einsatz für einen pausierten oder beendeten Kunden angelegt oder geändert wird
- **THEN** blockiert das System das Speichern mit dem Hinweis, dass der Kunde nicht aktiv ist

#### Scenario: Einsatz nach dem Austritt

- **WHEN** für einen Mitarbeiter mit Austrittsdatum eine Serie angelegt oder geändert wird, die nach dem Austritt beginnt, offen endet oder nach dem Austritt endet, oder ihm eine Vertretung für einen Tag nach dem Austritt übertragen wird
- **THEN** blockiert das System das Speichern mit 409 und dem deutschsprachigen Hinweis auf das Austrittsdatum, etwa „Mitarbeiter:in scheidet am 14.12.2026 aus – die Serie muss spätestens an diesem Tag enden"; eine Serie, die spätestens am Austrittstag endet, wird gespeichert

#### Scenario: Einsatz außerhalb des Kundenzeitraums

- **WHEN** ein Einsatz vor dem Startdatum oder, bei gesetztem Enddatum des Kunden, nach dessen Ende liegt oder offen endet
- **THEN** blockiert das System das Speichern und nennt das Start- bzw. Enddatum des Kunden

### Requirement: Vertretung

Das System SHALL bei Ausfall eines Mitarbeiters die betroffenen Einsätze anzeigen und verfügbare, qualifizierte Kollegen als Vertretung vorschlagen. Eine Vertretungszuweisung MUST den ursprünglichen Mitarbeiter historisch erhalten.

#### Scenario: Vertretung übernehmen

- **WHEN** eine Teamleitung für einen erkrankten Mitarbeiter eine Vertretung auswählt
- **THEN** wird der Einsatz der Vertretung zugewiesen und der Ausfall dokumentiert

#### Scenario: Vertretung aus einem anderen Team

- **WHEN** eine Teamleitung einen Einsatz einem Mitarbeiter eines anderen Teams als Vertretung zuweist
- **THEN** antwortet die API mit `403 Forbidden`; `office` und `pdl` dürfen teamübergreifend vertreten

#### Scenario: Vertretung mit hartem Konflikt

- **WHEN** die Vertretung zur selben Zeit einen anderen Einsatz hat oder an dem Tag genehmigt abwesend ist
- **THEN** lehnt das System die Zuweisung ab und nennt den Grund

#### Scenario: Vertretung mit weichem Konflikt

- **WHEN** der Vertretung eine Qualifikation des ursprünglichen Mitarbeiters fehlt, ein Abwesenheitsantrag noch offen ist oder ihre Wochenstunden durch den Einsatz überschritten werden
- **THEN** weist das System den Einsatz zu und gibt eine Warnung zurück

#### Scenario: Einsätze nach dem Austritt

- **WHEN** ein geplanter Einsatz auf einen Tag nach dem Austritt seines Mitarbeiters fällt, auch wenn seine Serie am Austrittstag endet
- **THEN** zeigt die Wochenansicht den Einsatz weiterhin als „Vertretung nötig" mit dem bisherigen Mitarbeiter und einer Aktion „Vertretung zuweisen", bis er einer Vertretung zugewiesen ist

### Requirement: Veröffentlichung

Das System SHALL zwischen Entwurf und veröffentlichtem Plan unterscheiden. Feldkräfte MUST ausschließlich veröffentlichte Einsätze sehen; Änderungen nach der Veröffentlichung MUST als Änderung markiert werden.

#### Scenario: Plan veröffentlichen

- **Story:** S1 AK1, S1 AK5
- **WHEN** die Teamleitung die Woche veröffentlicht
- **THEN** erscheinen die Einsätze in der Feld-App der zugeordneten Mitarbeiter

#### Scenario: Nach Veröffentlichung ändern

- **Story:** S1 AK4
- **WHEN** ein veröffentlichter Einsatz nachträglich verschoben wird
- **THEN** markiert das System ihn als geändert und zeigt den Mitarbeitern einen Hinweis

#### Scenario: Veröffentlichung pro Woche

- **Story:** S2 AK3
- **WHEN** die Teamleitung, PDL oder das Büro eine Woche veröffentlicht
- **THEN** werden alle Entwürfe und seit der Veröffentlichung geänderten Einsätze dieser Woche veröffentlicht und die Anzahl zurückgemeldet
- **AND** Teamleitungen veröffentlichen nur Einsätze ihres Teams

#### Scenario: Vertretung nach Veröffentlichung

- **WHEN** ein veröffentlichter Einsatz an eine Vertretung übergeben wird
- **THEN** sieht ihn nur noch die Vertretung, als geändert markiert, bis die Woche erneut veröffentlicht wird

> Die Änderungshistorie von Einsätzen ersetzt der Change `aenderungsprotokoll`.
