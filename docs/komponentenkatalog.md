# Komponentenkatalog

Der Komponentenkatalog zeigt jede gemeinsame Komponente der App mit ihren Varianten und Zuständen einzeln: Tabelle, Statistikkarte, Auswahlfelder, Filter, Plantafel und alles andere aus dem Inventar des Skills `ui-components`. Wer eine Variante prüfen will, muss die App nicht mit passenden Daten an die richtige Stelle bringen.

**[Komponentenkatalog öffnen](/nahbar/widgetbook/)** (`https://cedricziel.github.io/nahbar/widgetbook/`)

Im Katalog stellst du ein:

- die Breite: Schmal 320 px, Mittel 800 px, Breit 1280 px,
- die Textgröße von 1,0 bis 2,0,
- das Thema und die Sprache (Deutsch).

Der Katalog ist öffentlich. Er zeigt nur erfundene Daten, ruft keine API auf und sendet keine Telemetrie.

## Lokal starten

```sh
cd apps/widgetbook
flutter pub get
flutter run -d chrome
```

`flutter test` in `apps/widgetbook` prüft, dass jede Komponente des Inventars einen Anwendungsfall hat und jeder Anwendungsfall bei 320, 800 und 1280 px ohne Fehler und ohne Überlauf rendert.

## Neue Komponente, neuer Anwendungsfall

Jede neue oder geänderte Komponente des Inventars bekommt im selben Pull Request einen Anwendungsfall je Variante, dazu Leer-, Fehler- und Ladezustand, wo die Komponente sie hat:

1. Die Komponente steht im Inventar von `.claude/skills/ui-components/SKILL.md`.
2. Der Anwendungsfall steht in `apps/widgetbook/lib/use_cases/<Heimatdatei>/<komponente>.dart` und ist in `apps/widgetbook/lib/catalog.dart` eingetragen. Der Name der Komponente im Katalog ist der Bezeichner aus dem Inventar.
3. Die Daten stammen aus `demo_data.dart` oder `fixtures.dart`, nie von echten Personen.

CI vergleicht das Inventar mit dem Katalog und schlägt fehl, wenn eine Komponente ohne Anwendungsfall bleibt.
