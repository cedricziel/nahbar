package api

import "testing"

// noticeFor delivers a notice to the login of the role in the tenant and
// answers its id.
func (e *itEnv) noticeFor(t *testing.T, fx tenantFx, role, text string) string {
	t.Helper()
	return e.scalar(t, `INSERT INTO notices (tenant_id, user_id, kind, text)
		SELECT $1, id, 'visit_moved', $3 FROM users WHERE tenant_id=$1 AND role=$2 RETURNING id::text`, fx.ID, role, text)
}

// noticeTexts maps the text of each notice the token sees to whether it is
// read, and answers how many are unread.
func (e *itEnv) noticeTexts(t *testing.T, token string) (read map[string]bool, unread float64) {
	t.Helper()
	items, unread := notices(t, e, token)
	read = map[string]bool{}
	for _, item := range items {
		n := item.(map[string]any)
		read[n["text"].(string)] = n["readAt"] != nil
	}
	return read, unread
}

func TestNoticesBelongToTheirLogin(t *testing.T) {
	const petraText = "Einsatz bei Karl Kunde am Dienstag verschoben: 09:00 Uhr auf 10:00 Uhr"
	const nicoleText = "Einsatz bei Karl Kunde am Mittwoch verschoben: 09:00 Uhr auf 11:00 Uhr"

	setup := func(t *testing.T) (e *itEnv, fx tenantFx, nicoleNotice string) {
		e = newEnv(t)
		fx = e.newTenant(t)
		e.noticeFor(t, fx, "field", petraText)
		return e, fx, e.noticeFor(t, fx, "teamlead", nicoleText)
	}

	// Story: hinweise: Petra sieht nur ihre Hinweise
	t.Run("Petra sieht nur ihre Hinweise", func(t *testing.T) {
		e, fx, _ := setup(t)

		items, unread := notices(t, e, fx.Tokens["field"])

		if len(items) != 1 || items[0].(map[string]any)["text"] != petraText || unread != 1 {
			t.Fatalf("Petra's notices = %v (%v unread), want only %q and 1 unread", items, unread, petraText)
		}
	})

	// Story: hinweise: Hinweis als gelesen markieren
	t.Run("Hinweis als gelesen markieren", func(t *testing.T) {
		e, fx, _ := setup(t)
		items, _ := notices(t, e, fx.Tokens["field"])
		id := items[0].(map[string]any)["id"].(string)

		marked := e.expect(t, 200, "POST", "/api/v1/notices/"+id+"/read", fx.Tokens["field"], nil)

		if marked["readAt"] == nil {
			t.Fatalf("marked notice has no readAt: %v", marked)
		}
		read, unread := e.noticeTexts(t, fx.Tokens["field"])
		if unread != 0 || len(read) != 1 || !read[petraText] {
			t.Fatalf("after marking: %v (%v unread), want the notice kept as read and 0 unread", read, unread)
		}
	})

	// Story: hinweise: Fremden Hinweis markieren
	t.Run("Fremden Hinweis markieren", func(t *testing.T) {
		e, fx, nicoleNotice := setup(t)

		e.expect(t, 404, "POST", "/api/v1/notices/"+nicoleNotice+"/read", fx.Tokens["field"], nil)

		read, unread := e.noticeTexts(t, fx.Tokens["teamlead"])
		if read[nicoleText] || unread != 1 {
			t.Fatalf("Nicole's notices = %v (%v unread), want her notice still unread", read, unread)
		}
	})
}
