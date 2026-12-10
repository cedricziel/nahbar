## REMOVED Requirements

### Requirement: Führungszeugnis nur eingesehen

**Reason**: Matthias legt das Führungszeugnis als Datei ab (Antwort A19); „nur eingesehen“ entfällt für neue Dokumente.

**Migration**: Ersetzt durch „Führungszeugnis als Datei“. Bereits vermerkte Einsichten bleiben lesbar. „Ohne Datei bei anderer Art“ geht in die neue Anforderung über; die Tests von „Einsicht vermerken“ werden auf „Führungszeugnis ohne Datei“ und „Frühere Einsicht bleibt sichtbar“ umgestellt.

## ADDED Requirements

### Requirement: Führungszeugnis als Datei

Für jede Art einschließlich des Führungszeugnisses MUST ein neues Dokument eine Datei haben; die App MUST NOT anbieten, ein Dokument ohne Datei als „nur eingesehen“ zu speichern. Ein vor dieser Änderung als „nur eingesehen“ vermerktes Führungszeugnis SHALL mit Datum der Einsicht und Wiedervorlage sichtbar bleiben, bis ein neueres Führungszeugnis mit Datei es für die Wiedervorlage ablöst.

#### Scenario: Führungszeugnis als Datei ablegen

- **WHEN** Matthias für Petra ein Führungszeugnis als PDF mit Prüfdatum 10. Januar 2026 hochlädt
- **THEN** zeigt Petras Mitarbeiterseite unter „Dokumente“ das Führungszeugnis mit Datei und Wiedervorlage 10.01.2028

#### Scenario: Führungszeugnis ohne Datei

- **WHEN** Matthias für Petra ein Führungszeugnis ohne Datei speichern will
- **THEN** lehnt Nahbar mit einem Feldfehler an der Datei ab, und der Dialog „Dokument hinzufügen“ bietet „nur eingesehen“ nicht an

#### Scenario: Frühere Einsicht bleibt sichtbar

- **WHEN** bei Petra vor der Änderung ein Führungszeugnis „nur eingesehen am 10. Januar 2026“ vermerkt war und Matthias danach ein Führungszeugnis mit Datei und Prüfdatum 1. Dezember 2026 hochlädt
- **THEN** zeigt die Mitarbeiterseite vor dem Hochladen „Führungszeugnis eingesehen am 10.01.2026, Wiedervorlage 10.01.2028“ und danach die Wiedervorlage 01.12.2028, mit der Einsicht darunter im Verlauf

#### Scenario: Ohne Datei bei anderer Art

- **WHEN** Matthias einen Erste-Hilfe-Nachweis ohne Datei speichern will
- **THEN** lehnt Nahbar mit einem Feldfehler an der Datei ab
