# Proposal

## Why

Frau Meier kommt für zwei Wochen ins Krankenhaus oder fährt in den Urlaub. Heute kennt das System nur Abwesenheiten von Mitarbeitenden (`absences.employee_id`). Für Kunden gibt es nichts: Nicole muss jeden Einsatz einzeln absagen, vergisst einen, und Petra steht vor einer verschlossenen Tür. Eine solche Absage im Voraus ist außerdem kein Ausfall und darf nicht wie eine kurzfristige Absage abgerechnet werden (S12 AK5).

## What Changes

- Neue Capability **Kundenabwesenheiten**: Das Büro oder die Teamleitung erfasst für einen Kunden einen Zeitraum (von, bis) mit einem Grund aus einer festen Auswahl (Urlaub, Krankenhaus, Reha oder Kur, Sonstiges).
- Beim Erfassen setzt das System alle geplanten Einsätze des Kunden im Zeitraum **automatisch aus**: Sie erhalten den Status `cancelled`, sind kein Ausfall und werden nicht abgerechnet. Einsätze, die erst später entstehen, etwa durch eine weiterlaufende Serie, werden ebenso ausgesetzt.
- Einsätze des Erfassungstags und frühere bleiben unverändert und erscheinen als „noch zu entscheiden“: Hier entscheidet Nicole per Absage (siehe `einsatzkorrekturen`), ob es ein Ausfall ist.
- Jede betroffene Betreuungskraft erhält einen Hinweis (Capability `hinweise`) mit Kunde, Zeitraum und Zahl der ausgesetzten Einsätze, aber ohne den Grund.
- Verkürzen oder Aufheben einer Abwesenheit gibt die zuvor ausgesetzten Einsätze wieder frei und informiert die Betreuungskräfte erneut.

Nicht-Ziele: Abwesenheiten durch Kundinnen selbst im Kundenportal erfassen, wiederkehrende Abwesenheiten (z. B. jeden Winter), automatisches Aussetzen bei Tod oder Vertragsende (dafür gibt es das Vertragsende), eine Vertretung oder Nachholtermine, Abrechnung der ausgesetzten Einsätze, Benachrichtigung des Kunden, Versand per SMS oder E-Mail (gehört zu S16).

## Capabilities

### New Capabilities

- `kundenabwesenheiten`: Geplante Abwesenheiten von Kunden, die ihre Einsätze aussetzen und die Betreuungskräfte informieren.

### Modified Capabilities

Keine.

## Impact

- **Backend:** neue Tabelle für Kundenabwesenheiten (Migration), Routen zum Erfassen, Ändern und Aufheben, Aussetzen und Freigeben von Einsätzen, Hinweise an Betreuungskräfte; Berechtigung wie `dienstplan.bearbeiten`.
- **Frontend:** Abschnitt „Abwesenheiten“ im Kundendetail, Kennzeichen „ausgesetzt“ am Einsatz.
- **Deployment:** nur die Migration; der Hive-Compose-Stack bleibt unverändert.
- **Datenschutz:** Der Grund „Krankenhaus“ ist ein Gesundheitsdatum. Er steht nur für Büro und Teamleitung im Kundendetail und im Änderungsverlauf. Hinweise an Betreuungskräfte, Leistungsnachweis und Rechnung nennen ihn nicht. Abwesenheiten werden mit dem Kunden aufbewahrt und mit ihm gelöscht (Capability `datenschutz-betroffenenrechte`).
