# Tasks

Jede Slice ist ein eigener PR unter etwa 500 Zeilen. Tests werden zuerst rot geschrieben und laufen in CI. Keine bestehende Anforderung ändert ihr Verhalten; Story-Tests (`**Story:**`) gibt es nicht, weil keine Board-Story den Katalog verlangt.

Abhängigkeit: Die Komponenten aus `auslastungsplanung` (`PlanningBoard`, `DemandCard`, die Ampel-Zelle für Plus/Minus und die Hervorhebung von Vorschlägen) bekommen ihre Anwendungsfälle in den PRs, die sie bauen. Ab Slice 3 erzwingt die Vollständigkeitsprüfung das; diese Änderung baut sie nicht.

## 1. Gerüst, Addons und erste Komponenten

- [x] 1.1 `apps/widgetbook` mit `widgetbook: 3.25.0`, Pfadabhängigkeit auf `../app`, `analysis_options.yaml` der App und `.gitignore` für `build/`; Eintrag `pub` für `/apps/widgetbook` in `.github/dependabot.yml`; Verifikation: `flutter pub get` und `flutter analyze --no-fatal-infos` in `apps/widgetbook` bestehen, `apps/app/pubspec.yaml` ist unverändert
- [x] 1.2 Addons: Thema aus `buildNahbarTheme()`, Breiten „Schmal 320 px“, „Mittel 800 px“ und „Breit 1280 px“, Textgröße 1,0/1,3/2,0, Sprache `de_DE`; Verifikation: Widget-Test pumpt den Katalog und findet die vier Addons mit diesen Werten
- [x] 1.3 `fixtures.dart` mit festen Daten (Stichtag 07.12.2026) und Zugriff auf `demo_data.dart`; Verifikation: Test prüft, dass kein Fixture-Name außerhalb der Demo-Daten vorkommt
- [x] 1.4 Anwendungsfälle für `PageHeader`, `SectionCard`, `KpiCard` (Standard, mit Delta, mit Fußnote, Warnung, als Link), `StatusChip`/`CareLevelChip`/`InvoiceStatusChip` (alle benannten Varianten) und `EmptyState`/`LoadError`/`WarningNotice`; Verifikation: `flutter build web --release --no-web-resources-cdn` in `apps/widgetbook` besteht, lokal geöffnet zeigt der Katalog die Szenarien „Varianten von KpiCard“ und „Große Schrift“

## 2. Übriges Inventar

Kann bei Bedarf in 2a (`widgets.dart`) und 2b (übrige Heimatdateien) geteilt werden, um unter 500 Zeilen zu bleiben.

- [ ] 2.1 `widgets.dart`: `ResponsiveTable`, `Cell`, `MobileCard`, `SoftProgress` (Prozent, `loading`, Höhe 2), `Avatar` (Initialen, `photo` lädt, scheitert, fehlt), `InfoRow` (mit `trailing`), `EntryCard`, `PullToRefresh`, `SwipeSwitcher`, `ExportButton`, `confirmAction`, `runApiAction` (gelingt, scheitert), `showNotice` (Erfolg, Fehler, Info, mit Rückgängig, mit Warnungen), `SuggestionDetails`; Verifikation: Szenario „Demo-Daten“ und „Ohne API“ als Widget-Test
- [ ] 2.2 `nahbar_table.dart`: `NahbarTable` mit Daten, Spaltengruppen, Filter-Chips, Summenzeile, leer, Fehler, lädt; Verifikation: Szenarien „Zustände der Tabelle“ und „Schmale Breite“ als Widget-Test
- [ ] 2.3 `search_select.dart`, `date_time_fields.dart`, `series_rhythm_fields.dart`: `SearchSelect`, `MultiSearchSelect` (mit nicht mehr angebotenem Wert), `DateField` (Standard, `clearable`, `typed`), `TimeField` (Standard, `clearable`), `SeriesRhythmFields` (wöchentlich, 14-tägig); Verifikation: Szenario „Deutsches Datum“ als Widget-Test
- [ ] 2.4 `filter_bar.dart`, `day_timeline.dart`, `day_review_table.dart`, `year_planner.dart`: `MonthStepper`, `WeekStepper`, `WeekPairStepper`, `UtilizationViewSwitch`, `FilterDropdown`, `FilterSearchSelect`, `DayTimeline` (mit allen Markierungen), `SollIstTable` (mit Abweichung über 30 Minuten), `YearPlanner` (mit U/K/S und offenem Antrag); Verifikation: `flutter build web` in `apps/widgetbook` besteht und jede Inventarzeile hat einen Eintrag im Katalog (manueller Abgleich, bis Slice 3 ihn automatisiert)

## 3. Prüfung in CI

- [ ] 3.1 `test/inventory_test.dart`: Inventar aus `.claude/skills/ui-components/SKILL.md` gegen Katalog, Ausnahmeliste für `NahbarTableColumn`, `TimelineRow`, `TimelineBar`, `SollIstRow`, Mindestzahl 20; Verifikation: Szenarien „Neue Komponente ohne Anwendungsfall“, „Komponente nur im Katalog“, „Begleittyp“ und „Inventar nicht lesbar“ als Tests mit präparierten Inventartexten
- [ ] 3.2 `test/render_test.dart`: jeder Anwendungsfall bei 320 × 640, 800 × 800 und 1280 × 800, Fehler und Überlauf lassen ihn scheitern; Verifikation: ein absichtlich überlaufender Anwendungsfall lässt den Test lokal scheitern (nicht committet), alle echten bestehen
- [ ] 3.3 Job `widgetbook` in `.github/workflows/ci.yml` (Flutter 3.50.1, analyze, test, `flutter build web --release --no-web-resources-cdn --dart-define=API_URL=https://api.invalid/api/v1 --dart-define=OTEL=false`); Verifikation: der Job läuft im PR grün und scheitert in einem Probe-Commit ohne Anwendungsfall für eine Inventarkomponente
- [ ] 3.4 Regel im Skill `ui-components`: Jede neue oder geänderte Inventarkomponente braucht im selben PR einen Anwendungsfall je Variante in `apps/widgetbook`; Eintrag in der Review-Checkliste; Verifikation: der Skill nennt Pfad, Startbefehl `cd apps/widgetbook && flutter run -d chrome` und Regel, `openspec validate --all` besteht

## 4. Veröffentlichung im Handbuch

Entscheidung von Cedric: Der Katalog ist Teil des öffentlichen Handbuchs auf GitHub Pages. Kein Hive-Deploy.

- [ ] 4.1 `apps/widgetbook/tool/check_build.sh` (verbotene Zeichenfolgen `58lab.org`, `localhost`, `127.0.0.1`, `demo1234`, `demo@matthias.de`, `/api/v1` ohne `https://api.invalid`), aufgerufen im Job `widgetbook` nach `flutter build web … --dart-define=API_URL=https://api.invalid/api/v1 --dart-define=OTEL=false`; `HttpOverrides` im Rendertest, die jede Verbindung als Fehler melden; Verifikation: Szenarien „API-Adresse im Build“, „Demo-Zugang im Build“ (lokale Probe-Builds, nicht committet) und „Netzwerkzugriff im Anwendungsfall“ (Test) scheitern wie beschrieben, der echte Build besteht
- [ ] 4.2 `.github/workflows/pages.yml`: Flutter 3.50.1 mit Cache einrichten, Katalog mit `--base-href /nahbar/widgetbook/` und denselben `--dart-define`-Werten bauen, `check_build.sh` ausführen, nach `.handbook/site/widgetbook/` kopieren; Auslöser um `apps/app/lib/**` und `apps/widgetbook/**` erweitern; `timeout-minutes` des Build-Jobs von 10 auf 20 heben, weil `flutter pub get` und der Web-Build einige Minuten dazubringen; Verifikation: der PR-Lauf baut beides innerhalb des Limits ohne Deploy, das Artefakt eines Laufs über `workflow_dispatch` enthält `widgetbook/index.html`
- [ ] 4.3 Seite `komponentenkatalog.md` und Navigationseintrag „Komponentenkatalog“ in `scripts/handbook.py` (Zweck, `cd apps/widgetbook && flutter run -d chrome`, Regel „neue Komponente, neuer Anwendungsfall“, Link `/nahbar/widgetbook/`); Verifikation: `make handbook` erzeugt Seite und Eintrag, `mkdocs build --strict` besteht
- [ ] 4.4 Nach dem Merge URL melden; Verifikation: `https://cedricziel.github.io/nahbar/widgetbook/` öffnet ohne Anmeldung und zeigt `KpiCard` mit allen Varianten; die Netzwerkansicht des Browsers zeigt beim Durchklicken nur Anfragen an `cedricziel.github.io` (Szenario „Keine Telemetrie“)
