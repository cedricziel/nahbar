package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http/httptest"
	"net/textproto"
	"strings"
	"testing"
)

// photoOf is an image of the given type and size: the signature the API reads
// the type from, then filler that must never reach a history entry.
func photoOf(contentType string, size int) []byte {
	head := []byte{0xFF, 0xD8, 0xFF, 0xE0, 0x00, 0x10, 'J', 'F', 'I', 'F', 0x00}
	if contentType == "image/png" {
		head = []byte{0x89, 'P', 'N', 'G', 0x0D, 0x0A, 0x1A, 0x0A}
	}
	return append(head, bytes.Repeat([]byte{0x5A}, size-len(head))...)
}

// putPhoto sends the form a browser sends: the form fields, then the file as
// the part "photo". Nil data sends no file.
func (e *itEnv) putPhoto(t *testing.T, token, clientID string, fields map[string]string, filename string, data []byte) *httptest.ResponseRecorder {
	t.Helper()
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	for name, value := range fields {
		if err := form.WriteField(name, value); err != nil {
			t.Fatal(err)
		}
	}
	if data != nil {
		header := textproto.MIMEHeader{}
		header.Set("Content-Disposition", fmt.Sprintf(`form-data; name="photo"; filename=%q`, filename))
		header.Set("Content-Type", "application/octet-stream")
		part, err := form.CreatePart(header)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = part.Write(data)
	}
	_ = form.Close()
	req := httptest.NewRequest("PUT", "/api/v1/clients/"+clientID+"/photo", &body)
	req.Header.Set("Content-Type", form.FormDataContentType())
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	e.handler.ServeHTTP(rec, req)
	return rec
}

var consented = map[string]string{"consent": "true"}

func photoAnswer(t *testing.T, rec *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var out map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("answer %d is no JSON: %q", rec.Code, rec.Body.String())
	}
	return out
}

func (e *itEnv) storedPhotos(t *testing.T, fx tenantFx) string {
	t.Helper()
	return e.scalar(t, `SELECT count(*)::text FROM client_photos WHERE tenant_id=$1`, fx.ID)
}

// clientRow is the client as the page and the list show it.
func (e *itEnv) clientRow(t *testing.T, token, clientID string) (page, listed map[string]any) {
	t.Helper()
	page = e.expect(t, 200, "GET", "/api/v1/clients/"+clientID, token, nil)
	for _, item := range e.expect(t, 200, "GET", "/api/v1/clients", token, nil)["items"].([]any) {
		if row := item.(map[string]any); row["id"] == clientID {
			return page, row
		}
	}
	t.Fatalf("the client list has no %s", clientID)
	return nil, nil
}

// Story: kundenfoto: Foto hochladen
func TestOfficeUploadsAPhotoAndPageListAndHistoryShowIt(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	photo := photoOf("image/jpeg", 2<<20)

	if page, listed := e.clientRow(t, office, fx.ClientID); page["hasPhoto"] != false || listed["hasPhoto"] != false || page["photoVersion"] != nil {
		t.Fatalf("a client without a photo shows hasPhoto %v / %v and photoVersion %v", page["hasPhoto"], listed["hasPhoto"], page["photoVersion"])
	}
	rec := e.putPhoto(t, office, fx.ClientID, consented, "frau-meier.jpg", photo)
	if rec.Code != 200 {
		t.Fatalf("upload: status %d: %s", rec.Code, rec.Body.String())
	}
	saved := photoAnswer(t, rec)
	if saved["hasPhoto"] != true || saved["photoVersion"] == "" || saved["contentType"] != "image/jpeg" || saved["sizeBytes"] != float64(len(photo)) {
		t.Errorf("the answer of the upload = %v", saved)
	}

	// The client page header and the client list.
	page, listed := e.clientRow(t, office, fx.ClientID)
	for name, row := range map[string]map[string]any{"page": page, "list": listed} {
		if row["hasPhoto"] != true || row["photoVersion"] != saved["photoVersion"] {
			t.Errorf("%s: hasPhoto %v, photoVersion %v, want true and %v", name, row["hasPhoto"], row["photoVersion"], saved["photoVersion"])
		}
	}
	got := e.getRaw(t, "/api/v1/clients/"+fx.ClientID+"/photo", office)
	if got.Code != 200 || !bytes.Equal(got.Body.Bytes(), photo) {
		t.Fatalf("GET photo: status %d, %d bytes, want the uploaded %d bytes", got.Code, got.Body.Len(), len(photo))
	}
	for header, want := range map[string]string{
		"Content-Type": "image/jpeg", "Cache-Control": "private, max-age=300", "X-Content-Type-Options": "nosniff",
	} {
		if value := got.Header().Get(header); value != want {
			t.Errorf("%s: %q, want %q", header, value, want)
		}
	}
	if got.Header().Get("ETag") == "" {
		t.Error("the photo comes without an ETag")
	}

	// The history names the one who uploaded, never the image.
	history := e.expect(t, 200, "GET", "/api/v1/history/client_photo/"+fx.ClientID, office, nil)
	versions := history["versions"].([]any)
	if len(versions) != 1 || versions[0].(map[string]any)["op"] != "create" || versions[0].(map[string]any)["actorName"] != "office" {
		t.Fatalf("history of the photo: %v", versions)
	}
	for _, table := range []string{"entity_changes", "audit_log"} {
		if leaked := e.scalar(t, `SELECT count(*)::text FROM `+table+` x WHERE x.tenant_id=$1 AND (x::text LIKE '%ZZZZ%' OR x::text LIKE '%/9j/%')`, fx.ID); leaked != "0" {
			t.Errorf("%s holds image content in %s rows", table, leaked)
		}
	}
	if n := e.scalar(t, `SELECT count(*)::text FROM audit_log WHERE tenant_id=$1 AND entity='client' AND entity_id=$2 AND action='photo_set' AND user_id IS NOT NULL`, fx.ID, fx.ClientID); n != "1" {
		t.Errorf("audit entries for setting the photo: %s, want 1", n)
	}
}

// Story: kundenfoto: Foto ersetzen
func TestReplacingAPhotoLeavesOnlyTheNewOne(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	old, fresh := photoOf("image/jpeg", 4096), photoOf("image/png", 2048)

	first := photoAnswer(t, e.putPhoto(t, office, fx.ClientID, consented, "alt.jpg", old))
	rec := e.putPhoto(t, office, fx.ClientID, consented, "neu.png", fresh)
	if rec.Code != 200 {
		t.Fatalf("replace: status %d: %s", rec.Code, rec.Body.String())
	}
	second := photoAnswer(t, rec)

	got := e.getRaw(t, "/api/v1/clients/"+fx.ClientID+"/photo", office)
	if !bytes.Equal(got.Body.Bytes(), fresh) || got.Header().Get("Content-Type") != "image/png" {
		t.Errorf("after the replacement GET answers %d bytes of %s, want the new %d-byte PNG", got.Body.Len(), got.Header().Get("Content-Type"), len(fresh))
	}
	if n := e.storedPhotos(t, fx); n != "1" {
		t.Errorf("%s photos stored for the client, want only the new one", n)
	}
	if first["photoVersion"] == second["photoVersion"] {
		t.Errorf("the photo version stayed %v, so caches would keep the old image", first["photoVersion"])
	}
	if page, _ := e.clientRow(t, office, fx.ClientID); page["photoVersion"] != second["photoVersion"] {
		t.Errorf("the client shows version %v, want %v", page["photoVersion"], second["photoVersion"])
	}
	if n := e.scalar(t, `SELECT count(*)::text FROM entity_changes WHERE tenant_id=$1 AND entity='client_photo' AND entity_id=$2 AND op='update'`, fx.ID, fx.ClientID); n != "1" {
		t.Errorf("history entries for the replacement: %s, want 1", n)
	}
}

// Story: kundenfoto: Foto entfernen
func TestRemovingAPhotoAnswers404AndTheClientShowsNoPhoto(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	e.putPhoto(t, office, fx.ClientID, consented, "frau-meier.jpg", photoOf("image/jpeg", 4096))

	e.expect(t, 204, "DELETE", "/api/v1/clients/"+fx.ClientID+"/photo", office, nil)

	if got := e.getRaw(t, "/api/v1/clients/"+fx.ClientID+"/photo", office); got.Code != 404 {
		t.Errorf("GET photo after the removal: status %d, want 404", got.Code)
	}
	page, listed := e.clientRow(t, office, fx.ClientID)
	for name, row := range map[string]map[string]any{"page": page, "list": listed} {
		if row["hasPhoto"] != false || row["photoVersion"] != nil {
			t.Errorf("%s still shows a photo: hasPhoto %v, photoVersion %v", name, row["hasPhoto"], row["photoVersion"])
		}
	}
	if n := e.storedPhotos(t, fx); n != "0" {
		t.Errorf("%s photos stored after the removal", n)
	}
	if n := e.scalar(t, `SELECT count(*)::text FROM entity_changes WHERE tenant_id=$1 AND entity='client_photo' AND entity_id=$2 AND op='delete'`, fx.ID, fx.ClientID); n != "1" {
		t.Errorf("history entries for the removal: %s, want 1", n)
	}
	if n := e.scalar(t, `SELECT count(*)::text FROM audit_log WHERE tenant_id=$1 AND entity='client' AND entity_id=$2 AND action='photo_remove'`, fx.ID, fx.ClientID); n != "1" {
		t.Errorf("audit entries for the removal: %s, want 1", n)
	}
	e.expect(t, 404, "DELETE", "/api/v1/clients/"+fx.ClientID+"/photo", office, nil)
}

// Story: kundenfoto: Ohne Einwilligung
func TestPhotoWithoutConfirmedConsentIsRefused(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	for name, fields := range map[string]map[string]string{
		"no field": nil, "false": {"consent": "false"}, "empty": {"consent": ""}, "other": {"consent": "yes"},
	} {
		rec := e.putPhoto(t, office, fx.ClientID, fields, "frau-meier.jpg", photoOf("image/jpeg", 4096))
		if rec.Code != 422 {
			t.Errorf("%s: status %d, want 422: %s", name, rec.Code, rec.Body.String())
		}
		if message, _ := photoAnswer(t, rec)["message"].(string); !strings.Contains(message, "Einwilligung") {
			t.Errorf("%s: message %q does not name the consent", name, message)
		}
	}
	if n := e.storedPhotos(t, fx); n != "0" {
		t.Errorf("Frau Meier has %s photos after the refused uploads, want none", n)
	}
	if page, _ := e.clientRow(t, office, fx.ClientID); page["hasPhoto"] != false {
		t.Errorf("the page shows a photo: %v", page["hasPhoto"])
	}

	// A refused replacement keeps the photo that was there.
	old := photoOf("image/jpeg", 4096)
	e.putPhoto(t, office, fx.ClientID, consented, "alt.jpg", old)
	e.putPhoto(t, office, fx.ClientID, nil, "neu.jpg", photoOf("image/jpeg", 8192))
	if got := e.getRaw(t, "/api/v1/clients/"+fx.ClientID+"/photo", office); !bytes.Equal(got.Body.Bytes(), old) {
		t.Errorf("a refused replacement changed the photo")
	}
}

// Story: kundenfoto: Falscher Dateityp
func TestPDFNamedAsJPEGIsRefusedWithAGermanMessage(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	for name, c := range map[string]struct {
		filename string
		data     []byte
	}{
		"PDF as .jpg":     {"foto.jpg", append([]byte("%PDF-1.7\n"), bytes.Repeat([]byte{'x'}, 2048)...)},
		"HTML as .png":    {"foto.png", []byte("<html><script>alert(1)</script></html>")},
		"WebP":            {"foto.webp", append([]byte("RIFF\x00\x00\x00\x00WEBP"), bytes.Repeat([]byte{1}, 64)...)},
		"GIF":             {"foto.gif", append([]byte("GIF89a"), bytes.Repeat([]byte{1}, 64)...)},
		"truncated PNG":   {"foto.png", []byte{0x89, 'P', 'N', 'G', 0x0D, 0x0A}},
		"text as .jpeg":   {"foto.jpeg", []byte("Hallo")},
		"no extension":    {"foto", []byte("%PDF-1.7")},
		"exe with .jpg":   {"foto.jpg", append([]byte("MZ"), bytes.Repeat([]byte{0}, 64)...)},
		"empty file":      {"foto.jpg", []byte{}},
		"audio as .jpg":   {"foto.jpg", append([]byte{0, 0, 0, 0x20, 'f', 't', 'y', 'p', 'M', '4', 'A', ' '}, bytes.Repeat([]byte{2}, 64)...)},
		"JPEG in the PDF": {"foto.pdf", append([]byte("%PDF-1.7\n"), photoOf("image/jpeg", 64)...)},
	} {
		rec := e.putPhoto(t, office, fx.ClientID, consented, c.filename, c.data)
		body := photoAnswer(t, rec)
		message, _ := body["message"].(string)
		if rec.Code != 422 || !strings.Contains(message, "nur JPEG- oder PNG-Bilder") {
			t.Errorf("%s: status %d, message %q, want 422 and a message that only JPEG or PNG images are allowed", name, rec.Code, message)
		}
	}
	if n := e.storedPhotos(t, fx); n != "0" {
		t.Errorf("%s photos stored, want none", n)
	}
	// What is allowed is accepted whatever the name says.
	if rec := e.putPhoto(t, office, fx.ClientID, consented, "foto.pdf", photoOf("image/png", 512)); rec.Code != 200 {
		t.Errorf("a PNG named .pdf: status %d: %s", rec.Code, rec.Body.String())
	}
}

// Story: kundenfoto: Zu großes Foto
func TestPhotoOfSixMegabytesIsRefusedWithAGermanMessage(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	for name, size := range map[string]int{"6 MB": 6 << 20, "5 MB and one byte": 5<<20 + 1, "11 MB": 11 << 20} {
		rec := e.putPhoto(t, office, fx.ClientID, consented, "frau-meier.jpg", photoOf("image/jpeg", size))
		message, _ := photoAnswer(t, rec)["message"].(string)
		if rec.Code != 422 || !strings.Contains(message, "höchstens 5 MB") {
			t.Errorf("%s: status %d, message %q, want 422 and a message that a photo may be 5 MB at most", name, rec.Code, message)
		}
	}
	if n := e.storedPhotos(t, fx); n != "0" {
		t.Errorf("%s photos stored, want none", n)
	}
	if rec := e.putPhoto(t, office, fx.ClientID, consented, "frau-meier.jpg", photoOf("image/jpeg", 5<<20)); rec.Code != 200 {
		t.Errorf("a photo of exactly 5 MB: status %d: %s", rec.Code, rec.Body.String())
	}
}

func TestPhotoUploadAndRemovalNeedTheRightToUploadClientDocuments(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	photo := photoOf("image/jpeg", 4096)
	for _, role := range []string{"teamlead", "field", "client"} {
		if rec := e.putPhoto(t, fx.Tokens[role], fx.ClientID, consented, "foto.jpg", photo); rec.Code != 403 {
			t.Errorf("%s uploads: status %d, want 403", role, rec.Code)
		}
	}
	if rec := e.putPhoto(t, "", fx.ClientID, consented, "foto.jpg", photo); rec.Code != 401 {
		t.Errorf("without a login: status %d, want 401", rec.Code)
	}
	e.putPhoto(t, fx.Tokens["pdl"], fx.ClientID, consented, "foto.jpg", photo)
	for _, role := range []string{"teamlead", "field", "client"} {
		e.expect(t, 403, "DELETE", "/api/v1/clients/"+fx.ClientID+"/photo", fx.Tokens[role], nil)
	}
	if n := e.storedPhotos(t, fx); n != "1" {
		t.Errorf("%s photos stored, want the one the PDL uploaded", n)
	}
}

func TestPhotoOfAnotherTenantOrAnArchivedClientCannotBeChanged(t *testing.T) {
	e := newEnv(t)
	fx, other := e.newTenant(t), e.newTenant(t)
	photo := photoOf("image/jpeg", 4096)

	if rec := e.putPhoto(t, other.Tokens["office"], fx.ClientID, consented, "foto.jpg", photo); rec.Code != 404 {
		t.Errorf("another tenant's upload: status %d, want 404", rec.Code)
	}
	e.putPhoto(t, fx.Tokens["office"], fx.ClientID, consented, "foto.jpg", photo)
	e.expect(t, 404, "DELETE", "/api/v1/clients/"+fx.ClientID+"/photo", other.Tokens["office"], nil)
	if got := e.getRaw(t, "/api/v1/clients/"+fx.ClientID+"/photo", other.Tokens["office"]); got.Code != 404 {
		t.Errorf("another tenant's GET: status %d, want 404", got.Code)
	}
	if rec := e.putPhoto(t, fx.Tokens["office"], "not-a-uuid", consented, "foto.jpg", photo); rec.Code != 404 {
		t.Errorf("malformed id: status %d, want 404", rec.Code)
	}

	e.exec(t, `UPDATE clients SET archived_at=now() WHERE id=$1`, fx.ClientID)
	if rec := e.putPhoto(t, fx.Tokens["office"], fx.ClientID, consented, "foto.jpg", photo); rec.Code != 409 {
		t.Errorf("upload for an archived client: status %d, want 409", rec.Code)
	}
}

func TestPhotoUploadNeedsAMultipartFormWithAPhotoPart(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	if rec := e.putPhoto(t, fx.Tokens["office"], fx.ClientID, consented, "", nil); rec.Code != 400 {
		t.Errorf("a form without a photo part: status %d, want 400", rec.Code)
	}
	req := httptest.NewRequest("PUT", "/api/v1/clients/"+fx.ClientID+"/photo", strings.NewReader(`{"consent":true}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+fx.Tokens["office"])
	rec := httptest.NewRecorder()
	e.handler.ServeHTTP(rec, req)
	if rec.Code != 400 {
		t.Errorf("a JSON body: status %d, want 400", rec.Code)
	}
}

func TestPhotoIsServedConditionallyByItsETag(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	path := "/api/v1/clients/" + fx.ClientID + "/photo"
	e.putPhoto(t, office, fx.ClientID, consented, "foto.jpg", photoOf("image/jpeg", 4096))

	first := e.getRaw(t, path, office)
	etag := first.Header().Get("ETag")
	conditional := func(tag string) *httptest.ResponseRecorder {
		req := httptest.NewRequest("GET", path, nil)
		req.Header.Set("Authorization", "Bearer "+office)
		req.Header.Set("If-None-Match", tag)
		rec := httptest.NewRecorder()
		e.handler.ServeHTTP(rec, req)
		return rec
	}
	if rec := conditional(etag); rec.Code != 304 || rec.Body.Len() != 0 {
		t.Errorf("a matching ETag: status %d with %d bytes, want an empty 304", rec.Code, rec.Body.Len())
	}
	if rec := conditional(`"other"`); rec.Code != 200 {
		t.Errorf("another ETag: status %d, want 200", rec.Code)
	}
	e.putPhoto(t, office, fx.ClientID, consented, "neu.png", photoOf("image/png", 4096))
	if rec := conditional(etag); rec.Code != 200 || rec.Header().Get("ETag") == etag {
		t.Errorf("after a replacement the old ETag still matches: status %d, ETag %q", rec.Code, rec.Header().Get("ETag"))
	}
}

func TestStaffWithAccessToClientsSeesThePhotoAndClientsOwnLoginDoesNot(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	path := "/api/v1/clients/" + fx.ClientID + "/photo"
	e.putPhoto(t, fx.Tokens["office"], fx.ClientID, consented, "foto.jpg", photoOf("image/jpeg", 4096))

	for _, role := range []string{"office", "pdl", "teamlead"} {
		if got := e.getRaw(t, path, fx.Tokens[role]); got.Code != 200 {
			t.Errorf("%s: status %d, want 200", role, got.Code)
		}
	}
	if got := e.getRaw(t, path, fx.Tokens["client"]); got.Code != 404 {
		t.Errorf("the client's own login: status %d, want 404", got.Code)
	}
	page, listed := e.clientRow(t, fx.Tokens["client"], fx.ClientID)
	for name, row := range map[string]map[string]any{"page": page, "list": listed} {
		if row["hasPhoto"] == true || row["photoVersion"] != nil {
			t.Errorf("the client's own %s announces the photo: %v / %v", name, row["hasPhoto"], row["photoVersion"])
		}
	}
	if got := e.getRaw(t, path, ""); got.Code != 401 {
		t.Errorf("without a login: status %d, want 401", got.Code)
	}
	if got := e.getRaw(t, "/api/v1/clients/00000000-0000-0000-0000-000000000000/photo", fx.Tokens["office"]); got.Code != 404 {
		t.Errorf("the photo of an unknown client: status %d, want 404", got.Code)
	}
}

// An avatar in the list is one request per client; the access log keeps the
// opening of the page, not every fetch of a photo, and still keeps a refusal.
func TestAccessLogSkipsServedPhotosButKeepsRefusals(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	path := "/api/v1/clients/" + fx.ClientID + "/photo"
	e.putPhoto(t, fx.Tokens["office"], fx.ClientID, consented, "foto.jpg", photoOf("image/jpeg", 4096))

	e.getRaw(t, path, fx.Tokens["office"])
	e.getRaw(t, path, fx.Tokens["client"])
	e.expect(t, 200, "GET", "/api/v1/clients/"+fx.ClientID, fx.Tokens["office"], nil)

	rows := e.accessRows(t, `tenant_id = $1 AND route LIKE '%/photo'`, fx.ID)
	var statuses []int
	for _, row := range rows {
		if row.Method == "GET" {
			statuses = append(statuses, row.Status)
		}
	}
	if len(statuses) != 1 || statuses[0] != 404 {
		t.Errorf("GET photo entries in the access log: %v, want only the refused fetch (404)", statuses)
	}
	if opened := e.accessRows(t, `tenant_id = $1 AND route = '/api/v1/clients/{id}' AND method = 'GET'`, fx.ID); len(opened) == 0 {
		t.Error("opening the client page is not in the access log")
	}
}
