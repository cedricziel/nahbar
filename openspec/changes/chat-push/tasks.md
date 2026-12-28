# Tasks

Voraussetzung: Der Change `chat` ist ausgeliefert.

## 1. Klärung

- [ ] 1.1 Vorgabe der Ruhezeiten bestätigen, Zustelldienste in `docs/datenschutz/verarbeitungsverzeichnis.md` und `docs/datenschutz/avv-vorlage.md` ergänzen; Verifikation: beides liegt vor dem ersten Versand schriftlich vor

## 2. Backend

- [ ] 2.1 Geräte für Mitteilungen an- und abmelden, gekoppelt an Abmeldung, Widerruf und Sperre; Verifikation: Story-Tests zu „Mitteilungen enden mit dem Zugang“
- [ ] 2.2 Versand im Hintergrund ohne Inhalt; Verifikation: Story-Tests „Erwähnung“ und „Nachricht mit Kundenname“ gegen einen lokalen Empfänger
- [ ] 2.3 Ruhezeiten je Mandant und Person mit Zusammenfassung; Verifikation: Story-Tests zu „Ruhezeiten“ mit festgelegter Zeit

## 3. App

- [ ] 3.1 Erlaubnis bei der ersten Erwähnung und Sprung zur Nachricht; Verifikation: Prüfung der installierten Web-App auf je einem iPhone und Android-Gerät
- [ ] 3.2 Einstellungen im Profil und Vorgabe des Mandanten; Verifikation: UI-Story „Eigene Ruhezeit“

## 4. Verifikation und Auslieferung

- [ ] 4.1 `verify.sh --unit --stories`, `flutter test`, `openspec validate --all` und `make score-ratchet`; Verifikation: alle bestehen
- [ ] 4.2 Umgebungsvariablen auf Hive setzen und in `docs/betrieb/betriebshandbuch.md` beschreiben, Deploy durch den Orchestrator und URL melden (https://nahbar.58lab.org); Verifikation: Testmitteilung kommt an
