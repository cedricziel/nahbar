# Proposal

## Why

Einladungen und Passwort-Links gibt das System heute nur als Link auf dem Bildschirm des Büros aus, das ihn von Hand weitergibt (WhatsApp, Zettel). Das Planungsboard (S16) verlangt, dass die Mitarbeiterin die Einladung selbst bekommt, auf allen vorhandenen Kanälen gleichzeitig, dass sie ihr Passwort ohne Büro zurücksetzen kann und dass die Teamleitung eine Einladung erneut senden kann. Dafür fehlen Versandkanäle und ein öffentlicher Reset-Weg.

## What Changes

- Das System versendet Einladungs- und Reset-Links per E-Mail und per SMS, je nach hinterlegtem Kanal der Person, gleichzeitig auf allen vorhandenen Kanälen. Es zeigt dem Büro je Kanal „gesendet“ oder „fehlgeschlagen“.
- Ist kein Kanal vorhanden oder schlägt jeder Versand fehl, gibt das System den Link wie bisher einmalig an das Büro aus.
- Die Person löst das Zurücksetzen ihres Passworts selbst aus, ohne Anmeldung, per E-Mail oder SMS. Die Antwort verrät nicht, ob die Adresse bekannt ist. Das alte Passwort gilt bis zum Festlegen eines neuen weiter.
- Wer Zugänge verwalten darf (Büro, PDL, Teamleitung für ihr Team), sendet eine Einladung erneut. Der neue Link macht den alten ungültig.
- Der Import von Mitarbeitenden (Change `csv-import`) nutzt denselben Versand für alle importierten Personen.

Nicht-Ziele: Zustellnachweis über die Übergabe an den Anbieter hinaus, Antworten auf SMS, Benachrichtigungen über Änderungen im Plan (eigener Change), Push-Nachrichten, Zwei-Faktor-Anmeldung, Wahl eines bestimmten Anbieters in diesem Change, Versand an Kundinnen und Kunden.

## Capabilities

### New Capabilities

- `zugangsversand`: Versand von Einladungs- und Reset-Links über SMS und E-Mail, Zurücksetzen durch die Person, erneutes Senden.

### Modified Capabilities

- `benutzerverwaltung`: Der Link erscheint nur noch dann in der Antwort an das Büro, wenn der Versand keinen Kanal erreicht (Delta mit der Umsetzung).

## Impact

- **Backend:** Versandschnittstelle für E-Mail (SMTP) und SMS, neue öffentliche Route zum Anfordern eines Reset-Links, Route zum erneuten Senden, Zustellstatus in der Antwort beim Anlegen.
- **Deployment:** neue Variablen für den E-Mail- und den SMS-Zugang in `.env.example` und im Hive-Compose-Stack. Ohne sie bleibt der Link-Fallback wie heute.
- **Datenschutz:** E-Mail-Adresse und Mobilnummer stehen schon im Mitarbeiterdatensatz. Der Versand protokolliert Kanal und Ergebnis, nie den Link und nie Adresse oder Nummer im Klartext. Der Anbieter sieht den Link im Nachrichtentext; er gilt nur einmal und 72 Stunden.
