# Proposal

## Why

Matthias plant Einsätze heute in einem anderen Programm mit einem Dialog „Planungsrhythmus“. Dort wählt er Muster wie „jede 2. Woche, Mittwoch“, „jeden Werktag“ oder „nur Sonn- und Feiertage“ und setzt „nicht an Feiertagen“. In Nahbar läuft eine Serie an genau einem Wochentag, wöchentlich oder 14-tägig. Wer zweimal die Woche kommt, braucht zwei Serien; wer täglich, alle drei Tage oder einmal im Monat kommt, lässt sich gar nicht als Serie planen. An Feiertagen entstehen Einsätze, die Nicole einzeln absagen muss. Das war in seinem Video-Feedback vom 9. Dezember 2026 die offene Frage „andere Rhythmen“.

## What Changes

- Neue Capability **planungsrhythmus**: Eine Serie bekommt ein Muster statt eines einzelnen Wochentags:
  - **Wöchentlich:** jede N. Woche (N von 1 bis 12) an einem oder mehreren Wochentagen Montag bis Sonntag, mit Startwoche.
  - **Täglich:** jeden Tag, jeden N. Tag (N von 2 bis 31, gezählt ab „gültig ab“), jeden Werktag (Montag bis Freitag), nur Sonn- und Feiertage, Samstag, Sonntag und Feiertage.
  - **Monatlich:** am 1., 2., 3., 4. oder letzten Wochentag des Monats, etwa „jeden 1. Montag“.
- Option **„Nicht an Feiertagen“**: An gesetzlichen Feiertagen in NRW entsteht kein Besuch und kein Ersatztermin. Bei Mustern, die Feiertage einschließen, gibt es die Option nicht.
- Beginn und Ende der Serie bleiben „gültig ab“ und „gültig bis“; Beginn, Ende und Dauer des Besuchs bleiben die Uhrzeiten der Serie.
- Der Dienstplan, die Konfliktprüfung, die Wochenstunden, die Veröffentlichung, die Vertretung, Kundenabwesenheiten und die Doppelbesetzung arbeiten mit jedem Muster so, wie sie heute mit 14-tägigen Serien arbeiten: Es zählen nur die Tage, an denen die Serie läuft.
- Bestehende Serien behalten ihr Verhalten: wöchentlich wird „jede Woche“ an ihrem Wochentag, 14-tägig wird „jede 2. Woche“ mit derselben Startwoche.
- Die Requirement „Rhythmus einer Serie“ in `vierzehntaegige-serien` wird auf die neuen Muster erweitert.

Nicht-Ziele:

- Der Betreuungsbedarf am Kunden, „nach Bedarf“ und die Umrechnung im offenen Bedarf (eigene Änderung `planungsrhythmus-bedarf`).
- Neue Schreibweisen im Serien- und Kundenimport. Der Import liest weiter nur „wöchentlich“ und „14-tägig“ in allen heutigen Schreibweisen; „monatlich“ bleibt dort ein unbekannter Rhythmus.
- Feiertage anderer Bundesländer und regionale Feiertage; Nahbar richtet sich nach der AnFöVO NRW.
- Ein Ersatztermin für einen ausgefallenen Feiertag.
- Die weiteren Felder seines bisherigen Dialogs: Einsatz-Slots 1–4, Preiskategorie, „Leistung berechnen“ und „Keine Folgeverordnung“. Sie stehen als Frage auf der Entscheidungsliste.

## Capabilities

### New Capabilities

- `planungsrhythmus`: Muster einer Serie (wöchentlich, täglich, monatlich), die Option „Nicht an Feiertagen“ und wie Planung, Konflikte und Wochenstunden damit rechnen.

### Modified Capabilities

- `vierzehntaegige-serien`: „Rhythmus einer Serie“ lässt alle Muster aus `planungsrhythmus` zu; 14-tägig ist „jede 2. Woche“.

## Impact

- **Backend:** Migration für die Musterfelder an `assignments`, eine gemeinsame Regel „läuft die Serie an diesem Tag“ für Besuchserzeugung, Wochenansicht, Konflikte, Abwesenheiten und Wochenstunden; Validierung und Fehlermeldungen auf Deutsch.
- **Frontend:** Rhythmusfelder im Serien-Dialog (`series_rhythm_fields.dart`), Anzeige des Musters im Dienstplan.
- **Deployment:** nur die Migration; der Hive-Compose-Stack bleibt unverändert.
- **Datenschutz:** keine neuen personenbezogenen Daten.
