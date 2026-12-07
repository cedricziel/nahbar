# Handbuch

Das Handbuch wird vollständig aus dem Repository erzeugt:

```sh
python3 -m pip install -r docs/handbook/requirements.txt
make handbook            # .handbook/site/index.html
```

`make handbook` schreibt zuerst die Markdown-Seiten mit `scripts/handbook.py` und
baut sie dann mit MkDocs. Es liest Katalog, OpenSpec-Szenarien und Story-Tests,
also dieselben Quellen wie `make score`.

## Bilder zu den Stories

Jede Story hat ein Bild oder einen genannten Grund, warum sie keine Oberfläche
hat. Die Zuordnung steht in [`docs/stories/screenshots.yaml`](../stories/screenshots.yaml),
die Aufnahmen liegen in [`docs/screens/stories/`](../screens/stories/).

Neu aufnehmen, zum Beispiel nach einer UI-Änderung:

```sh
python3 -m pip install -r scripts/requirements-screens.txt
python3 -m playwright install chromium

# Web-App mit Demo-Daten irgendwo laufen lassen, z. B.:
cd apps/app && flutter build web --release --no-web-resources-cdn
python3 ../../scripts/serve_spa.py 8088 build/web

SCREENSHOTS_BASE_URL=http://127.0.0.1:8088 make screens
```

`make screens` nimmt alle Bilder neu auf; `--only S1 S13` beschränkt den Lauf.
`make screens-check` prüft ohne Browser, dass jede Story im Katalog entweder
ein Bild oder eine Begründung in der Zuordnung hat. CI führt diese Prüfung aus.

Die Aufnahmen sind eingecheckt, damit eine UI-Änderung im Pull Request sichtbar
wird. Nach dem Merge baut GitHub Pages das Handbuch neu.
