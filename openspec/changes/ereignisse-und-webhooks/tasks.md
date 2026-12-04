# Tasks

Voraussetzung: `aenderungsprotokoll` ist gemergt (`entity_changes`, erweitertes `audit_log` mit `seq` und `tx_id`).

## 1. Katalog und Verteiler

- [ ] 1.1 Migration `webhook_subscriptions`, `webhook_deliveries`, Lesezeiger, mit RLS; Geheimnisspalte vom Änderungsprotokoll ausgeschlossen; `go run ./cmd/migrate` besteht
- [ ] 1.2 Ereigniskatalog im Code (Zeilenänderungen und Vorgänge); Unit-Test: jede Vorgangsaktion im Katalog existiert im Code, interne Entitäten fehlen
- [ ] 1.3 Verteiler liest nur abgeschlossene Transaktionen (`tx_id < xmin`); Integrationstest mit zwei überlappenden Transaktionen, die in umgekehrter Reihenfolge committen

## 2. Zustellung

- [ ] 2.1 Zusteller mit Signatur nach „Standard Webhooks“, Wiederholungsplan, Zeitlimit, ohne Weiterleitungen; Integrationstest gegen `httptest`-Server prüft Signatur und 503/503/200
- [ ] 2.2 SSRF-Schutz (HTTPS, private Adressen); Unit-Test der Adressprüfung
- [ ] 2.3 Standortdaten-Sperrliste; Integrationstest für Check-in ohne Koordinaten
- [ ] 2.4 Pausieren nach 50 Fehlschlägen, Löschen nach 30 Tagen im Aufbewahrungsjob; Tests bestehen

## 3. API

- [ ] 3.1 Routen `/api/v1/webhooks` (CRUD, Geheimnis rotieren, Test, Zustellungen, erneut senden, Ereignistypen) nur für `office`; Rollen- und Mandantentests der Sicherheits-Suite bestehen
- [ ] 3.2 Je Vorgangstyp ein Integrationstest, der die echte API-Aktion ausführt und den Typ zugestellt bekommt

## 4. App

- [ ] 4.1 Seite „Webhooks“ unter Einstellungen nur für `office`; Widget-Test besteht
- [ ] 4.2 Anlegen mit Datenschutzhinweis und einmaligem Geheimnis, Zustellprotokoll mit erneutem Senden; Widget-Test besteht
- [ ] 4.3 Layout bei 320 px ohne Überlauf; Widget-Test besteht

## 5. Deployment

- [ ] 5.1 Neue Variablen in `deploy/hive` dokumentieren; `/verify`-Skill um eine Webhook-Zustellung erweitern
- [ ] 5.2 Auf Hive deployen; Testereignis von `https://nahbar.58lab.org` an einen Testempfänger kommt signiert an; URL melden
