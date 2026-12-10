//go:build e2e

package e2etest

import (
	"bytes"
	"crypto/rand"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"slices"
	"testing"
)

// The journey of the deploy milestone of the change kundenfoto: Matthias puts
// a photo on the page of Frau Meier, replaces it and removes it again. The
// steps follow the scenarios of the capability kundenfoto. Petra's side of the
// journey is TestJourneyKundenfotoImEinsatz.

// syntheticJPEG is a small, valid JPEG, padded to size bytes. The padding follows
// the end of the image, which decoders ignore; the API reads the type from the
// first bytes and the size from the length.
func syntheticJPEG(t *testing.T, size int) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, syntheticImage(color.RGBA{R: 200, G: 120, B: 60, A: 255}), nil); err != nil {
		t.Fatal(err)
	}
	return append(buf.Bytes(), bytes.Repeat([]byte{0}, max(0, size-buf.Len()))...)
}

func syntheticPNG(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, syntheticImage(color.RGBA{R: 40, G: 90, B: 200, A: 255})); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func syntheticImage(c color.Color) image.Image {
	img := image.NewRGBA(image.Rect(0, 0, 16, 16))
	for x := 0; x < 16; x++ {
		for y := 0; y < 16; y++ {
			img.Set(x, y, c)
		}
	}
	return img
}

// putClientPhoto sends the form the client page sends.
func putClientPhoto(t *testing.T, s *session, clientID string, fields map[string]string, filename string, data []byte) response {
	t.Helper()
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	for name, value := range fields {
		if err := form.WriteField(name, value); err != nil {
			t.Fatal(err)
		}
	}
	header := textproto.MIMEHeader{}
	header.Set("Content-Disposition", fmt.Sprintf(`form-data; name="photo"; filename=%q`, filename))
	part, err := form.CreatePart(header)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write(data); err != nil {
		t.Fatal(err)
	}
	if err := form.Close(); err != nil {
		t.Fatal(err)
	}
	req, err := http.NewRequest("PUT", s.base+"/api/v1/clients/"+clientID+"/photo", &body)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", form.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+s.token)
	res, err := httpClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	return response{status: res.StatusCode, header: res.Header, body: raw}
}

// photoClient creates Frau Meier as an E2E client and removes her photo again
// when the test finishes.
func photoClient(t *testing.T, office *session) string {
	t.Helper()
	body := newStoryClient()
	body["firstName"], body["lastName"] = e2ePrefix, "Meier "+rand.Text()[:8]
	id := createStoryClient(t, office, body)["id"].(string)
	t.Cleanup(func() { office.send(t, "DELETE", "/api/v1/clients/"+id+"/photo", nil, nil) })
	return id
}

// clientInList is the client as the list shows it.
func clientInList(t *testing.T, office *session, id string) map[string]any {
	t.Helper()
	for _, c := range office.must(t, http.StatusOK, "GET", "/api/v1/clients?limit=1000", nil).items(t) {
		if c["id"] == id {
			return c
		}
	}
	t.Fatalf("die Kundenliste enthält %s nicht", id)
	return nil
}

func TestJourneyKundenfoto(t *testing.T) {
	office := login(t, baseURL(t), envOr("E2E_OFFICE_EMAIL", "demo@matthias.de"))
	clientID := photoClient(t, office)
	path := "/api/v1/clients/" + clientID
	me := office.must(t, http.StatusOK, "GET", "/api/v1/me", nil).object(t)

	journey := t
	step := func(name string, run func(t *testing.T)) {
		t.Helper()
		if !journey.Run(name, run) {
			journey.FailNow()
		}
	}

	var firstVersion any
	jpegPhoto := syntheticJPEG(t, 2<<20)

	// Story: kundenfoto: Foto hochladen
	step("Foto hochladen", func(t *testing.T) {
		for name, row := range map[string]map[string]any{
			"Kundenseite": office.must(t, http.StatusOK, "GET", path, nil).object(t), "Kundenliste": clientInList(t, office, clientID),
		} {
			if row["hasPhoto"] != false {
				t.Fatalf("%s: Frau Meier hat noch kein Foto, hasPhoto = %v", name, row["hasPhoto"])
			}
		}
		office.must(t, http.StatusNotFound, "GET", path+"/photo", nil)

		saved := putClientPhoto(t, office, clientID, map[string]string{"consent": "true"}, "frau-meier.jpg", jpegPhoto)
		if saved.status != http.StatusOK {
			t.Fatalf("Hochladen: %d %s", saved.status, saved.body)
		}
		firstVersion = saved.object(t)["photoVersion"]

		for name, row := range map[string]map[string]any{
			"Kundenseite": office.must(t, http.StatusOK, "GET", path, nil).object(t), "Kundenliste": clientInList(t, office, clientID),
		} {
			if row["hasPhoto"] != true || row["photoVersion"] != firstVersion {
				t.Fatalf("%s: hasPhoto %v, photoVersion %v, erwartet true und %v", name, row["hasPhoto"], row["photoVersion"], firstVersion)
			}
		}
		got := office.must(t, http.StatusOK, "GET", path+"/photo", nil)
		if got.header.Get("Content-Type") != "image/jpeg" || !bytes.Equal(got.body, jpegPhoto) {
			t.Fatalf("das Foto: %s, %d Bytes, erwartet das hochgeladene JPEG mit %d Bytes", got.header.Get("Content-Type"), len(got.body), len(jpegPhoto))
		}
		if got.header.Get("Cache-Control") != "private, max-age=300" || got.header.Get("ETag") == "" {
			t.Fatalf("Zwischenspeicher: Cache-Control %q, ETag %q", got.header.Get("Cache-Control"), got.header.Get("ETag"))
		}

		versions, _ := historyOf(t, office, "client_photo", clientID)
		if len(versions) != 1 || versions[0]["op"] != "create" || versions[0]["actorUserId"] != me["id"] {
			t.Fatalf("der Änderungsverlauf nennt Matthias nicht: %v", versions)
		}
		if name, _ := versions[0]["actorName"].(string); name == "" {
			t.Fatalf("der Änderungsverlauf trägt keinen Namen: %v", versions[0])
		}
		detail := versionOf(t, office, "client_photo", clientID, int(versions[0]["version"].(float64)))
		if _, leaked := detail["state"].(map[string]any)["data"]; leaked || slices.Contains(fieldsOf(versions[0]), "data") {
			t.Fatalf("der Änderungsverlauf enthält die Bilddaten: %v", detail)
		}
	})

	// Story: kundenfoto: Foto ersetzen
	step("Foto ersetzen", func(t *testing.T) {
		pngPhoto := syntheticPNG(t)
		saved := putClientPhoto(t, office, clientID, map[string]string{"consent": "true"}, "frau-meier-neu.png", pngPhoto)
		if saved.status != http.StatusOK {
			t.Fatalf("Ersetzen: %d %s", saved.status, saved.body)
		}
		got := office.must(t, http.StatusOK, "GET", path+"/photo", nil)
		if got.header.Get("Content-Type") != "image/png" || !bytes.Equal(got.body, pngPhoto) {
			t.Fatalf("nach dem Ersetzen zeigt Nahbar %s mit %d Bytes, erwartet nur das neue PNG mit %d Bytes", got.header.Get("Content-Type"), len(got.body), len(pngPhoto))
		}
		if version := office.must(t, http.StatusOK, "GET", path, nil).object(t)["photoVersion"]; version == firstVersion || version != saved.object(t)["photoVersion"] {
			t.Fatalf("photoVersion = %v, erwartet eine neue Version statt %v", version, firstVersion)
		}
		if versions, _ := historyOf(t, office, "client_photo", clientID); len(versions) != 2 || versions[0]["op"] != "update" {
			t.Fatalf("der Änderungsverlauf zeigt das Ersetzen nicht: %v", versions)
		}
	})

	// Story: kundenfoto: Foto entfernen
	step("Foto entfernen", func(t *testing.T) {
		office.must(t, http.StatusNoContent, "DELETE", path+"/photo", nil)

		office.must(t, http.StatusNotFound, "GET", path+"/photo", nil)
		for name, row := range map[string]map[string]any{
			"Kundenseite": office.must(t, http.StatusOK, "GET", path, nil).object(t), "Kundenliste": clientInList(t, office, clientID),
		} {
			if row["hasPhoto"] != false || row["photoVersion"] != nil {
				t.Fatalf("%s zeigt noch ein Foto: hasPhoto %v, photoVersion %v", name, row["hasPhoto"], row["photoVersion"])
			}
		}
		if versions, _ := historyOf(t, office, "client_photo", clientID); versions[0]["op"] != "delete" {
			t.Fatalf("der Änderungsverlauf zeigt das Entfernen nicht: %v", versions)
		}
	})
}

// The visit side of the journey: what Petra sees of Frau Meier's photo at her
// published visit, and nothing of anyone else's.
func TestJourneyKundenfotoImEinsatz(t *testing.T) {
	w := newPlanWorld(t)
	office := w.office
	clientID := photoClient(t, office)
	photo := syntheticJPEG(t, 64<<10)
	if saved := putClientPhoto(t, office, clientID, map[string]string{"consent": "true"}, "frau-meier.jpg", photo); saved.status != http.StatusOK {
		t.Fatalf("Hochladen: %d %s", saved.status, saved.body)
	}
	version := office.must(t, http.StatusOK, "GET", "/api/v1/clients/"+clientID, nil).object(t)["photoVersion"]

	// Petra's visit at Frau Meier stays a draft until the week is published.
	visitID := w.plan(t, clientID, w.petra.employeeID, "04:00", "04:30")["id"].(string)
	w.petra.must(t, http.StatusNotFound, "GET", "/api/v1/clients/"+clientID+"/photo", nil)

	// A colleague's visit at another client who has a photo, too.
	otherClient := photoClient(t, office)
	putClientPhoto(t, office, otherClient, map[string]string{"consent": "true"}, "fremd.png", syntheticPNG(t))
	foreign := w.plan(t, otherClient, w.employee(t, "Fremdes Team"), "04:00", "04:30")["id"].(string)
	w.publish(t, w.nicole)

	// Story: kundenfoto: Petra erkennt Frau Meier
	t.Run("Petra erkennt Frau Meier", func(t *testing.T) {
		for name, visit := range map[string]map[string]any{
			"Einsatz":   w.petra.must(t, http.StatusOK, "GET", "/api/v1/visits/"+visitID, nil).object(t),
			"Tagesplan": planFind(w.visits(t, w.petra), visitID),
		} {
			if visit["clientHasPhoto"] != true || visit["clientPhotoVersion"] != version {
				t.Fatalf("%s: clientHasPhoto %v, clientPhotoVersion %v, erwartet true und %v", name, visit["clientHasPhoto"], visit["clientPhotoVersion"], version)
			}
		}
		got := w.petra.must(t, http.StatusOK, "GET", "/api/v1/clients/"+clientID+"/photo", nil)
		if got.header.Get("Content-Type") != "image/jpeg" || !bytes.Equal(got.body, photo) {
			t.Fatalf("das Foto für Petra: %s, %d Bytes, erwartet das hochgeladene JPEG mit %d Bytes", got.header.Get("Content-Type"), len(got.body), len(photo))
		}
	})

	// Story: kundenfoto: Kein Foto für Fremde
	t.Run("Kein Foto für Fremde", func(t *testing.T) {
		res := w.petra.send(t, "GET", "/api/v1/clients/"+otherClient+"/photo", nil, nil)
		if res.status != http.StatusNotFound {
			t.Fatalf("Foto eines Kunden ohne eigenen Einsatz: Status %d, erwartet 404", res.status)
		}
		if planFind(w.visits(t, w.petra), foreign) != nil {
			t.Fatal("der fremde Einsatz steht im Tagesplan")
		}
		// The answer is that of a client without a photo.
		if none := w.petra.send(t, "GET", "/api/v1/clients/"+w.client(t)["id"].(string)+"/photo", nil, nil); none.status != res.status || !bytes.Equal(none.body, res.body) {
			t.Fatalf("ein Kunde ohne Foto antwortet %d %s, einer mit Foto %d %s", none.status, none.body, res.status, res.body)
		}

		// Frau Meier's own login: the demo client behind kunde@ has a photo, too.
		customer := login(t, baseURL(t), envOr("E2E_CLIENT_EMAIL", "kunde@matthias.de"))
		visits := customer.must(t, http.StatusOK, "GET", "/api/v1/visits", nil).items(t)
		if len(visits) == 0 {
			t.Fatal("Kundenzugang hat keinen veröffentlichten Einsatz")
		}
		own := visits[0]["clientId"].(string)
		if saved := putClientPhoto(t, office, own, map[string]string{"consent": "true"}, "eigenes.jpg", photo); saved.status != http.StatusOK {
			t.Fatalf("Hochladen für den Kundenzugang: %d %s", saved.status, saved.body)
		}
		t.Cleanup(func() { office.send(t, "DELETE", "/api/v1/clients/"+own+"/photo", nil, nil) })
		customer.must(t, http.StatusNotFound, "GET", "/api/v1/clients/"+own+"/photo", nil)
		page := customer.must(t, http.StatusOK, "GET", "/api/v1/clients/"+own, nil).object(t)
		if page["hasPhoto"] == true || page["photoVersion"] != nil {
			t.Fatalf("die Kundenakte des Kundenzugangs nennt das Foto: %v", page)
		}
		for _, v := range customer.must(t, http.StatusOK, "GET", "/api/v1/visits", nil).items(t) {
			for _, key := range []string{"clientHasPhoto", "clientPhotoVersion"} {
				if value, present := v[key]; present {
					t.Fatalf("der Einsatz des Kundenzugangs trägt %s: %v", key, value)
				}
			}
		}
	})
}
