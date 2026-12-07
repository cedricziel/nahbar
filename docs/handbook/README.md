# Handbuch

Das Handbuch wird vollständig aus dem Repository erzeugt:

```sh
python3 -m pip install -r docs/handbook/requirements.txt
make handbook            # .handbook/site/index.html
```

`make handbook` schreibt zuerst die Markdown-Seiten mit `scripts/handbook.py` und
baut sie dann mit MkDocs. Es liest Katalog, OpenSpec-Szenarien, Story-Tests und
die Abläufe in [`docs/stories/journeys.yaml`](../stories/journeys.yaml), also
dieselben Quellen wie `make score`.

## Bilder zu den Stories

Jede Story hat ein Bild oder einen genannten Grund, warum sie keine Oberfläche
hat. Die Zuordnung steht in [`docs/stories/screenshots.yaml`](../stories/screenshots.yaml),
die Aufnahmen liegen in [`docs/screens/stories/`](../screens/stories/).

Neu aufnehmen, zum Beispiel nach einer UI-Änderung. Die beiden Stories mit
`login` (S17, S20) brauchen eine laufende, geseedete API; der Verify-Harness
startet API und Web-Build zusammen:

```sh
python3 -m pip install -r scripts/requirements-screens.txt
python3 -m playwright install chromium

# Terminal 1: Wegwerf-Instanz mit API, Demo-Daten und Web-Build.
# Es gibt am Ende die Web-URL aus; mit Enter wird sie wieder abgebaut.
.claude/skills/verify/scripts/verify.sh --web --keep

# Terminal 2, im Repository-Wurzelverzeichnis:
SCREENSHOTS_BASE_URL=<Web-URL aus Terminal 1> make screens
```

Wer den Web-Build selbst bereitstellt, baut ihn gegen dieselbe API und serviert
ihn mit History-Fallback, damit die Demo-Pfade funktionieren:

```sh
cd apps/app && flutter build web --release --no-web-resources-cdn \
  --dart-define=API_URL=http://127.0.0.1:8080/api/v1
cd ../.. && python3 scripts/serve_spa.py 8088 apps/app/build/web
SCREENSHOTS_BASE_URL=http://127.0.0.1:8088 make screens
```

`make screens` läuft immer aus dem Repository-Wurzelverzeichnis und nimmt alle
Bilder neu auf; `--only S1 S13` beschränkt den Lauf. `make screens-check` prüft
ohne Browser, dass jede Story im Katalog entweder ein Bild oder eine Begründung
in der Zuordnung hat. CI führt diese Prüfung aus.

Die Aufnahmen sind eingecheckt, damit eine UI-Änderung im Pull Request sichtbar
wird. Nach dem Merge baut GitHub Pages das Handbuch neu.
