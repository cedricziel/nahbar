# Tasks

## 1. Klärung

- [ ] 1.1 Unbefristete Aufbewahrung mit der oder dem Datenschutzbeauftragten klären und Eintrag „Chat“ im Verarbeitungsverzeichnis ergänzen; Verifikation: Bestätigung liegt vor dem ersten Deploy schriftlich vor, weil das Modul damit für alle Mandanten aktiv ist

## 2. Räume und Rechte

- [x] 2.1 Modul `chat` und die drei Berechtigungen im Katalog, Löschrecht für die Verwaltung ausgenommen, `chat.nutzen` in bestehenden eigenen Rollen ergänzt; Verifikation: Test der Standardrechte je Systemrolle, Story-Test „Eigene Rolle des Mandanten“, Sicherheitssuite besteht
- [x] 2.2 Migration für Räume, ausgewählte Personen, Nachrichten, Reaktionen und Lesestand, Raum „Allgemein“ für bestehende und neue Mandanten, Inhalte und Lesestand vom Änderungsprotokoll ausgeschlossen; Verifikation: Migrationstest, `TestEveryTenantTableIsTrackedOrExempt`, Story-Test „Gelöschter Text im Änderungsprotokoll“
- [ ] 2.3 Routen zum Anlegen, Ändern und Archivieren mit berechneter Mitgliedschaft; Verifikation: Story-Tests zu „Räume mit automatischer Mitgliedschaft“ und „Räume anlegen und verwalten“

## 3. Nachrichten

- [x] 3.1 Nachrichten, Antworten, Reaktionen, Erwähnungen und Einsatzverweis; Verifikation: Story-Tests, darunter „Mitglied ohne Zugriff auf den Einsatz“
- [x] 3.2 Lesestand und Zähler, automatische Abfragen ohne Eintrag im Zugriffsprotokoll; Verifikation: Story-Tests zu „Ungelesenes und Erwähnungen“ und „Automatische Abfrage im Chat“, Zählerabfrage unter 100 ms in `make perf`
- [x] 3.3 Löschen mit sichtbarer Spur, Antwort auf das Senden ohne Text; Verifikation: Story-Tests zu „Nachrichten löschen“, Test des Speichers für wiederholte Anfragen

## 4. App

- [x] 4.1 Bausteine für Raumliste, Nachricht und Eingabe mit Beispielen im Komponentenkatalog; Verifikation: Abgleich von Inventar und Katalog in der CI besteht
- [x] 4.2 Büro-App: Seite „Chat“ mit Raumliste, Raum und Antworten sowie Dialog „Neuer Raum“ mit Personensuche; Verifikation: UI-Story „Raum mit ausgewählten Personen“, Widget-Test bei 320 px und 1280 px, hell und dunkel
- [ ] 4.3 Feld-App: vierter Reiter, Raumliste, Raum und Antworten; Verifikation: UI-Story „Erwähnung“
- [ ] 4.4 Schreiben ohne Verbindung und Entfernen des Verlaufs beim Abmelden; Verifikation: Story-Tests zu „Chat ohne Verbindung“

## 5. Aufbewahrung und Betroffenenrechte

- [ ] 5.1 Einstellbare Frist im Aufbewahrungslauf; Verifikation: Story-Tests „Keine Frist eingestellt“ und „Frist eingestellt“ mit festgelegter Zeit
- [ ] 5.2 Suche für den Datenschutz, Datenauskunft, Pseudonymisierung und Hinweis vor dem Löschen einer Kundin; Verifikation: Story-Tests „Löschersuchen einer Kundin“, „Suche ohne Berechtigung“, „Modul ausgeschaltet“ und „Datenauskunft einer Mitarbeiterin“
- [ ] 5.3 `docs/protokollierung.md`, `docs/oberflaeche.md` und `docs/datenschutz/verarbeitungsverzeichnis.md` ergänzen; Verifikation: Angaben gegen den Code geprüft

## 6. Verifikation und Auslieferung

Erster Deploy erst nach Abschnitt 5: Das Modul ist danach für alle Mandanten aktiv. Der Betreiber kann den Chat mit `CHAT_ENABLED=false` für die ganze Installation abschalten.

- [ ] 6.1 E2E-Ablauf Raum anlegen, schreiben, antworten, löschen; Verifikation: `verify.sh --unit --stories`, `flutter test`, `openspec validate --all` und `make score-ratchet` bestehen
- [ ] 6.2 Deploy auf Hive durch den Orchestrator und URL melden (https://nahbar.58lab.org); Verifikation: `/readyz` zeigt den Commit
- [ ] 6.3 `chat` erst nach `fahrtkosten-bei-freigabe` und `planungstafel-navigation` archivieren, weil alle drei dieselbe Anforderung in `navigation-gruppen` ändern; Verifikation: Die Navigation in `openspec/specs` nennt „Chat“, „Fahrtkosten“ und „Planungstafel“
