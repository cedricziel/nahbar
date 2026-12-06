# Spec Delta

## Purpose

Betreuungskräfte wissen vor dem Einsatz, worauf sie bei Kunden achten müssen und was die Teamleitung für diesen Termin vorgemerkt hat.

## ADDED Requirements

### Requirement: Kundenhinweise vor dem Einsatz

Das System SHALL je Kunde Hinweise für die Betreuung führen (zum Beispiel Tiere im Haus, Anfahrt, Schlüssel) und sie der Feldkraft an jedem eigenen veröffentlichten Einsatz dieses Kunden anzeigen, bevor sie den Einsatz startet. Das System MUST Kundenhinweise nur Zugängen mit Berechtigung zum Bearbeiten von Kunden pflegen lassen. Kundenzugänge und Feldkräfte ohne eigenen veröffentlichten Einsatz bei diesem Kunden MUST sie nicht sehen.

#### Scenario: Kundenhinweis im Einsatz

- **Story:** S4 AK2
- **GIVEN** das Büro (demo@) hat für Frau Meier den Hinweis „Hund im Haus, Tür bitte geschlossen halten“ hinterlegt
- **WHEN** Petra (feld@) einen veröffentlichten Einsatz bei Frau Meier abruft
- **THEN** enthält die Antwort den Hinweis „Hund im Haus, Tür bitte geschlossen halten“, auch wenn der Einsatz noch nicht gestartet ist

#### Scenario: Kundenhinweis vor dem Start in der App

- **Story:** S4 AK2
- **GIVEN** für Frau Meier ist der Hinweis „Hund im Haus“ hinterlegt
- **WHEN** Petra den Einsatz bei Frau Meier im Tagesplan öffnet
- **THEN** zeigt die App den Hinweis „Hund im Haus“ hervorgehoben oberhalb der Schaltfläche „Einsatz starten“

#### Scenario: Kundin sieht den Hinweis nicht

- **WHEN** Frau Meier (kunde@) ihre Einsätze abruft
- **THEN** enthält die Antwort keinen Kundenhinweis

#### Scenario: Kein Hinweis fremder Kunden

- **WHEN** Petra den Einsatz einer Kollegin bei einem anderen Kunden abruft
- **THEN** antwortet die API mit `403 Forbidden` ohne Hinweis

### Requirement: Hinweis der Teamleitung je Einsatz

Das System SHALL Zugängen mit der Berechtigung `einsaetze.hinweisen` erlauben, an einem einzelnen Einsatz einen Hinweis für die Betreuungskraft zu hinterlegen, zu ändern und zu entfernen. Ein Zugang mit Team-Umfang MUST nur Einsätze von Mitarbeitenden des eigenen Teams beschriften. Die Betreuungskraft MUST den Hinweis ab der Veröffentlichung des Einsatzes in Wochenübersicht und Tagesplan sehen, nicht erst am Einsatztag. Ein nach der Veröffentlichung gesetzter oder geänderter Hinweis MUST den Einsatz in der Wochenübersicht als „Geändert“ markieren. Allen anderen Zugängen, auch Betreuungskräften, MUST das System mit `403` antworten. Der Hinweis MUST im Änderungsverlauf des Einsatzes stehen.

#### Scenario: Teamleitung hinterlegt Hinweis zum Einsatz

- **Story:** S4 AK3
- **GIVEN** Petra hat morgen einen veröffentlichten Einsatz bei Frau Meier
- **WHEN** Nicole (team@) am Einsatz den Hinweis „Einkaufsfahrt beim nächsten Termin, Liste liegt bei Frau Meier“ hinterlegt
- **THEN** enthält Petras Einsatz heute schon diesen Hinweis, und der Einsatz trägt in ihrer Wochenübersicht die Markierung „Geändert“

#### Scenario: Hinweis in der Wochenübersicht

- **Story:** S4 AK3
- **GIVEN** Nicole hat am Einsatz von morgen bei Frau Meier einen Hinweis hinterlegt
- **WHEN** Petra den Reiter „Woche“ öffnet
- **THEN** zeigt die App am Einsatz von morgen den Hinweistext, ohne dass Petra den Einsatz öffnen muss

#### Scenario: Hinweis entfernen

- **WHEN** Nicole den Hinweis eines Einsatzes entfernt
- **THEN** zeigt die Wochenübersicht ihn nicht mehr, und der Änderungsverlauf des Einsatzes nennt den alten Text

#### Scenario: Betreuungskraft darf keinen Hinweis setzen

- **WHEN** Petra am eigenen Einsatz einen Hinweis hinterlegen will
- **THEN** antwortet die API mit `403 Forbidden`, und der Einsatz bleibt unverändert

#### Scenario: Hinweis fremder Teams

- **WHEN** eine Teamleitung einen Hinweis an einem Einsatz einer Mitarbeiterin aus einem anderen Team hinterlegen will
- **THEN** antwortet die API mit `403 Forbidden`

#### Scenario: Zu langer Hinweis

- **WHEN** das Büro einen Hinweis mit mehr als 500 Zeichen hinterlegt
- **THEN** antwortet die API mit `422 Unprocessable Entity` und einer deutschen Meldung zum Feld `hint`
