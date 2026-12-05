# Spec Delta

## Purpose

Betreuungskräfte erreichen die Kundin und ihre Angehörigen direkt aus dem Einsatz, ohne die eigene Nummer preiszugeben und ohne eine zweite App.

## ADDED Requirements

### Requirement: Kontakte je Einsatz

Das System SHALL Feldkräften an jedem eigenen veröffentlichten Einsatz die Kontaktdaten des Kunden und seiner Angehörigen (Name, Beziehung, Telefonnummer, Vermerk „bevollmächtigt“) liefern und in der Feld-App anzeigen. Das System MUST Kontakte ausschließlich für Kunden liefern, bei denen die Feldkraft einen eigenen veröffentlichten Einsatz hat. Eine Feldkraft MUST keine Kundenliste und keine Kundenakte abrufen können.

#### Scenario: Kontakte im Einsatz

- **Story:** S15 AK1
- **GIVEN** für Frau Meier sind ihre Tochter Sabine Meier (Telefon 0211 1234567, bevollmächtigt) und ihr Nachbar Herr Kaya (Telefon 0171 7654321) als Kontakte hinterlegt
- **WHEN** Petra (feld@) einen veröffentlichten Einsatz bei Frau Meier abruft
- **THEN** enthält die Antwort die Telefonnummer von Frau Meier und beide Kontakte mit Name, Beziehung, Telefonnummer und Vermerk „bevollmächtigt“ bei Sabine Meier

#### Scenario: Keine Kontakte fremder Kunden

- **Story:** S15 AK1
- **WHEN** Petra die Kundenliste oder die Kundenakte eines Kunden abruft, bei dem sie keinen eigenen Einsatz hat
- **THEN** antwortet die API jeweils mit `403 Forbidden` und liefert keine Kontakte

#### Scenario: Kontaktanzeige in der Feld-App

- **Story:** S15 AK1, S15 AK3
- **WHEN** Petra in der App den Einsatz bei Frau Meier öffnet
- **THEN** zeigt die App einen Abschnitt „Kontakte“ mit Frau Meier und jedem Angehörigen mit Name, Beziehung und Telefonnummer, ohne dass sie dafür eine andere App öffnen muss

### Requirement: Anruf mit unterdrückter Nummer

Das System SHALL zu jedem Kontakt mit Telefonnummer einen Anruf per Tipp anbieten, der die Rufnummer der Betreuungskraft unterdrückt. Kontakte ohne Telefonnummer MUST keine Anrufaktion zeigen. Kann die Plattform die Rufnummer nicht unterdrücken, MUST die App keinen Anruf anbieten, sondern die Nummer anzeigen und kopierbar machen.

#### Scenario: Anruf mit unterdrückter Nummer

- **Story:** S15 AK2
- **WHEN** Petra bei Sabine Meier auf die Telefonnummer tippt
- **THEN** startet das Telefon einen Anruf an 0211 1234567 mit unterdrückter Rufnummer, ohne dass Petra vorher eine Vorwahl eintippen muss

#### Scenario: Plattform ohne Unterdrückung

- **WHEN** Petra die App im Browser auf einem Rechner öffnet, der keine Rufnummer unterdrücken kann, und bei einem Kontakt auf die Telefonnummer tippt
- **THEN** startet die App keinen Anruf, sondern zeigt die Nummer an und lässt sie kopieren
