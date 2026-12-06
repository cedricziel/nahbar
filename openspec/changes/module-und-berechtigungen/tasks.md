# Tasks

## 1. Berechtigungen ohne Verhaltensänderung

- [x] 1.1 Modul- und Berechtigungskatalog im Code, Systemrollen als feste Abbildung der fünf alten Rollen; Unit-Test vergleicht jede Systemrolle mit der bisherigen Routenfreigabe
- [x] 1.2 Routen je Modul registrieren (`routes_<modul>.go`) und mit Berechtigung statt `requireRoles` schützen; Sicherheitssuite besteht unverändert für alle fünf Rollen
- [x] 1.3 Handler-Prüfungen (`c.Role == …`, `isBillingRole`, `visitScopeOK`) auf Berechtigung und Reichweite umstellen; Integrationstests und Sicherheitssuite bestehen
- [x] 1.4 Werkzeuge deklarieren Berechtigung und Modul statt Rollen; Assistent- und MCP-Tests bestehen

## 2. Rollen und Module in der Datenbank

- [x] 2.1 Additive Migration: `roles`, `user_roles`, `tenants.disabled_modules`, Übertragung von `users.role` (Spalte und alte Lookup-Funktionen bleiben), neue Lookup-Funktionen, Sitzungsversion erhöht; `go run ./cmd/migrate` besteht, Migrationstest prüft die Abbildung, und ein Test meldet sich mit den alten Lookup-Funktionen am migrierten Schema an; ein Zugang mit nur einer eigenen Rolle ohne passende alte Rolle und sein API-Schlüssel werden dabei abgewiesen
- [x] 2.1a Reichweite `team` umfasst die eigenen Datensätze; Zugänge ohne Verknüpfung erhalten mit `eigene` nichts; Integrationstests bestehen
- [x] 2.2 Eigener, abgeleiteter Signaturschlüssel und Zielgruppe für Tokens ohne Rolle; Test: die Token-Prüfung des vorherigen Stands weist ein neues Token ohne Rolle mit 401 ab, und die neue Version weist alte Tokens ab. Effektive Rechte und Module je Anfrage in `tenantTx`; `/me` und Login liefern `roles`, `permissions`, `modules`; Integrationstest besteht
- [x] 2.3 Modulschalter: `GET/PUT /api/v1/modules`, Modul nur aktiv mit aktiven Voraussetzungen, 404 für ausgeschaltete Module, Werkzeuge und Hintergrundjobs gefiltert, Abhängigkeiten mit 409; Integrationstests und Sicherheitssuite bestehen

## 3. Rollenverwaltung

- [x] 3.1 `GET /api/v1/permissions`, Rollen anlegen, ändern, löschen; Systemrollen schreibgeschützt; Integrationstests bestehen
- [x] 3.2 Mehrere Rollen je Zugang, Art-Prüfung, Ausweitungsschutz mit Vergleich der geleiteten Teams, letztes Büro, `users.role` als rückwärtskompatible Spiegelung; `TestPDLCannotGrantOrTakeOverHigherRoles` erlaubt `pdl`→`pdl` und sperrt weiter `buero`; Integrationstests und Sicherheitssuite bestehen

## 4. App

- [x] 4.1 `access.dart` und Router nach Berechtigungen und Modulen aus `/me`; Widget-Tests für jede Systemrolle und eine eigene Rolle bestehen
- [x] 4.2 Einstellungsseite „Module“ mit Abhängigkeitshinweisen; Widget-Test besteht, auch bei 320 px
- [x] 4.3 Einstellungsseite „Rollen“ mit Berechtigungen je Modul und Reichweite; Widget-Test besteht, auch bei 320 px
- [x] 4.4 Mehrfachauswahl der Rollen auf „Benutzer & Zugänge“; Widget-Test besteht

## 5. Rollen Verwaltung, Geschäftsführung und Admin

- [ ] 5.1 Systemrollen `verwaltung` und `geschaeftsfuehrung` mit den Berechtigungen aus der Spec, `buero` als „Admin“ angezeigt; Migration legt sie je Mandant an, ändert keine bestehende Zuordnung; Migrationstest und Test „Geschäftsführung ⊃ Verwaltung, Admin = alle“ bestehen
- [ ] 5.2 `teamleitung` erhält `zugaenge.verwalten`; Rechteausweitungstest „Teamleitung verwaltet nur Zugänge ihrer Teams“ und Sicherheitssuite für die Zeilen `/users*` bestehen
- [ ] 5.3 Story-Tests „Systemrollen stehen bereit“, „Geschäftsführung hat mehr Rechte als Verwaltung“ und „Admin darf alles“ ohne `pending`; `make score` zeigt S20 AK1 und AK3 erfüllt

## 6. Auslieferung

- [ ] 6.1 `/verify` gegen eine Wegwerf-Instanz mit allen Systemrollen und einer eigenen Rolle besteht
- [ ] 6.2 Auf Hive deployen; `https://nahbar.58lab.org` zeigt „Module“ und „Rollen“ in den Einstellungen
