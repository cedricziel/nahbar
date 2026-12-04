# mahnwesen Specification

## Purpose
Überfällige Rechnungen erkennen, in drei Stufen mahnen, Gebühren nachvollziehbar erfassen und das Mahnwesen mit der Zahlung abschließen.

## Requirements

### Requirement: Überfällige Rechnungen

Das System SHALL eine Rechnung als überfällig führen, wenn sie ausgestellt, nicht bezahlt und nicht storniert ist, einen positiven Betrag hat und ihr Fälligkeitsdatum vor dem heutigen Tag liegt. Für jede überfällige Rechnung MUST das System Tage überfällig, aktuelle Mahnstufe, bisherige Mahngebühren und den offenen Betrag einschließlich Gebühren liefern.

#### Scenario: Rechnung wird überfällig

- **WHEN** das Fälligkeitsdatum einer ausgestellten Rechnung 20 Tage zurückliegt
- **THEN** erscheint sie in der Mahnliste mit 20 Tagen überfällig und Mahnstufe 0

#### Scenario: Gutschrift

- **WHEN** eine Stornorechnung mit negativem Betrag überfällig wäre
- **THEN** erscheint sie nicht in der Mahnliste

### Requirement: Mahnstufen und Gebühren

Das System SHALL je Rechnung die Stufen 1 bis 3 nacheinander erfassen und je Stufe nur einmal zulassen. Jede Mahnanfrage MUST die Stufe nennen, von der aus gemahnt wird (`fromLevel`); stimmt sie nicht mit der gespeicherten Stufe überein, lehnt das System die Anfrage ab, damit eine wiederholte oder doppelte Anfrage keine zweite Mahnung samt Gebühr erzeugt. Die Gebühr MUST aus den Einstellungen des Mandanten stammen; ohne Einstellung gelten 0 EUR für Stufe 1, 5 EUR für Stufe 2 und 10 EUR für Stufe 3. Jede Mahnung MUST mit Zeitpunkt, Gebühr, Notiz und im Audit-Trail festgehalten werden.

#### Scenario: Erste Mahnung

- **WHEN** ein Benutzer der Rolle `office` eine überfällige Rechnung ohne Mahnung mahnt
- **THEN** wird Stufe 1 mit einer Gebühr von 0 EUR erfasst

#### Scenario: Wiederholte Anfrage

- **WHEN** eine Mahnung für Stufe 1 erfasst wurde und dieselbe Anfrage (`fromLevel` 0) erneut eintrifft, auch gleichzeitig
- **THEN** lehnt das System die Wiederholung mit einem Konflikt ab und erfasst genau einen Eintrag

#### Scenario: Stufe über das Maximum

- **WHEN** eine Rechnung bereits Stufe 3 erreicht hat und erneut gemahnt wird
- **THEN** lehnt das System die Anfrage mit einem Konflikt ab und erfasst keinen weiteren Eintrag

#### Scenario: Abweichende Mandantengebühr

- **WHEN** ein Mandant für Stufe 1 eine Gebühr von 2,50 EUR hinterlegt hat
- **THEN** erfasst die erste Mahnung dieses Mandanten 2,50 EUR

### Requirement: Mahngebühren einstellen

Das System SHALL Benutzern der Rolle `office` erlauben, die Gebühr je Mahnstufe (1 bis 3) in den Einstellungen des Mandanten zu ändern; erlaubt sind Beträge von 0 EUR bis 1.000 EUR. Eine Änderung MUST nur für Mahnungen gelten, die danach erfasst werden; bereits erhobene Gebühren bleiben unverändert. Jede Änderung MUST im Audit-Trail festgehalten werden.

#### Scenario: Gebühr ändern

- **WHEN** ein Benutzer der Rolle `office` die Gebühr für Stufe 2 auf 7,50 EUR setzt
- **THEN** erfasst die nächste Mahnung der Stufe 2 dieses Mandanten 7,50 EUR
- **AND** bereits erfasste Mahnungen behalten ihre Gebühr

#### Scenario: Ungültiger Betrag

- **WHEN** eine negative Gebühr oder eine Gebühr über 1.000 EUR gespeichert werden soll
- **THEN** lehnt das System die Anfrage ab und lässt die bisherigen Gebühren bestehen

#### Scenario: Andere Rolle

- **WHEN** ein Benutzer der Rolle `pdl` die Gebühren ändern will
- **THEN** antwortet das System mit „nicht erlaubt"

### Requirement: Mahnschreiben als PDF

Das System SHALL zu jeder erfassten Mahnstufe ein Mahnschreiben als PDF liefern, abrufbar nur für `office` und `pdl`. Die Überschrift MUST der Stufe entsprechen: „Zahlungserinnerung", „1. Mahnung" oder „2. Mahnung". Gebühr und Datum MUST aus dem erfassten Eintrag stammen, damit eine spätere Gebührenänderung ein versendetes Schreiben nicht verändert. Das Schreiben MUST die Bankverbindung und den Fußtext aus den Rechnungsdaten des Mandanten nennen; fehlt die Bankverbindung, MUST es „Bankverbindung nicht hinterlegt" ausweisen.

#### Scenario: Inhalt

- **WHEN** ein Mahnschreiben erzeugt wird
- **THEN** enthält es den Briefkopf des Mandanten, Rechnungsnummer und -datum, das ursprüngliche Fälligkeitsdatum, den Rechnungsbetrag, die bis zu dieser Stufe erhobenen Gebühren, den offenen Betrag und eine Zahlungsfrist von sieben Tagen ab dem Mahndatum

#### Scenario: Schreiben der ersten Mahnung abrufen

- **WHEN** Stufe 1 einer Rechnung erfasst wurde und ein Benutzer der Rolle `office` das Schreiben für Stufe 1 abruft
- **THEN** liefert das System ein PDF mit der Überschrift „Zahlungserinnerung" und dem offenen Betrag

#### Scenario: Stufe noch nicht erfasst

- **WHEN** das Schreiben für Stufe 2 abgerufen wird, obwohl nur Stufe 1 erfasst wurde
- **THEN** antwortet das System mit „nicht gefunden"

#### Scenario: Gebühr nach dem Versand geändert

- **WHEN** der Mandant die Gebühr der Stufe 1 ändert, nachdem Stufe 1 mit 2,50 EUR erfasst wurde
- **THEN** zeigt das Schreiben der Stufe 1 weiterhin 2,50 EUR

### Requirement: Mahnung nur bei offener Forderung

Das System MUST Mahnungen für Rechnungen ablehnen, die bezahlt, storniert, Entwurf, noch nicht fällig oder Gutschriften sind. Mit der Zahlung einer Rechnung SHALL das Mahnwesen enden: die Rechnung erscheint nicht mehr in der Mahnliste, der Verlauf bleibt abrufbar.

#### Scenario: Bezahlte Rechnung

- **WHEN** eine gemahnte Rechnung als bezahlt gebucht wird
- **THEN** verschwindet sie aus der Mahnliste und weitere Mahnungen werden abgelehnt
- **AND** der bisherige Mahnverlauf bleibt einsehbar

### Requirement: Rollen und Mandantentrennung

Das System SHALL Mahnliste, Verlauf und Eskalation ausschließlich für die Rollen `office` und `pdl` freigeben. Daten eines Mandanten MUST für andere Mandanten unsichtbar und nicht veränderbar sein.

#### Scenario: Feldkraft ruft Mahnliste auf

- **WHEN** ein Benutzer der Rolle `field` die Mahnliste abruft
- **THEN** antwortet das System mit „nicht erlaubt"

#### Scenario: Fremde Rechnung mahnen

- **WHEN** ein Benutzer eines anderen Mandanten eine fremde Rechnung mahnt
- **THEN** antwortet das System mit „nicht gefunden"

### Requirement: Mahnwesen in der App

Die App SHALL Mahnliste, Mahnstufen, Gebühren und Verlauf bei angemeldetem Benutzer aus der API darstellen und Mahnungen über die API auslösen. Im Demo-Modus MUST die Seite mit lokalen Demo-Daten weiter funktionieren.

#### Scenario: Mahnung auslösen

- **WHEN** ein angemeldeter Büro-Benutzer im Dialog „Mahnung erstellen" bestätigt
- **THEN** ruft die App die Eskalation der API auf und zeigt die neue Stufe nach dem Neuladen

#### Scenario: Doppelte Mahnung vermeiden

- **WHEN** die Eskalation gespeichert wurde, die App die Antwort oder die Liste aber nicht laden konnte, und der Benutzer es erneut versucht
- **THEN** sendet die App die zuvor angezeigte Stufe, erhält einen Konflikt, lädt die Liste neu und zeigt, dass bereits gemahnt wurde

#### Scenario: Mahnlauf

- **WHEN** der Benutzer „Mahnlauf starten" wählt
- **THEN** sind Mahnlauf und Mahnaktionen je Zeile bis zum Ende des Laufs deaktiviert
- **AND** eine Rechnung, die inzwischen nicht mehr auf Stufe 0 steht, wird übersprungen

#### Scenario: Dialog während der Anfrage

- **WHEN** die Mahnung im Dialog gespeichert wird
- **THEN** lässt sich der Dialog bis zur Antwort weder abbrechen noch durch Tippen daneben schließen

#### Scenario: Gebühren in den Einstellungen

- **WHEN** ein Benutzer der Rolle `office` im Reiter „Mahnwesen" der Einstellungen Gebühren speichert
- **THEN** sendet die App sie an die API und zeigt die gespeicherten Werte
- **AND** andere Rollen sehen die Gebühren ohne Eingabemöglichkeit

#### Scenario: Mahnschreiben herunterladen

- **WHEN** ein angemeldeter Benutzer bei einer Rechnung mit mindestens Stufe 1 das PDF-Symbol wählt
- **THEN** lädt die App das Schreiben der aktuellen Stufe mit dem Sitzungstoken herunter

#### Scenario: Demo-Modus

- **WHEN** keine API-Verbindung besteht
- **THEN** werden Mahnstufen lokal gesetzt und die Seite bleibt bedienbar
