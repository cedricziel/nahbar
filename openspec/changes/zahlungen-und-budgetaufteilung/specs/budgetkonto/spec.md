# Spec Delta

## Purpose

Das Jahreskonto berücksichtigt Übertrag aus dem Vorjahr, Leistungen anderer Anbieter und Kürzungen der Kasse.

## ADDED Requirements

### Requirement: Übertrag aus dem Vorjahr festlegen

Das System SHALL je Kunde und Jahr einen festgelegten Übertrag aus dem Vorjahr für den Entlastungsbetrag annehmen. Er MUST den berechneten Übertrag ersetzen und wie dieser am 30.06. verfallen. Je Kunde und Jahr MUST es höchstens einen festgelegten Übertrag geben; ein neuer ersetzt den alten.

#### Scenario: Neukunde mit Restguthaben

- **WHEN** ein Kunde ab März 2026 betreut wird und das Büro für 2026 einen Übertrag von 300,00 € festlegt
- **THEN** zeigt das Jahreskonto 300,00 € Übertrag mit Verfall am 30.06.2026

### Requirement: Fremdnutzung erfassen

Das System SHALL je Kunde Beträge annehmen, die bei anderen Anbietern verbraucht wurden, mit Datum, Betrag, Topf (Entlastungsbetrag oder Verhinderungspflege) und Notiz. Sie MUST im Monat ihres Datums wie eigene Rechnungen verbraucht werden und im Monatsverlauf getrennt erscheinen. Anlegen und Löschen MUST die Berechtigung `klienten.bearbeiten` voraussetzen.

#### Scenario: Leistungen eines anderen Anbieters

- **WHEN** das Büro 100,00 € Fremdnutzung im April 2026 erfasst
- **THEN** sinkt der verfügbare Betrag ab April um 100,00 € und die Budgetprüfung beim Ausstellen rechnet damit

#### Scenario: Ohne Berechtigung

- **WHEN** eine Betreuungskraft Fremdnutzung erfassen will
- **THEN** antwortet das System mit „nicht erlaubt“

### Requirement: Kürzung mindert den Verbrauch

Das System SHALL den Verbrauch einer Rechnung an den Kostenträger um ihre Kürzungen mindern.

#### Scenario: Kasse kürzt

- **WHEN** die Kasse eine Rechnung über 262,00 € um 40,00 € kürzt
- **THEN** zählt das Jahreskonto 222,00 € als Verbrauch

### Requirement: Fremdnutzung in der App

Die Budgetkonto-Karte SHALL Übertrag und Fremdnutzung des Jahres zeigen und Benutzern mit `klienten.bearbeiten` das Erfassen und Löschen anbieten. Sie MUST bei 320 px und 1280 px bedienbar sein.

#### Scenario: Fremdnutzung in der App erfassen

- **WHEN** das Büro in der Karte 100,00 € Fremdnutzung erfasst
- **THEN** zeigt die Karte den Eintrag und den neuen verfügbaren Betrag
