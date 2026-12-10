# Tasks

Jede Task beginnt mit einem roten Test; erst danach folgt der Code.

## 1. Backend

- [x] 1.1 Fortschreibung der Serien bis 31.12. mit Rhythmus, Serienende, angelegten Einsätzen und Kundenabwesenheiten, aus derselben Regel wie das Anlegen der Einsätze; Verifikation: Unit-Tests „Serie ohne angelegte Einsätze“, „Serie endet vor Jahresende“, „Abwesenheit im Plan“ und ein 14-tägiger Fall
- [x] 1.2 Prognose aus Verbrauch, erbrachten nicht abgerechneten und geplanten Einsätzen mit Tag der Erschöpfung; Verifikation: Integrationstests „Plan reicht bis Jahresende“, „Plan erschöpft das Budget“, „Erbrachte, noch nicht abgerechnete Einsätze“, „Privat abgerechnete und abgesagte Einsätze“
- [x] 1.3 Prognose im Jahresüberblick und in der Budgetliste, ohne Prognose für Kundenzugang und vergangene Jahre; Verifikation: Integrationstests „Kundin sieht keine Prognose“ und „Vergangenes Jahr“
- [x] 1.4 Journey-Test in `apps/api/internal/e2etest`: Kunde mit Serie anlegen, eine Woche anlegen, Prognose und Erschöpfungsdatum abrufen, Serie kürzen, neue Prognose prüfen

## 2. App

- [x] 2.1 Budgetkarte auf der Kundenseite als Variante von `KpiCard` mit Prognose und Warnung; Verifikation: Widget-Tests „Warnung auf der Kundenseite“ und „Ausreichendes Budget“ bei 320 px und 1280 px
- [x] 2.2 Spalten „Prognose Jahresende“ und „ausgeschöpft am“, Filter, Summenzeile und Export in der gemeinsamen Tabelle der Budgetsteuerung; Verifikation: Widget-Test „Engpässe finden“

## 3. Verifikation und Auslieferung

- [x] 3.1 `verify.sh --unit`, `flutter test`, `flutter analyze --no-fatal-infos` und `openspec validate --all` bestehen; `make score` sinkt nicht
- [x] 3.2 Deploy auf Hive durch den Orchestrator und URL melden (https://nahbar.58lab.org) — deployt fcb01ff6 (Job 8566)
