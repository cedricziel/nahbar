# Tasks

## 1. Backend

- [x] 1.1 Migration für Kundenabwesenheiten (Kunde, Beginn, Ende, Grund) mit Mandantentrennung und Änderungsverlauf; Verifikation: Migrationstest und `TestEveryTenantTableIsTrackedOrExempt` bestehen
- [x] 1.2 Routen zum Erfassen, Ändern und Aufheben mit Prüfung von Zeitraum, Überschneidung und Umfang (höchstens sechs Monate); Verifikation: Integrationstests und Story-Test „Frau Meier ist im Krankenhaus“
- [x] 1.3 Aussetzen der Einsätze beim Erfassen und beim Anlegen neuer Einsätze, ohne Ausfall und ohne Abrechnung; Verifikation: Story-Tests „Einsätze werden ausgesetzt“, „Ausgesetzte Einsätze werden nicht abgerechnet“ und „Serie läuft in die Abwesenheit hinein“ ohne `pending`
- [ ] 1.4 Einsätze vom Erfassungstag bleiben unverändert und stehen in der Antwort als „noch zu entscheiden“; Verifikation: Story-Test „Einsatz am Erfassungstag“
- [x] 1.5 Hinweis je Betreuungskraft ohne Grund, nur für veröffentlichte Einsätze; setzt `hinweise-in-der-app` voraus; Verifikation: Story-Tests „Petra erfährt von den ausgesetzten Einsätzen“ und „Ausgesetzter Entwurf“
- [x] 1.6 Verkürzen und Aufheben geben nur die durch diese Abwesenheit ausgesetzten Einsätze frei, die noch bevorstehen und nicht in einem freigegebenen Monat liegen, und informieren die Betreuungskräfte einmal; Verifikation: Integrationstests zu „Frau Meier ist früher zurück“, „Abwesenheit aufheben“ und „Begonnener Einsatz und freigegebener Monat“
- [x] 1.7 Kundenabwesenheiten im Auskunfts- und Löschumfang (`datenschutz-betroffenenrechte`), samt Änderungsverlauf und Audit-Protokoll; Verifikation: Test der Datenauskunft und der Löschung, Test `TestEveryTrackedTableOfAPersonIsCoveredByTheirErasure`

## 2. App

- [x] 2.1 Abschnitt „Abwesenheiten“ im Kundendetail mit Erfassen, Ändern (auch Verkürzen) und Aufheben, Kennzeichen „ausgesetzt“ am Einsatz; Verifikation: Widget-Test bei 320 px und 1280 px

## 3. Verifikation und Auslieferung

- [ ] 3.1 `verify.sh --unit`, `flutter test` und `openspec validate --all` bestehen; `make score` zeigt S12 AK5 als erfüllt
- [ ] 3.2 Deploy auf Hive durch den Orchestrator und URL melden (https://nahbar.58lab.org)
