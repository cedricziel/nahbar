# Design: Leistungsart am Betreuungsbedarf

## Datenmodell

Eine Spalte an `clients` neben den Bedarfsspalten aus Migration 061:

```sql
ALTER TABLE clients
  ADD COLUMN care_service_type_id UUID,
  ADD CONSTRAINT clients_care_service_type_fk
    FOREIGN KEY (tenant_id, care_service_type_id)
    REFERENCES service_types (tenant_id, id) ON DELETE SET NULL (care_service_type_id);
```

- Der zusammengesetzte Fremdschlüssel auf `service_types_tenant_id_id_key` hält die Leistung im Mandanten, wie die übrigen mandantenbezogenen Schlüssel aus Migration 011.
- `ON DELETE SET NULL (care_service_type_id)` leert nur diese Spalte, falls eine Leistung je gelöscht wird; `DELETE /service-types/{id}` deaktiviert heute nur.
- Die Leistungsart ist unabhängig von Rhythmus und Dauer; der Check `clients_care_rhythm_check` bleibt unverändert.
- `track_entity('clients', …)` erfasst die Spalte im Änderungsverlauf ohne Zutun.

## Migration

`063_care_demand_service_type.sql`, die nächste freie Nummer auf `main` (Stand 2026-12-09: `062` ist die letzte). Ist sie beim Bau vergeben, nimmt der Build-PR die nächste freie und passt diese Zeile an. Additiv und ohne Standardwert; ein älteres Image ignoriert die Spalte. Keine Datenmigration.

## API

- **`CareDemand`** (`apps/api/internal/api/care_demand.go`) bekommt `ServiceTypeID *string` (`serviceTypeId`) und, nur in Antworten, `ServiceTypeName *string` (`serviceTypeName`) und `ServiceTypeActive *bool` (`serviceTypeActive`). `GET /clients`, `GET /clients/{id}`, `POST/PUT /clients` und `PUT /clients/{id}/care-demand` nehmen und liefern das Feld; die Rechte bleiben wie in `betreuungsbedarf`.
- **Prüfung** in `CareDemand.validate` bzw. im Handler: eine gesetzte `serviceTypeId` muss eine aktive Leistung des Mandanten sein, sonst `400` mit „Bitte eine aktive Leistung aus dem Katalog wählen“. Eine schon gespeicherte, inzwischen inaktive Leistung darf beim Speichern unverändert bleiben (Vergleich mit dem gespeicherten Wert), damit Matthias Rhythmus oder Dauer ändern kann, ohne die Leistung neu zu wählen.
- **Offener Bedarf:** `GET /care-demand/open` liefert je Kunde `serviceTypeId` und `serviceTypeName` (`null` ohne Leistungsart). Die Deckungsrechnung bleibt unverändert.
- **Einplanen:** In `careSeriesRequest` (`care_demand_series.go`) wird `serviceTypeId` optional. Fehlt es, nimmt der Handler die Leistungsart des Bedarfs, wenn sie aktiv ist; sonst `400` mit „Bitte eine Leistung wählen“. Eine übergebene `serviceTypeId` muss wie heute über `assignmentInTenant` gültig sein und gilt nur für die neuen Serien.
- **Datenauskunft** (`handlers_personal_data.go`) gibt die Leistungsart mit Namen aus; die Löschung eines Kunden (`erasure.go`) setzt `care_service_type_id` mit den übrigen Bedarfsspalten auf `NULL`.

## Import

- **Feld** in `import_fields.go`, Art `clients`, direkt nach `careMinutes`: `{Key: "careServiceType", Label: "Leistungsart", Aliases: []string{"Leistung", "Betreuungsart", "Art der Betreuung"}}`. Die Aliasse kollidieren nicht mit der Art `assignments`, weil Zuordnungen je Art gelten.
- **Auflösung** in `import_plan.go` über eine Variante von `resolveImportServiceType` ohne Rückfall auf die erste Leistung: Name oder Kürzel, ohne Rücksicht auf Groß- und Kleinschreibung, nur aktive Leistungen. Leere Zelle: keine Leistungsart. Unbekannt: Zeilenfehler in der Spalte mit „Leistungsart „<Wert>“ nicht gefunden“. Der Rückfall der Serien-Importe bleibt unverändert.
- `careDemand()` in `care_demand.go` liest die neue Zelle wie Rhythmus und Dauer.

## Oberfläche

Nach dem Skill `ui-components`:

- **Bedarfsdialog** (`screens/care_demand_dialog.dart`) und Kundendialog (`client_dialog.dart`): ein `SearchSelect<ServiceType>` „Leistungsart“ mit den aktiven Leistungen und einem Eintrag zum Leeren; `SearchSelect`, weil Kataloge mehr als fünf Leistungen haben. `CareDemandDraft` bekommt `serviceTypeId`.
- **Kundenseite** (`screens/clients.dart`, `InfoRow` „Betreuungsbedarf“): Text aus `careDemandLabel` in `care_demand_model.dart` mit angehängter Leistung, „(inaktiv)“ bei `serviceTypeActive == false`.
- **Planungsseite** (`screens/care_demand_plan.dart`): Vorauswahl des `SearchSelect<ServiceType>` „Leistung“ ist die Leistungsart des Bedarfs, wenn aktiv, sonst leer statt der ersten Leistung; Anlegen ist erst mit gewählter Leistung möglich. `CareSeriesChoice` sendet die gewählte Leistung immer mit.
- **Offener Bedarf** (`screens/open_demand.dart`): neue `NahbarTableColumn` „Leistungsart“ mit `filterValue` (Spaltenfilter per `SearchSelect`, weil mehr als fünf Werte möglich sind), in Sortierung und Export.
- `models.dart` und `api_mapping.dart` lesen die neuen Felder; der Demo-Modus (`open_demand_model.dart`) führt die Leistungsart mit.

## Datenschutz und Aufbewahrung

Die Leistungsart ist ein Planungsdatum ohne Gesundheitsbezug über den Pflegegrad hinaus. Datenauskunft und Löschung wie oben. Standort- und Rechnungsdaten berührt die Änderung nicht; Rechnungen entstehen weiter aus den Besuchen und deren Leistung.

## Deployment

Eine additive Migration, kein neuer Dienst, keine Umgebungsvariable, keine Änderung am Hive-Compose-Stack.

## Risiken

- **Rückfall im Import:** Der Serien-Import fällt bei leerer Leistung auf die erste Leistung zurück. Der Kundenimport darf das nicht übernehmen; ein Tabellentest prüft die leere Zelle.
- **Konflikt mit parallelen Import-Änderungen:** `serienimport-14-taegig` und `import-lohn-45b-befristung` ändern ebenfalls `import_fields.go` und `import_plan.go`. Die Import-Aufgaben dieser drei Changes laufen nacheinander (siehe Tasks).
