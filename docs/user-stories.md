# User Stories als Tests schreiben

Anleitung für Entwickler: ein OpenSpec-Szenario als Story-Test umsetzen, es mit einer Board-Story verknüpfen und prüfen, dass es als abgedeckt zählt.

## Begriffe

Eine User Story ist ein Szenario (`#### Scenario: <Titel>`) in `openspec/specs/*/spec.md` oder in einem offenen Change unter `openspec/changes/<name>/specs/*/spec.md`. Das Archiv zählt nicht. Die Capability ist der Verzeichnisname der Spec.

Ein Story-Test nennt sein Szenario in einer Kommentarzeile direkt über dem Test, mit dem exakten Titel:

```go
// Story: kundenverwaltung: Kunden anlegen
t.Run("Kunden anlegen", func(t *testing.T) {
```

Dasselbe Format gilt in Dart. Die Auswertung liest Tags in `apps/api/internal/e2etest`, `apps/api/internal/api` (Integrationstests), `apps/api/internal/db` (Migrationstests), `apps/api/internal/pdf` (PDF-Inhalt), `apps/api/internal/retention` (Löschjobs), `apps/app/integration_test` und `apps/app/test`; ein Test zählt nur, wenn die CI ihn ausführt. Vorlagen sind `apps/api/internal/e2etest/story_kundenverwaltung_test.go` und `apps/app/integration_test/rollenbasierte_navigation_test.dart`.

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

Das Skript startet eine Wegwerf-Instanz. Installiere für `--stories` GNU Coreutils und einen `chromedriver`, der zu deinem Chrome passt. Lege `chromedriver` in den `PATH` oder setze `CHROMEDRIVER` auf seinen Pfad.

Der lokale Lauf und der CI-Job `stories` verwenden dasselbe Skript. Es führt jede Datei `apps/app/integration_test/*_test.dart` einzeln aus, protokolliert ihre Laufzeit und bricht beim ersten Fehler ab. Pro Datei hat Flutter 150 Sekunden Zeit, einschließlich Kompilierung.

Gegen eine laufende Demo-API mit CORS-Freigabe für `http://localhost:18081` kannst du den UI-Lauf direkt starten.

```sh
bash scripts/ui-stories.sh http://127.0.0.1:18080/api/v1 18081
```

## Abläufe

Mehrere Stories einer Persona lassen sich in `docs/stories/journeys.yaml` zu einem
Ablauf verbinden (Tag, Woche, Abschluss). Jeder Schritt nennt Story und AK; das
Handbuch rendert daraus eine lesbare Erzählung mit Status. Die Referenzen werden
beim Bau geprüft, ein unbekannter Story- oder AK-Schlüssel bricht `make handbook` ab.

## Abdeckung prüfen

```sh
make stories-coverage
```

Das Ziel ruft `scripts/story-coverage.py --missing` auf. Es zeigt pro Capability, wie viele Szenarien abgedeckt sind, und listet die offenen. Nennt ein Tag kein existierendes Szenario, endet das Skript mit Exit-Code 1.

Die CI führt das Skript im Job `openspec` aus. Benennst du ein Szenario um, passe das Tag im Test im selben Commit an. Die API-Stories laufen in der CI im Job `backend`, die UI-Stories im Job `stories`.

## Board-Stories verknüpfen

Die Jobs, Stories und Akzeptanzkriterien (AK) des Planungsboards stehen in [stories/katalog.md](stories/katalog.md). Ein Szenario, das ein AK beschreibt, nennt es direkt unter dem Titel:

```markdown
#### Scenario: Kurzfristige Absage durch die Kundin

- **Story:** S12 AK2
- **WHEN** Frau Meier am Einsatztag absagt
- **THEN** wird der Einsatz als Ausfall mit einer Stunde abgerechnet
```

Mehrere AK trennst du mit Komma (`S1 AK1, S2 AK3`). Szenarien ohne diese Zeile zählen zum Spec-Backlog.

## Noch nicht gebaute Szenarien

Schreib den Story-Test, sobald das Szenario spezifiziert ist, auch wenn das Verhalten noch fehlt. Bis dahin markiert `pending` ihn:

```go
// Story: absage-und-ausfall: Kurzfristige Absage durch die Kundin
t.Run("Kurzfristige Absage durch die Kundin", func(t *testing.T) {
	pending(t, "Absage-Endpunkt fehlt")
})
```

```dart
// Story: feldapp: Kontakte im Einsatz
pending('Kontakte im Einsatz', 'Kontaktanzeige fehlt');
```

Der Test wird übersprungen und die Suite bleibt grün. Wer das Verhalten baut, ersetzt den `pending`-Aufruf durch den echten Test.

## Stand berechnen

```sh
make score
```

Das Ziel berechnet den Stand, zeigt ihn je Capability, Phase und Story und listet die nächsten zehn offenen AK, Phase 1 zuerst. Es schreibt keine Datei. Mit `python3 scripts/story-coverage.py --json stand.json` bekommst du den Stand als JSON, mit `--next 200` mehr offene AK. Ein AK ist erfüllt, wenn jedes seiner Szenarien einen Story-Test ohne `pending` hat. Die CI prüft die API- und UI-Stories. Mit `make stories` kannst du beide lokal gegen eine Wegwerf-Instanz prüfen.

Der Stand wird nicht eingecheckt. Mehrere Pull Requests, die je ein Szenario ergänzen, würden sich sonst an jeder Stand-Datei gegenseitig in Konflikt bringen. Die CI berechnet stattdessen im Job `openspec` den Stand des Pull Requests (genauer: seines Merge-Ergebnisses mit dem Zielbranch) und den des Zielbranchs und vergleicht beide. Der Job schlägt fehl, wenn ein erfülltes AK nicht mehr erfüllt ist, ein AK aus dem Katalog verschwindet oder insgesamt weniger Szenarien erfüllt sind. Ebenso bei einer fehlerhaften `**Story:**`-Zeile oder einem Tag ohne Szenario. Du musst dafür nichts committen. Den Stand von `main` zeigt das [Handbuch](#handbuch); es veröffentlicht ihn auch als `stand.json`.

## Handbuch

```sh
pip install -r docs/handbook/requirements.txt   # einmalig, am besten in einem venv
make handbook
```

Das Ziel erzeugt aus Katalog, Szenarien und Tests ein Handbuch mit einer Seite je Persona, Job und Story samt Status jedes AK und baut es nach `.handbook/site`. Es nutzt dieselbe Auswertung wie `make score`; nichts darin ist von Hand geschrieben. Der Workflow `pages.yml` baut es in jedem Pull Request mit `--strict` und veröffentlicht es nach dem Merge auf GitHub Pages.
