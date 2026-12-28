# Proposal

## Why

Der Chat (Change `chat`) erreicht Mitarbeitende nur, wenn sie die App öffnen. Eine Rückfrage zur Vertretung bleibt so bis zum nächsten Einsatz liegen. Push-Mitteilungen lösen das, dürfen aber weder Gesundheitsangaben auf den Sperrbildschirm bringen noch in die Freizeit reichen.

## What Changes

- Push-Mitteilungen über die installierte Web-App (Startbildschirm) auf iPhone und Android bei Erwähnungen und Antworten, auf Wunsch bei allen Nachrichten oder gar nicht.
- Eine Mitteilung nennt nur Absender:in und Raum, nie den Text. Mandanten können auch den Raumnamen ausblenden.
- **Ruhezeiten:** Der Mandant legt eine Vorgabe fest, jede Person kann sie verlängern. Zurückgehaltene Mitteilungen kommen danach als eine Zusammenfassung.

Dies ist ein zweiter Schritt. Der Chat geht zuerst ohne Push in Betrieb und braucht dafür keine Änderung.

Nicht-Ziele: Push für Hinweise an der Glocke, eigene Apps für iOS und Android, SMS und E-Mail, Antworten direkt aus der Mitteilung, Lesebestätigungen.

## Capabilities

### New Capabilities

- `chat-push`: Push-Mitteilungen aus dem Chat, ihre Auslöser, Inhalte und Ruhezeiten.

### Modified Capabilities

Keine.

## Impact

- **Backend:** eigene Geräteanmeldung für Mitteilungen, unabhängig von der Gerätefreigabe, Versand im Hintergrund, Einstellungen je Mandant und Person.
- **Frontend:** Erlaubnis des Geräts, Einstellungen im Profil, Sprung zur Nachricht.
- **Deployment:** ein Schlüsselpaar für den Versand als neue Umgebungsvariablen; ausgehende Verbindungen vom Hive-Stack.
- **Datenschutz:** Mitteilungen laufen über die Zustelldienste der Browser, etwa von Apple und Google. Sie sehen, wann welches Gerät eine Mitteilung erhält. Verarbeitungsverzeichnis und Auftragsverarbeitung sind vorher zu ergänzen.
