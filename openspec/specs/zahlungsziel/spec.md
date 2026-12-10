# zahlungsziel Specification

## Purpose

Matthias legt fest, bis wann Rechnungen zu zahlen sind, und verschiebt den Zahltermin einer Rechnung, wenn er mit einer Kundin etwas anderes vereinbart.

## Requirements

### Requirement: Zahlungsziel des Betriebs

Jeder Mandant SHALL ein Zahlungsziel in Tagen einstellen können, vorgegeben 14, zulässig von 0 bis 90. Beim Ausstellen MUST das Fälligkeitsdatum einer Rechnung der Ausstellungstag plus Zahlungsziel sein. Eine Änderung des Zahlungsziels MUST nur für Rechnungen gelten, die danach ausgestellt werden.

#### Scenario: Zahlungsziel 30 Tage

- **WHEN** Matthias das Zahlungsziel auf 30 Tage stellt und am 1. Dezember 2026 eine Rechnung an Frau Meier ausstellt
- **THEN** ist die Rechnung am 31. Dezember 2026 fällig, und ihr PDF nennt dieses Datum als Zahlungsziel

#### Scenario: Unzulässiges Zahlungsziel

- **WHEN** Matthias das Zahlungsziel auf 120 Tage stellt
- **THEN** lehnt Nahbar mit einem Feldfehler ab und behält das bisherige Zahlungsziel

### Requirement: Fälligkeit in der Rechnungsliste

Die Rechnungsliste SHALL die Spalte „Fällig am“ haben, nach ihr sortieren und filtern lassen. Die Rechnungsansicht MUST das Fälligkeitsdatum zeigen; bei einem verschobenen Zahltermin MUST sie zusätzlich das ursprüngliche Datum nennen.

#### Scenario: Nach Fälligkeit sortieren

- **WHEN** Matthias die Rechnungsliste nach „Fällig am“ sortiert
- **THEN** steht die am frühesten fällige Rechnung oben, und Entwürfe ohne Fälligkeit stehen am Ende

### Requirement: Zahltermin verschieben

Zugänge mit `zahlungen.erfassen` SHALL das Fälligkeitsdatum einer ausgestellten Rechnung mit offenem Betrag auf einen vereinbarten Zahltermin verschieben können, mit optionaler Notiz. Das Datum MUST am oder nach dem Ausstellungstag liegen. Bezahlte, übertragene und stornierte Rechnungen sowie Entwürfe MUST mit `409` abgelehnt werden. Das festgeschriebene PDF MUST unverändert bleiben; Mahnliste und Mahnschreiben MUST mit dem neuen Datum rechnen. Jede Verschiebung SHALL im Änderungsverlauf der Rechnung stehen.

#### Scenario: Frau Meier zahlt zum Monatsende

- **WHEN** Matthias den Zahltermin einer am 15. Dezember 2026 fälligen Rechnung von Frau Meier auf den 31. Januar 2027 verschiebt
- **THEN** erscheint die Rechnung am 20. Januar 2027 nicht in der Mahnliste, die Rechnungsansicht zeigt „Fällig am 31.01.2027 (ursprünglich 15.12.2026)“, und das PDF ist unverändert

#### Scenario: Zahltermin vor dem Ausstellungstag

- **WHEN** Matthias den Zahltermin einer am 1. Dezember 2026 ausgestellten Rechnung auf den 20. November 2026 setzen will
- **THEN** lehnt Nahbar mit einem Feldfehler ab und behält das bisherige Datum

#### Scenario: Bezahlte Rechnung

- **WHEN** Matthias den Zahltermin einer bezahlten Rechnung verschieben will
- **THEN** antwortet die API mit `409`
