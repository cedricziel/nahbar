# Tasks

## 1. Projektfundament

- [x] 1.1 Monorepo-Struktur `apps/api`, `apps/app`, `deploy/hive`, `docs` anlegen; `find . -maxdepth 2 -type d` zeigt die erwarteten Verzeichnisse
- [x] 1.2 Go-Modul und API-Skelett mit `chi`, `pgx`, Konfiguration und `/healthz` anlegen; `go build ./...` und `go vet ./...` laufen fehlerfrei
- [x] 1.3 Flutter-Projekt mit Riverpod, go_router und Dio anlegen; `flutter analyze` ist fehlerfrei
- [x] 1.4 Makefile mit `dev`, `test`, `lint`, `build`, `deploy` und README mit Schnellstart; `make help` listet alle Ziele
- [x] 1.5 `.gitignore`, `.env.example` und Secret-Handling dokumentieren; `git status` zeigt keine Secrets oder Build-Artefakte

## 2. Phase 0 – Deploy-Pipeline auf Hive

- [x] 2.1 Hive-Zugang über den hive-MCP-Server (TrueNAS-App `matthias`), App-Domain `nahbar.58lab.org` und TLS über Pangolin bestätigen; `apps list` zeigt die App `matthias` als `RUNNING` und die Domain löst auf
- [x] 2.2 Compose-Stack mit Postgres, Migration, Seed, API und nginx-Web (Images von ghcr.io) schreiben; `docker compose --env-file deploy/hive/.env.example -f deploy/hive/docker-compose.yml config` validiert ohne Fehler
- [x] 2.3 CI-Image-Pipeline und `deploy/hive/deploy.sh` (pull, Migration, `compose up`, Healthcheck) implementieren; `deploy/hive/test/compose-smoke.sh` startet den Stack aus den Images und `/healthz` liefert HTTP 200
- [x] 2.4 Rollback über unveränderliche Image-Tags (`IMAGE_TAG` = vorheriger Commit-SHA) dokumentieren; lokal gezeigt: Wechsel auf das vorherige Tag und ein fehlgeschlagener Pull lassen eine lauffähige Version aktiv
- [x] 2.5 Ersten Stand auf Hive deployen und URL melden; `curl -f https://<domain>/healthz` liefert 200

## 3. Phase 1 – Datenmodell, Mandanten und Zugriff

- [x] 3.1 Migration für Mandanten, Benutzer, Kunden, Kostenträger, Leistungen, Mitarbeiter, Einsätze, Abwesenheiten, Rechnungen und Fahrten schreiben; `migrate` läuft auf leerer Datenbank fehlerfrei
- [x] 3.2 `tenant_id` und RLS-Policies für alle fachlichen Tabellen ergänzen; Integrationstest mit zwei Mandanten liefert keine fremden Datensätze
- [x] 3.3 Login, JWT, Passwort-Hashing und Rate-Limit implementieren; Tests für gültige, falsche und abgelaufene Anmeldung bestehen
- [x] 3.4 RBAC-Middleware und objektbezogene Prüfungen für die fünf Rollen implementieren; Tests für Feldkraft, Teamleitung und Kunde bestehen
- [x] 3.5 Kunden-CRUD inkl. Pflegegrad, Kontakten, Kostenträger, Abtretung und Budget implementieren; API-Tests für Anlage, Validierung und Fremdzugriff bestehen
- [x] 3.6 Mitarbeiter-CRUD inkl. Beschäftigungsart, Wochenstunden, Qualifikationen und Urlaubsanspruch implementieren; API-Tests bestehen
- [x] 3.7 Leistungskatalog und Kostenträger-CRUD inkl. Preis-Gültigkeitsdatum implementieren; Tests für Preis-Snapshot und doppelten Code bestehen
- [x] 3.8 Idempotenten Seed mit drei Trägern, ~120 Kunden, ~35 Mitarbeitern und Demo-Logins schreiben; zweimaliges Ausführen erzeugt keine Duplikate
- [x] 3.9 Flutter-Admin-Shell, Login, Kundenliste, Kundendetail, Mitarbeiterliste und Einstellungen bauen; Widget-Tests und `flutter analyze` bestehen
- [x] 3.10 Phase 1 auf Hive deployen, Demo-Login prüfen und URL melden; Login und Kundenliste funktionieren in der gehosteten App

## 4. Phase 2 – Planung, Auslastung und Urlaub

- [x] 4.1 Einsatz-Serien und Einzeltermine im Backend implementieren; Tests für Anlage, Gültigkeitszeitraum und Serienende bestehen
- [x] 4.2 Konfliktprüfung für Überschneidung, Abwesenheit, Qualifikation, inaktiven Kunden und Wochenstunden implementieren; Tests für harte und weiche Konflikte bestehen
- [x] 4.3 Wochenansicht der Dienstplanung mit Anlegen, Verschieben und Filtern bauen; Widget-Test deckt Wochenwechsel und Einsatzanlage ab
- [x] 4.4 Veröffentlichung und Vertretungszuweisung implementieren; Feldkraft sieht nur veröffentlichte eigene Einsätze, Test besteht
- [x] 4.5 Soll-, Plan- und Ist-Stunden sowie Auslastungsgrad berechnen; Unit-Tests für Teilzeit, Eintritt im Monat und Überauslastung bestehen
- [x] 4.6 Auslastungsansicht mit Filter, Drilldown und Warnschwellen bauen; Widget-Test zeigt 60 % als Unterauslastung
- [x] 4.7 Urlaubsantrag, Genehmigung, Saldo, Krankmeldung und Storno im Backend implementieren; Tests für Wochenende, Feiertag NRW und Saldo bestehen
- [x] 4.8 Urlaubs- und Abwesenheitsansicht inkl. Kalender und Konfliktanzeige bauen; Widget-Test deckt Antrag und Genehmigung ab
- [x] 4.9 Dashboard-Endpoint und -Ansicht mit Kennzahlen, Filtern und Drilldown bauen; API-Test prüft Kennzahlen und Mandantentrennung
- [x] 4.11 Austrittsdatum je Mitarbeiter speichern, Soll im Austrittsmonat anteilig berechnen und Planung nach dem Austritt blockieren; Tests für Validierung, Soll, Auslastung, Dashboard und Konflikte bestehen
- [x] 4.12 Austrittsdatum im Stammdatendialog bearbeiten und ausgeschiedene Mitarbeitende aus der Besetzungsauswahl ausblenden; Widget-Tests für Dialog bei 320 px und Auswahl bestehen
- [x] 4.13 Genehmigten Urlaub und genehmigte Krankheit vom Monats-Soll abziehen; Unit- und API-Tests für Monatswechsel, Wochenende, offene Anträge und Dashboard bestehen
- [x] 4.14 Beim Speichern eines Austrittsdatums Serien am Austrittstag beenden und spätere geplante Einsätze als „Vertretung nötig" markieren; Integrationstest für Serien, Zusammenfassung, Wochenansicht und Vertretung besteht
- [x] 4.15 Zusammenfassung nach dem Speichern eines Austrittsdatums im Stammdatendialog zeigen und Einsätze mit „Vertretung nötig" in der Wochenansicht auflisten; Widget-Tests bei 320 px bestehen
- [x] 4.16 Soll und Auslastung der Mitarbeiterliste wie in der Auslastungsansicht anteilig berechnen und ausgeschiedene Mitarbeitende aus den Team- und Standortfiltern des Monats entfernen; API-Tests für Liste und Filteroptionen bestehen
- [x] 4.17 Beim Bearbeiten einer Serie nur unveränderte geplante Termine neu erzeugen und verschobene, vertretene, begonnene oder abgerechnete Termine sowie Termine nach dem bisherigen Serienende erhalten; Integrationstests für Uhrzeit, Wochentag, Serienende und Austritt bestehen
- [x] 4.18 Beim Löschen oder Deaktivieren einer Serie einzeln geänderte Termine erhalten und in der Wochenansicht zeigen; Integrationstest für Löschen und Deaktivieren besteht
- [x] 4.19 Serie ab einem Datum teilen (`POST /api/v1/assignments/{id}/split`): alte Serie endet am Vortag, die neue übernimmt die späteren Termine; Integrationstests für Teilung, ungültiges Datum, Konflikt und Teambeschränkung bestehen
- [x] 4.20 „Ab Datum ändern“ mit Datumsauswahl im Seriendialog anbieten; Widget-Test besteht
- [x] 4.10 Phase 2 auf Hive deployen und URL melden; Dienstplan, Auslastung, Urlaub und Dashboard funktionieren mit Demo-Daten

## 5. Phase 3 – Rechnungen und Fahrtkosten

- [x] 5.1 Rechnungserzeugung aus abgeschlossenen Einsätzen inkl. Gruppierung und Preis-Snapshot implementieren; Tests für zwei Leistungsarten und bereits abgerechnete Einsätze bestehen
- [x] 5.2 Lückenlosen Nummernkreis je Mandant und Jahr mit Advisory Lock implementieren; Parallel-Test erzeugt keine doppelten Nummern
- [x] 5.3 PDF-Template mit allen Pflichtangaben in Go (fpdf) bauen; Test prüft Pflichtfelder im erzeugten PDF
- [x] 5.4 Rechnungsstatus, Zahlungserfassung und Storno mit Gegenrechnung implementieren; Tests für Unveränderbarkeit und Storno bestehen
- [x] 5.5 Rechnungsliste, Erstellungsdialog, Detailansicht und PDF-Vorschau bauen; Widget-Test deckt Erstellung und Download ab
- [x] 5.6 Fahrtenerfassung aus Check-in/Check-out, Routenberechnung, Fallback und manuelle Korrektur implementieren; Tests für Routing, Schätzung und Audit bestehen
- [x] 5.7 Fahrtenkette je Arbeitstag mit Kürzere-Strecke-Regel für erste und letzte Fahrt implementieren; Tests für Büro näher, Wohnort näher und Rückfahrt bestehen
- [x] 5.8 Monatsabrechnung, Freigabe, Ablehnung und CSV-/PDF-Lohnexport implementieren; Tests für Statusübergänge und Export bestehen
- [x] 5.9 Fahrtkostenansicht für Büro und Feldkraft bauen; Widget-Test zeigt Fahrten, Kilometer und Betrag
- [x] 5.11 Kilometersatz je Mandant mit Gültigkeitsdatum (Migration, API, Neubewertung offener Fahrten) implementieren; Tests für Satzwechsel im Monat und unveränderte Abrechnungen bestehen
- [x] 5.12 Authentifizierten Datei-Download (Web und Mobil) für Rechnungs-PDF, Abrechnungs-PDF/-CSV und Lohnexport in der App implementieren; Widget-Tests prüfen Token, Dateiname und Fehlermeldung
- [x] 5.13 Korrekturdialog für Fahrten (Kilometer, Grund, Historie) für Büro und Teamleitung bauen; Widget-Tests prüfen Pflichtgrund, gesperrte Abrechnung und 320 px
- [x] 5.14 Einstellungsansicht für den Kilometersatz mit Gültigkeitsdatum bauen und in der Fahrtkostenansicht anzeigen; Widget-Tests prüfen Validierung, Speichern und 320 px
- [x] 5.15 Team- und Standortfilter des Dashboards in der Rechnungsliste anwenden und vom Dashboard übernehmen; Widget-Tests für Filter, Kennzahlen und 320 px bestehen
- [x] 5.16 Versichertennummer im Kundenstamm (Migration, API, Kundendialog, Kundenakte) erfassen und auf Rechnungen an Kostenträger die versicherte Person drucken; Ausstellen ohne Versichertennummer scheitert mit `422`; Go-Integrations-, PDF- und Widget-Tests bestehen
- [x] 5.17 Leistungsnachweis als PDF je Rechnung und je Kunde und Monat mit Unterschrift je Einsatz erzeugen; Ausstellen mit nicht unterschriebenen Einsätzen scheitert ohne Bestätigung mit `409 unsigned_visits`; Go-Integrations- und PDF-Tests bestehen
- [ ] 5.18 Leistungsnachweis in Rechnungs- und Kundendetail herunterladen, Unterschrift im Einsatzdetail zeigen und vor dem Ausstellen nicht unterschriebene Einsätze bestätigen lassen; Widget-Tests bestehen
- [x] 5.10 Phase 3 auf Hive deployen und URL melden; Rechnung als PDF und genehmigte Fahrtkostenabrechnung funktionieren

## 6. Phase 4 – Feld-App und Offline

- [x] 6.1 Mobile Shell, Login und Tagesplan der Feldkraft bauen; Widget-Test zeigt ausschließlich eigene veröffentlichte Einsätze (`test/field_week_test.dart` blendet Entwürfe aus; dass die API nur eigene veröffentlichte Einsätze liefert, beweist `field_visits_test.go`)
- [x] 6.2 Lokale Offline-Warteschlange (Browser-/Gerätespeicher) mit Idempotenzschlüsseln implementieren; Test für Offline-Anlage und doppelte Übertragung besteht
- [x] 6.3 Check-in/Check-out mit Zeitstempel und GPS-Punkt implementieren; Test deckt fehlendes GPS und Zeiterfassung ab
- [x] 6.4 Unterschrift, Notizen, Fotos und Sprachmemo erfassen und übertragen; Widget-Test deckt Signatur und Anhang-Upload ab (`test/visit_capture_test.dart`, `test/attachment_sync_test.dart`; API `handlers_attachments.go`, Tests `attachments_test.go`, `attachments_rules_test.go`; Kamera und Mikrofon echter Geräte nicht getestet)
- [ ] 6.5 Navigation zur Kundenadresse über externe Karten-App anbinden; manueller Test auf Android und iOS öffnet die Route (automatisiert erledigt: `lib/navigation.dart` mit URL-Bau je Plattform und Web-Rückfall, `test/navigation_test.dart`; offen: manueller Test auf Android und iOS)
- [x] 6.6 Sync-Konflikte anzeigen und nach Rechnungsstellung ablehnen; Test für Konfliktfall und Konfliktliste besteht
- [x] 6.7 PWA-Manifest, Installation und Sitzungssperre konfigurieren; `flutter build web` erzeugt installierbare App ohne externe Fonts (Manifest und Icons, `test/pwa_test.dart`; Build mit `--no-web-resources-cdn` und gebündeltem Roboto öffnet im Browser ohne Anfrage an einen fremden Host; Sitzungssperre nach 15 Minuten, `test/session_lock_test.dart`; Installationsdialog auf echten Geräten nicht getestet)
- [ ] 6.8 Phase 4 auf Hive deployen und URL melden; Tagesplan, Check-in/Out und Offline-Sync funktionieren auf einem echten Gerät
- [x] 6.9 Beim Abmelden Warteschlange, zurückgehaltene Anhänge und heruntergeladene Dateien des Geräts löschen, nach Bestätigung bei nicht übertragenen Erfassungen; `test/sign_out_test.dart` besteht (Löschen im Gerätespeicher echter Android-/iOS-Geräte nicht getestet)
- [x] 6.10 Sprachmemos in der Anhangsliste abspielen (Abspielen/Pause, Fortschritt, Länge, Lade- und Fehlerzustand); `test/voice_memo_player_test.dart` und `test/visit_attachments_test.dart` bestehen mit nachgebildetem Audio-Backend, `flutter build web` baut (Wiedergabe auf echten Android-/iOS-Geräten und im Browser nicht getestet)

## 7. Härtung und Abnahme

- [x] 7.1 Mandantentrennung, Rollen und Objektzugriffe in einem Security-Test gegen die laufende API prüfen; kein Test ermöglicht Fremdzugriff (`internal/securitytest`, `make security`, CI-Job `backend` gegen die gestartete API)
- [x] 7.2 Löschjob für Rohstandortdaten und Aufbewahrungsfristen implementieren; Test bestätigt Löschung nach 90 Tagen und Erhalt der Abrechnung (`internal/retention`, `cmd/retention`)
- [x] 7.3 Indizes und langsame Abfragen für Listen, Auslastung und Dashboard prüfen; `EXPLAIN ANALYZE` bleibt unter 100 ms bei Seed-Daten (Migration `008_query_indexes.sql`, `make perf`)
- [x] 7.4 Datenschutz- und Betriebsdokumentation ergänzen: AVV, Verarbeitungsverzeichnis, Backup, Rollback, Notfallkontakte; Dokumente liegen unter `docs/` (`docs/datenschutz/`, `docs/betrieb/`; Notfallkontakte und AVV-Angaben bleiben Platzhalter für den Betreiber)
- [x] 7.5 End-to-End-Smoke-Test auf Hive: Login, Kunde, Dienstplan, Urlaub, Rechnung, Fahrtkosten, Feld-Sync; alle Schritte bestehen
- [x] 7.6 Abschlussdeploy auf Hive und URL melden; `curl -f https://<domain>/healthz` und `/readyz` liefern 200
