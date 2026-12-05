# Tasks

## 1. Betriebsbefehl

- [x] 1.1 `cmd/tenant` mit `create`, `list`, `admin-reset` und `edit`; Go-Tests gegen die Wegwerf-Datenbank aus `verify.sh --unit` bestehen
- [x] 1.2 `PUBLIC_BASE_URL` für den Dienst `migrate` im Hive-Compose; `deploy/hive/test/compose-env.sh` besteht

## 2. Stammdaten in der App

- [x] 2.1 Migration mit Spaltenrechten und `PUT /tenant/profile` mit `mandant.verwalten`; Integrationstest mit Änderungsprotokoll und Routentabelle bestehen
- [x] 2.2 Karte „Stammdaten des Trägers“ in den Einstellungen; Widget-Test bei 320 px und 1280 px besteht

## 3. Dokumentation und Auslieferung

- [x] 3.1 Betriebshandbuch und Hive-README beschreiben `/app/tenant` statt des SQL-Rezepts; Beispiele mit `docker compose -p ix-matthias` geprüft gegen die Compose-Datei
- [ ] 3.2 Auf Hive deployen; `https://nahbar.58lab.org` zeigt die Karte „Stammdaten des Trägers“
