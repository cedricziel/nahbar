# Proposal

## Why

Die App zeigt jeder Rolle das komplette Büro-Menü. Kundinnen und Kunden landen nach der Anmeldung auf der Übersicht, die die API für sie mit `403` ablehnt, und sehen Mitarbeitende, Dienstplan und Mahnwesen. Teamleitungen sehen Rechnungen und Mahnwesen, obwohl die API beides verweigert. Eine eigene Ansicht für Kunden mit Terminen, Budget und Rechnungen fehlt (Issue #136).

## What Changes

- Eine einzige Freigabeliste in der App legt je Seite fest, welche Rollen sie öffnen dürfen. Sie folgt den Rollenprüfungen der API.
- Menü (breit, schmal und Schublade) zeigt nur freigegebene Seiten. Der Router leitet nicht freigegebene Pfade, auch Direktlinks, auf die Startseite der Rolle um.
- Startseiten: `office`, `pdl` und `teamlead` die Übersicht, `field` „Meine Einsätze“, `client` die neue Seite „Meine Betreuung“.
- „Meine Betreuung“ zeigt kommende und vergangene Termine mit dem Vornamen der Betreuungskraft, das Budget (verfügbar und verbraucht) und die eigenen Rechnungen als PDF.
- `GET /api/v1/visits` und `GET /api/v1/visits/{id}` liefern Kundenbenutzern ihre eigenen veröffentlichten Einsätze, mit Vornamen der Betreuungskraft und ohne Dokumentation.

Nicht-Ziele: Termine absagen oder verschieben durch Kunden, Nachrichten an das Büro, Verhinderungspflege-Budget auf der Kundenseite, Benutzerverwaltung (Issue #135).

## Capabilities

### New Capabilities

- `rollenbasierte-navigation`: Menü und Router nach Rolle, Startseite je Rolle und die Kundenansicht „Meine Betreuung“.

### Modified Capabilities

Keine.

## Impact

- **Backend:** `internal/api/handlers_visit.go`, `types.go`; Rollen- und Sicherheitstests.
- **Frontend:** neue Freigabeliste, `router.dart`, `screens/shell.dart`, `screens/login.dart`, neue Seite `screens/client_home.dart`, `app_state.dart`.
- **Datenschutz:** Kunden sehen nur eigene, veröffentlichte Einsätze und vom Personal nur den Vornamen. Notizen, Unterschrift, Fotos, Sprachnotizen und GPS-Hinweise bleiben beim Träger.
- **Deployment:** keine Änderung am Hive-Compose-Stack, keine Migration.
