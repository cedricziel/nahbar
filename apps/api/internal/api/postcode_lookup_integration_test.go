package api

import (
	"bytes"
	"net/http"
	"os"
	"slices"
	"strings"
	"testing"
)

const lookupPath = "/api/v1/postcodes/lookup"

// placesOf reads the places of a lookup answer.
func placesOf(t *testing.T, answer map[string]any) []string {
	t.Helper()
	raw, ok := answer["places"].([]any)
	if !ok {
		t.Fatalf("answer %v has no places list", answer)
	}
	places := make([]string, len(raw))
	for i, place := range raw {
		places[i], _ = place.(string)
	}
	return places
}

// Story: kunden-eingabehilfen: Eindeutige Postleitzahl
func TestPostcodeLookupAnswersUniquePlace(t *testing.T) {
	e := newEnv(t)
	office := e.newTenant(t).Tokens["office"]

	answer := e.expect(t, http.StatusOK, "POST", lookupPath, office, map[string]any{"plz": "40210"})

	if got := placesOf(t, answer); !slices.Equal(got, []string{"Düsseldorf"}) || answer["plz"] != "40210" {
		t.Fatalf("answer %v, want exactly Düsseldorf for 40210", answer)
	}
}

func TestPostcodeLookupAnswersSeveralPlaces(t *testing.T) {
	e := newEnv(t)
	office := e.newTenant(t).Tokens["office"]

	answer := e.expect(t, http.StatusOK, "POST", lookupPath, office, map[string]any{"plz": "01945"})

	got := placesOf(t, answer)
	if len(got) < 2 || !slices.Contains(got, "Ruhland") || !slices.Contains(got, "Guteborn") {
		t.Fatalf("places %v, want every place of 01945", got)
	}
}

// Story: kunden-eingabehilfen: Unbekannte Postleitzahl
func TestPostcodeLookupUnknownIsAnEmptyList(t *testing.T) {
	e := newEnv(t)
	office := e.newTenant(t).Tokens["office"]

	answer := e.expect(t, http.StatusOK, "POST", lookupPath, office, map[string]any{"plz": "00000"})

	if got := placesOf(t, answer); len(got) != 0 {
		t.Fatalf("places %v, want an empty list for 00000", got)
	}
}

// Story: kunden-eingabehilfen: Ungültige Postleitzahl
func TestPostcodeLookupRejectsMalformedInput(t *testing.T) {
	e := newEnv(t)
	office := e.newTenant(t).Tokens["office"]

	for _, body := range []map[string]any{
		{"plz": "4021A"}, {"plz": "4021"}, {"plz": "402100"}, {"plz": " 40210"}, {"plz": ""}, {}, {"plz": 40210},
	} {
		answer := e.expect(t, http.StatusUnprocessableEntity, "POST", lookupPath, office, body)
		if fields, _ := answer["fields"].(map[string]any); fields["plz"] == nil {
			t.Errorf("body %v: answer %v, want the error at the field plz", body, answer)
		}
	}
}

func TestPostcodeLookupIsClosedToStaffWithoutClientEditing(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)

	e.expect(t, http.StatusForbidden, "POST", lookupPath, fx.Tokens["field"], map[string]any{"plz": "40210"})
	e.expect(t, http.StatusForbidden, "POST", lookupPath, fx.Tokens["client"], map[string]any{"plz": "40210"})
	e.expect(t, http.StatusUnauthorized, "POST", lookupPath, "", map[string]any{"plz": "40210"})
}

// The postal code travels in the body so that no log keeps it: the request
// logger prints the path, the audit log the route.
func TestPostcodeLookupLeavesNoTraceOfTheCode(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	var buf bytes.Buffer
	accessLog.SetOutput(&buf)
	t.Cleanup(func() { accessLog.SetOutput(os.Stdout) })

	e.expect(t, http.StatusOK, "POST", lookupPath, fx.Tokens["office"], map[string]any{"plz": "40210"})

	logged := buf.String()
	if !strings.Contains(logged, "/api/v1/postcodes/lookup") {
		t.Fatalf("request path missing from the log: %q", logged)
	}
	if strings.Contains(logged, "40210") {
		t.Fatalf("postal code leaked into the request log: %q", logged)
	}
	if rows := e.scalar(t, `SELECT count(*)::text FROM audit_log WHERE tenant_id=$1`, fx.ID); rows != "0" {
		t.Fatalf("a lookup wrote %s audit entries, want none", rows)
	}
}

func TestPostcodeInThePathIsNoRoute(t *testing.T) {
	e := newEnv(t)
	office := e.newTenant(t).Tokens["office"]

	for _, method := range []string{"GET", "POST"} {
		got, _ := e.call(t, method, "/api/v1/postcodes/40210", office, nil)
		if got != http.StatusNotFound && got != http.StatusMethodNotAllowed {
			t.Errorf("%s with the code in the path: status %d, want 404 or 405", method, got)
		}
	}
}
