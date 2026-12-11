# budgetprognose Specification

## Purpose

Matthias sieht früh, ob der geplante Betreuungsumfang einer Kundin mit dem Entlastungsbetrag bis Jahresende auskommt.

## Requirements

### Requirement: Prognose des Entlastungsbetrags bis Jahresende

Das System SHALL je Kunde für das laufende Jahr eine Prognose des Entlastungsbetrags berechnen. Sie MUST bestehen aus dem Verbrauch laut Budgetkonto, dem Betrag erbrachter, noch nicht an einen Kostenträger abgerechneter Einsätze und dem Betrag geplanter Einsätze von morgen bis 31.12. Gegenübergestellt MUST der Anspruch bis 31.12. einschließlich des noch nicht verfallenen Übertrags. Nur Einsätze, die an den Kostenträger gehen würden, MUST zählen; Privatrechnungen, abgesagte und ausgesetzte Einsätze MUST NOT zählen. Bewertet MUST jeder Einsatz wie bei der Abrechnung: angefangene Viertelstunde, Preis am Einsatztag und eine Zusatzleistung wie die Anfahrtspauschale, bei einer abweichenden Vereinbarung des Kunden mit deren Betrag und bei einer Doppelbesetzung je Kraft. Erbrachte wie geplante Einsätze MUST mit der Zusatzleistung genau so viel zählen, wie das Budgetkonto sie nach der Abrechnung zählt. Ergebnis MUST der prognostizierte Rest am 31.12. sein und, falls er negativ wird, der Tag des Einsatzes, mit dem die Summe der Einsätze den Anspruch bis 31.12. übersteigt.

#### Scenario: Plan reicht bis Jahresende

- **WHEN** Frau Meier am 1. Oktober 2026 bis Jahresende noch 600,00 € zur Verfügung hat (Anspruch bis 31.12. einschließlich Übertrag abzüglich Verbrauch) und ihre Serie bis Jahresende 12 Einsätze zu je 45,00 € vorsieht
- **THEN** zeigt die Prognose 540,00 € geplant und 60,00 € Rest am 31.12.2026

#### Scenario: Plan erschöpft das Budget

- **WHEN** Frau Meier am 1. Oktober 2026 bis Jahresende noch 300,00 € zur Verfügung hat und ihre wöchentliche Serie an allen 13 Dienstagen bis Jahresende Einsätze zu je 45,00 € vorsieht
- **THEN** zeigt die Prognose einen Rest von minus 285,00 € und als Tag der Erschöpfung den 17. November 2026, den siebten Einsatz

#### Scenario: Erbrachte, noch nicht abgerechnete Einsätze

- **WHEN** Frau Meier im November drei abgeschlossene Einsätze zu je 45,00 € hat, die noch nicht abgerechnet sind
- **THEN** zählt die Prognose diese 135,00 € zum Verbrauch, auch wenn das Budgetkonto sie noch nicht als Verbrauch führt

#### Scenario: Zusatzleistung zählt in der Prognose

- **WHEN** Frau Meier im November einen abgeschlossenen Einsatz und eine abgeschlossene Doppelbesetzung zu je 45,00 € mit 5,00 € Anfahrtspauschale je Kraft hat, einen geplanten Einsatz im November und einen im Dezember, ab 1. Dezember gilt für sie eine abweichende Vereinbarung von 2,50 €, und ihre Serie sieht weitere Einsätze zu je 45,00 € vor
- **THEN** zählt die Prognose die erbrachten Einsätze mit 150,00 €, wie das Budgetkonto sie führt, den geplanten Einsatz im November mit 50,00 €, den im Dezember mit 47,50 € und jeden Serieneinsatz mit seiner Zusatzleistung am Einsatztag

#### Scenario: Privat abgerechnete und abgesagte Einsätze

- **WHEN** Frau Meier einen geplanten Einsatz abgesagt hat und ein anderer Kunde nur privat abgerechnet wird
- **THEN** zählt der abgesagte Einsatz nicht zur Prognose, und für den Privatkunden zeigt das System keine Prognose

### Requirement: Serien fortschreiben

Für die Prognose MUST das System jede aktive Serie des Kunden bis zu ihrem Ende oder bis 31.12. fortschreiben, auch für Wochen, in denen noch keine Einsätze angelegt sind. Ihr Rhythmus MUST gelten, eine 14-tägige Serie zählt nur in ihren Wochen. Bereits angelegte Einsätze MUST statt der Serie zählen, damit ein verschobener oder abgesagter Einsatz nicht doppelt oder trotzdem gezählt wird. Eine Doppelbesetzung MUST mit beiden Kräften zählen, wie sie abgerechnet wird. Tage einer erfassten Kundenabwesenheit MUST NOT zählen.

#### Scenario: Serie ohne angelegte Einsätze

- **WHEN** für Frau Meier Einsätze bis Ende Oktober angelegt sind und ihre Serie unbefristet weiterläuft
- **THEN** zählt die Prognose auch die Dienstage im November und Dezember

#### Scenario: Serie endet vor Jahresende

- **WHEN** die Serie von Frau Meier am 30. November 2026 endet
- **THEN** zählt die Prognose keine Einsätze im Dezember

#### Scenario: Abwesenheit im Plan

- **WHEN** Frau Meier vom 1. bis 14. Dezember 2026 als abwesend erfasst ist
- **THEN** zählt die Prognose für diese zwei Wochen keine Einsätze

### Requirement: Prognose abrufen

Der Jahresüberblick des Budgetkontos SHALL für das laufende Jahr die Prognose enthalten: geplanter Betrag, prognostizierter Rest am 31.12. und gegebenenfalls den Tag der Erschöpfung. Für vergangene Jahre MUST die Prognose fehlen. Die Budgetliste MUST dieselben Werte je Kunde liefern. Büro, PDL und Teamleitung MUST die Prognose lesen dürfen; Kundinnen und Kunden und Betreuungskräfte MUST NOT.

#### Scenario: Kundin sieht keine Prognose

- **WHEN** Frau Meier mit ihrem Kundenzugang ihr Budgetkonto abruft
- **THEN** enthält die Antwort ihr Konto ohne Prognose

#### Scenario: Vergangenes Jahr

- **WHEN** Nicole das Budgetkonto von Frau Meier für 2025 abruft
- **THEN** enthält die Antwort keine Prognose

### Requirement: Prognose auf der Kundenseite

Die Budgetkarte auf der Kundenseite SHALL neben verbraucht und verfügbar die „Prognose Jahresende“ zeigen. Reicht der Betrag nicht, MUST die Karte als Warnung erscheinen mit dem Text „Achtung: Budget voraussichtlich am <Datum> ausgeschöpft“. Die Karte MUST zur Budgetsteuerung des Kunden führen und bei 320 px und 1280 px lesbar sein.

#### Scenario: Warnung auf der Kundenseite

- **WHEN** Matthias die Kundenseite von Frau Meier öffnet und die Prognose am 17. November 2026 erschöpft ist
- **THEN** zeigt die Budgetkarte „Achtung: Budget voraussichtlich am 17.11.2026 ausgeschöpft“ und den Rest „−285,00 €“

#### Scenario: Ausreichendes Budget

- **WHEN** die Prognose von Frau Meier 60,00 € Rest am 31.12. ergibt
- **THEN** zeigt die Budgetkarte „Prognose Jahresende: 60,00 € übrig“ ohne Warnung

### Requirement: Prognose in der Budgetsteuerung

Die Budgetsteuerung SHALL je Kunde die Spalten „Prognose Jahresende“ und „ausgeschöpft am“ zeigen. Beide Spalten MUST sortierbar sein, die Summenzeile MUST die Prognosen der gefilterten Zeilen addieren, und ein Filter „reicht nicht bis Jahresende“ MUST nur Kunden mit negativem Rest zeigen. Der Export MUST beide Spalten mit Filter und Sortierung enthalten.

#### Scenario: Engpässe finden

- **WHEN** Matthias in der Budgetsteuerung den Filter „reicht nicht bis Jahresende“ setzt und nach „ausgeschöpft am“ sortiert
- **THEN** sieht er nur Kunden mit negativem Rest, der früheste Tag zuerst, und der Export enthält genau diese Zeilen
