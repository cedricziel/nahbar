package api

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
	"time"
)

// hintWorld is a tenant with a published visit of Petra (Team A) at Karl
// Kunde, who has a care hint, and the visit hint a teamlead may set.
type hintWorld struct {
	e         *itEnv
	fx        tenantFx
	visit     string
	careHint  string
	visitHint string
}

func newHintWorld(t *testing.T) hintWorld {
	t.Helper()
	e := newEnv(t)
	fx := e.newTenant(t)
	w := hintWorld{e: e, fx: fx, careHint: "Hund im Haus, Tür bitte geschlossen halten", visitHint: "Einkaufsfahrt beim nächsten Termin"}
	e.exec(t, `UPDATE clients SET care_hints=$2 WHERE id=$1`, fx.ClientID, w.careHint)
	w.visit = e.addVisit(t, fx, fx.ClientID, "planned", time.Now().AddDate(0, 0, 1), 60)
	e.exec(t, `UPDATE visits SET actual_start=NULL, actual_end=NULL, published_at=now() WHERE id=$1`, w.visit)
	return w
}

func (w hintWorld) hintPath() string { return "/api/v1/visits/" + w.visit + "/hint" }

func (w hintWorld) storedHint(t *testing.T) string {
	t.Helper()
	return w.e.scalar(t, `SELECT team_hint FROM visits WHERE id=$1`, w.visit)
}

// body answers the raw response body of a GET as the token.
func (w hintWorld) body(t *testing.T, want int, path, token string) []byte {
	t.Helper()
	rec := w.e.getRaw(t, path, token)
	if rec.Code != want {
		t.Fatalf("GET %s: status %d, want %d: %s", path, rec.Code, want, rec.Body.Bytes())
	}
	return rec.Body.Bytes()
}

func TestVisitHintsAreScopedToWhoMaySetThem(t *testing.T) {
	// Story: einsatzhinweise: Betreuungskraft darf keinen Hinweis setzen
	t.Run("Betreuungskraft darf keinen Hinweis setzen", func(t *testing.T) {
		w := newHintWorld(t)

		w.e.expect(t, 403, "PUT", w.hintPath(), w.fx.Tokens["field"], map[string]string{"hint": w.visitHint})

		if got := w.storedHint(t); got != "" {
			t.Fatalf("the visit's hint after the refused request = %q, want none", got)
		}
		if changed := w.e.scalar(t, `SELECT changed::text FROM visits WHERE id=$1`, w.visit); changed != "false" {
			t.Fatalf("the visit was marked changed by the refused request")
		}
	})

	// Story: einsatzhinweise: Hinweis fremder Teams
	t.Run("Hinweis fremder Teams", func(t *testing.T) {
		w := newHintWorld(t)
		other := w.e.addEmployee(t, w.fx.ID, "Team B")
		w.e.exec(t, `UPDATE visits SET employee_id=$2 WHERE id=$1`, w.visit, other)

		w.e.expect(t, 403, "PUT", w.hintPath(), w.fx.Tokens["teamlead"], map[string]string{"hint": w.visitHint})

		if got := w.storedHint(t); got != "" {
			t.Fatalf("the other team's visit carries %q after the refused request, want no hint", got)
		}
		// The same teamlead may label a visit of their own team.
		w.e.exec(t, `UPDATE visits SET employee_id=$2 WHERE id=$1`, w.visit, w.fx.EmployeeID)
		w.e.expect(t, 204, "PUT", w.hintPath(), w.fx.Tokens["teamlead"], map[string]string{"hint": w.visitHint})
	})

	// Story: einsatzhinweise: Zu langer Hinweis
	t.Run("Zu langer Hinweis", func(t *testing.T) {
		w := newHintWorld(t)
		w.e.expect(t, 204, "PUT", w.hintPath(), w.fx.Tokens["office"], map[string]string{"hint": strings.Repeat("ü", 500)})
		before := w.storedHint(t)

		out := w.e.expect(t, 422, "PUT", w.hintPath(), w.fx.Tokens["office"], map[string]string{"hint": strings.Repeat("ü", 501)})

		messages, _ := out["messages"].(map[string]any)
		if messages["hint"] != "Der Hinweis darf höchstens 500 Zeichen lang sein." {
			t.Fatalf("messages = %v, want the German message for the field hint", out["messages"])
		}
		if fields, _ := out["fields"].(map[string]any); fields["hint"] != "too_long" {
			t.Fatalf("fields = %v, want hint: too_long", out["fields"])
		}
		if got := w.storedHint(t); got != before {
			t.Fatalf("the too long hint was stored: %.20q", got)
		}
	})
}

func TestVisitHintsStayWithTheCarer(t *testing.T) {
	// Story: einsatzhinweise: Hinweis entfernen
	t.Run("Hinweis entfernen", func(t *testing.T) {
		w := newHintWorld(t)
		w.e.expect(t, 204, "PUT", w.hintPath(), w.fx.Tokens["teamlead"], map[string]string{"hint": w.visitHint})
		week := "/api/v1/visits?from=" + time.Now().AddDate(0, 0, -1).Format("2006-01-02") + "&to=" + time.Now().AddDate(0, 0, 3).Format("2006-01-02")
		if !bytes.Contains(w.body(t, 200, week, w.fx.Tokens["field"]), []byte(w.visitHint)) {
			t.Fatalf("Petra's week lacks the hint before it is removed")
		}

		w.e.expect(t, 204, "PUT", w.hintPath(), w.fx.Tokens["teamlead"], map[string]string{"hint": ""})

		if bytes.Contains(w.body(t, 200, week, w.fx.Tokens["field"]), []byte(w.visitHint)) {
			t.Fatalf("Petra's week still shows the removed hint")
		}
		detail := w.e.expect(t, 200, "GET", "/api/v1/history/visit/"+w.visit, w.fx.Tokens["office"], nil)
		versions, _ := detail["versions"].([]any)
		if len(versions) == 0 {
			t.Fatalf("the visit has no history: %v", detail)
		}
		version := versions[0].(map[string]any)["version"]
		change := w.e.expect(t, 200, "GET", "/api/v1/history/visit/"+w.visit+"/"+fmt.Sprint(version), w.fx.Tokens["office"], nil)
		before, _ := change["previousState"].(map[string]any)
		after, _ := change["state"].(map[string]any)
		if before["team_hint"] != w.visitHint || after["team_hint"] != "" {
			t.Fatalf("the history of the removal: before %v, after %v, want the old text %q and none", before["team_hint"], after["team_hint"], w.visitHint)
		}
	})

	// Story: einsatzhinweise: Kundin sieht den Hinweis nicht
	t.Run("Kundin sieht den Hinweis nicht", func(t *testing.T) {
		w := newHintWorld(t)
		w.e.expect(t, 204, "PUT", w.hintPath(), w.fx.Tokens["teamlead"], map[string]string{"hint": w.visitHint})
		client := w.fx.Tokens["client"]
		list := w.body(t, 200, "/api/v1/visits", client)
		if !bytes.Contains(list, []byte(w.visit)) {
			t.Fatalf("the client's visits lack the visit it is about: %s", list)
		}

		for name, body := range map[string][]byte{"list": list, "visit": w.body(t, 200, "/api/v1/visits/"+w.visit, client)} {
			for _, leak := range []string{w.careHint, w.visitHint, "careHints", "teamHint"} {
				if bytes.Contains(body, []byte(leak)) {
					t.Errorf("the client's %s carries %q: %s", name, leak, body)
				}
			}
		}
	})

	// Story: einsatzhinweise: Kein Hinweis fremder Kunden
	t.Run("Kein Hinweis fremder Kunden", func(t *testing.T) {
		w := newHintWorld(t)
		colleague := w.e.addEmployee(t, w.fx.ID, "Team A")
		w.e.exec(t, `UPDATE visits SET employee_id=$2 WHERE id=$1`, w.visit, colleague)

		body := w.body(t, 403, "/api/v1/visits/"+w.visit, w.fx.Tokens["field"])

		for _, leak := range []string{w.careHint, "careHints"} {
			if bytes.Contains(body, []byte(leak)) {
				t.Errorf("the refusal carries %q: %s", leak, body)
			}
		}
	})
}
