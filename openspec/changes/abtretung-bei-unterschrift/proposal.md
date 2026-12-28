# Abtretungserklärung je Budget

## Why

Matthias hat am 15. Dezember 2026 auf dem Planungsboard eine Auswahl der Abtretung bei der Monatsunterschrift gewünscht (Änderungswunsch 4). Sie ist mit Migration 091 gebaut.

Am 28. Dezember 2026 hat er das auf dem Board anders entschieden: Der Kunde unterschreibt die Abtretungserklärung einmal je Budget. Solange sie in den Stammdaten gültig ist, steht ihr Text automatisch auf jedem Leistungsnachweis. Eine Auswahl bei jeder Monatsunterschrift entfällt.

Heute kennt Nahbar nur eine Erklärung am Kunden, ohne Budget. Einen Widerruf, zwei Erklärungen nacheinander und eine Erklärung für die Verhinderungspflege kann es nicht abbilden.

## What Changes

Die Änderung kommt in vier Schritten. Jeder Schritt bringt seinen Teil der Spezifikation mit.

1. **Abtretungserklärung je Budget.** Entlastungsbetrag (§ 45b SGB XI), Verhinderungspflege (§ 39 SGB XI) und Umwandlungsanspruch (§ 45a SGB XI) haben je eine eigene Erklärung mit „gültig ab“ und „gültig bis“. Bestehende Abtretungen werden zu Papiererklärungen für den Entlastungsbetrag.
2. **Text auf dem Leistungsnachweis aus den Stammdaten.** Der Text erscheint für jedes genutzte Budget mit gültiger Erklärung. Die Auswahl bei der Monatsunterschrift, ihre Voreinstellung und der Hinweis auf eine herausgenommene Abtretung entfallen. Unterschriebene und freigegebene Monate behalten ihre bisherige Zeile.
3. **Digital unterschreiben.** Der Kunde unterschreibt die Erklärung im eigenen Zugang oder auf einem Gerät der Verwaltung. Nahbar hält den Ort der Unterschrift fest und liefert ein PDF.
4. **Erklärungen auf der Kundenseite.** Die Verwaltung sieht je Budget Gültigkeit und Dokument, lädt Papiererklärungen hoch und trägt Widerrufe ein.

## Nicht-Ziele

- Keine Änderung daran, an wen abgerechnet wird. Die Rechnung an die Pflegekasse prüft weiter nur die Erklärung für den Entlastungsbetrag. Die Prüfung je Budget kommt mit der Änderung `budgetkaskade`.
- Keine Übernahme der Voreinstellung „Verhinderungspflege“ als Erklärung. Eine Voreinstellung belegt keine Unterschrift.
- Keine Änderung an unterschriebenen Nachweisen und ausgestellten Rechnungen.
- Keine Tagespflege; Nahbar hat dieses Leistungsangebot nicht.

## Offene Fragen an Matthias

1. Passt der Wortlaut der digitalen Erklärung? Vorgesehen ist: „Ich beauftrage die Pflegekasse, die mir zustehenden Leistungen nach § 45b SGB XI ab dem <Datum> bis auf Widerruf an die <Firma> zu zahlen.“ Er muss vor dem Deployment von Schritt 3 bestätigt sein.
