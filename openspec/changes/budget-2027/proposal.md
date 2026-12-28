# Proposal

## Why

Ab dem 01.01.2027 gelten für das Budgetkonto neue Regeln aus dem Pflegeneuordnungsgesetz (PNOG). Nahbar rechnet bisher mit 131,00 € je Monat, Übertrag ins Folgejahr und dem Gemeinsamen Jahresbetrag von 3.539,00 €. Ohne Änderung würde das Konto ab Januar 2027 Geld zeigen, das verfallen ist, und Quartalsrechnungen falsch prüfen.

**Status: Verkündung noch offen.** Der Bundestag hat das Gesetz am 11.12.2026 beschlossen, der Bundesrat am 18.12.2026. Am 22.12.2026 war es noch nicht im Bundesgesetzblatt verkündet.

- **Entlastungsbetrag (§ 45b SGB XI):** 131,00 € je Monat, nur noch innerhalb des Kalendervierteljahrs ansparbar (höchstens 393,00 €). Nicht genutztes Geld verfällt am Quartalsende. Der Rest aus 2026 bleibt bis zum 30.06.2027 nutzbar.
- **Verhinderungspflege:** Höchstbetrag je Kalenderjahr nach Pflegegrad: PG 2 1.100,00 €, PG 3 1.650,00 €, PG 4 2.375,00 €, PG 5 3.000,00 €.

Quellen sind sekundär: VdK, pflege.de und dco-care.de. Matthias hat dieselben Beträge am 13.12.2026 auf dem Planungsboard genannt. Der Gesetzestext ist nach der Verkündung gegenzuprüfen.

## What Changes

- Der Entlastungsbetrag sammelt sich ab 2027 Monat für Monat innerhalb des Quartals an, verfällt am Quartalsende und beginnt im neuen Quartal wieder beim Betrag des ersten Monats. Aus 2027 geht nichts nach 2028 über.
- Verhinderungspflege hat ab 2027 einen Höchstbetrag je Pflegegrad.
- Beide Regeln sind Daten mit Gültigkeitsdatum. Eigene Beträge von Mandanten und Kunden gelten weiter. Jahre bis 2026 rechnen unverändert.
- Prüfung beim Ausstellen, Warnungen und Prognose folgen der Quartalsregel.
- Der Jahresüberblick nennt für Quartalsjahre zusätzlich Betrag, Rest, Verfallenes und Verfallstag des laufenden Quartals.
- Budgetseite, Kundenseite und „Meine Betreuung“ zeigen die Texte, die zum Jahr passen.

Nicht-Ziele:

- Überbrückungsbetrag („Notfallbudget“) von 3.539,00 €.
- Umwandlungsanspruch nach § 45a SGB XI.
- Neue Regeln für Pflegegrad 1. Der Entlastungsbetrag bleibt für PG 1 wie für alle anderen.
- Verlauf des Pflegegrads. Es zählt weiter der aktuelle Pflegegrad, auch für den Höchstbetrag des Jahres.
- Mandantenbeträge je Pflegegrad. Ein eigener Betrag des Mandanten gilt für alle Pflegegrade ab 2.

## Offene Fragen

1. Wann wird das Gesetz verkündet, und weicht der verkündete Text von den genannten Beträgen ab?
2. Wird die Verhinderungspflege vom Überbrückungsbetrag abgezogen, und gilt er nur für Tagespflege?
3. Wie funktioniert der Umwandlungsanspruch nach § 45a ab 2027?
4. Neue Fälle mit PG 1 sollen ab 2027 nichts mehr erhalten, bestehende bis zum 30.06.2028. Die Quellen nennen verschiedene Beträge, und Nahbar kennt den Beginn des Pflegegrads nicht. Bis zur Klärung zeigt Nahbar für neue PG-1-Kunden daher möglicherweise zu viel Budget.
5. Welcher Höchstbetrag gilt, wenn der Pflegegrad im Jahr wechselt?

## Capabilities

### New Capabilities

Keine.

### Modified Capabilities

- `budgetkonto`: Quartalsregel, Verfall am Quartalsende und Höchstbeträge nach Pflegegrad ab 2027.
- `budgetprognose`: Die Prognose hält die Quartale ab 2027 getrennt.

## Impact

- **Backend:** Migration `090_budget_2027.sql`, Paket `budget`, Laden des Kontos, Budgetkorrekturen, Meldungen.
- **Frontend:** Budgetseite, Kontoansicht, Modelle, API-Mapping.
- **Deployment:** eine Migration, keine Änderung am Hive-Compose-Stack.
