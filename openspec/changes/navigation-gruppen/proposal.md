# Proposal

## Why

Das Büro-Menü ist eine flache Liste mit 17 Einträgen, von „Übersicht“ bis „Assistent“. Matthias hat in seiner Rückmeldung vom 9. Dezember 2026 gebeten, das Menü so zu ordnen, wie das Büro denkt: alles zum Kunden, alles zur Abrechnung, alles zu den Mitarbeitenden. Die Budgetsteuerung gehört für ihn zum Kunden und nicht als eigener Hauptpunkt ins Menü. Heute führt von der Kundenseite außerdem kein Weg zur Budgetsteuerung dieses Kunden.

## What Changes

- Die Seitenleiste ordnet die Einträge in drei Gruppen mit Überschrift: **Kunde**, **Abrechnung**, **Mitarbeiter**. „Übersicht“ steht ungruppiert oben; „Assistent“, „Einstellungen“ und „Feld-App“ stehen ungruppiert unten.
- Zuordnung:
  - **Kunde:** Kunden, darunter eingerückt „Budgetsteuerung“; Termine.
  - **Abrechnung:** Tagesprüfung, Unterschriften, Monatsfreigabe, Rechnungen, Monatsabrechnung, Mahnwesen.
  - **Mitarbeiter:** Mitarbeitende, Dienstplan, Auslastung, Urlaub, Fahrtkosten.
- Die Tagesprüfung steht unter „Abrechnung“, weil sie im Ablauf des Büros der erste Schritt vor Monatsfreigabe und Rechnung ist (Leistungen → Prüfung je Tag → Freigabe → Rechnung). Fahrtkosten stehen unter „Mitarbeiter“, weil sie den Mitarbeitenden erstattet und nie dem Kunden berechnet werden (Capability `fahrtkosten`).
- Pfade und Berechtigungen bleiben unverändert; `/budgets` bleibt als Direktlink erreichbar. Eine Gruppe, in der eine Rolle oder ein Mandant ohne das Modul keinen Eintrag sehen darf, verschwindet ganz.
- Die schmale Seitenleiste (ab 900 px und unter 1180 px) zeigt statt Überschriften Trennlinien, die Schublade auf dem Handy (unter 900 px) die Überschriften.
- Die Kundenseite bekommt im Budget-Abschnitt den Link „Budgetsteuerung öffnen“ auf `/budgets?client=<id>`; die Budgetsteuerung zeigt dann nur diesen Kunden und bietet „Alle Kunden“ zum Zurücksetzen an.

Nicht-Ziele: neue Seiten oder Pfade (außer dem Query-Parameter `client` an `/budgets`), auf- und zuklappbare Gruppen, eine eigene Navigation in der Feld-App oder auf „Meine Betreuung“, Umbenennen bestehender Seiten, eine Änderung der Berechtigungen aus `rollenbasierte-navigation` und `module-und-berechtigungen`, eine Budgetprognose (eigene Änderung).

## Capabilities

### New Capabilities

- `navigation-gruppen`: Gruppierte Büro-Navigation und der Weg vom Kunden zu seiner Budgetsteuerung.

### Modified Capabilities

Keine. Die Regeln aus `rollenbasierte-navigation` (nur freigegebene Seiten im Menü, Umleitung bei Direktlinks) gelten unverändert für jeden Eintrag einer Gruppe.

## Impact

- **Frontend:** `NavEntry` erhält eine Gruppe und optional einen übergeordneten Eintrag; `_Sidebar` in `apps/app/lib/screens/shell.dart` zeichnet Überschriften, Trennlinien und eingerückte Unterpunkte; `/budgets` liest den Query-Parameter `client`; Link im Budget-Abschnitt der Kundenseite.
- **Backend:** keine Änderung.
- **Deployment:** nur ein neuer Web-Build; der Hive-Compose-Stack bleibt unverändert.
- **Datenschutz:** keine neuen Daten; der Link trägt nur die Kunden-ID, die schon in `/clients/:id` steht.
