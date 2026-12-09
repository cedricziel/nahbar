# Lohn, Befristung und Entlastungsbetrag in Import und Stammdaten

## Warum

Matthias' Mitarbeiterliste enthält je Person „Befristet bis“, „Grundlohn €/Std.“, „Zulage §45b €/Std.“, „Gesamtlohn €/Std.“ und einen rechnerischen Monatsbruttolohn. Der Import verwirft diese Spalten, und Nahbar hat kein Feld für Lohn oder Befristung. Bei den Kunden will Matthias festhalten, ob ein Kunde Anspruch auf den Entlastungsbetrag nach § 45b SGB XI hat und ob er ihn nutzt.

Bestand, geprüft im Code:

| Angabe | heute | diese Änderung |
| ------ | ----- | -------------- |
| Austrittsdatum (`employees.exit_date`) | vorhanden, beendet die Planung hart | bleibt |
| Befristung (Vertragsende) | fehlt | **neu** `employees.contract_end` |
| Stundenlohn, Monatsgehalt mit Gültigkeit | fehlt | **neu** Tabelle `employee_wages` |
| Anspruch auf Entlastungsbetrag | vorhanden: ab Pflegegrad 1 mit dem gesetzlichen Betrag (`budget_rate_defaults`, `budget_rates`), je Kunde abweichend über `clients.budget_cents`, Jahreskonto aus `entlastungsbetrag-jahreskonto` | bleibt; neu im Import und sichtbar als „Anspruch“ |
| Nutzung des Entlastungsbetrags | fehlt | **neu** `clients.relief_in_use` |
| Verhinderungs- und Kurzzeitpflege (§ 42a), Budgetsätze | vorhanden | bleibt |

## Was sich ändert

- **Lohn:** Je Mitarbeiter:in eine Lohnhistorie mit „gültig ab“, Stundenlohn und/oder Monatsgehalt. Die Mitarbeiterseite zeigt den aktuell gültigen Lohn und die Historie. Lohn sehen und pflegen nur Zugänge mit den neuen Berechtigungen `verguetung.lesen` und `verguetung.bearbeiten`.
- **Befristung:** Ein optionales Vertragsende „befristet bis“. Die Mitarbeiterliste markiert Befristungen, die in den nächsten 30 Tagen enden; die Serienplanung warnt weich, wenn eine Serie über die Befristung hinaus läuft. Anders als das Austrittsdatum beendet die Befristung keine Planung.
- **Entlastungsbetrag:** Die Kundenseite zeigt den Anspruch (Betrag je Monat aus Pflegegrad und Budgetsatz, oder „kein Anspruch“) und die Nutzung („genutzt“, „nicht genutzt“, „nicht erfasst“). Die Kundenliste lässt sich nach Nutzung filtern.
- **Import Mitarbeitende:** neue Felder „Befristet bis“, „Stundenlohn“, „Monatsgehalt“ und „Lohn gültig ab“ mit Aliassen, darunter Matthias' „Gesamtlohn €/Std.“. Der rechnerische Monatsbruttolohn wird bewusst nicht zugeordnet.
- **Import Kunden:** neue Felder „Entlastungsbetrag genutzt“ (ja/nein) und „Entlastungsbetrag (€/Monat)“ für einen abweichenden Monatsbetrag.

## Szenarien

Capability `lohn-und-befristung` (neu):

1. Stundenlohn erfassen
2. Lohnerhöhung ab einem Datum
3. Monatsgehalt statt Stundenlohn
4. Lohn ohne Betrag
5. Lohn nur für Berechtigte
6. Befristung erfassen
7. Befristung endet bald
8. Serie über die Befristung hinaus
9. Befristung vor dem Eintritt
10. Matthias' Mitarbeiterliste mit Lohn und Befristung
11. Lohn gültig ab im Import
12. Unlesbarer Lohn im Import
13. Lohnspalten ohne Berechtigung

Capability `entlastungsbetrag-nutzung` (neu):

14. Anspruch aus dem Pflegegrad
15. Nutzung erfassen
16. Kunden nach Nutzung filtern
17. Entlastungsbetrag importieren
18. Unlesbare Nutzung im Import

## Nicht-Ziele

- Keine Lohnabrechnung, keine Lohnsteuer, Sozialversicherung oder Minijob-Prüfung. Nahbar speichert den Lohn als Stammdatum.
- Keine Aufteilung in Grundlohn und Zulage: Gespeichert wird der Gesamtstundenlohn. „Grundlohn €/Std.“ und „Zulage §45b €/Std.“ bleiben im Import unzugeordnet (siehe Offene Fragen).
- Keine Personalkosten in Auslastung, Übersicht oder Rechnungen.
- Keine automatische Verlängerung oder Beendigung bei Ablauf einer Befristung; das Austrittsdatum setzt weiter das Büro.
- Kein neuer Abrechnungsweg für Kunden, die den Entlastungsbetrag nicht nutzen; Budgetanzeige und Rechnungen bleiben, wie sie sind.
- Kein Pflegegrad-Verlauf; der Anspruch folgt dem aktuellen Pflegegrad, wie im Jahreskonto.

## Offene Fragen

Annahmen, die Matthias bestätigen soll:

1. **Gesamtlohn statt Grundlohn plus Zulage:** Nahbar speichert einen Stundenlohn und ordnet ihm „Gesamtlohn €/Std.“ zu. Braucht Matthias die „Zulage §45b“ getrennt, etwa weil sie an der Tätigkeit hängt?
2. **Wer sieht Löhne:** `buero`, `geschaeftsfuehrung` und `verwaltung` erhalten die neuen Berechtigungen, `pdl`, `teamleitung` und `betreuungskraft` nicht. Auch die eigene Person sieht ihren Lohn in Nahbar nicht.
3. **Befristung und Planung:** Eine Serie über das Vertragsende hinaus ist nur eine Warnung, weil Befristungen oft verlängert werden. Das Austrittsdatum bleibt die harte Grenze.
4. **„Genutzt“ heißt:** Der Kunde setzt seinen Entlastungsbetrag für Leistungen dieses Dienstes ein. Hat „nicht genutzt“ Folgen, etwa keine Budgetwarnungen oder Rechnungen nur an den Kunden? Die Spec ändert daran nichts.
5. **Anspruch ab Pflegegrad 1:** Der Anspruch folgt dem Pflegegrad (1 bis 5) und dem gültigen Budgetsatz; Pflegegrad 0 heißt „kein Anspruch“.

## Auswirkungen

- **API:** Migration 064 (Spalten `employees.contract_end`, `clients.relief_in_use`, Tabelle `employee_wages`), zwei Berechtigungen im Modul `kern`, Endpunkte für die Lohnhistorie, Felder an Mitarbeitenden und Kunden, sechs Importfelder.
- **App:** Abschnitt „Vergütung“ und Befristung auf der Mitarbeiterseite, Felder im Mitarbeiter- und Kundendialog, Markierung in der Mitarbeiterliste, Anzeige und Filter für den Entlastungsbetrag.
- **Daten:** Löhne sind besonders schutzwürdige Personaldaten; Zugriff, Datenauskunft und Löschung im Design.
- **Betrieb:** keine neuen Dienste oder Umgebungsvariablen.
