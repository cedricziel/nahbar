# Spec Delta

## Purpose

Zahlungseingänge und Kürzungen je Rechnung erfassen und daraus Zahlungsstand und offenen Betrag ableiten.

## ADDED Requirements

### Requirement: Zahlungen erfassen

Das System SHALL für eine ausgestellte Rechnung mit positiver Summe eine oder mehrere Zahlungen mit Datum, Betrag, Verwendungszweck und Zahlungsweg annehmen. Eine Zahlung MUST abgelehnt werden, wenn ihr Betrag nicht positiv ist, den offenen Betrag übersteigt oder die Rechnung ein Entwurf, storniert oder eine Gutschrift ist. Jede Buchung MUST im Audit-Log festgehalten werden.

#### Scenario: Teilzahlung

- **WHEN** auf eine Rechnung über 393,00 € eine Zahlung über 200,00 € gebucht wird
- **THEN** ist der offene Betrag 193,00 €, der Zahlungsstand „teilweise bezahlt“ und der Status bleibt ausgestellt

#### Scenario: Ausgleich durch zweite Zahlung

- **WHEN** danach 193,00 € gebucht werden
- **THEN** ist der offene Betrag 0,00 €, der Status bezahlt und das Zahlungsdatum das Datum der zweiten Zahlung

#### Scenario: Überzahlung

- **WHEN** auf eine Rechnung mit 193,00 € offen 200,00 € gebucht werden sollen
- **THEN** antwortet das System mit `422` und einer deutschen Meldung und bucht nichts

### Requirement: Kürzung durch den Kostenträger

Das System SHALL eine Kürzung mit Datum, Betrag und Pflichtgrund annehmen. Eine Kürzung MUST den offenen Betrag mindern wie eine Zahlung, aber getrennt ausgewiesen werden. Ohne Grund MUST das System die Kürzung ablehnen.

#### Scenario: Kasse kürzt

- **WHEN** die Kasse von 393,00 € nur 350,00 € zahlt und das Büro 350,00 € Zahlung und 43,00 € Kürzung mit Grund „Leistung nicht anerkannt“ bucht
- **THEN** ist die Rechnung bezahlt, mit 350,00 € gezahlt und 43,00 € gekürzt

#### Scenario: Kürzung ohne Grund

- **WHEN** eine Kürzung ohne Grund gebucht werden soll
- **THEN** antwortet das System mit `400` und einer deutschen Meldung

### Requirement: Zahlungsstand und offener Betrag

Das System SHALL zu jeder Rechnung gezahlten Betrag, gekürzten Betrag, offenen Betrag und den Zahlungsstand `open`, `partial` oder `paid` liefern und die Buchungen einer Rechnung auflisten. Kundinnen und Kunden MUST Buchungen nur zu eigenen, nicht im Entwurf befindlichen Rechnungen sehen.

#### Scenario: Buchungen abrufen

- **WHEN** das Büro die Buchungen einer Rechnung mit einer Zahlung und einer Kürzung abruft
- **THEN** liefert das System beide mit Art, Datum, Betrag, Verwendungszweck, Zahlungsweg oder Grund

### Requirement: Buchung korrigieren

Das System SHALL das Löschen einer Buchung erlauben, solange die Rechnung nicht storniert ist. Danach MUST der Status dem neuen offenen Betrag folgen.

#### Scenario: Falsche Zahlung löschen

- **WHEN** die ausgleichende Zahlung einer bezahlten Rechnung gelöscht wird
- **THEN** ist die Rechnung wieder ausgestellt und der offene Betrag entsprechend höher

### Requirement: Restbetrag als Zahlung erfassen

Das System SHALL „als bezahlt markieren“ als Zahlung über den offenen Betrag buchen, mit dem angegebenen oder dem heutigen Datum. Auf einer bezahlten Rechnung MUST die Aktion nichts ändern.

#### Scenario: Restbetrag nach Teilzahlung

- **WHEN** nach einer Teilzahlung über 200,00 € auf 393,00 € die Rechnung als bezahlt markiert wird
- **THEN** bucht das System eine Zahlung über 193,00 € und die Rechnung ist bezahlt

### Requirement: Zahlungen in der App

Die App SHALL einen Zahlungsdialog mit Betrag (vorbelegt mit dem offenen Betrag), Datum, Zahlungsweg, Verwendungszweck sowie wahlweise einer Kürzung mit Grund anbieten. Die Rechnungsdetailansicht MUST Buchungen, gezahlten, gekürzten und offenen Betrag zeigen. Beides MUST bei 320 px und 1280 px Breite bedienbar sein.

#### Scenario: Teilzahlung in der App

- **WHEN** das Büro im Zahlungsdialog 200,00 € von 393,00 € erfasst
- **THEN** zeigt die Detailansicht „teilweise bezahlt“ und 193,00 € offen
