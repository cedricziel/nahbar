package api

import (
	"bytes"
	"testing"
)

// visitOf is the visit with the id out of a list answer.
func visitOf(t *testing.T, list map[string]any, id string) map[string]any {
	t.Helper()
	for _, item := range list["items"].([]any) {
		if v := item.(map[string]any); v["id"] == id {
			return v
		}
	}
	t.Fatalf("the visit list has no %s: %v", id, list)
	return nil
}

// Story: kundenfoto: Petra erkennt Frau Meier
func TestFieldStaffSeesThePhotoOfAClientAtAnOwnPublishedVisit(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	photo := photoOf("image/jpeg", 4096)
	e.putPhoto(t, fx.Tokens["office"], fx.ClientID, consented, "frau-meier.jpg", photo)
	visit := e.addVisitOn(t, fx, fx.ClientID, fx.EmployeeID, 1, true)
	version := e.expect(t, 200, "GET", "/api/v1/clients/"+fx.ClientID, fx.Tokens["office"], nil)["photoVersion"]
	petra := fx.Tokens["field"]

	if got := e.getRaw(t, "/api/v1/clients/"+fx.ClientID+"/photo", petra); got.Code != 200 || !bytes.Equal(got.Body.Bytes(), photo) {
		t.Fatalf("Petra's GET photo: status %d, %d bytes, want the stored photo", got.Code, got.Body.Len())
	}
	if got := e.getRaw(t, "/api/v1/clients/"+fx.ClientID+"/photo", petra); got.Header().Get("Cache-Control") != "private, max-age=300" {
		t.Errorf("Cache-Control for Petra: %q", got.Header().Get("Cache-Control"))
	}

	// The visit card shows the photo only because the answer says so.
	listed := visitOf(t, e.expect(t, 200, "GET", "/api/v1/visits?clientId="+fx.ClientID, petra, nil), visit)
	detail := e.expect(t, 200, "GET", "/api/v1/visits/"+visit, petra, nil)
	for name, v := range map[string]map[string]any{"list": listed, "detail": detail} {
		if v["clientHasPhoto"] != true || v["clientPhotoVersion"] != version {
			t.Errorf("%s: clientHasPhoto %v, clientPhotoVersion %v, want true and %v", name, v["clientHasPhoto"], v["clientPhotoVersion"], version)
		}
	}

	// A client without a photo says so, and the photo of a replacement has a new version.
	other := e.scalar(t, `INSERT INTO clients (tenant_id, first_name, last_name, birth_date) VALUES ($1,'Paula','Pohl','1950-01-01') RETURNING id::text`, fx.ID)
	otherVisit := e.addVisitOn(t, fx, other, fx.EmployeeID, 1, true)
	if v := visitOf(t, e.expect(t, 200, "GET", "/api/v1/visits?clientId="+other, petra, nil), otherVisit); v["clientHasPhoto"] != false {
		t.Errorf("a client without a photo: clientHasPhoto %v, want false", v["clientHasPhoto"])
	}
	e.putPhoto(t, fx.Tokens["office"], fx.ClientID, consented, "neu.png", photoOf("image/png", 2048))
	if v := e.expect(t, 200, "GET", "/api/v1/visits/"+visit, petra, nil); v["clientPhotoVersion"] == version || v["clientHasPhoto"] != true {
		t.Errorf("after a replacement the visit still carries version %v", v["clientPhotoVersion"])
	}
}

// Story: kundenfoto: Kein Foto für Fremde
func TestFieldStaffAndClientsOwnLoginGetNoPhotoOfOthers(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	petra := fx.Tokens["field"]
	path := "/api/v1/clients/" + fx.ClientID + "/photo"
	e.putPhoto(t, fx.Tokens["office"], fx.ClientID, consented, "frau-meier.jpg", photoOf("image/jpeg", 4096))

	// No visit at all, a draft visit and a colleague's published visit give Petra nothing.
	if got := e.getRaw(t, path, petra); got.Code != 404 {
		t.Errorf("Petra without a visit: status %d, want 404", got.Code)
	}
	e.addVisitOn(t, fx, fx.ClientID, fx.EmployeeID, 1, false)
	if got := e.getRaw(t, path, petra); got.Code != 404 {
		t.Errorf("Petra with an unpublished visit: status %d, want 404", got.Code)
	}
	colleague := e.addEmployee(t, fx.ID, "Team A")
	e.addVisitOn(t, fx, fx.ClientID, colleague, 1, true)
	if got := e.getRaw(t, path, petra); got.Code != 404 {
		t.Errorf("Petra with only a colleague's published visit: status %d, want 404", got.Code)
	}
	// The answer is the one a client without a photo gets: it tells nothing.
	other := e.scalar(t, `INSERT INTO clients (tenant_id, first_name, last_name, birth_date) VALUES ($1,'Paula','Pohl','1950-01-01') RETURNING id::text`, fx.ID)
	none, foreign := e.getRaw(t, "/api/v1/clients/"+other+"/photo", petra), e.getRaw(t, path, petra)
	if none.Code != foreign.Code || none.Body.String() != foreign.Body.String() {
		t.Errorf("a client without a photo answers %d %q, a client with one %d %q: the answers differ", none.Code, none.Body.String(), foreign.Code, foreign.Body.String())
	}

	// Frau Meier's own login gets no photo, not even her own, and her visits do not announce one.
	if got := e.getRaw(t, path, fx.Tokens["client"]); got.Code != 404 {
		t.Errorf("the client's own login: status %d, want 404", got.Code)
	}
	e.addVisitOn(t, fx, fx.ClientID, fx.EmployeeID, 2, true)
	for _, v := range e.expect(t, 200, "GET", "/api/v1/visits", fx.Tokens["client"], nil)["items"].([]any) {
		for _, key := range []string{"clientHasPhoto", "clientPhotoVersion"} {
			if value, ok := v.(map[string]any)[key]; ok {
				t.Errorf("the client's own visit list carries %s: %v", key, value)
			}
		}
	}

	// Once Petra has a published visit of her own she sees the photo.
	if got := e.getRaw(t, path, petra); got.Code != 200 {
		t.Errorf("Petra with a published visit: status %d, want 200", got.Code)
	}
}
