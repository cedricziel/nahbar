# Proposal

## Why

Im Erstgespräch hält Matthias fest, an welchen Tagen und wie oft ein Kunde betreut werden möchte. Der Betreuungsbedarf in Nahbar kennt nur „wöchentlich 1x–7x“ und „14-tägig“. Einen Kunden, der werktags, alle drei Tage, einmal im Monat oder nur nach Anruf betreut wird, kann er nicht erfassen, und gewünschte Wochentage gehen verloren. Mit `planungsrhythmus-serien` können Serien diese Muster; der Bedarf und der offene Bedarf müssen dieselben Muster verstehen (Video-Feedback vom 9. Dezember 2026, „andere Rhythmen“ und „Gewünschte Tage / Frequenz“).

## What Changes

- Der Rhythmus des Betreuungsbedarfs wird ein Muster wie bei Serien: wöchentlich jede N. Woche mit 1–7 Besuchen und optionalen Wunschtagen, täglich, monatlich, außerdem **„nach Bedarf“**. Die Option „Nicht an Feiertagen“ gibt es auch hier.
- **„Nach Bedarf“** erzeugt keine Planungslücke: Der Kunde erscheint nicht im offenen Bedarf.
- Der **offene Bedarf** rechnet jedes Muster auf durchschnittliche Besuche je Woche um (werktags 5, jeden 3. Tag 2,33, monatlich 0,23 usw.) und vergleicht wie bisher Besuche und Minuten.
- **Einplanen aus dem Bedarf:** Wunschtage sind vorausgewählt; tägliche und monatliche Bedarfe ergeben genau eine Serie mit demselben Muster.
- Bestehender Bedarf und der Kundenimport bleiben gleich: „wöchentlich nx“ und „14-tägig“ werden jede Woche bzw. jede 2. Woche.

Nicht-Ziele:

- Neue Schreibweisen im Import (etwa „werktags“ oder „monatlich“); „monatlich“ bleibt im Import ein unbekannter Rhythmus.
- Ein automatischer Planer; Nahbar legt weiter nie selbst Tag, Uhrzeit oder Kraft fest.
- Feiertage anderer Bundesländer.
- Budgetwünsche aus dem Erstgespräch (Privat, § 45b, § 45a, Verhinderungspflege) und Budgetprognosen; sie gehören zu eigenen Änderungen.

## Capabilities

### New Capabilities

Keine.

### Modified Capabilities

- `betreuungsbedarf`: Rhythmus als Muster mit „nach Bedarf“ und Wunschtagen, Umrechnung im offenen Bedarf, Einplanen nach Muster.

## Impact

- **Abhängigkeit:** setzt `planungsrhythmus-serien` voraus (Muster und `seriesRunsOn`).
- **Backend:** Migration für die Musterfelder des Bedarfs an `clients`, Validierung, Umrechnung im offenen Bedarf, Anlegen der Serien aus dem Bedarf.
- **Frontend:** Bedarf-Dialog (`care_demand_dialog.dart`), Anzeige auf der Kundenseite, Planungsdialog im offenen Bedarf.
- **Deployment:** nur die Migration; der Hive-Compose-Stack bleibt unverändert.
- **Datenschutz:** keine neuen personenbezogenen Daten.
