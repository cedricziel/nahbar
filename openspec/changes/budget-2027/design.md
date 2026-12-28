# Design

## Ansparen im Quartal

Beträge bleiben Monatsbeträge. Innerhalb eines Quartals sammeln sie sich an, gesetzlich also bis 3 × 131,00 € = 393,00 €. Dadurch gelten eigene Beträge von Mandanten und Kunden ohne Umrechnung weiter.

- **Gutschrift je Monat.** Januar 131,00 €, Februar 262,00 €, März 393,00 €, April wieder 131,00 €. So hat es der Auftraggeber am 28.12.2026 entschieden; es entspricht dem Änderungswunsch von Matthias vom 13.12.2026. Die erste Fassung stellte die 393,00 € ab dem ersten Tag des Quartals bereit und wurde vor dem 01.01.2027 ersetzt.
- **Vertragsmonate.** Nur Monate zwischen Leistungsbeginn und Vertragsende zählen. Wer am 15.02. beginnt, hat im Februar 131,00 € und im März 262,00 €.
- **Verfall.** Am Quartalsende verfällt der Rest. Er geht weder ins nächste Quartal noch ins nächste Jahr.
- **Rest aus 2026.** Er ist ein eigener Topf bis zum 30.06.2027, ohne monatliche Freigabe. Verbraucht wird zuerst, was zuerst verfällt: von Januar bis März erst das Quartal (31.03.), dann der Rest aus 2026. Von April bis Juni verfallen beide am 30.06.; dann geht der Rest aus 2026 vor.
- **Festgelegter Übertrag.** Für 2027 bleibt er möglich. Für 2028 und später lehnt das System ihn ab, weil es keinen Rest gibt.

## Pflegegrad 1

Ab 2027 hängt der Entlastungsbetrag bei Pflegegrad 1 vom Datum „Pflegegrad seit“ ab (`clients.care_level_since`). Lag der Beginn vor dem 01.01.2027 oder fehlt er, gilt der Betrag bis zum 30.06.2028; danach und bei späterem Beginn ist er 0. Das gilt auch für eigene Beträge des Kunden, wie bei der Verhinderungspflege unter Pflegegrad 2. Maßgeblich ist der aktuelle Pflegegrad: Nach einer Höherstufung entfällt die Grenze. Der Rest aus 2026 ist ein eigener Topf und bleibt unberührt.

## Restbudget im Import

Das Feld „Restbudget § 45b aus 2026“ legt beim Kunden einen festgelegten Übertrag für 2027 an, denselben Eintrag wie „Übertrag festlegen“ auf der Kundenseite. Das Büro kann ihn dort ändern oder löschen. Eine leere Zelle legt nichts an; dann gilt der Rest, den Nahbar aus 2026 errechnet. `0,00` hält fest, dass nichts übrig ist.

## Regeln als Daten

- `budget_accrual_defaults` nennt je Gültigkeitsdatum den Zeitraum `month` oder `quarter`. Das Datum ist immer ein 1. Januar, damit ein Jahr nur eine Regel hat. `care_level_1_until` nennt dort den letzten Tag für Pflegegrad 1.
- `budget_rate_defaults` erhält einen optionalen Pflegegrad. Ohne Pflegegrad gilt der Betrag für alle. Es gilt weiter der jüngste Betrag; bei gleichem Datum gewinnt der Mandant auch gegen einen Betrag je Pflegegrad.
- Ein Mandantenbetrag für Verhinderungspflege mit einem Datum vor 2027 wird ab 01.01.2027 vom gesetzlichen Höchstbetrag abgelöst, wie bei jeder Gesetzesänderung. Ein eigener Betrag am Kunden gilt weiter.

Kommt das Gesetz anders oder später, ändert eine weitere Migration diese Zeilen.

## Warnungen

Verglichen werden erbrachte, nicht abgerechnete Einsätze mit dem heute verfügbaren Betrag. Im April sind die Einsätze des ersten Quartals oft noch nicht abgerechnet. Sie nutzen das Geld ihres eigenen Quartals und zählen deshalb nur, soweit sie den Übertrag verringern, der heute noch verfügbar ist. In Monatsjahren zählt wie bisher alles Offene.

Offene Einsätze können außerdem über dem Betrag liegen, der bis zu ihrem Leistungsmonat freigegeben war, obwohl der heute verfügbare Betrag reicht: 200,00 € für Januar sind im März zu 131,00 € gedeckt. `overdrawnCents` nennt diesen Teil; ist er größer als 0, gilt das Budget als überschritten.

## Prognose

Jedes Quartal ist ein eigener Topf mit dem vollen Betrag seiner drei Monate, so wie die Prognose bis 2026 das ganze Jahr als einen Topf sieht. Übersteigen erbrachte und geplante Einsätze ein Quartal, ist der Rest negativ, auch wenn später Geld übrig bleibt. Sonst nennt die Prognose den Rest des vierten Quartals. Bereits abgerechnete Überschreitungen hat das Büro freigegeben; sie zählen nicht erneut.

## API

Die Antwort bleibt abwärtskompatibel. `quarter` mit `cents`, `availableCents`, `lapsedCents` und `expiresOn` kommt in Quartalsjahren hinzu und fehlt sonst. `quarter.cents` ist der volle Betrag des Quartals, `quarter.availableCents` der bis heute freigegebene, noch nicht verbrauchte Teil. `accruedCents` summiert wie bisher die Monate bis heute. `GET /budget-rates` nennt bei gesetzlichen Beträgen den Pflegegrad.

## Datenschutz und Aufbewahrung

Neu ist „Pflegegrad seit“, ein Gesundheitsdatum wie der Pflegegrad. Es wird mit ihm anonymisiert. Standort- und Rechnungsdaten und ihre Aufbewahrung bleiben unverändert.

## Deployment

Die Migrationen `090_budget_2027.sql` und `103_pflegegrad_seit.sql` laufen beim Start. Der Hive-Compose-Stack ändert sich nicht. Die Regeln greifen über ihr Datum, das Deployment kann also vor dem Jahreswechsel erfolgen.
