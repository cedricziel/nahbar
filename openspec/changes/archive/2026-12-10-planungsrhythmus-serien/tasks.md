# Tasks

Jeder Test entsteht zuerst rot und wird mit dem Verhalten grün.

## 1. Backend

- [x] 1.1 Migration für die Musterfelder an `assignments` mit Bestandsübernahme (`weekly`, `weekdays = ARRAY[weekday]`) und CHECK der Kombinationen; Verifikation: Migrationstest, der eine wöchentliche und eine 14-tägige Serie vor und nach der Migration vergleicht („Bestehende Serien bleiben wöchentlich“, „Bestehende 14-tägige Serie bleibt jede 2. Woche“)
- [x] 1.2 `seriesRunsOn` für alle Muster und „Nicht an Feiertagen“ mit den NRW-Feiertagen; Verifikation: tabellengetriebener Unit-Test in `series_rhythm_test.go` mit den Daten aller Szenarien aus „Wöchentliches Muster“, „Tägliches Muster“, „Monatliches Muster“ und „Nicht an Feiertagen“
- [x] 1.3 Anlegen und Ändern von Serien mit Muster, Validierung und deutschen Meldungen („Muster ohne Wochentag“, „Option bei Feiertagsmustern“); Verifikation: API-Integrationstests
- [x] 1.4 Besuchserzeugung und Wochenansicht nach `seriesRunsOn`, SQL-Parität entfernen; Verifikation: Journey-Test `apps/api/internal/e2etest/journey_planungsrhythmus_test.go` mit „Zwei Wochentage in einer Serie“, „Jede dritte Woche“, „Jeden dritten Tag“, „Ostermontag fällt aus“ und „Jeden ersten Montag“; die Tests aus `journey_serienimport_14_taegig_test.go` bleiben grün
- [x] 1.5 Konfliktprüfung Tag für Tag im Prüfzeitraum, Meldung mit dem ersten gemeinsamen Tag, auch im Serienimport; Verifikation: Integrationstests „Konflikt am gemeinsamen Tag“, „Abwechselnde Wochen ohne Konflikt“, „Urlaub nur an Tagen der Serie“ und die bestehenden Konflikttests der 14-tägigen Serien
- [x] 1.6 Wochenstunden und Auslastung nach Muster, Doppelbesetzung und Vertretung; Verifikation: Integrationstests „Wochenstunden mit Werktagsmuster“, „Doppelbesetzung mit täglichem Muster“, „Vertretung eines Besuchs im Muster“; `journey_doppelbesetzung_test.go` bleibt grün
- [x] 1.7 Teilen ab einem Datum übernimmt das Muster, „jeden N. Tag“ zählt ab dem neuen Beginn; Verifikation: Integrationstest „Von Werktagen auf drei Tage umstellen“

## 2. App

- [x] 2.1 Musterwähler im Serien-Dialog mit Vorschau der nächsten fünf Termine und dem Schalter „Nicht an Feiertagen“; Verifikation: Widget-Test „Vorschau der nächsten Termine“ bei 320 px und 1280 px
- [x] 2.2 Kurztext des Musters an der Serie im Dienstplan; Verifikation: Widget-Test „Kurztext im Dienstplan“ für alle Kurztexte der Requirement „Muster in der Oberfläche“

## 3. Verifikation und Auslieferung

- [x] 3.1 `verify`-Skill (Security-, E2E- und Story-Suite), `flutter analyze --no-fatal-infos`, `flutter test` und `openspec validate --all` bestehen; `make score` zeigt keinen Rückgang
- [x] 3.2 Deploy auf Hive durch den Orchestrator und URL melden (https://nahbar.58lab.org) — deployt fcb01ff6 (Job 8566)
