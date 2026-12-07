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

Jede Story zeigt ihre Aufnahmen in der Reihenfolge des Ablaufs. Die Galerie
zeigt das erste Bild und die Anzahl. In einem Ablauf erscheint pro Story die
letzte Aufnahme. Stories ohne Oberfläche nennen den Grund.

Die Aufnahmen stehen in [`docs/stories/screenshots.yaml`](../stories/screenshots.yaml).
Unter `shots` bekommt jedes Bild eine `caption` und bei Bedarf eine
`click`-Liste. Ein Eintrag ist ein sichtbarer Text oder eine Auswahl über
`role` und `name`. Mit `exact: false` reicht ein Teil des Namens.
Klicks bauen auf dem Zustand der vorigen Aufnahme auf. `scroll` verschiebt
den Bildausschnitt vor den Klicks um die angegebene Pixelzahl.

Für Datumsangaben in `query` stehen `{today}`, `{monday}`, `{current_month}`
und `{last_workday}` (der vorige Werktag von Montag bis Freitag) zur Verfügung.

Eine Sequenz für S1 erzeugt `s1-1.png`, `s1-2.png` und so weiter unter
[`docs/screens/stories/`](../screens/stories/). Einträge mit `caption` direkt
unter der Story behalten den bisherigen Namen wie `s2.png`.

### Aufnahmen erneuern

Starte den Verify-Harness für alle Stories mit `login`. Er baut die App
gegen eine lokale, geseedete Wegwerf-API. `login: true` meldet das Bürokonto
an. Für andere Rollen steht die E-Mail-Adresse des Demokontos im Manifest.
S3 startet einen Arbeitstag in den Demo-Daten und benötigt für jede
Neuaufnahme eine frische Instanz.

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

Führe `make screens` im Repository-Wurzelverzeichnis aus, um alle Bilder neu
aufzunehmen. Für einzelne Stories verwende
`python3 scripts/screenshots.py --base-url <Web-URL> --only S1 S13`.
`make screens-check` prüft ohne Browser jede im Manifest erwartete Bilddatei
und die Abdeckung des Katalogs. CI führt diese Prüfung aus.

Die Aufnahmen sind eingecheckt, damit eine UI-Änderung im Pull Request sichtbar
wird. Nach dem Merge baut GitHub Pages das Handbuch neu.
