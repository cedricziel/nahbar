# User Stories als Tests schreiben

Anleitung für Entwickler: ein OpenSpec-Szenario als Story-Test umsetzen und prüfen, dass es als abgedeckt zählt.

## Begriffe

Eine User Story ist ein Szenario (`#### Scenario: <Titel>`) in `openspec/specs/*/spec.md` oder in einem offenen Change unter `openspec/changes/<name>/specs/*/spec.md`. Das Archiv zählt nicht. Die Capability ist der Verzeichnisname der Spec.

Ein Story-Test nennt sein Szenario in einer Kommentarzeile direkt über dem Test, mit dem exakten Titel:

```go
// Story: kundenverwaltung: Kunden anlegen
t.Run("Kunden anlegen", func(t *testing.T) {
```

Dasselbe Format gilt in Dart. Vorlagen sind `apps/api/internal/e2etest/story_kundenverwaltung_test.go` und `apps/app/integration_test/rollenbasierte_navigation_test.dart`.

## Welche Ebene?

Regeln, Validierung und Berechtigungen gehören in eine API-Story. Sie ist schnell. Was eine Person sieht oder wohin sie navigiert, gehört in eine UI-Story. Nimm im Zweifel die API-Story.

## API-Story schreiben

1. Lege `apps/api/internal/e2etest/story_<capability>_test.go` an, mit dem Build-Tag `//go:build e2e`.
2. Melde dich mit `login(t, baseURL(t), …)` an und schreibe pro Szenario ein `t.Run` mit Tag-Zeile.
3. Lege nur Datensätze an, die mit "E2E " beginnen, und räume sie über `t.Cleanup` weg. Demo-Daten bleiben unberührt.

Die Tests laufen gegen eine laufende, mit Demo-Daten befüllte API:

```sh
make e2e E2E_BASE_URL=http://localhost:8080
```

## UI-Story schreiben

Lege `apps/app/integration_test/<name>_test.dart` an. Die Hilfen stehen in `integration_test/story.dart`:

- `setUpStories()` bereitet die Datei vor und meldet nach jedem Test ab.
- `signIn(tester, email)` startet die App und meldet über den Login-Screen an.
- `pumpUntilFound(tester, finder)` und `pumpUntil(tester, bedingung, was)` warten auf die echte API. `pumpAndSettle` taugt dafür nicht, weil Spinner es blockieren.

Die Tests steuern die echte Flutter-App in Headless-Chrome per `flutter drive` mit `test_driver/integration_test.dart`. Demo-Logins mit Passwort `demo1234`: `demo@` (Büro), `pdl@`, `team@`, `feld@` und `kunde@`, jeweils `…@matthias.de`.

## Ausführen

```sh
.claude/skills/verify/scripts/verify.sh            # API-Stories mit der e2e-Suite
.claude/skills/verify/scripts/verify.sh --stories  # zusätzlich alle UI-Stories (auch: make stories)
```

Das Skript startet eine Wegwerf-Instanz. Für `--stories` muss ein `chromedriver` passend zum lokalen Chrome im `PATH` liegen oder in `CHROMEDRIVER` stehen. Es führt jede Datei `apps/app/integration_test/*_test.dart` einzeln aus.

## Abdeckung prüfen

```sh
make stories-coverage
```

Das Ziel ruft `scripts/story-coverage.py --missing` auf. Es zeigt pro Capability, wie viele Szenarien abgedeckt sind, und listet die offenen. Nennt ein Tag kein existierendes Szenario, endet das Skript mit Exit-Code 1.

Die CI führt das Skript im Job `openspec` aus. Benennst du ein Szenario um, passe das Tag im Test im selben Commit an. Die API-Stories laufen in der CI im Job `backend`, die UI-Stories im Job `stories`.
