package api

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
)

// maxPhotoBytes is the largest client photo.
const maxPhotoBytes = 5 << 20

// photoTypes are the accepted images, recognised by their first bytes.
var photoTypes = []fileType{fileTypes[0], fileTypes[1]} // JPEG, PNG

// photoCacheControl lets the app keep a photo for five minutes. The photo is
// personal data, so no shared cache may hold it.
const photoCacheControl = "private, max-age=300"

// clientPhotoRoute is the pattern of the route that serves the photo.
const clientPhotoRoute = "/api/v1/clients/{id}/photo"

// photoVersion names the photo now stored: the microseconds of the time it
// was set. A replacement changes it, so the app can cache by it.
const photoVersionSQL = `(extract(epoch FROM p.created_at) * 1000000)::bigint::text`

// ClientPhoto is the answer to setting a photo.
type ClientPhoto struct {
	HasPhoto     bool   `json:"hasPhoto"`
	PhotoVersion string `json:"photoVersion"`
	ContentType  string `json:"contentType"`
	SizeBytes    int    `json:"sizeBytes"`
}

var (
	errNoMultipart = errors.New("not multipart")
	errNoPhotoPart = errors.New("no photo part")
	errPhotoTooBig = errors.New("photo too big")
	errUnreadable  = errors.New("unreadable")
)

// photoUpload is the form of a photo upload: the photo and whether the
// consent field says true.
type photoUpload struct {
	data    []byte
	consent bool
}

// readPhotoForm reads the multipart form: the part "photo" and the field
// "consent". A photo over the limit is read only up to the limit, so a large
// upload does not fill the memory.
func readPhotoForm(w http.ResponseWriter, r *http.Request) (photoUpload, error) {
	var up photoUpload
	r.Body = http.MaxBytesReader(w, r.Body, maxPhotoBytes+multipartOverhead)
	form, err := r.MultipartReader()
	if err != nil {
		return up, errNoMultipart
	}
	found := false
	for {
		part, err := form.NextPart()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return up, uploadFailure(err)
		}
		switch part.FormName() {
		case "consent":
			value, err := io.ReadAll(io.LimitReader(part, 16))
			if err != nil {
				return up, uploadFailure(err)
			}
			up.consent = string(value) == "true"
		case "photo":
			data, err := io.ReadAll(io.LimitReader(part, maxPhotoBytes+1))
			if err != nil {
				return up, uploadFailure(err)
			}
			if len(data) > maxPhotoBytes {
				return up, errPhotoTooBig
			}
			up.data, found = data, true
		}
	}
	if !found {
		return up, errNoPhotoPart
	}
	return up, nil
}

func uploadFailure(err error) error {
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		return errPhotoTooBig
	}
	return errUnreadable
}

// setClientPhoto stores the photo of the client, replacing the one there.
func (s *Server) setClientPhoto(w http.ResponseWriter, r *http.Request) {
	clientID, ok := s.documentClient(w, r)
	if !ok {
		return
	}
	if archived, err := s.clientArchived(r, clientID); err != nil || archived {
		if err != nil {
			fail(w, http.StatusInternalServerError, "could not load client")
		} else {
			fail(w, http.StatusConflict, "an archived client is read-only")
		}
		return
	}
	up, err := readPhotoForm(w, r)
	switch {
	case errors.Is(err, errNoMultipart):
		fail(w, http.StatusBadRequest, "expected a multipart/form-data upload")
		return
	case errors.Is(err, errNoPhotoPart):
		fail(w, http.StatusBadRequest, "the form has no photo part")
		return
	case errors.Is(err, errPhotoTooBig):
		fail(w, http.StatusUnprocessableEntity, "a photo may be 5 MB at most")
		return
	case err != nil:
		fail(w, http.StatusBadRequest, "could not read the upload")
		return
	}
	if !up.consent {
		fail(w, http.StatusUnprocessableEntity, "the client's consent to the photo must be confirmed")
		return
	}
	var file *fileType
	for i := range photoTypes {
		if photoTypes[i].matches(up.data) {
			file = &photoTypes[i]
		}
	}
	if file == nil {
		fail(w, http.StatusUnprocessableEntity, "only JPEG or PNG photos are accepted")
		return
	}
	c := claimsFrom(r.Context())
	var out ClientPhoto
	err = s.q(r).QueryRow(r.Context(), `
		INSERT INTO client_photos AS p (tenant_id, client_id, content_type, size_bytes, data, consent_confirmed_by)
		VALUES ($1,$2,$3,$4,$5,$6)
		ON CONFLICT (tenant_id, client_id) DO UPDATE
		SET content_type=EXCLUDED.content_type, size_bytes=EXCLUDED.size_bytes, data=EXCLUDED.data,
		    consent_confirmed_by=EXCLUDED.consent_confirmed_by, created_at=now()
		RETURNING true, `+photoVersionSQL+`, p.content_type, p.size_bytes`,
		c.TenantID, clientID, file.contentType, len(up.data), up.data, nilIfEmpty(c.UserID)).
		Scan(&out.HasPhoto, &out.PhotoVersion, &out.ContentType, &out.SizeBytes)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not store photo")
		return
	}
	s.audit(r, "photo_set", "client", clientID, nil, map[string]any{"contentType": out.ContentType, "sizeBytes": out.SizeBytes})
	writeJSON(w, http.StatusOK, out)
}

// removeClientPhoto removes the photo of the client.
func (s *Server) removeClientPhoto(w http.ResponseWriter, r *http.Request) {
	clientID, ok := s.documentClient(w, r)
	if !ok {
		return
	}
	if archived, err := s.clientArchived(r, clientID); err != nil || archived {
		if err != nil {
			fail(w, http.StatusInternalServerError, "could not load client")
		} else {
			fail(w, http.StatusConflict, "an archived client is read-only")
		}
		return
	}
	tag, err := s.q(r).Exec(r.Context(), `DELETE FROM client_photos WHERE tenant_id=$1 AND client_id=$2`,
		claimsFrom(r.Context()).TenantID, clientID)
	switch {
	case err != nil:
		fail(w, http.StatusInternalServerError, "could not remove photo")
	case tag.RowsAffected() == 0:
		fail(w, http.StatusNotFound, "photo not found")
	default:
		s.audit(r, "photo_remove", "client", clientID, nil, nil)
		w.WriteHeader(http.StatusNoContent)
	}
}

// mayViewClientPhoto says whether the caller may see the photo of the client:
// staff who read clients, and field staff with a published visit of their own
// at the client. A client's own login never sees a photo.
func (s *Server) mayViewClientPhoto(r *http.Request, c *Caller, clientID string) bool {
	switch {
	case isClientAccount(c):
		return false
	case can(c, "klienten.lesen") && !ownOnly(c, "klienten.lesen"):
		return true
	case c.EmployeeID == "" || !can(c, "einsaetze.lesen"):
		return false
	}
	var own bool
	err := s.q(r).QueryRow(r.Context(), `SELECT EXISTS (SELECT 1 FROM visits
		WHERE tenant_id=$1 AND client_id=$2 AND employee_id=$3 AND published_at IS NOT NULL)`,
		c.TenantID, clientID, c.EmployeeID).Scan(&own)
	return err == nil && own
}

// getClientPhoto serves the photo. Everyone who may not see it, and everyone
// when there is none, gets the same 404: the answer must not tell whether the
// client has a photo.
func (s *Server) getClientPhoto(w http.ResponseWriter, r *http.Request) {
	clientID := chi.URLParam(r, "id")
	if !mustUUID(clientID) || !s.mayViewClientPhoto(r, claimsFrom(r.Context()), clientID) {
		fail(w, http.StatusNotFound, "photo not found")
		return
	}
	var (
		contentType, version string
		size                 int
		data                 []byte
		setAt                time.Time
	)
	err := s.q(r).QueryRow(r.Context(), `SELECT p.content_type, p.size_bytes, p.data, p.created_at, `+photoVersionSQL+`
		FROM client_photos p WHERE p.tenant_id=$1 AND p.client_id=$2`, claimsFrom(r.Context()).TenantID, clientID).
		Scan(&contentType, &size, &data, &setAt, &version)
	if err != nil {
		fail(w, http.StatusNotFound, "photo not found")
		return
	}
	h := w.Header()
	h.Set("Content-Type", contentType)
	h.Set("ETag", `"`+version+"-"+strconv.Itoa(size)+`"`)
	h.Set("Cache-Control", photoCacheControl)
	h.Set("X-Content-Type-Options", "nosniff")
	http.ServeContent(w, r, "", setAt, bytes.NewReader(data))
}
