# Proposal

## Why

Sagt eine Kundin ab, vergisst eine Betreuungskraft den Check-out oder ist ihr Handy leer, bleibt der Einsatz für immer `planned` oder `in_progress`. Abgerechnet werden nur Einsätze im Status `completed` mit tatsächlichem Beginn und Ende, also lässt sich so ein Einsatz nie abrechnen. Die API kennt nur Check-in, Check-out, Verschieben und Vertretung: nichts setzt `missed` oder `cancelled`, obwohl die Datenbank beide Status zulässt, nichts ändert die tatsächlichen Zeiten, und ein Einsatz lässt sich nicht nachtragen.

## What Changes

- Neue Berechtigung `einsaetze.korrigieren` („Einsätze nachträglich korrigieren“, Modul `einsaetze`, Umfang alle oder Team). Büro und Pflegedienstleitung haben sie, Teamleitung, Betreuungskräfte und Kunden nicht.
- Das Büro kann einen geplanten oder laufenden Einsatz als **abgesagt** (vom Kunden, mit Grund und optional „kurzfristig“) oder als **nicht stattgefunden** (mit Grund) markieren.
- Das Büro kann die tatsächlichen Zeiten eines Einsatzes **korrigieren** (Grund Pflicht). Ein geplanter oder laufender Einsatz wird dabei abgeschlossen; so lässt sich ein vergessener Check-out nachholen.
- Das Büro kann einen vergangenen Einsatz **nachtragen** (Kunde, Mitarbeiter:in, Leistung, Beginn, Ende, Grund). Er ist sofort abgeschlossen und abrechenbar.
- Jede dieser Aktionen schreibt einen Eintrag ins Audit-Protokoll mit Grund; der Änderungsverlauf des Einsatzes zeigt die geänderten Felder.
- Schutz: Einsätze auf einer Rechnung (auch einem Entwurf) bleiben unverändert (`409` mit deutscher Meldung). Ende nach Beginn, nicht in der Zukunft, höchstens 24 Stunden Dauer.
- Die Abrechnung übernimmt korrigierte und nachgetragene Einsätze wie andere abgeschlossene; abgesagte und nicht stattgefundene Einsätze werden nie abgerechnet.
- Der Leistungsnachweis zeigt die korrigierten Zeiten und markiert korrigierte und nachgetragene Einsätze.
- App: Aktionen im Einsatzdetail für Berechtigte, ein Dialog mit Grund für Korrektur und Absage, ein Einstieg „Einsatz nachtragen“ im Einsatzplan und in der Befehlspalette.

Nicht-Ziele: Ausfallgebühren für kurzfristige Absagen (das Kennzeichen wird nur gespeichert), Korrekturen durch Betreuungskräfte selbst, Bearbeiten bereits abgerechneter Einsätze (dafür gibt es die Stornorechnung), Löschen von Einsätzen, Änderungen an Kunde, Mitarbeiter:in oder Leistung eines bestehenden Einsatzes.

## Capabilities

### New Capabilities

- `einsatzkorrekturen`: Absagen, Korrigieren und Nachtragen von Einsätzen durch das Büro.

### Modified Capabilities

Keine.

## Impact

- **Backend:** Migration `032` (Spalten an `visits`), `internal/api` (Routen, Berechtigungskatalog, Handler, deutsche Meldungen), `internal/pdf/proof.go`.
- **Frontend:** Einsatzdetail, Einsatzplan, Befehlspalette, `access.dart`, `AppState`/`ApiClient`.
- **Deployment:** nur die Migration; der Hive-Compose-Stack bleibt unverändert.
- **Datenschutz:** Gründe sind Freitext des Büros und landen im Audit-Protokoll und Änderungsverlauf mit deren Aufbewahrung; es entstehen keine neuen Standortdaten.
