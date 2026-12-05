# Tasks

## 1. Suchmaschine

- [x] 1.1 Normalisierung, Rangfolge, mehrere Begriffe, Trefferbereiche und stabile Reihenfolge; `flutter test test/palette_engine_test.dart` besteht
- [x] 1.2 Index mit mehreren tausend Einträgen antwortet auf eine Eingabe ohne spürbare Verzögerung; derselbe Test enthält eine Zeitgrenze

## 2. Palette

- [x] 2.1 Überlagerung mit Gruppen, Hervorhebung, Tastaturbedienung und Beschriftung; `flutter test test/palette_test.dart` besteht
- [x] 2.2 Tastenkürzel ⌘K, Strg+K und „/“ auf Büro- und Detailseiten; Kopfzeilen-Feld und Such-Symbol öffnen die Palette; `flutter test test/palette_shortcuts_test.dart` besteht

## 3. Befehle

- [x] 3.1 Seiten und Aktionen je Rolle, Präfixe „>“, „@“, „#“; `flutter test test/palette_commands_test.dart` besteht

## 4. Kontextaktionen und Zuletzt geöffnet

- [x] 4.1 Kontextaktionen mit → und Tab; `flutter test test/palette_actions_test.dart` besteht
- [x] 4.2 Zuletzt geöffnet je Nutzer:in, bei Abmeldung gelöscht; `flutter test test/palette_recents_test.dart` besteht

## 5. Intelligente Anfragen

- [x] 5.1 Datumsangaben und Statuswörter; `flutter test test/palette_smart_test.dart` besteht

## 6. Auslieferung

- [x] 6.1 Mit dem Verify-Skill (`--web`) gegen eine Wegwerf-Instanz prüfen; `verify: all checks passed`
- [ ] 6.2 Auf Hive deployen; `https://nahbar.58lab.org` öffnet mit Strg+K die Palette und findet eine Rechnung nach Nummer
