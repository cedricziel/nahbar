# Tasks

## 1. Backend

- [ ] 1.1 Migration `032`: `visits.status_reason`, `visits.short_notice`, `visits.correction_reason`, `visits.manual_entry`; Verifikation: Migrationstest und `TestEveryTenantTableIsTrackedOrExempt` bestehen
- [ ] 1.2 Berechtigung `einsaetze.korrigieren` im Katalog, Pflegedienstleitung erhält sie; Verifikation: Katalogtests
- [ ] 1.3 `POST /visits/{id}/cancel` für Absage und „nicht stattgefunden“; Verifikation: Integrationstest mit Statuswechsel, Grund, Audit-Eintrag und `403` für Betreuungskraft
- [ ] 1.4 `PUT /visits/{id}/actual-times` korrigiert Zeiten und schließt offene Einsätze ab; Verifikation: Integrationstest inklusive Abrechnungsvorschau
- [ ] 1.5 `POST /visits/manual` trägt einen Einsatz nach; Verifikation: Integrationstest, der den Einsatz anschließend abrechnet
- [ ] 1.6 Schutzregeln (`409` bei Rechnung, `400` bei unplausiblen Zeiten) mit deutschen Meldungen; Verifikation: Tests und `TestUserFacingErrorsHaveGermanMessages`
- [ ] 1.7 Leistungsnachweis markiert korrigierte und nachgetragene Einsätze; Verifikation: Test des PDF-Inhalts

## 2. App

- [x] 2.1 Aktionen „Zeiten korrigieren“, „Abgesagt“ und „Nicht stattgefunden“ im Einsatzdetail nur mit `einsaetze.korrigieren`; Verifikation: Widget-Test bei 320 px und 1280 px
- [x] 2.2 Dialog „Einsatz nachtragen“ aus dem Einsatzplan und der Befehlspalette; Verifikation: Widget-Test bei 320 px und 1280 px
- [x] 2.3 Kennzeichen „korrigiert“, „nachgetragen“, „abgesagt“ im Einsatzdetail; Verifikation: Widget-Test

## 3. Absage, Ausfall und Hinweis (Board-Story S12)

- [x] 3.1 Absagezeitpunkt, Absagender (`client` oder `service`) und Ausfall an `visits`; `POST /visits/{id}/cancel` verlangt sie bei `cancelled` und prüft Zukunft und Einsatzende; Verifikation: Story-Tests „Kunde sagt ab“, „Dienst sagt ab“, „Ohne Angabe, wer abgesagt hat“, „Absagezeitpunkt liegt in der Zukunft“ ohne `pending`
- [x] 3.2 Kurzfristig aus Absagezeitpunkt und Einsatztag ableiten, das Feld `shortNotice` der Anfrage entfällt; Verifikation: Story-Tests „Kundin sagt am Einsatztag ab“, „Dienst sagt am Einsatztag ab“, „Kundin sagt am Vortag ab“ ohne `pending`
- [x] 3.3 Abrechnung nimmt einen Ausfall mit 60 Minuten zum Preis des Einsatztags auf, Leistungsnachweis zeigt „Ausfall (1 Stunde)“; Verifikation: Story-Tests „Ausfall zählt eine Stunde auch bei kürzerem Einsatz“ und „Ausfall steht in der Rechnung“ ohne `pending`
- [x] 3.4 Hinweis an die Betreuungskraft bei Absage und Ausfall veröffentlichter Einsätze, ohne Grund im Text; setzt den Change `hinweise-in-der-app` voraus; Verifikation: Story-Tests „Petra erfährt von der Absage“ und „Absage eines Entwurfs“ ohne `pending`
- [x] 3.5 App: Absagedialog mit Zeitpunkt und Auswahl Kunde oder Dienst, Kennzeichen „Ausfall“; Verifikation: Widget-Test bei 320 px und 1280 px

## 4. Verifikation und Auslieferung

- [ ] 4.1 `verify.sh --unit`, `flutter test` und `openspec validate --all` bestehen
- [ ] 4.2 Deploy auf Hive durch den Orchestrator und URL melden (https://nahbar.58lab.org)
