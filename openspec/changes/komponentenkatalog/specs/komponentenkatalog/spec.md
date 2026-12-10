# Spec Delta

## Purpose

Jede gemeinsame Komponente der App ist mit ihren Varianten und Zuständen einzeln sichtbar, ohne die App mit passenden Daten an die richtige Stelle zu bringen.

## ADDED Requirements

### Requirement: Katalog getrennt vom Produkt

Der Komponentenkatalog SHALL eine eigene Anwendung sein, die die Komponenten der App einbindet. Die ausgelieferte App MUST weder Code noch Abhängigkeiten des Katalogs enthalten.

#### Scenario: Produkt ohne Katalog

- **WHEN** CI die App für das Web-Image baut
- **THEN** enthalten die Abhängigkeiten der App kein Katalogpaket und der Build keinen Anwendungsfall des Katalogs

#### Scenario: Komponente aus der App

- **WHEN** eine Entwicklerin `KpiCard` in der App ändert und den Katalog neu startet
- **THEN** zeigt der Katalog die geänderte `KpiCard`, ohne dass sie Code in den Katalog kopiert

### Requirement: Jede Variante und jeder Zustand

Der Katalog SHALL für jede Komponente im Inventar des Skills `ui-components` mindestens einen Anwendungsfall je dokumentierter Variante zeigen. Hat eine Komponente einen Leer-, Fehler- oder Ladezustand, MUST der Katalog ihn als eigenen Anwendungsfall zeigen. Anwendungsfälle MUST deutsche, synthetische Demo-Daten nutzen und dürfen keine echten Namen von Kunden oder Mitarbeitenden enthalten. Sie MUST ohne Verbindung zur API rendern.

#### Scenario: Varianten von KpiCard

- **WHEN** jemand im Katalog die Komponente `KpiCard` öffnet
- **THEN** findet er die Anwendungsfälle „Standard“, „mit Delta“, „mit Fußnote“, „Warnung“ und „als Link“

#### Scenario: Zustände der Tabelle

- **WHEN** jemand im Katalog die Komponente `NahbarTable` öffnet
- **THEN** findet er neben Daten mit Summenzeile die Anwendungsfälle „leer“, „Fehler“ und „lädt“

#### Scenario: Demo-Daten

- **WHEN** der Anwendungsfall „Standard“ von `MobileCard` rendert
- **THEN** zeigt er eine Person aus den Demo-Daten wie „Anna Berger, Düsseldorf“

#### Scenario: Ohne API

- **WHEN** der Katalog ohne laufende API geöffnet wird
- **THEN** rendern alle Anwendungsfälle und keiner zeigt einen Verbindungsfehler, außer dem Anwendungsfall „Fehler“ von `LoadError`

### Requirement: Darstellung einstellen

Der Katalog SHALL jeden Anwendungsfall mit den Themen aus `theme.dart`, in den Breiten 320 px, 800 px und 1280 px, mit wählbarer Textgröße von 1,0 bis 2,0 und in der Sprache Deutsch zeigen. Datums- und Zahlformate MUST deutsch sein.

#### Scenario: Schmale Breite

- **WHEN** jemand für `NahbarTable` die Breite „Schmal 320 px“ wählt
- **THEN** zeigt der Katalog die Zeilen als `MobileCard` mit Summe und Export

#### Scenario: Große Schrift

- **WHEN** jemand für `PageHeader` die Textgröße 2,0 wählt
- **THEN** zeigt der Katalog Titel und Aktionen in doppelter Größe ohne abgeschnittenen Text

#### Scenario: Deutsches Datum

- **WHEN** der Anwendungsfall „Standard“ von `DateField` rendert
- **THEN** zeigt das Feld das Datum im Format „07.12.2026“

### Requirement: Vollständigkeit wird geprüft

CI SHALL das Inventar des Skills `ui-components` mit den Komponenten des Katalogs vergleichen. Steht eine Komponente im Inventar und nicht im Katalog, MUST die Prüfung scheitern und die Komponente nennen. Steht eine Komponente im Katalog und nicht im Inventar, MUST die Prüfung ebenfalls scheitern. Begleittypen ohne eigene Darstellung DÜRFEN nur mit Nennung der Komponente, die sie zeigt, ausgenommen sein.

#### Scenario: Neue Komponente ohne Anwendungsfall

- **WHEN** ein PR `WeekPairStepper` ins Inventar aufnimmt, aber keinen Anwendungsfall anlegt
- **THEN** scheitert die Prüfung mit der Meldung, dass `WeekPairStepper` im Katalog fehlt

#### Scenario: Komponente nur im Katalog

- **WHEN** ein PR eine Komponente `StundenBalken` in den Katalog legt, ohne sie ins Inventar aufzunehmen
- **THEN** scheitert die Prüfung mit der Meldung, dass `StundenBalken` im Inventar fehlt

#### Scenario: Begleittyp

- **WHEN** das Inventar `NahbarTableColumn` neben `NahbarTable` nennt
- **THEN** besteht die Prüfung, weil `NahbarTableColumn` als von `NahbarTable` gezeigt ausgenommen ist

#### Scenario: Inventar nicht lesbar

- **WHEN** die Prüfung im Inventar weniger als 20 Komponenten findet
- **THEN** scheitert sie mit dem Hinweis, dass das Tabellenformat des Inventars nicht erkannt wurde

### Requirement: Jeder Anwendungsfall rendert

CI SHALL jeden Anwendungsfall des Katalogs je einmal bei 320 px, 800 px und 1280 px Breite rendern. Wirft ein Anwendungsfall beim Bauen oder Layouten einen Fehler oder läuft sein Inhalt über, MUST CI scheitern und den Anwendungsfall nennen. CI MUST den Katalog außerdem für das Web bauen.

#### Scenario: Überlauf bei 320 px

- **WHEN** eine Änderung an `PageHeader` den Titel bei 320 px über den Rand schiebt
- **THEN** scheitert CI mit dem Namen des betroffenen Anwendungsfalls von `PageHeader` und der Breite 320 px

#### Scenario: Katalog baut nicht

- **WHEN** eine Änderung einen Parameter von `KpiCard` umbenennt, den ein Anwendungsfall nutzt
- **THEN** scheitert der Web-Build des Katalogs in CI

### Requirement: Katalog im Handbuch

Nach jedem Merge auf `main`, der Komponenten oder den Katalog ändert, SHALL der gebaute Katalog als Teil des Handbuchs unter `https://cedricziel.github.io/nahbar/widgetbook/` erreichbar sein. Pull Requests SHALL nur prüfen, dass er baut, und MUST nichts veröffentlichen. Der Betrieb auf Hive MUST unverändert bleiben.

#### Scenario: Katalog nach Merge

- **WHEN** ein PR mit einer geänderten `KpiCard` auf `main` gemergt ist und der Handbuch-Workflow durchgelaufen ist
- **THEN** zeigt `https://cedricziel.github.io/nahbar/widgetbook/` die geänderte `KpiCard`

#### Scenario: Pull Request veröffentlicht nicht

- **WHEN** der Handbuch-Workflow für einen Pull Request läuft, der `apps/widgetbook` ändert
- **THEN** baut er Handbuch und Katalog, und die öffentliche Seite bleibt auf dem Stand von `main`

#### Scenario: Hive unberührt

- **WHEN** der Orchestrator nach dieser Änderung auf Hive deployt
- **THEN** ist kein neuer Dienst, kein neues Image und keine neue Umgebungsvariable nötig

### Requirement: Komponentenkatalog in der Navigation des Handbuchs

Die Navigation des Handbuchs SHALL einen Eintrag „Komponentenkatalog“ haben. Er MUST auf eine Seite führen, die Zweck und lokalen Start des Katalogs sowie die Regel „neue Komponente, neuer Anwendungsfall“ erklärt und den Katalog verlinkt.

#### Scenario: Eintrag in der Navigation

- **WHEN** jemand im Handbuch „Komponentenkatalog“ wählt
- **THEN** erklärt eine Seite den Katalog und die Regel für neue Komponenten und führt ein Link zu `https://cedricziel.github.io/nahbar/widgetbook/`

### Requirement: Öffentlicher Katalog ohne API und Geheimnisse

Weil die Seite öffentlich ist, MUST der Katalog ausschließlich erfundene Daten zeigen und darf keine echten Namen von Kunden oder Mitarbeitenden enthalten. Er MUST ohne API und ohne Telemetrie laufen und darf keine Geheimnisse, keine Zugangsdaten und keine Adresse einer echten API enthalten. CI SHALL den gebauten Katalog darauf prüfen und scheitern, wenn er die Adresse einer Instanz, eine lokale API-Adresse, die Standard-Basis der API oder den Demo-Zugang enthält.

#### Scenario: API-Adresse im Build

- **WHEN** ein PR den Katalog so baut, dass `/api/v1` als erreichbare API-Basis im Build steht
- **THEN** scheitert die Prüfung des Builds und nennt die gefundene Zeichenfolge

#### Scenario: Demo-Zugang im Build

- **WHEN** ein Anwendungsfall den Anmeldebildschirm mit Demo-Zugang einbindet und damit `demo1234` in den Build bringt
- **THEN** scheitert die Prüfung des Builds

#### Scenario: Netzwerkzugriff im Anwendungsfall

- **WHEN** ein Anwendungsfall beim Rendern eine HTTP-Verbindung öffnet
- **THEN** scheitert der Rendertest mit dem Namen des Anwendungsfalls

#### Scenario: Keine Telemetrie

- **WHEN** jemand den veröffentlichten Katalog öffnet und durch alle Anwendungsfälle klickt
- **THEN** sendet die Seite keine Anfrage an einen anderen Host als `cedricziel.github.io`
