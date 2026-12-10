package api

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

// A tiny stand-in for a client photo: the start of a JPEG followed by a marker
// that must never turn up in the history or in anything that outlives the photo.
var photoMarker = []byte("FOTO-VON-FRAU-MEIER")

func photoJPEG() []byte {
	return append([]byte{0xFF, 0xD8, 0xFF, 0xE0, 0x00, 0x10, 'J', 'F', 'I', 'F', 0x00}, photoMarker...)
}

// storePhoto gives the client a photo the way the upload route does.
func (e *itEnv) storePhoto(t *testing.T, fx tenantFx, clientID string) []byte {
	t.Helper()
	data := photoJPEG()
	e.exec(t, `INSERT INTO client_photos (tenant_id, client_id, content_type, size_bytes, data)
		VALUES ($1,$2,'image/jpeg',$3,$4)`, fx.ID, clientID, len(data), data)
	return data
}

// photoTraces counts what is left of a client's photo: the stored row and the
// history entries of it.
func (e *itEnv) photoTraces(t *testing.T, fx tenantFx) (rows, history string) {
	t.Helper()
	return e.scalar(t, `SELECT count(*)::text FROM client_photos WHERE tenant_id=$1`, fx.ID),
		e.scalar(t, `SELECT count(*)::text FROM entity_changes WHERE tenant_id=$1 AND entity='client_photo'`, fx.ID)
}

// Story: kundenfoto: Foto in Auskunft und Löschung
func TestClientPhotoIsInTheExportAndGoneAfterTheErasure(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	want := e.storePhoto(t, fx, fx.ClientID)
	if rows, history := e.photoTraces(t, fx); rows != "1" || history == "0" {
		t.Fatalf("setup: %s stored photos, %s history entries", rows, history)
	}

	rec := e.getRaw(t, "/api/v1/clients/"+fx.ClientID+"/export", fx.Tokens["pdl"])
	if rec.Code != 200 {
		t.Fatalf("export: status %d: %s", rec.Code, rec.Body.Bytes())
	}
	files := unzip(t, rec.Body.Bytes())
	if got := fileNamed(files, "foto/"); !bytes.Equal(got, want) {
		t.Errorf("the export holds the photo %q, want the stored image (%d bytes)", got, len(want))
	}
	for name := range files {
		if strings.HasPrefix(name, "foto/") && !strings.HasSuffix(name, ".jpg") {
			t.Errorf("the photo of the export is called %q, want a .jpg file", name)
		}
	}
	if meta := files["foto.json"]; !bytes.Contains(meta, []byte(`"content_type": "image/jpeg"`)) || bytes.Contains(meta, []byte(`"data"`)) {
		t.Errorf("foto.json = %s, want the type and size without the image", meta)
	}

	e.expect(t, 200, "POST", "/api/v1/clients/"+fx.ClientID+"/erasure", fx.Tokens["office"], map[string]string{"confirmName": "Karl Kunde"})
	if e.scalar(t, `SELECT count(*)::text FROM clients WHERE id=$1`, fx.ClientID) != "0" {
		t.Fatal("setup: the client without evidence was not deleted")
	}
	if rows, history := e.photoTraces(t, fx); rows != "0" || history != "0" {
		t.Errorf("after the deletion %s photos and %s history entries remain, want none", rows, history)
	}
}

func TestExportWithoutAPhotoHasNoPhotoFile(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	files := unzip(t, e.getRaw(t, "/api/v1/clients/"+fx.ClientID+"/export", fx.Tokens["pdl"]).Body.Bytes())
	if fileNamed(files, "foto/") != nil {
		t.Errorf("the export of a client without photo holds %v", keys(files))
	}
}

// Archiving removes what no retention duty covers; a photo is one of those, and
// so is its history.
func TestArchivingAClientRemovesThePhotoAndItsHistory(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.storePhoto(t, fx, fx.ClientID)
	visit := e.addVisit(t, fx, fx.ClientID, "completed", time.Now().AddDate(0, -2, 0), 60)
	e.addIssuedInvoice(t, fx, fx.ClientID, visit, time.Now().AddDate(0, -1, 0), 3000)

	e.expect(t, 200, "POST", "/api/v1/clients/"+fx.ClientID+"/erasure", fx.Tokens["pdl"], map[string]string{"confirmName": "Karl Kunde"})

	if e.scalar(t, `SELECT (archived_at IS NOT NULL)::text FROM clients WHERE id=$1`, fx.ClientID) != "true" {
		t.Fatal("setup: the client was deleted, not archived")
	}
	if rows, history := e.photoTraces(t, fx); rows != "0" || history != "0" {
		t.Errorf("after archiving %s photos and %s history entries remain, want none", rows, history)
	}
}

func TestAnonymisingAClientRemovesThePhotoAndItsHistory(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.storePhoto(t, fx, fx.ClientID)
	long := time.Now().AddDate(-12, 0, 0)
	visit := e.addVisit(t, fx, fx.ClientID, "completed", long, 60)
	e.addIssuedInvoice(t, fx, fx.ClientID, visit, long, 4500)

	e.expect(t, 200, "POST", "/api/v1/clients/"+fx.ClientID+"/erasure", fx.Tokens["office"], map[string]string{"confirmName": "Karl Kunde"})

	if e.scalar(t, `SELECT (anonymized_at IS NOT NULL)::text FROM clients WHERE id=$1`, fx.ClientID) != "true" {
		t.Fatal("setup: the client was not anonymised")
	}
	if rows, history := e.photoTraces(t, fx); rows != "0" || history != "0" {
		t.Errorf("after anonymising %s photos and %s history entries remain, want none", rows, history)
	}
}

// The photo of one client stays when another client is erased.
func TestErasingAClientLeavesOtherPhotosAlone(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	other := e.scalar(t, `INSERT INTO clients (tenant_id, first_name, last_name, birth_date) VALUES ($1,'Paula','Pohl','1950-01-01') RETURNING id::text`, fx.ID)
	e.storePhoto(t, fx, other)

	e.expect(t, 200, "POST", "/api/v1/clients/"+fx.ClientID+"/erasure", fx.Tokens["office"], map[string]string{"confirmName": "Karl Kunde"})

	if rows, history := e.photoTraces(t, fx); rows != "1" || history == "0" {
		t.Errorf("another client's photo: %s rows, %s history entries, want it untouched", rows, history)
	}
}
