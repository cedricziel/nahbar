# Design

## Quartalsbetrag

Beträge bleiben Monatsbeträge. Ein Quartal ist die Summe seiner drei Monatsbeträge, gesetzlich also 3 × 131,00 € = 393,00 €. Dadurch gelten eigene Beträge von Mandanten und Kunden ohne Umrechnung weiter.

- **Verfügbar ab dem ersten Tag.** Das Gesetz gewährt „bis zu 393 Euro“ je Kalendervierteljahr. Eine Rechnung über 393,00 € allein für Januar ist deshalb gedeckt.
- **Vertragsmonate.** Nur Monate zwischen Leistungsbeginn und Vertragsende zählen. Wer am 15.02. beginnt, hat im ersten Quartal 262,00 €, verfügbar ab Februar.
- **Verfall.** Am Quartalsende verfällt der Rest. Er geht weder ins nächste Quartal noch ins nächste Jahr.
- **Rest aus 2026.** Er folgt der bisherigen Regel: ältestes Geld zuerst, Verfall nach dem 30.06.2027.
- **Festgelegter Übertrag.** Für 2027 bleibt er möglich. Für 2028 und später lehnt das System ihn ab, weil es keinen Rest gibt.

## Regeln als Daten

- `budget_accrual_defaults` nennt je Gültigkeitsdatum den Zeitraum `month` oder `quarter`. Das Datum ist immer ein 1. Januar, damit ein Jahr nur eine Regel hat.
- `budget_rate_defaults` erhält einen optionalen Pflegegrad. Ohne Pflegegrad gilt der Betrag für alle. Es gilt weiter der jüngste Betrag; bei gleichem Datum gewinnt der Mandant auch gegen einen Betrag je Pflegegrad.
- Ein Mandantenbetrag für Verhinderungspflege mit einem Datum vor 2027 wird ab 01.01.2027 vom gesetzlichen Höchstbetrag abgelöst, wie bei jeder Gesetzesänderung. Ein eigener Betrag am Kunden gilt weiter.

Kommt das Gesetz anders oder später, ändert eine weitere Migration diese Zeilen.

## Warnungen

Verglichen werden erbrachte, nicht abgerechnete Einsätze mit dem heute verfügbaren Betrag. Im April sind die Einsätze des ersten Quartals oft noch nicht abgerechnet. Sie nutzen das Geld ihres eigenen Quartals und zählen deshalb nur, soweit sie den Übertrag verringern, der heute noch verfügbar ist. In Monatsjahren zählt wie bisher alles Offene.

## Prognose

Jedes Quartal ist ein eigener Topf. Übersteigen erbrachte und geplante Einsätze ein Quartal, ist der Rest negativ, auch wenn später Geld übrig bleibt. Sonst nennt die Prognose den Rest des vierten Quartals. Bereits abgerechnete Überschreitungen hat das Büro freigegeben; sie zählen nicht erneut.

## API

Die Antwort bleibt abwärtskompatibel. `quarter` mit `cents`, `availableCents`, `lapsedCents` und `expiresOn` kommt in Quartalsjahren hinzu und fehlt sonst. `accruedCents` läuft in Quartalsjahren bis zum Ende des laufenden Quartals, die Monatszeilen behalten den Monatsanteil. `GET /budget-rates` nennt bei gesetzlichen Beträgen den Pflegegrad.

## Datenschutz und Aufbewahrung

Keine neuen personenbezogenen Daten. Standort- und Rechnungsdaten und ihre Aufbewahrung bleiben unverändert.

## Deployment

Die Migration `090_budget_2027.sql` läuft beim Start. Der Hive-Compose-Stack ändert sich nicht. Die Regeln greifen über ihr Datum, das Deployment kann also vor dem Jahreswechsel erfolgen.
