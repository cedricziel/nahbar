# Proposal

## Why

Sagt eine Kundin ab, vergisst eine Betreuungskraft den Check-out oder ist ihr Handy leer, bleibt der Einsatz für immer `planned` oder `in_progress`. Abgerechnet werden nur Einsätze im Status `completed` mit tatsächlichem Beginn und Ende, also lässt sich so ein Einsatz nie abrechnen. Die API kennt nur Check-in, Check-out, Verschieben und Vertretung: nichts setzt `missed` oder `cancelled`, obwohl die Datenbank beide Status zulässt, nichts ändert die tatsächlichen Zeiten, und ein Einsatz lässt sich nicht nachtragen.

## What Changes

- Neue Berechtigung `einsaetze.korrigieren` („Einsätze nachträglich korrigieren“, Modul `einsaetze`, Umfang alle oder Team). Büro und Pflegedienstleitung haben sie, Teamleitung, Betreuungskräfte und Kunden nicht.
- Das Büro kann einen geplanten oder laufenden Einsatz als **abgesagt** (mit Absagezeitpunkt, Grund und der Angabe, ob Kunde oder Dienst abgesagt hat) oder als **nicht stattgefunden** (mit Grund) markieren.
- Eine Absage durch den Kunden am Kalendertag des Einsatzes ist **kurzfristig**: Der Einsatz wird ein **Ausfall** und mit einer Stunde der geplanten Leistung abgerechnet. Das System leitet das aus dem Absagezeitpunkt ab. Eine frühere Absage streicht den Einsatz ohne Abrechnung.
- Absage und Ausfall eines veröffentlichten Einsatzes erzeugen sofort einen Hinweis für die Betreuungskraft (Capability `hinweise`, Change `hinweise-in-der-app`); er nennt den Grund nicht.
- Das Büro kann die tatsächlichen Zeiten eines Einsatzes **korrigieren** (Grund Pflicht). Ein geplanter oder laufender Einsatz wird dabei abgeschlossen; so lässt sich ein vergessener Check-out nachholen.
- Das Büro kann einen vergangenen Einsatz **nachtragen** (Kunde, Mitarbeiter:in, Leistung, Beginn, Ende, Grund). Er ist sofort abgeschlossen und abrechenbar.
- Jede dieser Aktionen schreibt einen Eintrag ins Audit-Protokoll mit Grund; der Änderungsverlauf des Einsatzes zeigt die geänderten Felder.
- Schutz: Einsätze auf einer Rechnung (auch einem Entwurf) bleiben unverändert (`409` mit deutscher Meldung). Ende nach Beginn, nicht in der Zukunft, höchstens 24 Stunden Dauer.
- Die Abrechnung übernimmt korrigierte und nachgetragene Einsätze wie andere abgeschlossene; abgesagte und nicht stattgefundene Einsätze werden nie abgerechnet.
- Der Leistungsnachweis zeigt die korrigierten Zeiten und markiert korrigierte und nachgetragene Einsätze.
- App: Aktionen im Einsatzdetail für Berechtigte, ein Dialog mit Grund für Korrektur und Absage, ein Einstieg „Einsatz nachtragen“ im Einsatzplan und in der Befehlspalette.

Nicht-Ziele: Ausfallgebühren außer der einen Stunde der geplanten Leistung (keine Pauschale, keine Kulanzregel, keine abweichende Frist je Kunde), ein Ausfall für Leistungen ohne Stundenpreis (offene Frage an Matthias), Versand des Hinweises per SMS oder E-Mail (gehört zu S16), Korrekturen durch Betreuungskräfte selbst, Bearbeiten bereits abgerechneter Einsätze (dafür gibt es die Stornorechnung), Löschen von Einsätzen, Änderungen an Kunde, Mitarbeiter:in oder Leistung eines bestehenden Einsatzes.

## Capabilities

### New Capabilities

- `einsatzkorrekturen`: Absagen, Korrigieren und Nachtragen von Einsätzen durch das Büro.

### Modified Capabilities

Keine.

## Impact

- **Backend:** Migration `032` (Spalten an `visits`, später für Absagezeitpunkt, Absagenden und Ausfall), `internal/api` (Routen, Berechtigungskatalog, Handler, deutsche Meldungen), `internal/pdf/proof.go`.
- **Frontend:** Einsatzdetail, Einsatzplan, Befehlspalette, `access.dart`, `AppState`/`ApiClient`.
- **Deployment:** nur die Migration; der Hive-Compose-Stack bleibt unverändert.
- **Datenschutz:** Gründe sind Freitext des Büros und landen im Audit-Protokoll und Änderungsverlauf mit deren Aufbewahrung; es entstehen keine neuen Standortdaten.
