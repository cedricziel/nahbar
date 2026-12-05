# Proposal

## Why

Benutzerkonten entstehen nur über die Seed-Daten (#135). Ein Träger kann für neue Mitarbeitende oder Kundinnen und Kunden keinen Zugang anlegen, kein Passwort zurücksetzen und keinen Zugang sperren, etwa beim Austritt. Ein Austrittsdatum beendet den Zugang bisher nicht, und ein ausgestelltes Token bleibt bis zu seinem Ablauf gültig, auch wenn der Zugang gesperrt wird.

## What Changes

- Neue Seite „Benutzer & Zugänge“ für `office` und `pdl`: Zugänge anlegen (E-Mail, Rolle, Verknüpfung mit einer Mitarbeiterin oder einem Kunden), auflisten, sperren, entsperren, Rolle ändern und ein neues Passwort anstoßen.
- Weil die Anwendung keine E-Mails verschickt, erzeugen Einladung und Zurücksetzen einen einmaligen Link, der 72 Stunden gilt und nur einmal angezeigt wird. Das Büro gibt ihn weiter; die Person legt ihr Passwort über eine öffentliche Seite selbst fest. Gespeichert wird nur ein Hash des Links.
- Angemeldete Benutzer ändern ihr Passwort mit dem bisherigen Passwort.
- Passwortregeln: mindestens 10 Zeichen, höchstens 72 Byte, nicht auf einer Liste häufiger Passwörter.
- Sperren, Rollenwechsel, Zurücksetzen und Passwortänderung beenden alle bestehenden Sitzungen der Person. Gesperrte Benutzer und Mitarbeitende nach ihrem Austrittsdatum können sich nicht anmelden; ihre Tokens und API-Schlüssel werden abgelehnt.
- Jede Änderung steht im Audit-Trail, ohne Passwörter oder Links.
- Nachtrag zu den Board-Stories S16 und S17: Die Teamleitung verwaltet Zugänge ihrer Teams (sperren, Einladung erneut senden), Sperren beendet Sitzungen auf allen Geräten und erhält alle erfassten Daten, und das Büro sieht nie ein Passwort. Versand per SMS und E-Mail und das Zurücksetzen ohne Büro stehen im Change `zugangsversand`.
- Migration `014_user_management.sql`: Zeilensicherheit für `users`, Sitzungsversion je Benutzer, Tabelle für Einladungs- und Reset-Links.

Nicht-Ziele: E-Mail-Versand, „Passwort vergessen“ als Selbstbedienung ohne Büro (Change `zugangsversand`), Zwei-Faktor-Anmeldung, Löschen von Zugängen (Sperren genügt und erhält den Audit-Trail), Änderung von E-Mail-Adresse oder Verknüpfung eines bestehenden Zugangs, Verwaltung von Zugängen anderer Mandanten.

## Capabilities

### New Capabilities

- `benutzerverwaltung`: Zugänge anlegen und verwalten, Einladungs- und Reset-Links, eigenes Passwort ändern, Sperren und Sitzungsende.

### Modified Capabilities

Keine.

## Impact

- **Backend:** neue Handler für `/api/v1/users`, `/api/v1/auth/password` und `/api/v1/auth/set-password`; Sitzungsprüfung in der Authentifizierung; Migration `014_user_management.sql`.
- **Frontend:** Seite „Benutzer & Zugänge“, Dialog mit dem einmaligen Link, Seite „Passwort festlegen“, „Passwort ändern“ im Benutzermenü.
- **Deployment:** Die Migration läuft beim nächsten Start des Migrationsdienstes im Hive-Compose-Stack. Sie legt einen eindeutigen Index auf die E-Mail-Adresse; doppelte Adressen über Mandanten hinweg lassen die Migration scheitern und müssen vorher bereinigt werden. Jede authentifizierte Anfrage liest zusätzlich eine Zeile aus `users`.
- **Datenschutz/Aufbewahrung:** Links werden nur als Hash gespeichert und nach Ablauf wirkungslos. Zugänge werden gesperrt, nicht gelöscht, damit der Audit-Trail die handelnde Person behält.
