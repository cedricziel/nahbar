# Spec Delta

## Purpose

Jede Rolle sieht in der App nur die Seiten, die die API ihr erlaubt, und landet auf einer Startseite, die für sie funktioniert.

## ADDED Requirements

### Requirement: Navigation nach Rolle

Die App SHALL für jede Seite festlegen, welche Rollen sie öffnen dürfen, und diese Festlegung aus den Rollenprüfungen der API ableiten. Das Menü MUST nur freigegebene Seiten zeigen. Ruft eine Rolle einen nicht freigegebenen Pfad auf, auch über einen Direktlink, MUST die App auf die Startseite der Rolle umleiten.

#### Scenario: Teamleitung öffnet das Menü

- **WHEN** eine Teamleitung angemeldet ist
- **THEN** zeigt das Menü weder „Rechnungen“ noch „Mahnwesen“ noch „Einstellungen“

#### Scenario: Teamleitung folgt einem Link auf Rechnungen

- **WHEN** eine Teamleitung `/invoices` öffnet
- **THEN** leitet die App auf die Übersicht um

#### Scenario: Kunde folgt einem Link auf Mitarbeitende

- **WHEN** ein Kundenbenutzer `/employees` oder `/dashboard` öffnet
- **THEN** leitet die App auf „Meine Betreuung“ um

### Requirement: Startseite je Rolle

Die App SHALL nach der Anmeldung die Startseite der Rolle öffnen: `office`, `pdl` und `teamlead` die Übersicht, `field` „Meine Einsätze“ und `client` „Meine Betreuung“.

#### Scenario: Kunde meldet sich an

- **WHEN** sich ein Kundenbenutzer anmeldet
- **THEN** öffnet die App „Meine Betreuung“ statt der Übersicht

### Requirement: Meine Betreuung

Die App SHALL Kundenbenutzern eine Seite „Meine Betreuung“ zeigen mit den kommenden und vergangenen Terminen samt Leistung und Vorname der Betreuungskraft, dem Entlastungsbetrag (verfügbar und verbraucht) und den eigenen Rechnungen mit PDF-Download. Die API MUST Kundenbenutzern nur eigene, veröffentlichte Einsätze liefern und von der Betreuungskraft nur den Vornamen; Notizen, Unterschrift, Fotos, Sprachnotizen und GPS-Hinweise MUST sie weglassen.

#### Scenario: Kunde ruft Einsätze ab

- **WHEN** ein Kundenbenutzer die Einsatzliste abruft, auch mit dem Filter auf einen anderen Kunden
- **THEN** enthält sie nur seine eigenen veröffentlichten Einsätze, mit dem Vornamen der Betreuungskraft und ohne Notizen

#### Scenario: Kunde ruft einen fremden Einsatz ab

- **WHEN** ein Kundenbenutzer einen Einsatz eines anderen Kunden abruft
- **THEN** antwortet die API mit `403 Forbidden`

#### Scenario: Schmaler Bildschirm

- **WHEN** ein Kundenbenutzer „Meine Betreuung“ auf einem 320 px breiten Bildschirm öffnet
- **THEN** passen Termine, Budget und Rechnungen ohne horizontales Scrollen
