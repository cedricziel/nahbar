# Proposal

## Why

Wer die Zugangsdaten einer Mitarbeiterin kennt, kann sich heute auf jedem Gerät anmelden. Die App enthält Gesundheitsdaten von Kundinnen und Kunden; der Arbeitgeber will wissen, auf welchen Geräten sie liegen, und beim Gerätewechsel das alte Gerät sicher loswerden (Board-Story S18). Das System kennt kein Gerät, nur Sitzungen.

## What Changes

- Die App meldet bei der Anmeldung eine zufällige Geräte-Kennung und einen Gerätenamen mit. Das System speichert sie je Zugang.
- Meldet sich ein Zugang auf einem unbekannten Gerät an, lehnt das System die Anmeldung ab und legt eine Freigabeanfrage an. Die Teamleitung (für ihr Team), die PDL und das Büro sehen die Anfrage und geben sie frei oder lehnen sie ab.
- Das erste Gerät eines Zugangs ist das, auf dem die Person ihr Passwort über den Einladungslink festlegt; es ist ohne weitere Freigabe zugelassen.
- „Benutzer & Zugänge“ zeigt je Zugang die freigegebenen Geräte und offene Anfragen mit Name, Datum der Freigabe und letzter Nutzung.
- Bei der Freigabe wählt die freigebende Person, ob ein bisheriges Gerät abgemeldet wird. Ein abgemeldetes oder entferntes Gerät verliert sofort seine Sitzungen und kann sich nicht mehr anmelden.
- Die Freigabepflicht gilt je Mandant, wenn das Büro sie einschaltet. Standard ist aus, damit bestehende Mandanten und Zugänge unverändert funktionieren.

Nicht-Ziele: Verwaltung der Geräte über Mobile-Device-Management, Fernlöschen von Daten auf dem Gerät, Push-Tokens, Geräteprüfung der Kundinnen und Kunden, Geräte-Bindung für API-Schlüssel und OAuth-Zugriffe (sie haben eigene Widerrufswege), Erkennen gestohlener Geräte-Kennungen.

## Capabilities

### New Capabilities

- `geraetefreigabe`: Freigabe von Geräten je Zugang, Sichtbarkeit der Geräte, Abmelden des alten Geräts beim Wechsel.

### Modified Capabilities

- `benutzerverwaltung`: Anmeldung und Benutzerliste kennen Geräte (Delta mit der Umsetzung).

## Impact

- **Backend:** neue Tabelle für Geräte je Zugang, Geräte-Kennung in Login und Token, neue Routen für Freigabeanfragen und Geräteliste, Einstellung je Mandant; Migration.
- **Frontend:** Geräte-Kennung in der App erzeugen und speichern, Hinweisseite „Gerät wartet auf Freigabe“, Geräteliste auf „Benutzer & Zugänge“.
- **Deployment:** eine Migration, keine Änderung am Hive-Compose-Stack.
- **Datenschutz:** Gespeichert werden Kennung, vom Nutzer vergebener Gerätename und Zeitpunkte, keine Hardware-Kennungen, kein Standort. Die Daten eines Zugangs bleiben nach Sperren oder Austritt als Nachweis erhalten und fallen unter dessen Löschfristen.
