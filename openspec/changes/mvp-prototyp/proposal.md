# Proposal

## Why

Niedrigschwellige Betreuungsdienste nach § 45a SGB XI und AnFöVO NRW verwalten Kunden, Budgets, Einsatzplanung, Urlaub, Rechnungen und Fahrtkosten heute oft in Excel, Papier und getrennten Tools. Das führt zu doppelter Pflege, verpassten Budgetgrenzen, unklaren Auslastungen und fehleranfälliger Abrechnung. „Matthias" wird als mandantenfähige SaaS-Lösung für mehrere Träger gebaut, damit Büro, Pflegedienstleitung, Teamleitung und Feldkräfte auf einem Datenstand arbeiten.

## What Changes

- Neues Monorepo mit Go-API, Flutter-App (Web für Büro, mobil für Feld) und Postgres.
- Mandantenfähigkeit mit strikter Datentrennung und fünf Rollen.
- Kundenstammdaten inkl. Pflegegrad, Kostenträger, Abtretung, Monatsbudget und Verhinderungspflege.
- Mitarbeiterstammdaten inkl. Beschäftigungsart, Wochenstunden, Qualifikationen und Urlaubsanspruch.
- Leistungskatalog mit Musterpreisen sowie Budget- und Verbrauchsanzeige je Kunde.
- Wiederkehrende Dienstplanung mit Konfliktprüfung und Vertretungsvorschlägen.
- Auslastungsplanung je Mitarbeiter (Soll, Plan, Ist) und Dashboard-Kennzahlen.
- Urlaubs- und Abwesenheitsplanung mit Antrag, Genehmigung und Saldo.
- Rechnungsstellung je Kostenträger als PDF mit fortlaufender Nummer und Storno.
- Feld-App mit Offline-Erfassung, Check-in/Check-out, Unterschrift, Fotos, Sprachmemo und Navigation.
- Fahrtkostenabrechnung mit Kilometerpauschale, Geotagging nur bei Check-in/Check-out, Routing-Distanz, Freigabe und Lohnexport.
- Betrieb als Docker-Compose-Stack auf TrueNAS Scale.

**Nicht im MVP enthalten:** Lohn- und Finanzbuchhaltung, DTA-Übermittlung an Pflegekassen, rechtlich qualifizierte elektronische Signatur, native App-Store-Apps, ePA, MDK-Prüfungsmanagement, Zahlungsdienstleister, Mandanten-Selbstregistrierung.

## Capabilities

### New Capabilities

- `mandanten-und-zugriff`: Mandantentrennung, Anmeldung, Rollen, Berechtigungen, Mandantenstammdaten und Audit-Trail.
- `kundenverwaltung`: Kundenstammdaten, Pflegegrad, Kontakte, Kostenträger, Abtretung, Vertrag und Budgetrahmen.
- `mitarbeiterverwaltung`: Mitarbeiterstammdaten, Beschäftigungsart, Wochenstunden, Qualifikationen und Urlaubsanspruch.
- `leistungsplanung`: Leistungskatalog, Preise, Monatsbudget je Kunde, Verbrauch und Warnschwellen.
- `dienstplanung`: wiederkehrende Einsätze, Wochenplan, Konfliktprüfung, Vertretung und Veröffentlichung.
- `auslastungsplanung`: Soll-, Plan- und Ist-Stunden je Mitarbeiter, Auslastungsgrad und Warnungen.
- `urlaubsplanung`: Urlaubsanträge, Genehmigung, Saldo, Krankmeldungen und Kalender.
- `rechnungsstellung`: Rechnungen je Kostenträger, Positionen aus Einsätzen, PDF, Nummernkreis und Storno.
- `feldapp`: Offline-Arbeitsvorrat, Check-in/Check-out, Zeiterfassung, Unterschrift, Fotos, Sprachmemo und Navigation.
- `fahrtkosten`: Kilometerpauschale, Fahrtenlogik, Geotagging, Routing, Freigabe und Lohnexport.
- `reporting`: Dashboard mit Kennzahlen zu Kunden, Mitarbeitern, Auslastung, Budgets, Rechnungen und Anträgen.

### Modified Capabilities

Keine – Greenfield-Projekt.

## Impact

- **Neu:** Monorepo `apps/api` (Go), `apps/app` (Flutter), `deploy/` (Docker Compose), `docs/`.
- **Datenbank:** Postgres 16 mit `tenant_id` in allen Tabellen, Migrationen und Seed-Daten.
- **Externe Dienste:** OSRM für Routing, Gotenberg für PDF, MinIO für Dateien, Caddy für TLS.
- **Betrieb:** TrueNAS Scale, Docker Compose, persistente Volumes, Backup-Konzept.
- **Recht/DSGVO:** Auftragsverarbeitung, Rollen- und Zweckbindung, Standortdaten nur zu Check-in/Check-out, Aufbewahrung von Rechnungsbelegen.
- **Abhängigkeiten:** Go 1.27, Flutter 3.50, Postgres 16, OSRM, Gotenberg, MinIO.
