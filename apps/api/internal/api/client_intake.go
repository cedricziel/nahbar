package api

import (
	"encoding/json"
	"strings"
	"unicode/utf8"
)

// ClientIntake holds what Matthias notes in the Erstgespräch (openspec
// capability erstgespraech). Tasks and health notes are chosen from the
// lists of the tenant and kept as text, so a later rename or removal of a
// list entry leaves what was chosen as it was.
//
// GP, health notes and the free text about health are health data (Art. 9
// DSGVO): only logins that read clients get them, never a client's own login.
type ClientIntake struct {
	BillingEmail string `json:"billingEmail"`
	Directions   string `json:"directions"`
	// HomeCareService is "yes", "no" or "unknown": whether an outpatient care
	// service is already in the house. The name only exists with "yes".
	HomeCareService     string   `json:"homeCareService"`
	HomeCareServiceName string   `json:"homeCareServiceName"`
	GPName              string   `json:"gpName"`
	GPPhone             string   `json:"gpPhone"`
	Tasks               []string `json:"tasks"`
	TasksNote           string   `json:"tasksNote"`
	Agreements          string   `json:"agreements"`
	HealthNotes         []string `json:"healthNotes"`
	HealthNote          string   `json:"healthNote"`
	// Referral is where the client heard of the service; the note only exists
	// with the entry "Sonstiges".
	Referral      string `json:"referral"`
	ReferralNote  string `json:"referralNote"`
	InsuranceKind string `json:"insuranceKind"`
}

const (
	referralOther      = "Sonstiges"
	maxIntakeListItems = 30
	maxIntakeItemRunes = 200
)

// intakeColumns are the columns of ClientIntake in the order of Scan and of the
// INSERT and UPDATE statements; the lists leave as JSON text.
const intakeColumns = `c.billing_email, c.directions, c.home_care_service, c.home_care_service_name, c.gp_name, c.gp_phone,
	       c.tasks::text, c.tasks_note, c.agreements, c.health_notes::text, c.health_note, c.referral, c.referral_note, c.insurance_kind`

// scanTargets lists where the columns of intakeColumns go. The two list columns
// arrive as text; finish turns them into slices.
func (i *ClientIntake) scanTargets(tasks, healthNotes *string) []any {
	return []any{&i.BillingEmail, &i.Directions, &i.HomeCareService, &i.HomeCareServiceName, &i.GPName, &i.GPPhone,
		tasks, &i.TasksNote, &i.Agreements, healthNotes, &i.HealthNote, &i.Referral, &i.ReferralNote, &i.InsuranceKind}
}

func (i *ClientIntake) finish(tasks, healthNotes string) {
	_ = json.Unmarshal([]byte(tasks), &i.Tasks)
	_ = json.Unmarshal([]byte(healthNotes), &i.HealthNotes)
	i.Tasks, i.HealthNotes = defaultStrings(i.Tasks), defaultStrings(i.HealthNotes)
}

// clone copies the lists, so decoding a request into the copy cannot write
// through to the stored client the audit entry takes its before state from.
func (i ClientIntake) clone() ClientIntake {
	i.Tasks = append([]string{}, i.Tasks...)
	i.HealthNotes = append([]string{}, i.HealthNotes...)
	return i
}

// args returns the values for the columns billing_email … insurance_kind, in
// the order of intakeColumns.
func (i ClientIntake) args() []any {
	tasks, _ := json.Marshal(defaultStrings(i.Tasks))
	healthNotes, _ := json.Marshal(defaultStrings(i.HealthNotes))
	return []any{i.BillingEmail, i.Directions, i.HomeCareService, i.HomeCareServiceName, i.GPName, i.GPPhone,
		string(tasks), i.TasksNote, i.Agreements, string(healthNotes), i.HealthNote, i.Referral, i.ReferralNote, i.InsuranceKind}
}

// untouched marks the two texts that only exist next to an answer (the name of
// the service, the note of "Sonstiges") while a request is decoded, so settle
// can tell a request that leaves them out from one that sends them.
const untouched = "\x00untouched"

func (i *ClientIntake) expectDependents() {
	i.HomeCareServiceName, i.ReferralNote = untouched, untouched
}

// settle finishes the two dependent texts of a request: one that leaves them
// out keeps the stored text while the answer it belongs to stays, and loses it
// when the request moves to another answer. One that sends a text is judged
// as sent.
func (i *ClientIntake) settle(stored ClientIntake) {
	if i.HomeCareServiceName == untouched {
		i.HomeCareServiceName = stored.HomeCareServiceName
		if i.HomeCareService != "yes" {
			i.HomeCareServiceName = ""
		}
	}
	if i.ReferralNote == untouched {
		i.ReferralNote = stored.ReferralNote
		if !strings.EqualFold(i.Referral, referralOther) {
			i.ReferralNote = ""
		}
	}
}

func (i *ClientIntake) normalize() {
	for _, text := range []*string{&i.BillingEmail, &i.Directions, &i.HomeCareServiceName, &i.GPName, &i.GPPhone,
		&i.TasksNote, &i.Agreements, &i.HealthNote, &i.Referral, &i.ReferralNote} {
		*text = strings.TrimSpace(*text)
	}
	if i.HomeCareService == "" {
		i.HomeCareService = "unknown"
	}
	i.Tasks, i.HealthNotes = trimmed(i.Tasks), trimmed(i.HealthNotes)
}

func trimmed(list []string) []string {
	out := make([]string, len(list))
	for n, s := range list {
		out[n] = strings.TrimSpace(s)
	}
	return out
}

func (i ClientIntake) validate(errs fieldErrors) {
	errs.email("billingEmail", i.BillingEmail)
	errs.ensure(len(i.BillingEmail) <= 254, "billingEmail", "invalid")
	for _, limit := range []struct {
		field string
		value string
		max   int
	}{
		{"directions", i.Directions, 1000}, {"homeCareServiceName", i.HomeCareServiceName, 200},
		{"gpName", i.GPName, 200}, {"gpPhone", i.GPPhone, 50}, {"tasksNote", i.TasksNote, 1000},
		{"agreements", i.Agreements, 2000}, {"healthNote", i.HealthNote, 2000},
		{"referral", i.Referral, 200}, {"referralNote", i.ReferralNote, 200},
	} {
		errs.ensure(utf8.RuneCountInString(limit.value) <= limit.max, limit.field, "too_long")
	}
	errs.ensure(i.HomeCareService == "" || i.HomeCareService == "unknown" || i.HomeCareService == "no" || i.HomeCareService == "yes",
		"homeCareService", "invalid")
	errs.ensure(i.HomeCareServiceName == "" || i.HomeCareService == "yes", "homeCareServiceName", "not_allowed")
	errs.ensure(i.ReferralNote == "" || strings.EqualFold(i.Referral, referralOther), "referralNote", "not_allowed")
	errs.ensure(i.InsuranceKind == "" || i.InsuranceKind == "statutory" || i.InsuranceKind == "private", "insuranceKind", "invalid")
	validateChoices(errs, "tasks", i.Tasks)
	validateChoices(errs, "healthNotes", i.HealthNotes)
}

// validateChoices accepts at most 30 entries, each filled, short and chosen once.
func validateChoices(errs fieldErrors, field string, list []string) {
	errs.ensure(len(list) <= maxIntakeListItems, field, "too_many")
	seen := make(map[string]bool, len(list))
	for _, item := range list {
		key := strings.ToLower(item)
		errs.ensure(item != "" && utf8.RuneCountInString(item) <= maxIntakeItemRunes, field, "invalid")
		errs.ensure(!seen[key], field, "duplicate")
		seen[key] = true
	}
}

// intakeMessages are the German wordings the form shows at the fields whose
// rule needs explaining.
var intakeMessages = map[string]string{
	"billingEmail":        "Bitte eine gültige E-Mail-Adresse für Rechnungen eingeben.",
	"directions":          "Die Wegbeschreibung darf höchstens 1.000 Zeichen lang sein.",
	"homeCareService":     "Bitte „ja“, „nein“ oder „unbekannt“ wählen.",
	"homeCareServiceName": "Den Namen des Dienstes gibt es nur bei „ja“.",
	"gpName":              "Der Name des Hausarztes darf höchstens 200 Zeichen lang sein.",
	"gpPhone":             "Die Telefonnummer des Hausarztes darf höchstens 50 Zeichen lang sein.",
	"tasks":               "Höchstens 30 Aufgaben, jede ausgefüllt, nicht länger als 200 Zeichen und nur einmal.",
	"tasksNote":           "Der Freitext zu den Aufgaben darf höchstens 1.000 Zeichen lang sein.",
	"agreements":          "Die Absprachen dürfen höchstens 2.000 Zeichen lang sein.",
	"healthNotes":         "Höchstens 30 Besonderheiten, jede ausgefüllt, nicht länger als 200 Zeichen und nur einmal.",
	"healthNote":          "Der Freitext zu den Besonderheiten darf höchstens 2.000 Zeichen lang sein.",
	"referral":            "Die Herkunft darf höchstens 200 Zeichen lang sein.",
	"referralNote":        "Den Freitext gibt es nur bei „Sonstiges“, höchstens 200 Zeichen.",
	"insuranceKind":       "Bitte „gesetzlich“ oder „privat“ wählen.",
}

// The statement parts that name the columns of ClientIntake, built from one
// list so INSERT, UPDATE and SELECT cannot drift apart.
var intakeColumnNames = []string{"billing_email", "directions", "home_care_service", "home_care_service_name", "gp_name", "gp_phone",
	"tasks", "tasks_note", "agreements", "health_notes", "health_note", "referral", "referral_note", "insurance_kind"}

var intakeInsertColumns = strings.Join(intakeColumnNames, ", ")

// placeholders returns count numbered placeholders from $first on, with the
// two JSON lists cast.
func placeholders(first, count int) string {
	parts := make([]string, count)
	for n := range parts {
		parts[n] = "$" + itoa(first+n)
		if intakeColumnNames[n] == "tasks" || intakeColumnNames[n] == "health_notes" {
			parts[n] += "::jsonb"
		}
	}
	return strings.Join(parts, ",")
}

// intakeAssignments returns "column=$n" for every Erstgespräch column from $first on.
func intakeAssignments(first int) string {
	placeholder := strings.Split(placeholders(first, len(intakeColumnNames)), ",")
	parts := make([]string, len(intakeColumnNames))
	for n, name := range intakeColumnNames {
		parts[n] = name + "=" + placeholder[n]
	}
	return strings.Join(parts, ", ")
}
