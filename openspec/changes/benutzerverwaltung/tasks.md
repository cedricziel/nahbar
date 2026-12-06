# Tasks

## 1. Backend

- [x] 1.1 Migrationen `014_user_management.sql` (RLS für `users`, Sitzungsversion) und `015_password_links.sql` (Link-Tabelle); `go run ./cmd/migrate` besteht
- [x] 1.2 Gesperrte und ausgetretene Benutzer abweisen, Tokens per Sitzungsversion widerrufen; Integrationstests bestehen
- [x] 1.3 Zugänge anlegen, auflisten, sperren, entsperren und Rolle ändern mit Rollengrenzen für `pdl`; Integrationstests bestehen
- [x] 1.4 Einladungs- und Reset-Links, öffentliches Festlegen des Passworts mit Ratenbegrenzung; Integrationstests bestehen
- [x] 1.5 Eigenes Passwort ändern mit Passwortregeln; Integrationstests bestehen
- [x] 1.6 Neue Routen in der Sicherheits-Routentabelle; Sicherheitssuite und E2E-Lauf gegen eine lokale API bestehen

## 2. App

- [x] 2.1 Seite „Benutzer & Zugänge“ für `office` und `pdl`; Widget-Test besteht, auch bei 320 px
- [x] 2.2 Dialog mit einmaligem Link und Kopieren-Schaltfläche; Widget-Test besteht
- [x] 2.3 Seite „Passwort festlegen“ für den Link; Widget-Test besteht
- [x] 2.4 „Passwort ändern“ im Benutzermenü; Widget-Test besteht

## 3. Nachtrag Teamleitung

- [x] 3.1 Teamleitung darf Zugänge der Rolle `field` ihrer Teams verwalten (Berechtigung `zugaenge.verwalten`, siehe `module-und-berechtigungen` 5.2); Integrationstest „Teamleitung verwaltet Zugang ihres Teams“ und „Teamleitung außerhalb ihres Teams“ bestehen
- [x] 3.2 Story-Test „Teamleitung verwaltet Zugang ihres Teams“ ohne `pending`; `make score` zeigt S16 AK5 und S17 AK1 erfüllt, sobald auch `zugangsversand` 3.1 fertig ist

## 4. Auslieferung

- [ ] 4.1 Auf Hive deployen; `https://nahbar.58lab.org` zeigt „Benutzer & Zugänge“
