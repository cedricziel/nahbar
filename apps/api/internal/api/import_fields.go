package api

import (
	"slices"
	"sort"
	"strings"
)

// importField is one target field of an import kind. Aliases are the column
// headers the wizard suggests the field for; matching ignores case, spaces and
// punctuation, so "Geb.-Datum" and "Geburtsdatum" both suggest birthDate.
type importField struct {
	Key      string
	Label    string
	Required bool
	Aliases  []string
	// Fallbacks name columns that only count when none of the names and aliases
	// is in the file, so a total never takes the place of a base wage.
	Fallbacks []string
}

// importKind describes what an import creates and who may run it.
type importKind struct {
	Key        string // path segment: clients, employees, assignments, payers
	Entity     string // change-log entity: client, employee, assignment, payer
	Title      string // German plural for messages and the change log
	Permission string
	Fields     []importField
}

var importKinds = map[string]*importKind{
	"clients": {
		Key: "clients", Entity: "client", Title: "Kunden", Permission: "klienten.bearbeiten",
		Fields: []importField{
			{Key: "lastName", Label: "Nachname", Required: true, Aliases: []string{"Name", "Familienname"}},
			{Key: "firstName", Label: "Vorname", Required: true, Aliases: []string{"Vornamen", "Rufname"}},
			{Key: "birthDate", Label: "Geburtsdatum", Required: true, Aliases: []string{"Geb.-Datum", "GebDat", "Geburtstag"}},
			{Key: "careLevel", Label: "Pflegegrad", Aliases: []string{"PG", "Pflegestufe"}},
			{Key: "careLevelSince", Label: "Pflegegrad seit", Aliases: []string{"PG seit", "Pflegegrad ab", "Pflegegrad gültig ab"}},
			{Key: "street", Label: "Straße", Aliases: []string{"Strasse", "Anschrift", "Adresse", "Straße / Hausnummer", "Straße und Hausnummer", "Straße Hausnr.", "Str.", "Str./Hausnr.", "Hausnr."}},
			{Key: "zip", Label: "PLZ", Aliases: []string{"Postleitzahl", "Postleitzahl (PLZ)"}},
			{Key: "city", Label: "Ort", Aliases: []string{"Wohnort"}},
			{Key: "phone", Label: "Telefon", Aliases: []string{"Telefonnummer", "Telefon Kunde", "Tel.", "Tel.-Nr.", "Mobil", "Mobilnummer", "Handy"}},
			{Key: "email", Label: "E-Mail", Aliases: []string{"Email", "E-Mail-Adresse", "Mail"}},
			{Key: "insuranceNumber", Label: "Versichertennummer", Aliases: []string{"Vers.-Nr", "VersNr", "Versichertennr", "Versicherten-Nr"}},
			{Key: "identifier", Label: "Kennung", Aliases: []string{"Kundenkennung"}},
			{Key: "clientNumber", Label: "Kundennummer", Aliases: []string{"Kunden-Nr.", "KundenNr", "Kd.-Nr.", "Kundennr."}},
			{Key: "payer", Label: "Kostenträger", Aliases: []string{"Krankenkasse", "Pflegekasse", "Kasse"}},
			{Key: "contactName", Label: "Kontakt (Name)", Aliases: []string{"Angehöriger", "Angehörige", "Kontaktperson", "Ansprechpartner"}},
			{Key: "contactRelation", Label: "Kontakt (Beziehung)", Aliases: []string{"Beziehung", "Verhältnis"}},
			{Key: "contactPhone", Label: "Kontakt (Telefon)", Aliases: []string{"Telefon Angehöriger", "Telefon Kontakt"}},
			{Key: "contactEmail", Label: "Kontakt (E-Mail)", Aliases: []string{"E-Mail Angehöriger", "Email Angehöriger", "E-Mail Kontakt"}},
			{Key: "startDate", Label: "Beginn", Aliases: []string{"Startdatum", "Eintritt", "Eintrittsdatum", "Vertragsbeginn"}},
			{Key: "endDate", Label: "Ende", Aliases: []string{"Enddatum", "Vertragsende", "Austritt"}},
			{Key: "notes", Label: "Notizen", Aliases: []string{"Bemerkung", "Kommentar"}},
			{Key: "careRhythm", Label: "Besuchsrhythmus", Aliases: []string{"Rhythmus", "Turnus", "Häufigkeit"}},
			{Key: "careMinutes", Label: "Dauer je Besuch (Minuten)", Aliases: []string{"Dauer", "Besuchsdauer", "Minuten je Besuch"}},
			{Key: "careServiceType", Label: "Leistungsart", Aliases: []string{"Leistung", "Betreuungsart", "Art der Betreuung"}},
			{Key: "reliefInUse", Label: "Entlastungsbetrag genutzt", Aliases: []string{"45b genutzt", "Nutzt Entlastungsbetrag"}},
			{Key: "reliefAmount", Label: "Entlastungsbetrag (€/Monat)", Aliases: []string{"Entlastungsbetrag €", "Betrag 45b"}},
			{Key: "reliefRest2026", Label: "Restbudget § 45b aus 2026", Aliases: []string{"Restbudget § 45b", "Restbudget 45b", "Restbudget 2026", "Rest § 45b aus 2026", "Restbudget"}},
		},
	},
	"employees": {
		Key: "employees", Entity: "employee", Title: "Mitarbeitende", Permission: "mitarbeitende.bearbeiten",
		Fields: []importField{
			{Key: "lastName", Label: "Nachname", Required: true, Aliases: []string{"Name", "Familienname"}},
			{Key: "firstName", Label: "Vorname", Required: true, Aliases: []string{"Vornamen", "Rufname"}},
			{Key: "email", Label: "E-Mail", Required: true, Aliases: []string{"Email", "E-Mail-Adresse", "Mail"}},
			{Key: "phone", Label: "Telefon", Aliases: []string{"Telefonnummer", "Tel.", "Tel.-Nr.", "Mobil", "Mobilnummer", "Handy"}},
			{Key: "employmentType", Label: "Beschäftigungsart", Aliases: []string{"Anstellung", "Vertragsart", "Art"}},
			{Key: "weeklyHours", Label: "Wochenstunden", Aliases: []string{"Stunden/Woche", "Std./Woche", "Std.", "Stunden", "Arbeitszeit"}},
			{Key: "vacationDays", Label: "Urlaubstage", Aliases: []string{"Urlaub", "Jahresurlaub", "Urlaubstage (5-Tage-Woche)"}},
			{Key: "team", Label: "Team", Aliases: []string{"Gruppe", "Teamname"}},
			{Key: "location", Label: "Standort", Aliases: []string{"Ort", "Einsatzort"}},
			{Key: "startDate", Label: "Beginn", Aliases: []string{"Startdatum", "Eintritt", "Eintrittsdatum"}},
			{Key: "exitDate", Label: "Austrittsdatum", Aliases: []string{"Austritt", "Ende", "Enddatum"}},
			{Key: "contractEnd", Label: "Befristet bis", Aliases: []string{"Befristung", "Befristet", "Vertragsende"}},
			{Key: "hourlyWage", Label: "Stundenlohn", Aliases: []string{"Grundlohn €/Std.", "Grundlohn", "Lohn €/Std.", "Stundenlohn €"},
				Fallbacks: []string{"Gesamtlohn €/Std."}},
			{Key: "allowance45b", Label: "Zulage § 45b je Stunde", Aliases: []string{"Zulage §45b €/Std.", "Zulage § 45b €/Std.", "Zulage §45b", "Zulage 45b"}},
			{Key: "monthlySalary", Label: "Monatsgehalt", Aliases: []string{"Monatslohn", "Gehalt", "Monatsbrutto"}},
			{Key: "wageValidFrom", Label: "Lohn gültig ab", Aliases: []string{"Lohn ab"}},
		},
	},
	"assignments": {
		Key: "assignments", Entity: "assignment", Title: "Serien", Permission: "dienstplan.bearbeiten",
		Fields: []importField{
			{Key: "client", Label: "Kunde", Required: true, Aliases: []string{"Klient", "Kundin", "Kundenname"}},
			{Key: "employee", Label: "Mitarbeiter:in", Required: true, Aliases: []string{"Mitarbeiter", "Mitarbeitende", "Kraft", "Betreuungskraft"}},
			{Key: "weekday", Label: "Wochentag", Required: true, Aliases: []string{"Tag"}},
			{Key: "startTime", Label: "Beginn", Required: true, Aliases: []string{"Von", "Uhrzeit von", "Startzeit"}},
			{Key: "endTime", Label: "Ende", Required: true, Aliases: []string{"Bis", "Uhrzeit bis", "Endzeit"}},
			{Key: "validFrom", Label: "Gültig ab", Required: true, Aliases: []string{"Ab", "Gültig von", "Startdatum"}},
			{Key: "validTo", Label: "Gültig bis", Aliases: []string{"Bis", "Gültig bis zum", "Enddatum"}},
			{Key: "rhythm", Label: "Besuchsrhythmus", Aliases: []string{"Rhythmus", "Turnus", "Häufigkeit"}},
			{Key: "anchorWeek", Label: "Startwoche", Aliases: []string{"Erste Woche", "Ab Woche"}},
			{Key: "serviceType", Label: "Leistungsart", Aliases: []string{"Leistung", "Betreuungsart"}},
			{Key: "notes", Label: "Notizen", Aliases: []string{"Bemerkung", "Kommentar"}},
		},
	},
	"payers": {
		Key: "payers", Entity: "payer", Title: "Kostenträger", Permission: "kataloge.bearbeiten",
		Fields: []importField{
			{Key: "name", Label: "Name", Required: true, Aliases: []string{"Kasse", "Pflegekasse", "Krankenkasse", "Kostenträger"}},
			{Key: "type", Label: "Art", Required: true, Aliases: []string{"Typ", "Kostenträgerart", "Art des Kostenträgers"}},
			{Key: "ikNumber", Label: "IK-Nummer", Aliases: []string{"IK", "IKNr", "IK-Nr.", "Institutionskennzeichen"}},
			{Key: "street", Label: "Straße", Aliases: []string{"Anschrift", "Adresse", "Straße / Hausnummer", "Straße und Hausnummer", "Str."}},
			{Key: "zip", Label: "PLZ", Aliases: []string{"Postleitzahl"}},
			{Key: "city", Label: "Ort", Aliases: []string{"Stadt"}},
			{Key: "phone", Label: "Telefon", Aliases: []string{"Telefonnummer", "Tel.", "Tel.-Nr."}},
			{Key: "email", Label: "E-Mail für Rechnungen", Aliases: []string{"E-Mail", "E-Mail-Adresse", "Mail", "E-Mail Rechnung", "Rechnungs-E-Mail"}},
			{Key: "dispatch", Label: "Versandweg", Aliases: []string{"Versand", "Rechnungsversand"}},
			{Key: "contact", Label: "Ansprechpartner", Aliases: []string{"Hauptansprechpartner", "Kontakt", "Kontaktperson"}},
		},
	},
}

var importKindOrder = []string{"clients", "employees", "assignments", "payers"}

func importKindByKey(key string) *importKind { return importKinds[key] }

// wageImportFields are the employee columns that write the wage history.
var wageImportFields = []string{"hourlyWage", "allowance45b", "monthlySalary", "wageValidFrom"}

func isWageImportField(key string) bool { return slices.Contains(wageImportFields, key) }

func (k *importKind) field(key string) (importField, bool) {
	for _, f := range k.Fields {
		if f.Key == key {
			return f, true
		}
	}
	return importField{}, false
}

func (k *importKind) fieldKeys() []string {
	out := make([]string, 0, len(k.Fields))
	for _, f := range k.Fields {
		out = append(out, f.Key)
	}
	return out
}

var umlauts = strings.NewReplacer("ä", "ae", "ö", "oe", "ü", "ue", "ß", "ss")

// normalizedHeader makes a column header or alias comparable: lower case,
// umlauts folded and everything but letters and digits removed.
func normalizedHeader(value string) string {
	value = strings.ToLower(umlauts.Replace(strings.TrimSpace(value)))
	var b strings.Builder
	for _, r := range value {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// suggestMapping assigns every unassigned field the first free column whose
// header equals the field's name or one of its aliases.
func (k *importKind) suggestMapping(columns []string) map[string]string {
	used := map[int]bool{}
	mapping := map[string]string{}
	index := make(map[string]int, len(columns))
	for i, column := range columns {
		index[normalizedHeader(column)] = i
	}
	for _, field := range k.Fields {
		names := append([]string{field.Key, field.Label}, field.Aliases...)
		for _, group := range [][]string{names, field.Fallbacks} {
			if mapping[field.Key] != "" {
				break
			}
			for _, name := range group {
				i, ok := index[normalizedHeader(name)]
				if !ok || used[i] {
					continue
				}
				mapping[field.Key] = columns[i]
				used[i] = true
				break
			}
		}
	}
	return mapping
}

// columnIndex maps a lower-case column header to its position.
func columnIndex(columns []string) map[string]int {
	out := make(map[string]int, len(columns))
	for i, column := range columns {
		out[strings.ToLower(column)] = i
	}
	return out
}

// resolveMapping drops field keys the kind does not know and columns the file
// does not have. The dropped columns are returned so the preview can name them.
func (k *importKind) resolveMapping(columns []string, wanted map[string]string) (mapping map[string]string, missing []string) {
	index := columnIndex(columns)
	mapping = map[string]string{}
	for _, key := range importSortedKeys(wanted) {
		column := strings.TrimSpace(wanted[key])
		if _, known := k.field(key); !known || column == "" {
			continue
		}
		i, ok := index[strings.ToLower(column)]
		if !ok {
			missing = append(missing, column)
			continue
		}
		mapping[key] = columns[i]
	}
	return mapping, missing
}

func importSortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for key := range m {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

// missingRequired lists the labels of required fields without a column.
func (k *importKind) missingRequired(mapping map[string]string) []string {
	out := []string{}
	for _, field := range k.Fields {
		if field.Required && mapping[field.Key] == "" {
			out = append(out, field.Label)
		}
	}
	return out
}

// rowValues reads the mapped columns of one row, keyed by target field. The
// row number is 1-based and counts the header as row 1, as a spreadsheet does.
type importRow struct {
	Number int
	values map[string]string
}

func (k *importKind) readRow(number int, row []string, mapping map[string]string, columns []string) importRow {
	index := columnIndex(columns)
	values := make(map[string]string, len(mapping))
	for field, column := range mapping {
		if i, ok := index[strings.ToLower(column)]; ok && i < len(row) {
			values[field] = strings.TrimSpace(row[i])
		}
	}
	return importRow{Number: number, values: values}
}

func (r importRow) get(field string) string { return r.values[field] }

func (k *importKind) column(mapping map[string]string, field string) string {
	if column := mapping[field]; column != "" {
		return column
	}
	if f, ok := k.field(field); ok {
		return f.Label
	}
	return field
}
