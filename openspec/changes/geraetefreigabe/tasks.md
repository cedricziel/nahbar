# Tasks

## 1. Backend

- [ ] 1.1 Migration für Geräte je Zugang und Einstellung „Freigabepflicht“ je Mandant (Standard aus); `go run ./cmd/migrate` besteht, Row-Level-Security-Test zeigt: kein Zugriff auf Geräte anderer Mandanten
- [ ] 1.2 Geräte-Kennung in Login und Token, Freigabeanfrage bei unbekanntem Gerät, erstes Gerät über den Einladungslink; Integrationstests für Anmeldung, wiederholte Anmeldung und ausgeschaltete Pflicht bestehen
- [ ] 1.3 Routen für Geräteliste, Freigeben, Ablehnen, Abmelden und Entfernen mit Berechtigung und Mandanten-Trennung; Integrationstests und Sicherheitssuite bestehen, Audit-Einträge vorhanden
- [ ] 1.4 Route zum Ein- und Ausschalten der Freigabepflicht mit `mandant.verwalten`; Integrationstest besteht
- [ ] 1.5 Abgemeldetes Gerät verliert Sitzungen, andere Geräte bleiben gültig; Integrationstest besteht

## 2. App

- [ ] 2.1 App erzeugt und speichert eine Geräte-Kennung und sendet sie bei der Anmeldung; Seite „Gerät wartet auf Freigabe“; Widget-Test besteht
- [ ] 2.2 „Benutzer & Zugänge“ zeigt Geräte und offene Anfragen, Freigabe mit Auswahl des abzumeldenden Geräts; Widget-Test besteht, auch bei 320 px

## 3. Story-Tests und Auslieferung

- [ ] 3.1 Story-Tests der Capability `geraetefreigabe` ohne `pending`; `make score` zeigt S18 AK1 bis AK3 erfüllt
- [ ] 3.2 Auf Hive deployen; `https://nahbar.58lab.org` zeigt die Geräteliste in „Benutzer & Zugänge“
