package api

import (
	"net/http"
	"testing"
	"time"
)

const wantFutureMessage = "Das Geburtsdatum darf nicht in der Zukunft liegen"

// Story: kunden-eingabehilfen: Geburtsdatum in der Zukunft
func TestFutureBirthDateIsRefusedWithAGermanMessage(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	tomorrow := time.Now().AddDate(0, 0, 1).Format(dayLayout)
	today := time.Now().Format(dayLayout)

	check := func(t *testing.T, answer map[string]any) {
		t.Helper()
		messages, _ := answer["messages"].(map[string]any)
		if messages["birthDate"] != wantFutureMessage {
			t.Fatalf("answer %v, want the message %q at birthDate", answer, wantFutureMessage)
		}
		if fields, _ := answer["fields"].(map[string]any); fields["birthDate"] == nil {
			t.Fatalf("answer %v, want birthDate among the fields", answer)
		}
	}

	t.Run("anlegen", func(t *testing.T) {
		body := clientBody()
		body["birthDate"] = tomorrow
		check(t, e.expect(t, http.StatusUnprocessableEntity, "POST", "/api/v1/clients", office, body))
	})
	t.Run("ändern", func(t *testing.T) {
		body := clientBody()
		body["birthDate"] = tomorrow
		check(t, e.expect(t, http.StatusUnprocessableEntity, "PUT", "/api/v1/clients/"+fx.ClientID, office, body))
		if got := e.scalar(t, `SELECT birth_date::text FROM clients WHERE id=$1`, fx.ClientID); got == tomorrow {
			t.Fatalf("the refused change was stored: birth date %s", got)
		}
	})
	t.Run("heute ist erlaubt", func(t *testing.T) {
		body := clientBody()
		body["birthDate"] = today
		e.expect(t, http.StatusCreated, "POST", "/api/v1/clients", office, body)
	})
	t.Run("ungültiges Datum bleibt ungültig", func(t *testing.T) {
		body := clientBody()
		body["birthDate"] = "1936-02-31"
		answer := e.expect(t, http.StatusUnprocessableEntity, "POST", "/api/v1/clients", office, body)
		if fields, _ := answer["fields"].(map[string]any); fields["birthDate"] != "invalid" {
			t.Fatalf("answer %v, want birthDate invalid", answer)
		}
		if messages, _ := answer["messages"].(map[string]any); messages["birthDate"] != nil {
			t.Fatalf("answer %v, an impossible date is no future date", answer)
		}
	})
}
