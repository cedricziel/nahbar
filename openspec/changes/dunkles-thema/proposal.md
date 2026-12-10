# Proposal

## Why

`apps/app` kennt nur ein helles Thema. Wer abends die Planung prüft oder die Feld-App im Dunkeln vor der Haustür einer Kundin öffnet, wird geblendet, und Geräte im Dunkelmodus zeigen Nahbar als einzige helle Fläche. Cedric (Product Owner) wünscht ein dunkles Thema als eigene Änderung, getrennt vom Komponentenkatalog (`komponentenkatalog`, PR #658).

Ein Schalter in `MaterialApp` reicht nicht: Die Bildschirme lesen ihre Farben an 798 Stellen am Thema vorbei, nämlich 682 Verweise auf die festen Konstanten `NahbarColors.*`, 104 Material-Konstanten wie `Colors.white` (ohne `Colors.transparent`) und 12 Farbliterale `Color(0x…)`. Ein dunkles `ThemeData` allein ließe diese Stellen hell. Dazu kommt: Drei Farbpaare des hellen Themas verfehlen schon heute WCAG AA für Text (Bernstein auf `amberSoft` 4,30 : 1, Grün auf `greenSoft` 4,41 : 1, `muted` auf `sand` 4,37 : 1).

## What Changes

- `theme.dart` liefert neben dem hellen ein dunkles Thema aus denselben benannten Farbrollen. Beide Themen tragen alle Farbrollen der App, auch Status-, KPI-, Diagramm-, Tabellen-, Seitenleisten- und Planungsfarben.
- Statusfarben erreichen in beiden Themen WCAG AA: 4,5 : 1 für Text, 3 : 1 für Symbole, Balken und Rahmen. Die drei heute zu schwachen Paare im hellen Thema werden nachgeschärft.
- Jede Person wählt im Kontomenü „Darstellung: System, Hell oder Dunkel“. „System“ ist voreingestellt. Die Wahl gilt je Person und Gerät und wird nur auf dem Gerät gespeichert, nicht auf dem Server.
- PDFs (Leistungsnachweis und Vordruck, Rechnung, Mahnung, Fahrtkostennachweis), Druck und Exporte bleiben hell. Die Unterschriftsfläche bleibt dunkle Tinte auf hellem Grund. Diagramme folgen dem Thema.
- `design_system_lint_test.dart` zählt künftig neben Farbliteralen auch feste Farbkonstanten in Bildschirmen. Die Budgets sinken in Slices auf null.
- Ein Widget-Test rendert die Kernbildschirme im dunklen Thema bei 320 px und 1280 px und scheitert bei Überlauf oder unlesbarem Text.
- Der Komponentenkatalog zeigt „Dunkel“, sobald beide Änderungen gebaut sind.

Nicht-Ziele:

- Keine Speicherung der Darstellung auf dem Server, keine API-Änderung, keine Migration.
- Kein dunkles PDF, kein dunkler Druck, keine dunkle Unterschriftsfläche.
- Kein Hochkontrast-Thema und keine frei wählbaren Akzentfarben je Mandant.
- Keine automatische Umschaltung nach Uhrzeit oder Umgebungslicht; das übernimmt „System“ über das Betriebssystem.
- Keine Golden-Bildvergleiche als Pflicht.
- Die Planungstafel aus `auslastungsplanung` ist nicht auf `main`; ihre Ampelfarben bekommen ihre Werte in beiden Themen mit ihrem eigenen Bau, über die Farbrollen dieser Änderung.

## Capabilities

### New Capabilities

- `darstellung`: helles und dunkles Thema, Wahl der Darstellung, Kontrast, Ausnahmen für Dokumente und Unterschrift, Prüfung gegen Farben am Thema vorbei.

### Modified Capabilities

Keine. Die Feld-App (`feldapp`) ändert kein Verhalten; Slice 4 prüft sie im dunklen Thema.

## Impact

- **Frontend:** `apps/app/lib/theme.dart` (Farbrollen, dunkles Thema), `main.dart` (`darkTheme`, `themeMode`), Kontomenü in `screens/shell.dart`, Profil der Feld-App, Menü der Betreuungsansicht; Umstellung von 72 Dateien mit festen Farben in mehreren Slices.
- **Tests:** neue Regeln in `test/design_system_lint_test.dart`, Kontrasttest der Farbrollen, Rendertest der Kernbildschirme im dunklen Thema.
- **Skill:** `.claude/skills/ui-components/SKILL.md` nennt die Farbrollen statt `NahbarColors`.
- **Backend:** keine Änderung. PDFs entstehen in `apps/api/internal/pdf` und bleiben unverändert.
- **Deployment:** keine Änderung am Hive-Compose-Stack, keine Migration, kein neues Image; nur der Web-Build ändert sich.
- **Abhängigkeit:** `komponentenkatalog` bekommt „Dunkel“ im Thema-Addon, wenn beide gebaut sind.
