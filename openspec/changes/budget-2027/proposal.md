# Proposal

## Why

Ab dem 01.01.2027 gelten für das Budgetkonto neue Regeln aus dem Pflegeneuordnungsgesetz (PNOG). Nahbar rechnet bisher mit 131,00 € je Monat, Übertrag ins Folgejahr und dem Gemeinsamen Jahresbetrag von 3.539,00 €. Ohne Änderung würde das Konto ab Januar 2027 Geld zeigen, das verfallen ist, und Quartalsrechnungen falsch prüfen.

**Status: Verkündung noch offen.** Der Bundestag hat das Gesetz am 11.12.2026 beschlossen, der Bundesrat am 18.12.2026. Am 22.12.2026 war es noch nicht im Bundesgesetzblatt verkündet.

- **Entlastungsbetrag (§ 45b SGB XI):** bis zu 393,00 € je Kalendervierteljahr (3 × 131,00 €) statt 131,00 € je Monat. Nicht genutztes Geld verfällt am Quartalsende. Der Rest aus 2026 bleibt bis zum 30.06.2027 nutzbar.
- **Verhinderungspflege:** Höchstbetrag je Kalenderjahr nach Pflegegrad: PG 2 1.100,00 €, PG 3 1.650,00 €, PG 4 2.375,00 €, PG 5 3.000,00 €.

Quellen sind sekundär: VdK, pflege.de und dco-care.de. Matthias hat dieselben Beträge am 13.12.2026 auf dem Planungsboard genannt. Der Gesetzestext ist nach der Verkündung gegenzuprüfen.

## What Changes

- Der Entlastungsbetrag wird ab 2027 je Kalenderquartal gewährt. Nahbar gibt ihn auf Wunsch von Matthias monatlich mit 131,00 € frei; Ungenutztes bleibt bis zum Quartalsende nutzbar und verfällt dann. Aus 2027 geht nichts nach 2028 über.
- Verhinderungspflege hat ab 2027 einen Höchstbetrag je Pflegegrad.
- Pflegegrad 1 behält den Entlastungsbetrag nur, wenn er vor dem 01.01.2027 bestand, und nur bis zum 30.06.2028. Dafür führt Nahbar das Datum „Pflegegrad seit“.
- Beide Regeln sind Daten mit Gültigkeitsdatum. Eigene Beträge von Mandanten und Kunden gelten weiter. Jahre bis 2026 rechnen unverändert.
- Prüfung beim Ausstellen, Warnungen und Prognose folgen der Quartalsregel.
- Der Jahresüberblick nennt für Quartalsjahre zusätzlich Betrag, Rest, Verfallenes und Verfallstag des laufenden Quartals.
- Budgetseite, Kundenseite und „Meine Betreuung“ zeigen die Texte, die zum Jahr passen.

Nicht-Ziele:

- Überbrückungsbetrag („Notfallbudget“) von 3.539,00 €.
- Umwandlungsanspruch nach § 45a SGB XI (eigener Change).
- „Pflegegrad seit“ und das Restbudget im CSV-Import; sie folgen in einem eigenen PR dieses Changes.
- Verlauf des Pflegegrads. Es zählt weiter der aktuelle Pflegegrad, auch für den Höchstbetrag des Jahres.
- Mandantenbeträge je Pflegegrad. Ein eigener Betrag des Mandanten gilt für alle Pflegegrade ab 2.

## Offene Fragen

1. Wann wird das Gesetz verkündet, und weicht der verkündete Text von den genannten Beträgen ab?
2. Wird die Verhinderungspflege vom Überbrückungsbetrag abgezogen, und gilt er nur für Tagespflege?
3. Welcher Höchstbetrag gilt, wenn der Pflegegrad im Jahr wechselt?

## Capabilities

### New Capabilities

Keine.

### Modified Capabilities

- `budgetkonto`: Quartalsregel, Verfall am Quartalsende und Höchstbeträge nach Pflegegrad ab 2027.
- `budgetprognose`: Die Prognose hält die Quartale ab 2027 getrennt.

## Impact

- **Backend:** Migrationen `090_budget_2027.sql` und `103_pflegegrad_seit.sql`, Paket `budget`, Laden des Kontos, Budgetkorrekturen, Meldungen.
- **Frontend:** Budgetseite, Kontoansicht, Modelle, API-Mapping.
- **Deployment:** zwei Migrationen, keine Änderung am Hive-Compose-Stack.
