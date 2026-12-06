package api

import (
	"bytes"
	"errors"
	"io"
	"mime"
	"net/http"
	"path"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/go-chi/chi/v5"
)

const (
	// maxAttachmentBytes stays below nginx's client_max_body_size (12m), so the
	// API answers an oversized file with a readable error instead of nginx's.
	maxAttachmentBytes = 10 << 20
	// multipartOverhead is room for the boundary and part headers around the file.
	multipartOverhead      = 64 << 10
	maxAttachmentsPerVisit = 20
	maxFilenameRunes       = 120
)

// Attachment describes a stored file. The content itself is only served by the
// download endpoint.
type Attachment struct {
	ID          string    `json:"id"`
	VisitID     string    `json:"visitId"`
	Kind        string    `json:"kind"`
	ContentType string    `json:"contentType"`
	Filename    string    `json:"filename"`
	SizeBytes   int       `json:"sizeBytes"`
	CreatedAt   time.Time `json:"createdAt"`
}

const attachmentColumns = `id::text, visit_id::text, kind, content_type, filename, size_bytes, created_at`

func scanAttachment(row interface{ Scan(...any) error }) (Attachment, error) {
	var a Attachment
	err := row.Scan(&a.ID, &a.VisitID, &a.Kind, &a.ContentType, &a.Filename, &a.SizeBytes, &a.CreatedAt)
	return a, err
}

// visitForAttachments answers who may touch a visit's attachments, by the
// scope of anhaenge.lesen or, when [writing], anhaenge.hochladen: own scope
// reaches the linked employee's published visits, team scope the team's. It writes the refusal itself; foreign visits are a sync
// conflict only when [writing] and the visit was handed to a substitute.
// When [writing], the visit row stays locked until the request commits, so a
// handover cannot land between this check and the upload.
func (s *Server) visitForAttachments(w http.ResponseWriter, r *http.Request, writing bool) (visitID, status, invoiceID string, ok bool) {
	c := claimsFrom(r.Context())
	permission := "anhaenge.lesen"
	if writing {
		permission = "anhaenge.hochladen"
	}
	visitID = chi.URLParam(r, "id")
	if !mustUUID(visitID) {
		fail(w, http.StatusBadRequest, "invalid visit id")
		return
	}
	var (
		employeeID, clientID, originalID string
		published                        bool
	)
	lock := ""
	if writing {
		lock = " FOR NO KEY UPDATE OF v"
	}
	err := s.q(r).QueryRow(r.Context(), `
		SELECT v.employee_id::text, v.client_id::text, v.status, COALESCE(v.invoice_id::text,''),
		       COALESCE(v.original_employee_id::text,''), v.published_at IS NOT NULL
		FROM visits v
		WHERE v.tenant_id=$1 AND v.id=$2`+lock, c.TenantID, visitID).
		Scan(&employeeID, &clientID, &status, &invoiceID, &originalID, &published)
	if err != nil || (ownOnly(c, permission) && !published) || !s.employeeInTeamScope(r, c, permission, employeeID) {
		fail(w, http.StatusNotFound, "visit not found")
		return
	}
	if !visitScopeOK(c, permission, employeeID, clientID) {
		if writing {
			rejectForeignVisit(w, c, originalID)
		} else {
			fail(w, http.StatusForbidden, "visit is not yours")
		}
		return
	}
	return visitID, status, invoiceID, true
}

func (s *Server) listAttachments(w http.ResponseWriter, r *http.Request) {
	visitID, _, _, ok := s.visitForAttachments(w, r, false)
	if !ok {
		return
	}
	rows, err := s.q(r).Query(r.Context(), `
		SELECT `+attachmentColumns+` FROM visit_attachments
		WHERE tenant_id=$1 AND visit_id=$2 ORDER BY created_at, id`, claimsFrom(r.Context()).TenantID, visitID)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load attachments")
		return
	}
	defer rows.Close()
	items := []Attachment{}
	for rows.Next() {
		a, err := scanAttachment(rows)
		if err != nil {
			fail(w, http.StatusInternalServerError, "could not read attachment")
			return
		}
		items = append(items, a)
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "total": len(items)})
}

func (s *Server) downloadAttachment(w http.ResponseWriter, r *http.Request) {
	visitID, _, _, ok := s.visitForAttachments(w, r, false)
	if !ok {
		return
	}
	id := chi.URLParam(r, "attachmentId")
	if !mustUUID(id) {
		fail(w, http.StatusBadRequest, "invalid attachment id")
		return
	}
	var (
		contentType, filename string
		data                  []byte
	)
	err := s.q(r).QueryRow(r.Context(), `
		SELECT content_type, filename, data FROM visit_attachments
		WHERE tenant_id=$1 AND visit_id=$2 AND id=$3`, claimsFrom(r.Context()).TenantID, visitID, id).
		Scan(&contentType, &filename, &data)
	if err != nil {
		fail(w, http.StatusNotFound, "attachment not found")
		return
	}
	serveStoredFile(w, contentType, filename, data)
}

// serveStoredFile sends a stored upload as a download that browsers neither
// sniff nor cache.
func serveStoredFile(w http.ResponseWriter, contentType, filename string, data []byte) {
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": filename}))
	w.Header().Set("Content-Length", strconv.Itoa(len(data)))
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "private, no-store")
	_, _ = w.Write(data)
}

func (s *Server) uploadAttachment(w http.ResponseWriter, r *http.Request) {
	visitID, status, invoiceID, ok := s.visitForAttachments(w, r, true)
	if !ok {
		return
	}
	switch {
	case invoiceID != "":
		failSyncConflict(w, "invoiced", "visit is already invoiced")
		return
	case status == "planned":
		failSyncConflict(w, "not_started", "visit has not been started")
		return
	case status == "cancelled" || status == "missed":
		failSyncConflict(w, status, "visit is "+status)
		return
	}
	if locked, err := s.env(r).visitMonthLocked(visitID); err != nil {
		fail(w, http.StatusInternalServerError, "could not check the month")
		return
	} else if locked {
		failSyncConflict(w, "locked", "month is locked")
		return
	}
	c := claimsFrom(r.Context())
	var existing int
	if err := s.q(r).QueryRow(r.Context(),
		`SELECT count(*) FROM visit_attachments WHERE tenant_id=$1 AND visit_id=$2`, c.TenantID, visitID).Scan(&existing); err != nil {
		fail(w, http.StatusInternalServerError, "could not count attachments")
		return
	}
	if existing >= maxAttachmentsPerVisit {
		failSyncConflict(w, "limit", "a visit takes at most "+strconv.Itoa(maxAttachmentsPerVisit)+" attachments")
		return
	}

	filename, data, code, message := readUploadedFile(w, r)
	if message != "" {
		fail(w, code, message)
		return
	}
	file := sniffAttachment(data)
	if file == nil {
		fail(w, http.StatusUnsupportedMediaType, "only JPEG, PNG and WebP photos and MP4, WebM, Ogg, MP3, AAC and WAV audio are accepted")
		return
	}
	base := "foto"
	if file.kind == "voice" {
		base = "sprachmemo"
	}
	filename = cleanFilename(filename, base+file.extension)

	a, err := scanAttachment(s.q(r).QueryRow(r.Context(), `
		INSERT INTO visit_attachments (tenant_id, visit_id, kind, content_type, filename, size_bytes, data, created_by)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
		RETURNING `+attachmentColumns, c.TenantID, visitID, file.kind, file.contentType, filename, len(data), data, c.UserID))
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not store attachment")
		return
	}
	s.audit(r, "attachment_add", "visit", visitID, nil, map[string]any{"attachmentId": a.ID, "kind": file.kind, "sizeBytes": a.SizeBytes})
	writeJSON(w, http.StatusCreated, a)
}

// readUploadedFile returns the multipart part named "file". On failure it
// returns the status and message to answer with.
func readUploadedFile(w http.ResponseWriter, r *http.Request) (filename string, data []byte, code int, message string) {
	r.Body = http.MaxBytesReader(w, r.Body, maxAttachmentBytes+multipartOverhead)
	form, err := r.MultipartReader()
	if err != nil {
		return "", nil, http.StatusBadRequest, "expected a multipart/form-data upload"
	}
	for {
		part, err := form.NextPart()
		if errors.Is(err, io.EOF) {
			return "", nil, http.StatusBadRequest, "the form has no file part"
		}
		if err != nil {
			return "", nil, uploadErrorStatus(err), "could not read the upload"
		}
		if part.FormName() != "file" {
			continue
		}
		data, err = io.ReadAll(io.LimitReader(part, maxAttachmentBytes+1))
		if err != nil {
			return "", nil, uploadErrorStatus(err), "could not read the upload"
		}
		switch {
		case len(data) == 0:
			return "", nil, http.StatusBadRequest, "the file is empty"
		case len(data) > maxAttachmentBytes:
			return "", nil, http.StatusRequestEntityTooLarge, "the file exceeds " + strconv.Itoa(maxAttachmentBytes>>20) + " MB"
		}
		return part.FileName(), data, 0, ""
	}
}

func uploadErrorStatus(err error) int {
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		return http.StatusRequestEntityTooLarge
	}
	return http.StatusBadRequest
}

type fileType struct {
	kind, contentType, extension string
	matches                      func(data []byte) bool
}

func prefix(magic ...byte) func([]byte) bool {
	return func(data []byte) bool { return bytes.HasPrefix(data, magic) }
}

func riff(form string) func([]byte) bool {
	return func(data []byte) bool {
		return len(data) >= 12 && string(data[:4]) == "RIFF" && string(data[8:12]) == form
	}
}

// fileTypes are recognised by their first bytes, in this order.
var fileTypes = []fileType{
	{"photo", "image/jpeg", ".jpg", prefix(0xFF, 0xD8, 0xFF)},
	{"photo", "image/png", ".png", prefix(0x89, 'P', 'N', 'G', 0x0D, 0x0A, 0x1A, 0x0A)},
	{"photo", "image/webp", ".webp", riff("WEBP")},
	{"voice", "audio/wav", ".wav", riff("WAVE")},
	{"voice", "audio/mp4", ".m4a", func(d []byte) bool { return len(d) >= 8 && string(d[4:8]) == "ftyp" }},
	{"voice", "audio/webm", ".webm", prefix(0x1A, 0x45, 0xDF, 0xA3)},
	{"voice", "audio/ogg", ".ogg", prefix('O', 'g', 'g', 'S')},
	{"voice", "audio/aac", ".aac", func(d []byte) bool { return len(d) >= 2 && d[0] == 0xFF && d[1]&0xF6 == 0xF0 }},
	{"voice", "audio/mpeg", ".mp3", func(d []byte) bool {
		return bytes.HasPrefix(d, []byte("ID3")) || len(d) >= 2 && d[0] == 0xFF && d[1]&0xE0 == 0xE0
	}},
}

// sniffAttachment names the content by its first bytes and ignores whatever
// the client declared, so a script cannot be stored as a "photo". A nil result
// means the type is not accepted.
func sniffAttachment(data []byte) *fileType {
	for i := range fileTypes {
		if fileTypes[i].matches(data) {
			return &fileTypes[i]
		}
	}
	return nil
}

// cleanFilename keeps only a short, printable base name for display and the
// download header; without one it falls back to fallback.
func cleanFilename(name, fallback string) string {
	name = path.Base(strings.ReplaceAll(name, `\`, "/"))
	name = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || r == '"' {
			return -1
		}
		return r
	}, name)
	if runes := []rune(name); len(runes) > maxFilenameRunes {
		name = string(runes[:maxFilenameRunes])
	}
	if name = strings.TrimSpace(name); name == "" || name == "." || name == "/" {
		return fallback
	}
	return name
}
