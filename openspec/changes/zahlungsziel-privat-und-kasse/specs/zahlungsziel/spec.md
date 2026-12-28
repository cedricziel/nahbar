# Spec Delta

## MODIFIED Requirements

### Requirement: Zahlungsziel des Betriebs

Jeder Mandant SHALL zwei Zahlungsziele in Tagen einstellen können: „Privat“, vorgegeben 10, und „Kostenträger“, vorgegeben 28, jeweils zulässig von 0 bis 90. Ein Kostenträger SHALL ein eigenes Zahlungsziel von 0 bis 90 Tagen haben können; ohne eigenes MUST die Vorgabe des Betriebs gelten. Eine Rechnung an einen Kostenträger MUST dessen eigenes Zahlungsziel nehmen, sonst „Kostenträger“. Eine Rechnung an die Kundin selbst, auch über einen Kostenträger der Art „Selbstzahler“ ohne eigenes Zahlungsziel, und der private Eigenanteil einer geteilten Rechnung MUST „Privat“ nehmen. Beim Ausstellen MUST das Fälligkeitsdatum einer Rechnung der Ausstellungstag plus Zahlungsziel sein. Eine Änderung des Zahlungsziels MUST nur für Rechnungen gelten, die danach ausgestellt werden. Ein Mandant, der die frühere Vorgabe von 14 Tagen hatte, MUST die neuen Vorgaben erhalten; ein Mandant mit einem anderen Wert MUST ihn für beide behalten.

#### Scenario: Zahlungsziel 30 Tage

- **WHEN** Matthias das Zahlungsziel „Privat“ auf 30 Tage stellt und am 1. Dezember 2026 eine private Rechnung an Frau Meier ausstellt
- **THEN** ist die Rechnung am 31. Dezember 2026 fällig, und ihr PDF nennt dieses Datum als Zahlungsziel

#### Scenario: Unzulässiges Zahlungsziel

- **WHEN** Matthias das Zahlungsziel auf 120 Tage stellt
- **THEN** lehnt Nahbar mit einem Feldfehler ab und behält das bisherige Zahlungsziel

#### Scenario: Kasse und Eigenanteil

- **WHEN** Matthias ohne geänderte Zahlungsziele am 1. März 2027 eine Rechnung an „AOK Musterland“ ausstellt und den Eigenanteil als private Rechnung abteilt
- **THEN** ist die Rechnung an „AOK Musterland“ am 29. März 2027 fällig und die private am 11. März 2027

#### Scenario: Eigenes Zahlungsziel einer Kasse

- **WHEN** „AOK Musterland“ ein eigenes Zahlungsziel von 45 Tagen hat und Matthias am 1. März 2027 eine Rechnung an sie ausstellt
- **THEN** ist die Rechnung am 15. April 2027 fällig
