# Spec Delta

## Purpose

Benutzer lesen jede Fehlermeldung auf Deutsch und finden für dieselbe Sache überall denselben Begriff.

## ADDED Requirements

### Requirement: Deutsche Fehlermeldungen

Das System SHALL zu jeder Fehlerantwort mit `400`, `409`, `413`, `415`, `422` oder `429`, die Benutzer auslösen können, eine deutsche Meldung (`message`) senden. Jede `409` MUST einen maschinenlesbaren Grund (`reason`) tragen. Die App MUST die deutsche Meldung anzeigen; fehlt sie, MUST die App einen deutschen Standardtext je Statuscode anzeigen und nie den Servertext (`error`).

#### Scenario: Urlaub über dem Resturlaub

- **WHEN** eine Mitarbeiter:in 3 Tage Urlaub beantragt und nur 1 Tag verfügbar ist
- **THEN** antwortet das System mit `409`, dem Grund `insufficient_balance`, den Tagen und der Meldung „Nicht genug Resturlaub: 3 Tage beantragt, 1 Tag verfügbar.“
- **AND** die App zeigt diese Meldung

#### Scenario: Fehler ohne deutsche Meldung

- **WHEN** die API eine `404` nur mit englischem `error` beantwortet
- **THEN** zeigt die App „Der Eintrag wurde nicht gefunden. Vielleicht wurde er gelöscht.“

### Requirement: Einheitliche Begriffe für das Personal

Die Oberfläche SHALL das Personal in der Mehrzahl „Mitarbeitende“ nennen und in der Einzahl „Mitarbeiter:in“ oder, wenn es um die Betreuung beim Kunden geht, „Betreuungskraft“.

#### Scenario: Filter im Dienstplan

- **WHEN** eine Bürokraft den Dienstplan nach Personal filtert
- **THEN** heißt das Feld „Mitarbeiter:in“
