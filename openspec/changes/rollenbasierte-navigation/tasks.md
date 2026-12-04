# Tasks

## 1. Backend

- [x] 1.1 `GET /visits` und `GET /visits/{id}` für Kundenbenutzer auf eigene, veröffentlichte Einsätze begrenzen und Personaldaten kürzen; `TestRBACClientVisits` besteht
- [x] 1.2 Sicherheitssuite erwartet für Kunden nur eigene, veröffentlichte Einsätze; `go test -tags security ./internal/securitytest/` besteht

## 2. App

- [x] 2.1 Freigabeliste je Seite und Rolle anlegen, Menü und Router-Umleitung daraus ableiten; Widget-Tests je Rolle bestehen
- [x] 2.2 Anmeldung führt auf die Startseite der Rolle; Widget-Test besteht
- [x] 2.3 Seite „Meine Betreuung“ mit Terminen, Budget und Rechnungen; Widget-Test besteht, auch bei 320 px ohne Überlauf

## 3. Auslieferung

- [ ] 3.1 Mit dem Verify-Skill gegen eine Wegwerf-Instanz prüfen; `verify: all checks passed`
- [ ] 3.2 Auf Hive deployen; `https://nahbar.58lab.org` zeigt Kunden „Meine Betreuung“
