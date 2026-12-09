# Design

## Beschäftigungsart ableiten

`employees.employment_type` bleibt mit den Werten `full_time`, `part_time`, `minijob` und `honorary`, weil Validierung, Auslastungsfilter, Monats-Sollwert und Import ihn nutzen. Die API nimmt statt der Auswahl zwei Wahrheitswerte an:

| Ehrenamt | Minijob | Wochenstunden            | `employment_type` |
|----------|---------|--------------------------|-------------------|
| ja       | –       | beliebig, auch 0         | `honorary`        |
| nein     | ja      | ≥ 1                      | `minijob`         |
| nein     | nein    | ≥ Vollzeit-Wochenstunden | `full_time`       |
| nein     | nein    | < Vollzeit-Wochenstunden | `part_time`       |

„Ehrenamt“ und „Minijob“ zusammen lehnt die API ab. Ein Client, der weiter `employmentType` schickt (Import, MCP-Werkzeuge), bleibt gültig: `honorary` und `minijob` setzen das jeweilige Kontrollkästchen, `full_time` und `part_time` werden wie „beides nein“ behandelt und neu abgeleitet. Ändert sich die Vollzeit-Einstellung, werden bestehende Kräfte beim nächsten Speichern neu eingestuft; eine Massenumstellung gibt es nicht.

## Vollzeit-Wochenstunden und Prozent

Neue Spalte `tenants.full_time_weekly_hours NUMERIC(4,2) NOT NULL DEFAULT 40 CHECK (BETWEEN 10 AND 48)`. Prozent rechnet die App: Stunden = Prozent × Vollzeit / 100, auf zwei Nachkommastellen gerundet. Gespeichert werden nur Stunden. Die Anzeige in Prozent rundet auf ganze Prozent.

## Basisqualifikation

Das Kontrollkästchen schreibt oder entfernt in `employees.qualifications` den Eintrag mit dem Namen „Basisqualifikation (§ 53b oder vergleichbar)“. Bestehende Einträge mit einem anderen Namen bleiben „weitere Qualifikationen“. Vertretungsvorschlag und Ablaufwarnung (#517) lesen weiter nur die Liste.

## Personalangaben

Neue Tabelle `employee_personnel` (1:1 zu `employees`, `employee_id` als Primärschlüssel, `tenant_id`). Die Angaben liegen bewusst nicht an `employees`: Dessen Zeilenabbild ist der Inhalt der Webhooks `employee.*`, der Verlaufseinträge und der MCP-Werkzeuge `entity_version`, `compare` und `list_changes`. Spalten (Texte als `TEXT NOT NULL DEFAULT ''`):

- `birth_name`, `gender` (`weiblich`, `maennlich`, `divers`, `ohne_angabe`), `marital_status` (`ledig`, `verheiratet`, `eingetragene_partnerschaft`, `geschieden`, `verwitwet`, `ohne_angabe`), `birth_date`, `birth_place`, `nationality`;
- `street`, `zip`, `city`, `private_phone`, `private_email`;
- `emergency_contact` (JSON: Name, Beziehung, Telefon);
- `severely_disabled` (bool), `disability_degree` (20–100, in Zehnerschritten, nur bei Schwerbehinderung);
- `previously_employed` (bool) und `previous_employment_until` (Datum, optional);
- `health_insurance`, `social_security_number` (Format: zwei Ziffern, sechs Ziffern Geburtsdatum, ein Großbuchstabe, drei Ziffern), `tax_id` (elf Ziffern mit Prüfziffer);
- `iban` (Prüfsumme nach ISO 13616), `account_holder`;
- `other_minijob` (bool, nur bei Minijob), `pension_insurance_waiver` (bool, nur bei Minijob).

`employee_personnel` wird erfasst, aber der Eintrag im Änderungsverlauf speichert nur Zeitpunkt, Person und die Namen der geänderten Felder, nie alte oder neue Werte (kein Zeilenabbild). Damit kann kein Leseweg des Verlaufs Werte liefern, für keine Rolle. Die Tabelle löst kein Webhook-Ereignis aus; `employee.*`-Ereignisse enthalten weiter nur das Abbild von `employees` ohne Personalangaben. `TestEveryTenantTableIsTrackedOrExempt` bekommt dafür die Kategorie „erfasst ohne Werte“.

## Rechte

Neue Berechtigungen im Modul `kern`: `personalakte.lesen` („Personalangaben ansehen“) und `personalakte.bearbeiten` („Personalangaben pflegen“). Die Rollenvorlage Büro erhält beide, PDL nur `personalakte.lesen`, Teamleitung, Feld und Kunde keine. Ohne `personalakte.lesen` liefert `GET /employees` und `GET /employees/{id}` die Kraft ohne den Block `personnel`; ein `PUT` ohne `personalakte.bearbeiten` mit einem Block `personnel` antwortet `403`, ohne den Block bleiben die Personalangaben unverändert.

## Datenschutz und Aufbewahrung

- Rechtsgrundlage ist das Beschäftigungsverhältnis (§ 26 BDSG, Art. 9 Abs. 2 lit. b DSGVO für die Schwerbehinderung). Pflichtfelder gibt es im Abschnitt keine; der Betrieb erfasst nur, was er braucht.
- Die Personalangaben gehören zur Datenauskunft und zur Löschung der Kraft (`datenschutz-betroffenenrechte`). Nach Ablauf der Aufbewahrungsfrist werden sie mit der Kraft gelöscht; Lohnunterlagen folgen weiter `lohn-und-befristung`.
- Assistent, MCP-Werkzeuge und Webhooks geben Personalangaben für keine Rolle aus, auch nicht für Büro und PDL. Die Angaben verlassen Nahbar nur über die Mitarbeiterseite, die Datenauskunft und deren Export.

## Deployment

Eine Migration (neue Tabelle, Spalte an `tenants`), keine neue Umgebungsvariable. Bestehende Kräfte behalten ihren `employment_type`; die Kontrollkästchen zeigen ihn beim Öffnen an.
