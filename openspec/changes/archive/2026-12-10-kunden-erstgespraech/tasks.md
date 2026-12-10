# Tasks

Builders schreiben jeden genannten Test zuerst und sehen ihn rot, bevor sie das Verhalten bauen.

## 1. Backend

- [x] 1.1 Migration: neue Spalten an `clients`, Tabelle `client_choice_lists` mit RLS und Vorgaben je Mandant; Verifikation: Migrationstest, `TestEveryTenantTableIsTrackedOrExempt` besteht
- [x] 1.2 Kunden-API liest und schreibt die Felder mit Grenzen und Abhängigkeit ambulanter Dienst; Verifikation: Journey-Test `apps/api/internal/e2etest/journey_erstgespraech_test.go` zu „Erstgespräch erfassen“ und „Ambulanter Dienst ohne Namen“, API-Integrationstest zu „Ungültige Rechnungs-E-Mail“
- [x] 1.3 Routen für die Auswahllisten mit `kataloge.bearbeiten`; Verifikation: API-Integrationstest zu „Aufgabenliste erweitern“ und „Eintrag deaktivieren“; Test der Mandanten-Einrichtung zu „Vorgaben für neue Mandanten“
- [x] 1.4 Einsatzantwort der Feld-App um Wegbeschreibung, Aufgaben, Absprachen und Besonderheiten erweitern; Verifikation: Journey-Test zu „Petra sieht das Erstgespräch im Einsatz“ und „Kein Erstgespräch für Fremde“
- [x] 1.5 Änderungsverlauf, Auskunft und Anonymisierung; Verifikation: Journey-Test zu „Änderungsverlauf“, Test der Anonymisierung zu „Löschung leert das Erstgespräch“

## 2. App

- [x] 2.1 Abschnitt „Erstgespräch“ im Kundendialog (Mehrfachauswahl aus Listen, Freitexte, ja/nein/unbekannt); Verifikation: Widget-Test bei 320 px und 1280 px zu „Erstgespräch erfassen“ und „Ambulanter Dienst ohne Namen“
- [x] 2.2 Karte „Erstgespräch“ auf der Kundenseite; Verifikation: Widget-Test zu „Erstgespräch auf der Kundenseite“
- [x] 2.3 Einstellungsseite für die drei Listen mit eigener Route; Verifikation: Widget-Test zu „Aufgabenliste erweitern“
- [x] 2.4 Feld-App zeigt die Angaben vor „Einsatz starten“; Verifikation: Widget-Test zu „Petra sieht das Erstgespräch im Einsatz“

## 3. Verifikation und Auslieferung

- [x] 3.1 `flutter analyze --no-fatal-infos`, `flutter test`, Go-Tests, Journey-Tests und `openspec validate --all` bestehen; `make score` sinkt nicht
- [x] 3.2 Deploy auf Hive durch den Orchestrator und URL melden (https://nahbar.58lab.org) — deployt fcb01ff6 (Job 8566)
