# Proposal

## Why

Viele Fehlermeldungen der API sind englisch und erscheinen unverändert in der deutschen Oberfläche, etwa „insufficient vacation balance: 3.0 requested, 1.0 available“. Die Oberfläche nennt das Personal mal „Mitarbeiter“, mal „Mitarbeitende“ (Issue #141).

## What Changes

- Jede Fehlerantwort, die Benutzer auslösen können, trägt neben dem englischen `error` eine deutsche `message`. Jede `409` trägt zusätzlich einen maschinenlesbaren `reason`, bei fehlendem Resturlaub auch die Tage.
- Die App zeigt `message` oder einen deutschen Standardtext je Statuscode, nie den englischen Servertext.
- Ein Test prüft alle Fehleraufrufe der API auf eine deutsche Meldung und bei `409` auf einen `reason`.
- Die Oberfläche sagt durchgehend „Mitarbeitende“ und in der Einzahl „Mitarbeiter:in“. Die Regel steht im Glossar `docs/glossar.md`.

Nicht-Ziele: Übersetzung der Meldungen für Anfragen, die nur ein fehlerhafter Client sendet (ungültige IDs, kaputtes JSON); die App zeigt dafür ihren Standardtext. Weitere Sprachen.

## Capabilities

### New Capabilities

- `deutsche-oberflaeche`: deutsche Fehlermeldungen und einheitliche Begriffe.

### Modified Capabilities

Keine.

## Impact

- **Backend:** `internal/api/messages.go` (Meldungskatalog), `server.go`, einzelne Handler.
- **Frontend:** `api_client.dart`, `screens/password.dart`, Beschriftungen in mehreren Seiten.
- **Deployment:** keine Änderung am Hive-Compose-Stack, keine Migration.
