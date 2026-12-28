# Spec Delta

## Purpose

Mobile Feld-App für Betreuungskräfte: Tagesplan, Check-in/Check-out, Leistungsnachweis und Offline-Erfassung auf privaten Geräten.

## ADDED Requirements

### Requirement: Tagesplan

Das System SHALL Feldkräften ausschließlich ihre eigenen veröffentlichten Einsätze des Tages in zeitlicher Reihenfolge anzeigen. Der Tagesplan MUST auch ohne Netzverbindung verfügbar sein, wenn er zuvor geladen wurde.

#### Scenario: Tagesplan öffnen

- **Story:** S4 AK1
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

- **Story:** S4 AK1
- **WHEN** eine Feldkraft beim Kunden auf „Einsatz starten" tippt
- **THEN** speichert das System Startzeit, Breiten- und Längengrad sowie die Genauigkeit

#### Scenario: Einsatz ohne GPS-Signal

- **WHEN** beim Check-in kein GPS-Signal verfügbar ist
- **THEN** speichert das System die Zeit und markiert die Position als fehlend; die Erfassung bleibt möglich

#### Scenario: Unvollständige Position

- **WHEN** ein Check-in nur einen Breitengrad, einen Wert außerhalb des gültigen Bereichs oder eine negative Genauigkeit enthält
- **THEN** lehnt die API die Anfrage mit `400 Bad Request` ab

#### Scenario: Zeitstempel einer Offline-Erfassung

- **Story:** S4 AK4
- **WHEN** ein offline erfasster Check-in oder Check-out mit der Gerätezeit eintrifft
- **THEN** übernimmt der Server die Gerätezeit, sofern sie am geplanten Einsatztag liegt, und andernfalls seine eigene Uhrzeit; ein Check-out vor dem Check-in wird auf den Beginn gesetzt

#### Scenario: Übergabe während des Check-ins

- **WHEN** eine Übergabe an eine Vertretung den Einsatz bereits gesperrt hat und die ursprüngliche Feldkraft in diesem Moment ein- oder auscheckt
- **THEN** wartet der Check-in oder Check-out auf die Übergabe und lehnt danach mit `409 Conflict` und dem Grund `reassigned` ab, ohne den Einsatz zu ändern; sperrt umgekehrt der Check-in oder Check-out zuerst, wartet die Übergabe

### Requirement: Leistungsnachweis

Das System SHALL je Einsatz eine digitale Unterschrift des Kunden oder einer bevollmächtigten Person, freie Notizen, Fotos und eine Sprachaufnahme erfassen können. Unterschrift und Anhänge MUST dem Einsatz zugeordnet und unveränderbar gespeichert werden.

#### Scenario: Unterschrift erfassen

- **WHEN** der Kunde nach dem Einsatz auf dem Gerät unterschreibt
- **THEN** wird die Signatur als Bild gespeichert und dem Einsatz zugeordnet

#### Scenario: Unterschrift ansehen

- **WHEN** jemand einen abgeschlossenen Einsatz öffnet
- **THEN** zeigt die Einsatzansicht die erfasste Unterschrift als Bild oder den Hinweis „Nicht unterschrieben“

#### Scenario: Sprachmemo aufnehmen

- **Story:** S6 AK1
- **WHEN** die Feldkraft eine Sprachaufnahme startet und beendet
- **THEN** wird die Audiodatei lokal gespeichert und beim nächsten Sync übertragen

#### Scenario: Foto aufnehmen

- **WHEN** die Feldkraft bei einem gestarteten oder abgeschlossenen Einsatz ein Foto aufnimmt
- **THEN** wird es verkleinert lokal gespeichert, mit eigenem `Idempotency-Key` als Anhang des Einsatzes übertragen und danach vom Gerät entfernt

#### Scenario: Anhang vor dem Einsatzstart

- **WHEN** eine Feldkraft einen Anhang zu einem noch nicht gestarteten Einsatz hochlädt
- **THEN** lehnt die API ihn mit `409 Conflict` und dem Grund `not_started` ab; die App bietet Fotos und Sprachmemos erst nach dem Start an

#### Scenario: Anhang nicht zulässig

- **WHEN** eine Datei größer als 10 MB ist, weder ein Foto (JPEG, PNG, WebP) noch eine Audioaufnahme ist oder ein Einsatz bereits 20 Anhänge hat
- **THEN** lehnt die API sie ab (`413`, `415` bzw. `409` mit Grund `limit`); der Dateityp wird am Inhalt erkannt, nicht an der Angabe des Absenders

#### Scenario: Zugriff auf Anhänge

- **WHEN** Anhänge eines Einsatzes abgerufen oder hochgeladen werden
- **THEN** sieht eine Feldkraft nur Anhänge eigener veröffentlichter Einsätze, eine Teamleitung nur die ihres Teams, Büro und Pflegedienstleitung alle des Mandanten; Kundenzugänge und andere Mandanten erhalten keinen Zugriff

#### Scenario: Übergabe während eines Uploads

- **WHEN** eine Übergabe an eine Vertretung den Einsatz bereits gesperrt hat und die ursprüngliche Feldkraft in diesem Moment einen Anhang hochlädt
- **THEN** wartet der Upload auf die Übergabe und lehnt danach mit `409 Conflict` und dem Grund `reassigned` ab, ohne den Anhang zu speichern; sperrt umgekehrt der Upload zuerst, wartet die Übergabe

#### Scenario: Anhänge im Büro ansehen

- **WHEN** Büro, Pflegedienstleitung oder eine Teamleitung im Dienstplan bei einem Einsatz „Fotos und Sprachmemos" wählt
- **THEN** listet die App dessen Anhänge mit Art, Dateiname, Größe und Uhrzeit; Fotos erscheinen als Vorschaubild und lassen sich vergrößern, Sprachmemos und Fotos lassen sich herunterladen; ändern oder löschen lässt sich nichts

#### Scenario: Sprachmemo in der App anhören

- **WHEN** Büro, Pflegedienstleitung oder eine Teamleitung in der Anhangsliste bei einem Sprachmemo „Abspielen" wählt, im Browser wie auf Android und iOS
- **THEN** lädt die App das Sprachmemo mit der eigenen Anmeldung und spielt es ab; Pause, Fortschritt mit Springen und die Länge sind sichtbar, während des Ladens steht „Sprachmemo wird geladen …" und bei einem Fehler „Das Sprachmemo konnte nicht abgespielt werden."

#### Scenario: Anhänge unveränderbar

- **WHEN** ein Anhang gespeichert wurde
- **THEN** kann die Anwendung ihn weder ändern noch löschen; es gibt dafür keine Schnittstelle und die Datenbankrolle der Anwendung hat kein Recht dazu

### Requirement: Offline-Erfassung und Synchronisation

Das System SHALL Einsätze, Zeiten, Unterschriften und Anhänge offline erfassen und in einer lokalen Warteschlange halten. Bei verfügbarer Verbindung MUST die Synchronisation automatisch erfolgen; Konflikte MUST sichtbar gemacht und idempotent verarbeitet werden.

#### Scenario: Einsatz im Funkloch

- **Story:** S4 AK4
- **WHEN** eine Feldkraft einen Einsatz ohne Netzverbindung startet und beendet
- **THEN** bleiben alle Daten lokal erhalten und werden nach Verbindungsaufbau übertragen

#### Scenario: Doppelte Übertragung

- **Story:** S4 AK4
- **WHEN** dieselbe Offline-Erfassung zweimal mit demselben `Idempotency-Key` gesendet wird, auch gleichzeitig
- **THEN** erzeugt das System keine doppelten Einsätze oder Zeiten und liefert beim zweiten Mal die ursprüngliche Antwort, selbst wenn der Einsatz inzwischen abgerechnet wurde

#### Scenario: Lokale Warteschlange nach Neustart

- **WHEN** die App mit noch nicht übertragenen Erfassungen neu gestartet wird und die Feldkraft sich wieder anmeldet
- **THEN** sind die Erfassungen mit unverändertem Idempotenzschlüssel weiterhin vorhanden und werden übertragen

#### Scenario: Konflikt nach Rechnungsstellung

- **WHEN** ein bereits abgerechneter, abgesagter oder einer Vertretung übergebener Einsatz offline geändert wird
- **THEN** lehnt der Server die Änderung mit `409 Conflict` und einem Grund (`invoiced`, `cancelled`, `reassigned`, `not_started` oder Einsatzstatus) ab und die App führt sie unter „Sync-Konflikte" zur manuellen Klärung

#### Scenario: Konfliktliste

- **WHEN** die Feldkraft „Sync-Konflikte" öffnet
- **THEN** sieht sie je abgelehnter Erfassung Kunde, Zeitpunkt, Grund und Details der Erfassung und kann sie verwerfen; abgelehnte Erfassungen werden nicht erneut gesendet; abgelehnte Nachrichten aus dem Chat (Change `chat`) zeigt der Chat selbst mit Raum, Zeitpunkt und Grund

#### Scenario: Verbindung kehrt zurück

- **WHEN** das Gerät wieder eine Netzverbindung meldet
- **THEN** sendet die App die Warteschlange automatisch in der erfassten Reihenfolge

### Requirement: Navigation

Das System SHALL aus einem Einsatz heraus die Navigation zur Kundenadresse in einer externen Karten-App öffnen. Die App MUST keine dauerhafte Standortverfolgung benötigen.

#### Scenario: Route öffnen

- **WHEN** eine Feldkraft auf „Navigation" tippt
- **THEN** öffnet sich die Karten-App mit der Kundenadresse als Ziel

#### Scenario: Keine Karten-App

- **WHEN** das Gerät den nativen Kartenlink nicht öffnen kann oder die App im Browser läuft
- **THEN** öffnet die App stattdessen eine Karten-URL im Browser; gelingt auch das nicht, zeigt sie eine Meldung

### Requirement: Geräte und Sitzung

Das System SHALL auf privaten Geräten (BYOD) im Browser installierbar sein und die Sitzung nach längerer Inaktivität sperren. Nach der Abmeldung MUST der lokale Arbeitsvorrat gelöscht werden.

#### Scenario: Sitzung abgelaufen

- **WHEN** ein angemeldetes Gerät 15 Minuten lang weder berührt noch per Tastatur bedient wird
- **THEN** meldet die App ab, entfernt die geladenen Kundendaten aus dem Arbeitsspeicher und heruntergeladene Dateien vom Gerät und verlangt eine erneute Anmeldung, bevor Daten angezeigt werden; nicht übertragene Erfassungen bleiben erhalten und werden nach der Anmeldung gesendet

#### Scenario: Installation

- **WHEN** die Web-App im Browser geöffnet wird
- **THEN** ist sie als „Nahbar" installierbar (Manifest mit Symbolen, Standalone-Anzeige, Designfarbe) und lädt Schriften und Laufzeitdateien ausschließlich vom eigenen Server

#### Scenario: Installation auf Android und iOS

- **WHEN** die Web-App in Chrome auf Android oder in Safari auf iOS geöffnet wird
- **THEN** lässt sie sich zum Startbildschirm hinzufügen und startet von dort ohne Browserleiste unter dem Namen „Nahbar"

#### Scenario: Startbildschirm

- **WHEN** die Web-App startet und die Oberfläche noch lädt
- **THEN** zeigt sie das Nahbar-Symbol auf dem App-Hintergrund statt einer leeren Seite

#### Scenario: Start ohne Netz

- **WHEN** die installierte Web-App ohne Netzverbindung gestartet wird, nachdem sie einmal online geladen war
- **THEN** startet sie aus dem Gerätespeicher, zeigt „Offline" an und hält neue Erfassungen in der Warteschlange; Kundendaten und API-Antworten legt sie dafür nicht im Gerätespeicher ab

#### Scenario: Neue Version

- **WHEN** eine neue Version der Web-App bereitgestellt wurde, während die App geöffnet ist
- **THEN** bemerkt die App das spätestens nach 15 Minuten oder bei der Rückkehr in den Vordergrund und bietet „Neu laden" an; ein Neustart der App lädt die neue Version ohne Rückfrage und nie Dateien zweier Versionen gemischt, auch nicht aus Browser-Caches älterer Versionen

#### Scenario: Abmeldung auf privatem Gerät

- **WHEN** sich eine Feldkraft abmeldet
- **THEN** werden lokal gespeicherte Kundendaten und Anhänge entfernt, auch heruntergeladene Dateien und noch nicht übertragene Erfassungen, sodass die nächste Person am Gerät nichts davon sieht

#### Scenario: Abmeldung mit nicht übertragenen Erfassungen

- **WHEN** sich eine Feldkraft abmelden will, während noch Erfassungen auf die Übertragung warten
- **THEN** nennt die App deren Anzahl und meldet erst nach Bestätigung ab; „Abbrechen" lässt Sitzung und Erfassungen unverändert
