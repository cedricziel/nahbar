# Tasks

## 1. Backend

- [ ] 1.1 Fahrt vom Typ „Einkauf“ am Einsatz, die die automatische Fahrtenkette nicht ersetzt; Verifikation: Story-Tests der Capability `einkaufsfahrten`
- [ ] 1.2 Fahrt in Monatsabrechnung, PDF, CSV und Lohnexport; Verifikation: Story-Test zu „Erstattung an die Kraft“
- [ ] 1.3 Nachtragsabrechnung für Fahrten, die nach dem Einreichen eintreffen; Verifikation: Story-Test „Fahrt nach der Unterschrift“
- [ ] 1.4 Keine Kilometer auf Leistungsnachweis und Rechnungen, kein Budgetverbrauch; Verifikation: Story-Test „Rechnung nach einer Einkaufsfahrt“

## 2. App

- [ ] 2.1 Eingabe am laufenden Einsatz und beim Check-out, auch ohne Netz; Verifikation: Widget-Test bei 320 px
- [ ] 2.2 Einkaufsfahrten in Tagesprüfung und auf der Fahrtkostenseite, Kennzeichen „Nachtrag“; Verifikation: Widget-Tests

## 3. Auslieferung

- [ ] 3.1 Deploy auf Hive und URL melden, spätestens vor dem 01.04.2027; Verifikation: `/readyz` der neuen Version antwortet
