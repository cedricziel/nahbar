//go:build e2e

package e2etest

import (
	"net/http"
	"strings"
	"testing"
)

// The journey of the deploy milestone of the change mitarbeiter-erfassung
// (task 1.7), walked as one story through the public API: Matthias takes on a
// Minijob employee with the hours of Andrea Schulte from his workbook, fills in
// her personnel form and ticks the basic qualification. The employment type
// follows from the Minijob flag, the history names the fields and no value, and
// a team lead sees the employee, the qualification and the hours but nothing of
// the personnel form and cannot write it. It carries no "Story:" tag: the
// scenarios it touches are tagged on the finer tests of
// employee_personnel_integration_test.go and employment_integration_test.go.
func TestJourneyMitarbeiterErfassung(t *testing.T) {
	const (
		basicQualification = "Basisqualifikation (§ 53b oder vergleichbar)"
		iban               = "DE89370400440532013000"
		taxID              = "86095742719"
		socialSecurity     = "12010190A123"
		birthName          = "Schneiderbirth"
	)
	secrets := []string{iban, "DE89 3704", taxID, socialSecurity, birthName}

	base := baseURL(t)
	office := login(t, base, envOr("E2E_OFFICE_EMAIL", "demo@matthias.de"))
	nicole := storyTeamLead(t, base, office)

	// Andrea Schulte's row of the workbook: "Geringfügig", six hours a week.
	var sample map[string]string
	for _, row := range sampleRows(t, "mitarbeiterinnen-windows1252.csv") {
		if row["Nachname"] == "Schulte" {
			sample = row
		}
	}
	if sample == nil || sample["Beschäftigungsart"] != "Geringfügig" {
		t.Fatalf("sample row of Schulte = %v", sample)
	}

	// Matthias takes on a Minijob employee: no employment type, the flag says it.
	id, employee := createStoryEmployee(t, office)
	delete(employee, "employmentType")
	employee["minijob"] = true
	employee["weeklyHours"] = 6
	employee["qualifications"] = []any{map[string]any{"name": basicQualification}, map[string]any{"name": "Erste Hilfe"}}
	employee["personnel"] = map[string]any{
		"birthName": birthName, "birthDate": isoDay(sample["Geburtsdatum"]), "maritalStatus": "verheiratet",
		"socialSecurityNumber": socialSecurity, "taxId": taxID, "iban": "DE89 3704 0044 0532 0130 00",
		"accountHolder": "E2E Story", "healthInsurance": "AOK Rheinland/Hamburg", "otherMinijob": false,
		"pensionInsuranceWaiver": true,
	}
	saved := office.must(t, http.StatusOK, "PUT", "/api/v1/employees/"+id, employee).object(t)
	if saved["employmentType"] != "minijob" || saved["weeklyHours"] != 6.0 {
		t.Fatalf("saved employee = %v, want a minijob of 6 hours", saved)
	}

	// The office reads the form back, normalised.
	read := office.must(t, http.StatusOK, "GET", "/api/v1/employees/"+id, nil).object(t)
	form, _ := read["personnel"].(map[string]any)
	if form == nil || form["iban"] != iban || form["taxId"] != taxID || form["socialSecurityNumber"] != socialSecurity ||
		form["pensionInsuranceWaiver"] != true {
		t.Fatalf("personnel form of the office = %v", read["personnel"])
	}
	names := map[string]bool{}
	for _, q := range read["qualifications"].([]any) {
		names[q.(map[string]any)["name"].(string)] = true
	}
	if !names[basicQualification] || !names["Erste Hilfe"] {
		t.Errorf("qualifications = %v, want the basic qualification and first aid", read["qualifications"])
	}

	// A wrong IBAN is refused and leaves the form as it was.
	bad := office.must(t, http.StatusUnprocessableEntity, "PUT", "/api/v1/employees/"+id,
		map[string]any{"personnel": map[string]any{"iban": "DE89370400440532013001"}}).object(t)
	if bad["fields"].(map[string]any)["personnel.iban"] != "invalid" {
		t.Errorf("wrong IBAN answered %v", bad)
	}

	// Minijob and honorary at the same time is refused with the German text.
	both := office.must(t, http.StatusUnprocessableEntity, "PUT", "/api/v1/employees/"+id,
		map[string]any{"honorary": true, "minijob": true}).object(t)
	if both["message"] != "Eine Kraft ist entweder ehrenamtlich oder im Minijob tätig" {
		t.Errorf("both flags answered %v", both)
	}

	// Nicole sees the employee, the hours and the qualification, but no form.
	for _, path := range []string{"/api/v1/employees/" + id} {
		got := nicole.must(t, http.StatusOK, "GET", path, nil)
		var seen map[string]any
		got.decode(t, &seen)
		if _, has := seen["personnel"]; has {
			t.Errorf("%s shows the personnel form to the team lead", path)
		}
		if seen["employmentType"] != "minijob" || seen["weeklyHours"] != 6.0 {
			t.Errorf("%s = %v, want the minijob of 6 hours", path, seen)
		}
		for _, secret := range secrets {
			if strings.Contains(string(got.body), secret) {
				t.Errorf("%s shows %q to the team lead", path, secret)
			}
		}
	}
	list := nicole.must(t, http.StatusOK, "GET", "/api/v1/employees", nil)
	for _, secret := range secrets {
		if strings.Contains(string(list.body), secret) {
			t.Errorf("the employee list shows %q to the team lead", secret)
		}
	}
	for _, e := range list.items(t) {
		if _, has := e["personnel"]; has {
			t.Errorf("the employee list shows a personnel form to the team lead: %v", e["id"])
		}
	}

	// Nicole cannot write the form, and a save with it changes nothing.
	nicole.must(t, http.StatusForbidden, "PUT", "/api/v1/employees/"+id,
		map[string]any{"personnel": map[string]any{"iban": "DE02120300000000202051"}})
	if after := office.must(t, http.StatusOK, "GET", "/api/v1/employees/"+id, nil).object(t); after["personnel"].(map[string]any)["iban"] != iban {
		t.Errorf("the refused write changed the form: %v", after["personnel"])
	}

	// The history of the form names the fields and carries no value, not even for the office.
	for _, path := range []string{
		"/api/v1/history/employee_personnel/" + id,
		"/api/v1/history/employee_personnel/" + id + "/1",
		"/api/v1/changes?entity=employee_personnel",
		"/api/v1/changes?entity=employee&entityId=" + id,
		"/api/v1/changes",
	} {
		res := office.must(t, http.StatusOK, "GET", path, nil)
		for _, secret := range secrets {
			if strings.Contains(string(res.body), secret) {
				t.Errorf("the office reads %q in %s", secret, path)
			}
		}
	}
	versions := office.must(t, http.StatusOK, "GET", "/api/v1/history/employee_personnel/"+id, nil).object(t)["versions"].([]any)
	if len(versions) == 0 {
		t.Fatal("the personnel form has no history")
	}
	fields := map[string]bool{}
	for _, f := range versions[len(versions)-1].(map[string]any)["changedFields"].([]any) {
		fields[f.(string)] = true
	}
	if !fields["iban"] || !fields["tax_id"] {
		t.Errorf("the first version names %v, want iban and tax_id", fields)
	}
}
