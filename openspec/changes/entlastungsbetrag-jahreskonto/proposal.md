# Proposal

## Why

Das Budget wird heute als harte Monatsgrenze geführt (Issue #132). Verbrauch, Warnungen und die Prüfung beim Ausstellen zählen nur den laufenden Kalendermonat. Eine Quartalsrechnung über 3 × 131 € gilt damit als Überschreitung, und wer im Oktober nichts genutzt hat, bekommt im November trotzdem eine Warnung. Das Verhinderungspflege-Budget wird gespeichert, aber nie verrechnet, und sein Standardwert von 1.612 € ist veraltet.

Die Rechtslage (Stand 05.12.2026):

- **Entlastungsbetrag, § 45b Abs. 1 SGB XI:** „bis zu 131 Euro monatlich“, seit 01.01.2025 (vorher 125 €). Nach Abs. 1 Satz 5 kann die Leistung „innerhalb des jeweiligen Kalenderjahres in Anspruch genommen werden“; ein nicht verbrauchter Betrag „kann … in das folgende Kalenderhalbjahr übertragen werden“, also bis zum 30.06. des Folgejahres. Der Anspruch entsteht nach Abs. 2, sobald die Voraussetzungen vorliegen. Quellen: [§ 45b SGB XI](https://www.gesetze-im-internet.de/sgb_11/__45b.html), [BMG, Leistungsbeträge 2025](https://www.bundesgesundheitsministerium.de/fileadmin/Dateien/3_Downloads/P/Pflegeversicherung_Leistungsbeitraege/Uebersicht_Leistungsbetraege_2025.pdf), [BMG, Leistungsbeträge 2026](https://www.bundesgesundheitsministerium.de/fileadmin/Dateien/3_Downloads/P/Pflegeversicherung_Leistungsbeitraege/Uebersicht_Leistungsbetraege_2026.pdf).
- **Verhinderungspflege, § 42a SGB XI:** Seit 01.07.2025 haben Pflegebedürftige ab Pflegegrad 2 einen „Gemeinsamen Jahresbetrag“ für Verhinderungs- und Kurzzeitpflege von „bis zu 3 539 Euro je Kalenderjahr“. Bis 30.06.2025 galten 1.685 € für Verhinderungspflege (2024: 1.612 €). Ein Übertrag ins Folgejahr ist nicht vorgesehen. Quellen: [§ 42a SGB XI](https://www.gesetze-im-internet.de/sgb_11/__42a.html), [vdek, Gemeinsamer Jahresbetrag](https://www.vdek.com/presse/glossar_gesundheitswesen/gemeinsamer-jahresbetrag-pflege.html), [Verbraucherzentrale](https://www.verbraucherzentrale.de/wissen/gesundheit-pflege/alles-fuer-pflegende-angehoerige/wie-funktioniert-der-gemeinsame-jahresbetrag-fuer-verhinderungspflege-und-kurzzeitpflege-105845).
- **Ausblick:** Das Pflegeneuordnungsgesetz (PNOG) liegt seit 30.09.2026 als Regierungsentwurf vor und soll den Entlastungsbetrag ab 2027 umbauen. Es ist nicht verabschiedet ([BMG, Erläuterung PNOG](https://www.bundesgesundheitsministerium.de/fileadmin/Dateien/3_Downloads/P/PNOG/PNOG_Erlaeuterung_Massnahmen.pdf)). Deshalb sind alle Beträge Daten mit Gültigkeitsdatum und kein Code.

## What Changes

- Je Kunde und Kalenderjahr führt das System ein **Budgetkonto** für den Entlastungsbetrag: Anspruch je Monat ab Leistungsbeginn, Verbrauch aus ausgestellten Rechnungen an den Kostenträger nach Leistungsmonat, Übertrag aus dem Vorjahr bis 30.06., danach Verfall. Verbraucht wird das älteste Geld zuerst.
- Die **Verhinderungspflege** wird gegen ihren Jahresbetrag verrechnet: Einsätze der Kategorie Verhinderungspflege zählen nicht zum Entlastungsbetrag, sondern zum Jahresbetrag.
- **Beträge mit Gültigkeitsdatum:** Gesetzliche Standardbeträge stehen als Daten mit „gültig ab“ in der Datenbank (Entlastungsbetrag 125 € ab 2017, 131 € ab 01.01.2025; Verhinderungspflege 1.612 € ab 2017, 1.685 € ab 01.01.2025, 3.539 € ab 01.07.2025). Ein Mandant kann eigene Beträge ab einem Datum hinterlegen; der Kunde behält einen optionalen eigenen Monatsbetrag.
- Neuer Endpunkt `GET /clients/{id}/budget-account?year=` mit Jahresüberblick und Monatsverlauf. Büro, PDL und Teamleitung lesen jedes Konto, der Kunde nur sein eigenes.
- Die Budgetprüfung beim Ausstellen vergleicht mit dem **verfügbaren Betrag in den Leistungsmonaten** statt mit einem Monatsbudget. Die Bestätigung mit Begründung (`budget_exceeded`) bleibt.
- Dashboard-Warnungen und Budgetseite rechnen gegen den verfügbaren Betrag.
- Die App zeigt das Jahreskonto auf der Budgetseite, in der Kundendetailseite (mit Hinweis auf verfallenden Übertrag) und auf „Meine Betreuung“.

Nicht-Ziele:

- Kurzzeitpflege wird nicht abgerechnet; der Gemeinsame Jahresbetrag wird nur mit Verhinderungspflege-Einsätzen dieses Dienstes verrechnet. Leistungen anderer Anbieter kennt das System nicht.
- Kein Verlauf des Pflegegrads; die Anspruchsprüfung nutzt den aktuellen Pflegegrad.
- Keine Umwandlung von Pflegesachleistungen (§ 45a Abs. 4 SGB XI) und keine Übernahme der PNOG-Regeln, solange sie nicht Gesetz sind.
- Keine Pflegeoberfläche für Mandantenbeträge in dieser Änderung; die Beträge sind per API und Migration pflegbar.

## Capabilities

### New Capabilities

- `budgetkonto`: Jahreskonto für Entlastungsbetrag und Verhinderungspflege mit Übertrag, Verfall und Prüfung beim Ausstellen.

### Modified Capabilities

Keine. Die Monatsregeln in `mvp-prototyp/specs/kundenverwaltung` („Budgetverbrauch und Warnschwellen“) werden durch `budgetkonto` ersetzt.

## Impact

- **Backend:** Migration `022_budget_accounts.sql`, neues Paket für die Kontoberechnung, `handlers_invoice.go`, `handlers_masterdata.go`, `handlers_dashboard.go`, `tools.go`, `messages.go`.
- **Frontend:** `screens/budgets.dart`, `screens/clients.dart`, `screens/client_home.dart`, `budget_overrun.dart`, API-Mapping.
- **Deployment:** eine Migration, keine Änderung am Hive-Compose-Stack.
