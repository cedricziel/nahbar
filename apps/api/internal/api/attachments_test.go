package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"strings"
	"testing"
)

var (
	jpegBytes = append([]byte{0xFF, 0xD8, 0xFF, 0xE0, 0x00, 0x10, 'J', 'F', 'I', 'F', 0}, bytes.Repeat([]byte{1}, 64)...)
	m4aBytes  = append([]byte{0, 0, 0, 0x20, 'f', 't', 'y', 'p', 'M', '4', 'A', ' '}, bytes.Repeat([]byte{2}, 64)...)
	htmlBytes = []byte("<html><script>alert(1)</script></html>")
)

// upload posts one file like the field app does: multipart with an
// Idempotency-Key so the offline queue can retry it.
func (e *itEnv) upload(t *testing.T, visit, token, key, filename string, data []byte) (int, map[string]any, http.Header) {
	t.Helper()
	return e.postFile(t, "/api/v1/visits/"+visit+"/attachments", token, key, filename, data)
}

// postFile posts data as the multipart part "file"; nil data sends no part.
func (e *itEnv) postFile(t *testing.T, path, token, key, filename string, data []byte) (int, map[string]any, http.Header) {
	t.Helper()
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	if data != nil {
		header := textproto.MIMEHeader{}
		header.Set("Content-Disposition", fmt.Sprintf(`form-data; name="file"; filename=%q`, filename))
		header.Set("Content-Type", "application/octet-stream")
		part, err := form.CreatePart(header)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = part.Write(data)
	}
	_ = form.Close()
	req := httptest.NewRequest("POST", path, &body)
	req.Header.Set("Content-Type", form.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+token)
	if key != "" {
		req.Header.Set("Idempotency-Key", key)
	}
	rec := httptest.NewRecorder()
	e.handler.ServeHTTP(rec, req)
	var out map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return rec.Code, out, rec.Header()
}

func (e *itEnv) download(t *testing.T, visit, id, token string) *httptest.ResponseRecorder {
	t.Helper()
	return e.getRaw(t, "/api/v1/visits/"+visit+"/attachments/"+id, token)
}

func (e *itEnv) getRaw(t *testing.T, path, token string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest("GET", path, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	e.handler.ServeHTTP(rec, req)
	return rec
}

func (e *itEnv) startedVisit(t *testing.T, fx tenantFx) string {
	t.Helper()
	visit := e.plannedVisit(t, fx, fx.ClientID, syncDay+"T06:00:00Z")
	e.exec(t, `UPDATE visits SET status='in_progress', actual_start=planned_start WHERE id=$1`, visit)
	return visit
}

func TestFieldStaffUploadsAndDownloadsAttachments(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	visit := e.startedVisit(t, fx)
	field := fx.Tokens["field"]

	status, photo, _ := e.upload(t, visit, field, "photo-1", "Küche.jpg", jpegBytes)
	if status != 201 || photo["kind"] != "photo" || photo["contentType"] != "image/jpeg" || photo["sizeBytes"] != float64(len(jpegBytes)) {
		t.Fatalf("photo upload: %d %v", status, photo)
	}
	if status, voice, _ := e.upload(t, visit, field, "voice-1", "memo.m4a", m4aBytes); status != 201 || voice["kind"] != "voice" || voice["contentType"] != "audio/mp4" {
		t.Fatalf("voice upload: %d %v", status, voice)
	}

	list := e.expect(t, 200, "GET", "/api/v1/visits/"+visit+"/attachments", field, nil)
	items := list["items"].([]any)
	if len(items) != 2 || list["total"] != float64(2) || items[0].(map[string]any)["id"] != photo["id"] {
		t.Fatalf("list: %v", list)
	}
	if _, leaked := items[0].(map[string]any)["data"]; leaked {
		t.Fatal("the list must not carry the file content")
	}

	rec := e.download(t, visit, photo["id"].(string), field)
	if rec.Code != 200 || !bytes.Equal(rec.Body.Bytes(), jpegBytes) {
		t.Fatalf("download: %d, %d bytes", rec.Code, rec.Body.Len())
	}
	if got := rec.Header().Get("Content-Type"); got != "image/jpeg" {
		t.Fatalf("content type %q", got)
	}
	if rec.Header().Get("X-Content-Type-Options") != "nosniff" || !strings.HasPrefix(rec.Header().Get("Content-Disposition"), "attachment") {
		t.Fatalf("download must not be rendered by the browser: %v", rec.Header())
	}
	if got := e.auditCount(t, "attachment_add", visit); got != "2" {
		t.Fatalf("audit entries: %s", got)
	}
}

func TestAttachmentUploadIsIdempotent(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	visit := e.startedVisit(t, fx)
	field := fx.Tokens["field"]

	_, first, _ := e.upload(t, visit, field, "same-key", "a.jpg", jpegBytes)
	status, again, header := e.upload(t, visit, field, "same-key", "a.jpg", jpegBytes)
	if status != 201 || again["id"] != first["id"] || header.Get("Idempotent-Replayed") != "true" {
		t.Fatalf("retry not replayed: %d %v %v", status, again, header)
	}
	if got := e.scalar(t, `SELECT count(*)::text FROM visit_attachments WHERE visit_id=$1`, visit); got != "1" {
		t.Fatalf("%s attachments stored for one key", got)
	}
	// The visit gets invoiced after the first answer got lost: the retry still succeeds.
	e.invoice(t, fx, visit)
	if status, replay, _ := e.upload(t, visit, field, "same-key", "a.jpg", jpegBytes); status != 201 || replay["id"] != first["id"] {
		t.Fatalf("retry after invoicing: %d %v", status, replay)
	}
}
