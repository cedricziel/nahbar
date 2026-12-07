# Tasks

## 1. Versand

- [ ] 1.1 Versandschnittstelle mit E-Mail- und SMS-Kanal, im Test durch einen aufzeichnenden Ersatz ersetzt; Unit-Tests für beide Kanäle, Teilausfall und Gesamtausfall bestehen
- [x] 1.2 Anlegen und Import senden über alle hinterlegten Kanäle und melden das Ergebnis je Kanal; Link nur bei Gesamtausfall oder ohne Kanal in der Antwort; Integrationstests bestehen, das Protokoll enthält weder Link noch Adresse
- [x] 1.3 Route zum erneuten Senden mit Berechtigungsprüfung für Büro, PDL und Teamleitung ihres Teams; Integrationstest und Sicherheitssuite bestehen

## 2. Selbstbedienung

- [ ] 2.1 Öffentliche Route „Passwort vergessen“ mit gleicher Antwort für bekannte, unbekannte und gesperrte Adressen, Ratenbegrenzung, altes Passwort bleibt gültig; Integrationstests und Sicherheitssuite bestehen
- [ ] 2.2 App: „Passwort vergessen“ auf der Anmeldeseite mit Kanalwahl, Versandstatus im Dialog „Zugang anlegen“, „Einladung erneut senden“ auf „Benutzer & Zugänge“; Widget-Tests bestehen, auch bei 320 px

## 3. Story-Tests und Auslieferung

- [ ] 3.1 Story-Tests der Capability `zugangsversand` ohne `pending`, E-Mail und SMS gegen einen Testempfänger in der Wegwerf-Instanz; `make score` zeigt S16 AK2, AK4 und AK5 erfüllt
- [ ] 3.2 `.env.example`, Hive-Compose und Betriebshandbuch beschreiben die Variablen für E-Mail und SMS; Beispiele gegen die Compose-Datei geprüft
- [ ] 3.3 Auf Hive deployen; die Anmeldeseite von `https://nahbar.58lab.org` zeigt „Passwort vergessen“
