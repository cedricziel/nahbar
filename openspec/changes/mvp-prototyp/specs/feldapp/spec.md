# Spec Delta

## Purpose

Mobile Feld-App für Betreuungskräfte: Tagesplan, Check-in/Check-out, Leistungsnachweis und Offline-Erfassung auf privaten Geräten.

## ADDED Requirements

### Requirement: Tagesplan

Das System SHALL Feldkräften ausschließlich ihre eigenen veröffentlichten Einsätze des Tages in zeitlicher Reihenfolge anzeigen. Der Tagesplan MUST auch ohne Netzverbindung verfügbar sein, wenn er zuvor geladen wurde.

#### Scenario: Tagesplan öffnen

- **WHEN** eine Feldkraft die App öffnet
- **THEN** sieht sie ihre heutigen Einsätze mit Zeit, Kunde, Adresse und Leistungsart

#### Scenario: Fremde Einsätze

- **WHEN** eine Feldkraft versucht, den Einsatz einer Kollegin über die API abzurufen
- **THEN** antwortet die API mit `403 Forbidden`

### Requirement: Wochenübersicht

Das System SHALL Feldkräften ihre eigenen veröffentlichten Einsätze der aktuellen ISO-Kalenderwoche nach Tagen gruppiert mit Anzahl, Stunden und Zeitraum anzeigen. Nach der Veröffentlichung geänderte Einsätze MUST als „Geändert" markiert sein.

#### Scenario: Woche öffnen

- **WHEN** eine Feldkraft den Reiter „Woche" öffnet
- **THEN** lädt die App die Einsätze der aktuellen Woche und zeigt sie je Tag mit Uhrzeit, Kunde und Leistungsart; Entwürfe und Einsätze anderer Wochen fehlen

#### Scenario: Geänderter Einsatz

- **WHEN** ein veröffentlichter Einsatz der Woche verschoben oder einer Vertretung übergeben wurde
- **THEN** trägt er in der Wochenübersicht die Markierung „Geändert"

### Requirement: Check-in und Check-out

Das System SHALL je Einsatz einen Check-in und Check-out mit tatsächlicher Uhrzeit und Geoposition erfassen. Die Geoposition MUST ausschließlich zum Zeitpunkt des Check-in und Check-out erhoben werden; eine dauerhafte Standortverfolgung ist unzulässig.

#### Scenario: Einsatz starten

- **WHEN** eine Feldkraft beim Kunden auf „Einsatz starten" tippt
- **THEN** speichert das System Startzeit, Breiten- und Längengrad sowie die Genauigkeit

#### Scenario: Einsatz ohne GPS-Signal

- **WHEN** beim Check-in kein GPS-Signal verfügbar ist
- **THEN** speichert das System die Zeit und markiert die Position als fehlend; die Erfassung bleibt möglich

### Requirement: Leistungsnachweis

Das System SHALL je Einsatz eine digitale Unterschrift des Kunden oder einer bevollmächtigten Person, freie Notizen, Fotos und eine Sprachaufnahme erfassen können. Unterschrift und Anhänge MUST dem Einsatz zugeordnet und unveränderbar gespeichert werden.

#### Scenario: Unterschrift erfassen

- **WHEN** der Kunde nach dem Einsatz auf dem Gerät unterschreibt
- **THEN** wird die Signatur als Bild gespeichert und dem Einsatz zugeordnet

#### Scenario: Sprachmemo aufnehmen

- **WHEN** die Feldkraft eine Sprachaufnahme startet und beendet
- **THEN** wird die Audiodatei lokal gespeichert und beim nächsten Sync übertragen

### Requirement: Offline-Erfassung und Synchronisation

Das System SHALL Einsätze, Zeiten, Unterschriften und Anhänge offline erfassen und in einer lokalen Warteschlange halten. Bei verfügbarer Verbindung MUST die Synchronisation automatisch erfolgen; Konflikte MUST sichtbar gemacht und idempotent verarbeitet werden.

#### Scenario: Einsatz im Funkloch

- **WHEN** eine Feldkraft einen Einsatz ohne Netzverbindung startet und beendet
- **THEN** bleiben alle Daten lokal erhalten und werden nach Verbindungsaufbau übertragen

#### Scenario: Doppelte Übertragung

- **WHEN** dieselbe Offline-Erfassung zweimal gesendet wird
- **THEN** erzeugt das System keine doppelten Einsätze oder Zeiten

#### Scenario: Konflikt nach Rechnungsstellung

- **WHEN** ein bereits abgerechneter Einsatz offline geändert wird
- **THEN** lehnt der Server die Änderung ab und markiert sie zur manuellen Klärung

### Requirement: Navigation

Das System SHALL aus einem Einsatz heraus die Navigation zur Kundenadresse in einer externen Karten-App öffnen. Die App MUST keine dauerhafte Standortverfolgung benötigen.

#### Scenario: Route öffnen

- **WHEN** eine Feldkraft auf „Navigation" tippt
- **THEN** öffnet sich die Karten-App mit der Kundenadresse als Ziel

### Requirement: Geräte und Sitzung

Das System SHALL auf privaten Geräten (BYOD) im Browser installierbar sein und die Sitzung nach längerer Inaktivität sperren. Nach der Abmeldung MUST der lokale Arbeitsvorrat gelöscht werden.

#### Scenario: Sitzung abgelaufen

- **WHEN** die Sitzung nach der konfigurierten Inaktivität abläuft
- **THEN** verlangt die App eine erneute Anmeldung, bevor Daten angezeigt werden

#### Scenario: Abmeldung auf privatem Gerät

- **WHEN** sich eine Feldkraft abmeldet
- **THEN** werden lokal gespeicherte Kundendaten und Anhänge entfernt
