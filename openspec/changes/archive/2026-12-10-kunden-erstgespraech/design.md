# Design

## Kontext

`clients` kennt Stammdaten, Kostenträger, Abtretung, `notes`, `contacts` (JSONB) und `care_hints` (Kundenhinweise für die Feld-App, Migration 057). Änderungen an `clients` erfasst der Änderungsverlauf automatisch (`track_entity`). Für Auswahllisten eines Mandanten gibt es nur Kataloge (Leistungen, Kostenträger) mit dem Recht `kataloge.bearbeiten`. E-Mails verschickt Nahbar nur für Zugänge (`accessdelivery`), nicht für Rechnungen.

## Entscheidungen

### Felder am Kunden

Neue Spalten an `clients`, alle optional:

| Spalte                   | Typ                             | Grenze                           |
| ------------------------ | ------------------------------- | -------------------------------- |
| `billing_email`          | TEXT                            | gültige E-Mail oder leer         |
| `directions`             | TEXT                            | 1.000 Zeichen                    |
| `home_care_service`      | TEXT `unknown`/`no`/`yes`       | Vorgabe `unknown`                |
| `home_care_service_name` | TEXT                            | 200 Zeichen, nur bei `yes`       |
| `gp_name`, `gp_phone`    | TEXT                            | 200 / 50 Zeichen                 |
| `tasks`                  | JSONB-Liste von Texten          | höchstens 30 Einträge            |
| `tasks_note`             | TEXT                            | 1.000 Zeichen                    |
| `agreements`             | TEXT                            | 2.000 Zeichen                    |
| `health_notes`           | JSONB-Liste von Texten          | höchstens 30 Einträge            |
| `health_note`            | TEXT                            | 2.000 Zeichen                    |
| `referral`               | TEXT                            | 200 Zeichen                      |
| `referral_note`          | TEXT                            | 200 Zeichen, nur bei „Sonstiges“ |
| `insurance_kind`         | TEXT `statutory`/`private`/leer | —                                |

Gewählte Listeneinträge werden als **Text** gespeichert, nicht als Verweis. Benennt der Mandant einen Eintrag um oder entfernt ihn, bleibt beim Kunden stehen, was im Erstgespräch gewählt wurde.

`home_care_service_name` wird beim Wechsel auf `no` oder `unknown` geleert; die API lehnt einen Namen ohne `yes` mit `422` ab.

`insurance_kind` ist rein beschreibend. Abrechnungsart, Kostenträger und Abtretung bleiben unverändert, denn eine privat versicherte Person kann ebenfalls § 45b beziehen (Erstattung statt Abtretung).

### Auswahllisten des Mandanten

Tabelle `client_choice_lists (tenant_id, kind, label, position, active)` mit `kind` in `task`, `health`, `referral`, eindeutig je `(tenant_id, kind, lower(label))`. Pflege über `GET/PUT /api/v1/settings/client-choices/{kind}` mit dem Recht `kataloge.bearbeiten`; Lesen mit `klienten.lesen`. Die Migration legt für jeden bestehenden Mandanten Vorgaben an, die Mandanten-Einrichtung für neue:

- Aufgaben: Saugen, Wischen, Bad, Fenster, Küche
- Besonderheiten: „insulinpflichtig / Unterzuckerung möglich“, „immobil“, „dement“
- Herkunft: Pflegekasse, Pflegeberatung, Hausarzt, Angehörige oder Bekannte, Internet, Zeitung, Sonstiges

Ein Eintrag in Gebrauch kann deaktiviert werden; er erscheint dann nicht mehr zur Auswahl, bleibt bei Kunden aber stehen.

### Feld-App

Die Einsatzantwort für die Feldkraft trägt `directions`, `tasks`, `tasksNote`, `agreements`, `healthNotes` und `healthNote` mit denselben Regeln wie `care_hints` (`einsatzhinweise-und-kontakte`): nur bei eigenem veröffentlichtem Einsatz, nie für Kundenzugänge. Hausarzt, ambulanter Dienst, Herkunft, Versicherungsart und Rechnungs-E-Mail gehen nicht an die Feld-App.

### Datenschutz und Aufbewahrung

- `health_notes`, `health_note`, `gp_name` und `gp_phone` sind Gesundheitsdaten nach Art. 9 DSGVO. Lesen dürfen Zugänge mit `klienten.lesen` (Büro, PDL, Teamleitung) im eigenen Umfang und Feldkräfte nur bei eigenem veröffentlichtem Einsatz. Kundenzugänge erhalten keines der neuen Felder.
- Lesende Zugriffe auf die Kundenseite stehen wie bisher im Zugriffsprotokoll.
- Die Felder sind Teil des Kundendatensatzes: Auskunft (Art. 15) enthält sie, Löschung und Anonymisierung (`datenschutz-betroffenenrechte`) leeren sie. Die Anonymisierung setzt alle neuen Spalten auf ihren Leerwert.
- Auswahllisten enthalten keine Personendaten und bleiben beim Löschen eines Kunden bestehen.

## Deployment

Eine Migration (Spalten, Tabelle, Vorgaben, Rechte für `matthias_app`, RLS wie bei den übrigen Mandantentabellen). Kein neuer Dienst, keine Umgebungsvariable.

## Risiken

- Der Kundendialog wird lang. Der Abschnitt „Erstgespräch“ steht unter den Stammdaten und ist auf schmalen Bildschirmen eingeklappt; die Kundenseite zeigt ihn als eigene Karte.
