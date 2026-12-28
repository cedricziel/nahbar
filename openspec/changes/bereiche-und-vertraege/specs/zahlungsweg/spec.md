## ADDED Requirements

### Requirement: Zahlungsweg je Kunde

Das System SHALL je Kunde den Zahlungsweg Überweisung oder SEPA-Lastschrift führen, ohne Angabe Überweisung. Eine Lastschrift MUST Kontoinhaber, IBAN, Mandatsreferenz und Datum der Unterschrift haben. Die IBAN MUST auf ihre Prüfziffer geprüft werden. Die Mandatsreferenz MUST im Mandanten eindeutig sein. Nahbar MUST NOT selbst Geld einziehen.

#### Scenario: SEPA-Mandat erfassen

- **WHEN** die Verwaltung ein Mandat mit gültiger IBAN, Referenz und Unterschriftsdatum erfasst
- **THEN** zeigt der Reiter „SEPA-Lastschrift“ mit Kontoinhaber, Referenz und den letzten vier Stellen der IBAN

#### Scenario: Falsche IBAN

- **WHEN** die Prüfziffer der IBAN nicht stimmt
- **THEN** lehnt das System das Mandat ab und nennt das Feld

#### Scenario: Zurück zur Überweisung

- **WHEN** die Verwaltung ein Mandat widerruft
- **THEN** gilt wieder Überweisung, und das widerrufene Mandat bleibt mit dem Datum des Widerrufs nachweisbar

### Requirement: Bankdaten nur mit eigener Berechtigung

Das System MUST Zahlungsweg und Bankdaten nur mit `zahlungsweg.lesen` liefern und nur mit `zahlungsweg.bearbeiten` ändern. `buero`, `geschaeftsfuehrung` und `verwaltung` SHALL beide Berechtigungen haben, `pdl`, `teamleitung`, `betreuungskraft` und `kunde` keine. Eigene Rollen SHALL sie einzeln erhalten können.

#### Scenario: PDL öffnet den Reiter

- **WHEN** eine Pflegedienstleitung den Reiter „Bereiche & Verträge“ öffnet
- **THEN** fehlt der Abschnitt „Zahlungsweg“, und die API antwortet auf die Abfrage mit 403

#### Scenario: Eigene Rolle für die Buchhaltung

- **WHEN** ein Zugang mit einer eigenen Rolle `klienten.lesen:alle` und `zahlungsweg.lesen` hat
- **THEN** sieht er den Zahlungsweg, kann ihn aber nicht ändern

### Requirement: Schutz der IBAN

Die IBAN MUST verschlüsselt gespeichert sein und in Listen, Exporten, Hinweisen und im Änderungsprotokoll fehlen. Die App SHALL sie nur auf ausdrücklichen Wunsch vollständig zeigen; das Zugriffsprotokoll MUST dieses Anzeigen festhalten. Die Datenauskunft MUST sie enthalten.

#### Scenario: IBAN vollständig anzeigen

- **WHEN** die Verwaltung die vollständige IBAN anzeigen lässt
- **THEN** sieht sie die Nummer, und das Zugriffsprotokoll nennt Person, Zeitpunkt und Kunde

#### Scenario: IBAN geändert

- **WHEN** die Verwaltung eine neue IBAN speichert
- **THEN** nennt das Änderungsprotokoll die Änderung des Zahlungswegs ohne alte oder neue IBAN

### Requirement: Aufbewahrung des Mandats

SEPA-Mandate MUST bis zum Ende der Frist für Abrechnungsunterlagen erhalten bleiben und danach gelöscht werden. Hat der Kunde keine Belege, MUST das Mandat beim Löschen des Kunden sofort entfernt werden.

#### Scenario: Abrechnungsfrist abgelaufen

- **WHEN** die Abrechnungsfrist eines archivierten Kunden abgelaufen ist
- **THEN** löscht der Löschjob Kontoinhaber, IBAN und Mandatsreferenz

### Requirement: Zahlungsweg im Änderungsprotokoll schützen

Änderungsprotokoll, Versionen und Vergleiche MUST Kontoinhaber, Mandatsreferenz und Zahlungsweg nur zeigen, wenn der Zugang neben `aenderungen.lesen` auch `zahlungsweg.lesen` hat und den Kunden sehen darf. Die IBAN MUST dort immer fehlen. Das MUST auch für den Assistenten und API-Schlüssel gelten.

#### Scenario: PDL liest das Protokoll

- **WHEN** eine Pflegedienstleitung mit `aenderungen.lesen` die Versionen eines Zahlungswegs abruft
- **THEN** erhält sie weder Kontoinhaber noch Mandatsreferenz oder Zahlungsweg
