# Spec Delta

## Purpose

Ausgestellte Rechnungen, Stornorechnungen und ihre Leistungsnachweise bleiben so, wie sie ausgestellt wurden (GoBD).

## ADDED Requirements

### Requirement: Festschreibung beim Ausstellen

Das System MUST beim Ausstellen einer Rechnung das Rechnungs-PDF und den Leistungsnachweis in derselben Transaktion als Festschreibung speichern, jeweils mit SHA-256-Prüfsumme. Beim Storno MUST das System das PDF der Stornorechnung und beim Aufteilen über das Budget das PDF der privaten Restrechnung ebenso festschreiben. Schlägt die Festschreibung fehl, MUST das Ausstellen fehlschlagen.

#### Scenario: Ausstellen schreibt fest

- **WHEN** das Büro einen Entwurf ausstellt
- **THEN** nennt die Detailansicht der Rechnung zwei Festschreibungen (`invoice`, `proof`) mit Prüfsumme
- **AND** das Audit-Ereignis `issue` enthält die Prüfsumme des Rechnungs-PDFs

#### Scenario: Storno schreibt die Stornorechnung fest

- **WHEN** das Büro eine ausgestellte Rechnung storniert
- **THEN** hat die Stornorechnung eine Festschreibung `invoice`

### Requirement: Abruf liefert die Festschreibung

Für Rechnungen im Status `issued`, `paid` oder `cancelled` MUST `GET /api/v1/invoices/{id}/pdf` bzw. `/proof.pdf` die gespeicherten Bytes unverändert liefern, wenn eine Festschreibung besteht. Entwürfe MUST weiterhin aus den aktuellen Daten erzeugt werden.

#### Scenario: Umzug nach dem Ausstellen

- **GIVEN** eine ausgestellte Rechnung an eine Selbstzahlerin
- **WHEN** ihre Anschrift und die Bankverbindung des Mandanten geändert werden
- **THEN** liefern PDF und Leistungsnachweis dieselben Bytes wie vor der Änderung

#### Scenario: Entwurf zeigt aktuelle Daten

- **WHEN** die Anschrift einer Kundin mit Rechnungsentwurf geändert wird
- **THEN** enthält das PDF des Entwurfs die neue Anschrift

### Requirement: Festschreibungen sind unveränderlich

Die Anwendungsrolle MUST Festschreibungen nur anlegen und lesen können. Die Datenbank MUST jede Änderung abweisen und eine Löschung vor Ablauf der Aufbewahrungsfrist abweisen, auch für den Eigentümer der Tabelle. Die Frist endet am Ende des Ausstellungsjahres plus der Aufbewahrungsfrist für Abrechnungsunterlagen des Mandanten (mindestens zehn Jahre). Danach MUST die Anonymisierung einer Kundin deren Festschreibungen löschen. Das Löschen eines Mandanten löscht seine Festschreibungen mit.

#### Scenario: Ändern wird abgewiesen

- **WHEN** jemand die Bytes einer Festschreibung ändern will
- **THEN** weist die Datenbank die Änderung ab

#### Scenario: Löschen vor Fristablauf wird abgewiesen

- **WHEN** jemand eine Festschreibung innerhalb der Frist löschen will
- **THEN** weist die Datenbank die Löschung ab

### Requirement: Nachträgliche Festschreibung

Für Rechnungen und Stornorechnungen, die vor dieser Änderung ausgestellt wurden, MUST das System beim Start eine Festschreibung aus den dann aktuellen Daten erzeugen und sie als nachträglich erzeugt kennzeichnen. Einen Leistungsnachweis MUST es nur für Rechnungen nachholen, die Einsätze abrechnen und nicht storniert sind (keine Storno- und keine private Restrechnung). Der Lauf MUST idempotent sein.

#### Scenario: Altbestand

- **GIVEN** eine ausgestellte Rechnung ohne Festschreibung
- **WHEN** die API startet
- **THEN** nennt die Detailansicht eine Festschreibung mit `backfilled: true`
- **AND** ein zweiter Lauf legt keine weitere an
