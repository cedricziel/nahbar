# Design

## Ort: eigene App `apps/widgetbook`

`apps/widgetbook` ist eine eigene Flutter-App mit `nahbar: {path: ../app}`. Sie importiert die Komponenten über `package:nahbar/…`.

- Das Produkt bleibt frei von Katalogcode und von der Abhängigkeit `widgetbook`; `apps/app/pubspec.yaml` ändert sich nicht.
- Ein Verzeichnis unter `apps/app/widgetbook/` läge im Paket der App. `flutter analyze` und das Lint-Plugin `tools/nahbar_lints` würden es mitprüfen, und `design_system_lint_test.dart` müsste es ausnehmen. Als Geschwister unter `apps/` bleibt die Grenze eindeutig.
- `apps/widgetbook/analysis_options.yaml` übernimmt die Regeln der App, damit Anwendungsfälle dieselben Lints erfüllen.

## Version

`widgetbook: 3.25.0` (veröffentlicht am 25.06.2026, aktuelle stabile Version; verlangt Dart ≥ 3.10 und Flutter ≥ 3.44, CI nutzt 3.50.1). Die 4.0-Linie ist noch Beta und bleibt außen vor. Die Version ist exakt gepinnt; Ein Eintrag `pub` für `/apps/widgetbook` in `.github/dependabot.yml` hebt sie wie die übrigen Pakete.

## Anwendungsfälle von Hand statt Generator

Die Anwendungsfälle stehen von Hand als Baum aus `WidgetbookFolder`, `WidgetbookComponent` und `WidgetbookUseCase` in Dart, ein Ordner je Heimatdatei des Inventars (`widgets.dart`, `filter_bar.dart`, `search_select.dart`, …).

Gründe gegen `widgetbook_annotation` mit `build_runner`:

- Der Generator braucht `build_runner` und eine erzeugte Datei, die bei jedem neuen Anwendungsfall neu entsteht. Die App nutzt bisher keine Codegenerierung; das wäre ein zweiter Werkzeugpfad nur für den Katalog.
- Der Vollständigkeitstest liest die registrierten Komponenten direkt aus dem Baum. Mit dem Generator müsste er zuerst die erzeugte Datei voraussetzen.
- Rund 30 Komponenten sind von Hand gut zu pflegen; der Generator spart erst bei deutlich mehr Komponenten Arbeit.
- `widgetbook_generator` ist 3.24.0, der Katalog 3.25.0; ein Generator müsste der Katalogversion folgen.

## Aufbau

```
apps/widgetbook/
  lib/main.dart             Widgetbook.material(directories: catalog, addons: …)
  lib/catalog.dart          List<WidgetbookNode> catalog – der ganze Baum
  lib/use_cases/<heimat>/   ein File je Komponente, z. B. kpi_card.dart
  lib/fixtures.dart         Zugriff auf demo_data.dart und feste Daten
  test/inventory_test.dart  Inventar gegen Katalog
  test/render_test.dart     jeder Anwendungsfall bei 320, 800 und 1280 px
  tool/check_build.sh       Build frei von API-Zielen und Demo-Zugang
```

- **Name im Katalog:** Der Name einer `WidgetbookComponent` ist der Bezeichner aus dem Inventar (`KpiCard`, `SearchSelect`, `confirmAction`). Anwendungsfälle heißen nach der Variante oder dem Zustand auf Deutsch, z. B. „Standard“, „mit Delta“, „Warnung“, „leer“, „Fehler“, „lädt“.
- **Daten:** aus `package:nahbar/demo_data.dart` (z. B. Anna Berger, Düsseldorf) oder festen Werten in `fixtures.dart`. Keine echten Personen. Anwendungsfälle rufen keine API auf; Komponenten, die `AppState` brauchen (`Avatar.photo`, `ExportButton`), bekommen einen Provider-Override mit Demo-Daten. Zeitpunkte stehen fest (z. B. `DateTime(2026, 12, 7)`), damit Wochen- und Monatsnavigation reproduzierbar rendern.
- **Funktionen ohne Widget** (`confirmAction`, `runApiAction`, `showNotice`): Der Anwendungsfall zeigt eine Schaltfläche, die die Funktion mit Demo-Text auslöst; `runApiAction` bekommt eine Aktion, die nach einer Sekunde gelingt oder scheitert.

## Addons

| Addon                | Einstellung                                                                                                                                                                                                                                                                                                                             |
| -------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `MaterialThemeAddon` | Themen aus `theme.dart`; heute nur „Hell“ (`buildNahbarTheme()`). Sobald `theme.dart` ein dunkles Thema hat, kommt „Dunkel“ hinzu.                                                                                                                                                                                                      |
| `ViewportAddon`      | „Schmal 320 px“ (320 × 640), „Mittel 800 px“ (800 × 800) und „Breit 1280 px“ (1280 × 800). 320 und 1280 sind die Breiten der Hausregel für Widget-Tests; 800 liegt zwischen den Umschaltpunkten der App bei 720 px (breites Layout) und 1000 px (Tabelle statt Karten) und zeigt den Zwischenzustand, der sonst nirgends getestet wird. |
| `TextScaleAddon`     | 1,0, 1,3 und 2,0.                                                                                                                                                                                                                                                                                                                       |
| `LocalizationAddon`  | nur `de_DE`, mit `GlobalMaterialLocalizations` usw. wie in `main.dart`.                                                                                                                                                                                                                                                                 |

Die Breite 600 px (`compactWidth`) und die Umbrüche bei 720 und 1000 px liegen zwischen den beiden Breiten; wer sie prüfen will, stellt im Viewport-Addon eine freie Breite ein.

## Vollständigkeit: Inventar gegen Katalog

`test/inventory_test.dart` liest `../../.claude/skills/ui-components/SKILL.md`, nimmt aus der Tabelle unter `## Inventory` jeden Bezeichner in Backticks aus der ersten Spalte und vergleicht ihn mit den Namen aller `WidgetbookComponent` in `catalog`.

- Fehlt ein Bezeichner im Katalog, schlägt der Test fehl und nennt ihn.
- Begleittypen ohne eigene Darstellung (`NahbarTableColumn`, `TimelineRow`, `TimelineBar`, `SollIstRow`) stehen in einer Ausnahmeliste im Test, jeweils mit der Komponente, die sie zeigt. Ein Eintrag der Ausnahmeliste, der nicht mehr im Inventar steht, lässt den Test ebenfalls scheitern, damit die Liste nicht veraltet.
- Eine Katalogkomponente ohne Inventareintrag schlägt fehl. So landet eine neue Komponente nicht nur im Katalog, sondern auch im Inventar.
- Jede Komponente braucht mindestens einen Anwendungsfall.

Die Quelle bleibt die Markdown-Tabelle des Skills: Sie ist das Inventar, das Agenten und Menschen lesen. Eine zweite Liste in Dart oder YAML wäre eine Kopie, die auseinanderlaufen kann. Der Test hängt vom Tabellenformat ab; ändert sich das Format, scheitert der Test laut statt stillschweigend nichts zu prüfen (mindestens 20 gefundene Bezeichner).

## Rendertest

`test/render_test.dart` läuft über alle Anwendungsfälle des Baums und pumpt jeden einmal bei 320 × 640, 800 × 800 und 1280 × 800 mit dem hellen Thema und `de_DE`. Der Test schlägt fehl bei einer Ausnahme beim Bauen oder Layouten, also auch bei einem Überlauf („A RenderFlex overflowed“). Er vergleicht keine Bilder. Anwendungsfälle mit Endlosanimation (`SoftProgress.loading`) laufen mit `pump(duration)` statt `pumpAndSettle`.

## CI

Neuer Job `widgetbook` in `.github/workflows/ci.yml`, parallel zum Job `flutter`, gleiche Flutter-Version 3.50.1:

```
cd apps/widgetbook
flutter pub get
flutter analyze --no-fatal-infos
flutter test
flutter build web --release --no-web-resources-cdn
```

Er baut mit denselben `--dart-define`-Werten wie `pages.yml` und ruft danach `tool/check_build.sh` auf. Der Job lädt kein Artefakt hoch; die Veröffentlichung macht der Handbuch-Workflow. Er hängt nicht am Job `docker` und bremst die Images nicht.

## Veröffentlichung im Handbuch unter `/widgetbook/`

Entscheidung von Cedric: Der Katalog erscheint als Teil des Handbuchs auf GitHub Pages, unter `https://cedricziel.github.io/nahbar/widgetbook/`.

- `.github/workflows/pages.yml` richtet Flutter 3.50.1 ein und baut den Katalog:
  `flutter build web --release --no-web-resources-cdn --base-href /nahbar/widgetbook/ --dart-define=API_URL=https://api.invalid/api/v1 --dart-define=OTEL=false`.
  Danach kopiert der Job `apps/widgetbook/build/web` nach `.handbook/site/widgetbook/`, bevor er das Pages-Artefakt hochlädt.
- Pull Requests beweisen nur, dass Handbuch und Katalog bauen; nur `main` veröffentlicht.
- Die Auslöser von `pages.yml` umfassen zusätzlich `apps/app/lib/**` und `apps/widgetbook/**`, damit der Katalog nach jeder Komponentenänderung neu erscheint.
- Das Handbuch bekommt den Navigationseintrag „Komponentenkatalog“ (in `nav()` von `scripts/handbook.py`) auf eine kurze Seite `komponentenkatalog.md`. Sie erklärt, wofür der Katalog da ist, wie man ihn lokal startet und dass jede neue Inventarkomponente im selben PR einen Anwendungsfall braucht, und verlinkt `widgetbook/`. MkDocs kennt `widgetbook/` nicht als Seite; der Link ist deshalb ein absoluter Pfad `/nahbar/widgetbook/`, damit `mkdocs build --strict` ihn nicht als fehlende Seite meldet.
- **Laufzeit:** Der Pages-Job dauert heute wenige Minuten bei `timeout-minutes: 10`. `flutter pub get` und der Web-Build des Katalogs kommen hinzu (im Job `flutter` etwa 3–5 Minuten). Slice 4 hebt das Limit des Build-Jobs auf 20 Minuten und cacht Flutter über `subosito/flutter-action` mit `cache: true`.

Verworfen, weil das öffentliche Handbuch schon existiert und keinen Deploy-Aufwand hat:

- ein Pfad `/katalog` im Web-Container auf Hive hinter Login: neues Verzeichnis im Image, nginx-Route und Deploy über die TrueNAS-App des Orchestrators, für einen Inhalt, der ohnehin öffentlich ist;
- nur ein CI-Artefakt: niemand lädt es herunter und entpackt es.

## Öffentliche Seite: keine API, keine Geheimnisse

Die Seite ist öffentlich. Daraus folgt:

- **Daten:** nur erfundene Daten aus `demo_data.dart` und `fixtures.dart`, keine echten Kunden- oder Mitarbeiternamen. Der Fixture-Test aus Slice 1 hält das fest.
- **Keine API:** Kein Anwendungsfall ruft die API auf. Komponenten mit `AppState` bekommen einen Override, dessen API-Client jeden Aufruf mit einem Fehler beantwortet; die Zustände „Fehler“ entstehen aus festen Fehlerobjekten, nicht aus Netzwerkfehlern. Der Rendertest installiert `HttpOverrides`, die jede Verbindung als Testfehler melden.
- **Kein API-Ziel im Build:** `widgets.dart` importiert `api_client.dart`, dessen Standard-Basis `/api/v1` ist. Der Katalog wird deshalb mit `API_URL=https://api.invalid/api/v1` gebaut (`.invalid` ist nach RFC 2606 nie auflösbar) und mit `OTEL=false`, damit keine Telemetrie gesendet wird. Ohne Anmeldung gibt es ohnehin kein Token.
- **Prüfung des Builds:** `apps/widgetbook/tool/check_build.sh` durchsucht `build/web` und schlägt fehl, wenn eine der folgenden Zeichenfolgen vorkommt: `58lab.org`, `localhost`, `127.0.0.1`, `demo1234`, `demo@matthias.de`, oder `/api/v1` ohne vorangestelltes `https://api.invalid`. Der Job `widgetbook` in CI und `pages.yml` rufen sie nach dem Build auf.
- **Keine Geheimnisse:** Der Build bekommt keine Secrets und keine weiteren `--dart-define`-Werte; `pages.yml` nutzt nur die Rechte `pages: write` und `id-token: write` wie bisher.

## Datenschutz

Der Katalog enthält keine Standort-, Rechnungs- oder Personendaten aus einem Mandanten. Er verbindet sich mit keiner API. Alle Namen, Adressen und Beträge stammen aus den synthetischen Demo-Daten.

## Hive

Keine Auswirkung auf den Compose-Stack: kein neuer Dienst, kein neues Image, keine Umgebungsvariable, keine nginx-Änderung, kein Deploy-Task für den Orchestrator.
