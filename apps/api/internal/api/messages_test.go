package api

import (
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"matthias/api/internal/auth"
)

// Statuses whose message the app shows to the user. 401, 403 and 5xx get a
// fixed German text in the app; 404 falls back to "nicht gefunden".
var userFacingStatuses = map[string]bool{
	"StatusBadRequest": true, "StatusConflict": true, "StatusRequestEntityTooLarge": true,
	"StatusUnsupportedMediaType": true, "StatusUnprocessableEntity": true, "StatusTooManyRequests": true,
}

// malformedRequest matches messages only a broken client provokes; the app
// shows its generic German text for them.
var malformedRequest = regexp.MustCompile(`^invalid (payload|.*\bids?\b.*)$|^idempotency key is too long$`)

// TestUserFacingErrorsHaveGermanMessages scans every fail and refuse call in the package:
// each user-facing 4xx needs a literal English message with a German text in
// userMessages, and each 409 a reason. failSyncConflict is exempt: the field
// app maps its reasons itself.
func TestUserFacingErrorsHaveGermanMessages(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, name, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(file, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			fn, ok := call.Fun.(*ast.Ident)
			if !ok {
				return true
			}
			status, message := "", ast.Expr(nil)
			switch fn.Name {
			case "fail":
				if sel, ok := call.Args[1].(*ast.SelectorExpr); ok {
					status = sel.Sel.Name
				}
				message = call.Args[2]
			case "refuse":
				if sel, ok := call.Args[0].(*ast.SelectorExpr); ok {
					status = sel.Sel.Name
				}
				message = call.Args[1]
			case "failRateLimited":
				status, message = "StatusTooManyRequests", call.Args[2]
			default:
				return true
			}
			if !userFacingStatuses[status] {
				return true
			}
			pos := fset.Position(call.Pos())
			lit, ok := message.(*ast.BasicLit)
			if !ok || lit.Kind != token.STRING {
				t.Errorf("%s: %s with a computed message; use a literal or failWith with a German text", pos, status)
				return true
			}
			text, _ := strconv.Unquote(lit.Value)
			if malformedRequest.MatchString(text) {
				return true
			}
			msg, found := userMessages[text]
			switch {
			case !found || msg.text == "":
				t.Errorf("%s: no German text for %q", pos, text)
			case status == "StatusConflict" && fn.Name != "failRateLimited" && msg.reason == "":
				t.Errorf("%s: 409 %q has no reason", pos, text)
			}
			return true
		})
	}
}

// The field app maps the same reasons in SyncConflict.reasonLabel.
func TestSyncConflictReasonsHaveGermanTexts(t *testing.T) {
	for _, reason := range []string{"invoiced", "cancelled", "missed", "completed", "reassigned", "not_started", "limit"} {
		if syncConflictTexts[reason] == "" {
			t.Errorf("no German text for sync conflict %q", reason)
		}
	}
}

func TestPasswordRulesHaveGermanMessages(t *testing.T) {
	for _, err := range []error{auth.ErrPasswordTooShort, auth.ErrPasswordTooLong, auth.ErrPasswordCommon} {
		if userMessages[err.Error()].text == "" {
			t.Errorf("no German text for %q", err)
		}
	}
}

func TestDATEVSettingsRulesHaveGermanMessages(t *testing.T) {
	for _, d := range []datevSettings{
		{ConsultantNumber: 1, ClientNumber: 1, RevenueAccount: 8400, DebtorAccount: 10000},
		{ConsultantNumber: 1001, ClientNumber: 0, RevenueAccount: 8400, DebtorAccount: 10000},
		{ConsultantNumber: 1001, ClientNumber: 1, RevenueAccount: 84, DebtorAccount: 10000},
		{ConsultantNumber: 1001, ClientNumber: 1, RevenueAccount: 8400, DebtorAccount: 1},
	} {
		msg := d.validate()
		if msg == "" || userMessages[msg].text == "" {
			t.Errorf("no German text for %q", msg)
		}
	}
}

func TestFailSendsGermanMessageAndReason(t *testing.T) {
	rec := httptest.NewRecorder()
	fail(rec, http.StatusConflict, "only draft invoices can be issued")
	var body map[string]string
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"error":   "only draft invoices can be issued",
		"message": "Nur Rechnungsentwürfe können ausgestellt werden.",
		"reason":  "not_draft",
	}
	for key, value := range want {
		if body[key] != value {
			t.Errorf("%s = %q, want %q", key, body[key], value)
		}
	}
}

func TestInsufficientBalanceNamesTheDays(t *testing.T) {
	rec := httptest.NewRecorder()
	failInsufficientBalance(rec, 3, 1.5)
	var body map[string]any
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body["reason"] != "insufficient_balance" || body["requestedDays"] != 3.0 || body["availableDays"] != 1.5 {
		t.Errorf("body = %v", body)
	}
	if want := "Nicht genug Resturlaub: 3 Tage beantragt, 1,5 Tage verfügbar."; body["message"] != want {
		t.Errorf("message = %q, want %q", body["message"], want)
	}
}
