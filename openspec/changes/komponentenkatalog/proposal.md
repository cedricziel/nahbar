# Proposal

## Why

`apps/app` hat rund 30 gemeinsame Komponenten mit Varianten (Inventar im Skill `ui-components`). Sehen kann man sie nur in den Bildschirmen, in die sie eingebaut sind: Wer eine Variante von `KpiCard` oder einen Leerzustand prüfen will, muss die App mit passenden Daten an die richtige Stelle bringen. Dadurch entstehen Kopien statt Varianten, und eine Änderung an einer gemeinsamen Komponente zeigt ihre Wirkung auf die anderen Varianten erst spät. Cedric (Product Owner) wünscht einen Komponentenkatalog, in dem jede Komponente mit ihren Varianten und Zuständen einzeln sichtbar ist.

## What Changes

- Neue Flutter-App `apps/widgetbook` mit dem Paket `widgetbook`. Sie bindet `apps/app` als Pfadabhängigkeit ein; das Produkt enthält keinen Katalogcode.
- Jede Komponente des Inventars bekommt mindestens einen Anwendungsfall je dokumentierter Variante, dazu Leer-, Fehler- und Ladezustand, wo die Komponente sie hat. Alle Daten sind synthetisch und stammen aus `demo_data.dart` oder Testdaten der App.
- Der Katalog stellt das Thema aus `theme.dart`, die Breiten 320 px, 800 px und 1280 px, die Textgröße und die Sprache Deutsch ein.
- Ein Test in CI schlägt fehl, wenn eine Inventar-Komponente keinen Anwendungsfall hat. Ein zweiter Test rendert jeden Anwendungsfall je einmal bei 320 px, 800 px und 1280 px. Der Skill `ui-components` verlangt künftig einen Anwendungsfall im selben PR wie die neue oder geänderte Komponente.
- CI baut den Katalog für das Web. Der Handbuch-Workflow veröffentlicht ihn als Teil des Handbuchs auf GitHub Pages unter `/widgetbook/`, mit dem Navigationseintrag „Komponentenkatalog“ (Entscheidung von Cedric).
- Weil die Seite öffentlich ist, nutzt der Katalog nur erfundene Daten, ruft keine API auf und enthält keine Geheimnisse; eine Prüfung des Builds schlägt fehl, wenn er ein API-Ziel oder den Demo-Zugang enthält.

Nicht-Ziele:

- Kein Dunkelmodus. `theme.dart` definiert heute nur ein helles Thema; der Katalog bietet die Themen an, die `theme.dart` definiert, und erhält ein dunkles Thema erst mit einer eigenen Änderung.
- Keine Golden-Bildvergleiche. Der Rendertest prüft nur, dass jeder Anwendungsfall ohne Fehler und ohne Überlauf rendert.
- Keine ganzen Bildschirme im Katalog, nur die Komponenten des Inventars.
- Keine Auslieferung über Hive, kein Pfad im Web-Container und keine Anmeldung für den Katalog.
- Kein Widgetbook Cloud und kein Review-Dienst eines Dritten.
- Die Komponenten der Auslastungsplanung (`auslastungsplanung`) baut diese Änderung nicht; sie bekommen ihre Anwendungsfälle mit ihrem eigenen Bau.

## Capabilities

### New Capabilities

- `komponentenkatalog`: Katalog aller gemeinsamen Komponenten mit Varianten und Zuständen, Prüfung der Vollständigkeit und Veröffentlichung.

### Modified Capabilities

Keine.

## Impact

- **Frontend:** neue App `apps/widgetbook`; in `apps/app` keine Änderung außer gegebenenfalls Testdaten, die beide Apps nutzen.
- **CI:** neuer Job `widgetbook` (analyze, test, `flutter build web`) in `.github/workflows/ci.yml`; `.github/workflows/pages.yml` baut den Katalog mit, legt ihn unter `widgetbook/` ins Pages-Artefakt und braucht ein höheres Zeitlimit.
- **Handbuch:** Navigationseintrag und Seite „Komponentenkatalog“ aus `scripts/handbook.py`.
- **Skill:** `.claude/skills/ui-components/SKILL.md` erhält die Regel „Anwendungsfall im selben PR“.
- **Backend:** keine Änderung.
- **Deployment:** keine Änderung am Hive-Compose-Stack, keine Migration, kein neues Image.
