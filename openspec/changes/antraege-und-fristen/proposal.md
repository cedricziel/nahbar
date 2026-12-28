## Why

Ob ein Antrag bei der Kasse gestellt, in Prüfung oder bewilligt ist, steht heute nicht in Nahbar. Ein Betreuerausweis oder eine Vollmacht kann ablaufen, ohne dass es jemand merkt. Die Skizze der Kundenakte sieht dafür den Reiter „Dokumente & Anträge“ und die Kachel „Offene Anträge & Fristen“ vor.

## What Changes

- Anträge mit Art, Status, Wiedervorlage und Bescheid.
- Kundendokumente bekommen ein optionales „gültig bis“.
- Die Kachel „Fristen“ heißt „Offene Anträge & Fristen“ und nimmt beides auf.
- Der Reiter „Dokumente“ heißt „Dokumente & Anträge“.
- Zwei neue Berechtigungen für Anträge.

## Capabilities

### New Capabilities

- `antraege`: Anträge und Bescheide eines Kunden mit Status und Wiedervorlage.
- `dokumentfristen`: Ablaufdatum von Kundendokumenten mit Erinnerung.

## Nicht-Ziele

- Bescheide in das Budget übernehmen: dafür fehlen noch Regeln für die weiteren Töpfe. Betrag und Zeitraum werden nur angezeigt.
- Anträge und Schreiben aus Vorlagen erstellen, digital unterschreiben oder versenden.
- Ablage in SharePoint, zentraler Eingang für Fotos und E-Mails.
- Sichtbarkeit je Dokument, neue Dokumentkategorien und Aufbewahrungsfristen je Kategorie.
- Abtretungserklärungen je Topf: sie gehören zu `abtretung-bei-unterschrift`.

## Offen

- Der Auftraggeber muss die Liste der Antragsarten bestätigen.

## Impact

API, Datenbank, Berechtigungskatalog, Hinweise, Löschjob, Datenauskunft und Kundenseite. Baut auf der Frist „Schriftverkehr“ aus `notizen-und-aufgaben` auf.
