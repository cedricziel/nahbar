# Nahbar Komponentenkatalog

Widgetbook mit allen gemeinsamen Komponenten von `apps/app`, ihren Varianten
und Zuständen. Die Anwendungsfälle stehen von Hand in `lib/use_cases/`, ein
Ordner je Heimatdatei des Inventars im Skill `ui-components`.

```sh
cd apps/widgetbook
flutter pub get
flutter run -d chrome      # Katalog starten
flutter test               # Vollständigkeit und Rendern bei 320, 800 und 1280 px
```

Der Katalog ist öffentlich (<https://cedricziel.github.io/nahbar/widgetbook/>):
nur erfundene Daten aus `demo_data.dart` und `fixtures.dart`, keine API.
Spezifikation: `openspec/changes/komponentenkatalog/`.
