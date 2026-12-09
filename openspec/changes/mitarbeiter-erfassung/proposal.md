# Proposal

## Why

Matthias hat beim Anlegen einer neuen Kraft gezeigt, wo der Dialog nicht zu seinem Betrieb passt (Video-Feedback vom 09.12.2026):

- Die Beschäftigungsart muss er heute aus vier Werten wählen. Für ihn zählt nur, ob jemand ehrenamtlich arbeitet; Vollzeit und Teilzeit ergeben sich aus den Wochenstunden.
- Wochenstunden denkt er teils in Prozent einer Vollzeitstelle, teils in Stunden.
- Statt einer Freitextliste von Qualifikationen braucht er vor allem die Frage „Basisqualifikation (§ 53b oder vergleichbar) ja/nein“.
- Sein Personalbogen fragt deutlich mehr ab als Nahbar: Geburtsname, Geschlecht, Familienstand, Geburtsort, Staatsangehörigkeit, Anschrift, Notfallkontakt, Schwerbehinderung, Sozialversicherung, Steuer-ID, Bankverbindung und bei Minijobs weitere Angaben. Heute führt er das auf Papier neben Nahbar.

Die Beschäftigungsart steuert im Code weiterhin Verhalten: Ehrenamt erlaubt 0 Wochenstunden und hat keinen Monats-Sollwert, die Auslastung filtert nach ihr, und der Mitarbeiterimport liest sie. Sie bleibt deshalb als Wert bestehen, wird aber aus zwei Kontrollkästchen und den Wochenstunden abgeleitet.

Der Urlaubsanspruch ist bereits mit 30 Tagen vorbelegt; daran ändert diese Änderung nichts.

## What Changes

- **Beschäftigung:** Der Dialog zeigt die Kontrollkästchen „Ehrenamt“ und „Minijob“ statt der Auswahl. Ohne beide gilt Vollzeit, wenn die Wochenstunden die Vollzeit-Wochenstunden des Betriebs erreichen, sonst Teilzeit.
- **Vollzeit-Wochenstunden je Mandant:** neue Einstellung in den Betriebsdaten, vorgegeben 40 Stunden.
- **Wochenstunden in Stunden oder Prozent:** Umschalter am Feld; gespeichert werden immer Stunden.
- **Basisqualifikation:** Kontrollkästchen „Basisqualifikation (§ 53b oder vergleichbar)“. Es setzt eine Qualifikation mit festem Namen, damit Vertretungsvorschlag und Ablaufwarnung unverändert weiterarbeiten. Weitere Qualifikationen bleiben als Liste.
- **Personalangaben:** neuer Abschnitt mit den Feldern des Personalbogens, geschützt durch die neuen Berechtigungen `personalakte.lesen` und `personalakte.bearbeiten`.

Nicht-Ziele:

- Vertragsdaten (Tätigkeit, Probezeit, Vertragsbeginn) und die Übergabe an die Steuerberatung. Was die Kanzlei in welchem Format braucht, ist eine offene Entscheidung (siehe `docs/feedback/2026-12-09-matthias-video.md`). Lohn und Befristung bleiben in `lohn-und-befristung`.
- Dokumente und Wiedervorlage (Nachweis der Schwerbehinderung, Befreiung von der Rentenversicherung, Führerschein usw.): Änderung `mitarbeiter-dokumente`.
- Prüfung der Minijob-Verdienstgrenze und Meldungen an die Minijob-Zentrale.
- Eine Selbstauskunft der Mitarbeitenden in der Feld-App.

## Capabilities

### New Capabilities

- `mitarbeiter-erfassung`: Beschäftigung, Wochenstunden, Basisqualifikation und Personalangaben einer Kraft.

### Modified Capabilities

Keine. Die Anforderung „Beschäftigungsart und Wochenstunden“ aus `mvp-prototyp` gilt weiter; diese Änderung legt fest, wie die Beschäftigungsart entsteht.

## Impact

- **Backend:** Migration mit der Tabelle `employee_personnel` (Verlauf ohne Werte, keine Webhooks) und der Einstellung `full_time_weekly_hours` an `tenants`; Ableitung der Beschäftigungsart beim Speichern; zwei neue Berechtigungen im Katalog.
- **Frontend:** Mitarbeiterdialog, Betriebsdaten, Mitarbeiterseite.
- **Deployment:** nur die Migration; der Hive-Compose-Stack bleibt unverändert.
- **Datenschutz:** Schwerbehinderung ist ein Gesundheitsdatum (Art. 9 DSGVO); SV-Nummer, Steuer-ID und Bankverbindung sind besonders schutzwürdig. Siehe `design.md`.
