package api

import (
	"net/http"
	"slices"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
)

// maxDocumentsPerClient bounds what one client's file can grow to.
const maxDocumentsPerClient = 50

// documentKinds are the contract documents a client file holds.
var documentKinds = []string{"betreuungsvertrag", "abtretung", "vollmacht", "datenschutz", "sonstiges"}

// documentTypes are the accepted file types: PDFs and scans.
var documentTypes = []fileType{
	{"", "application/pdf", ".pdf", prefix('%', 'P', 'D', 'F', '-')},
	fileTypes[0], // JPEG
	fileTypes[1], // PNG
}

// ClientDocument describes a stored contract document; the content is only
// served by the download endpoint.
type ClientDocument struct {
	ID          string    `json:"id"`
	ClientID    string    `json:"clientId"`
	Kind        string    `json:"kind"`
	ContentType string    `json:"contentType"`
	Filename    string    `json:"filename"`
	SizeBytes   int       `json:"sizeBytes"`
	CreatedAt   time.Time `json:"createdAt"`
}

const clientDocumentColumns = `id::text, client_id::text, kind, content_type, filename, size_bytes, created_at`

func scanClientDocument(row interface{ Scan(...any) error }) (ClientDocument, error) {
	var d ClientDocument
	err := row.Scan(&d.ID, &d.ClientID, &d.Kind, &d.ContentType, &d.Filename, &d.SizeBytes, &d.CreatedAt)
	return d, err
}

// documentClient returns the client of the route when it belongs to the
// tenant and writes the refusal otherwise.
func (s *Server) documentClient(w http.ResponseWriter, r *http.Request) (string, bool) {
	id := chi.URLParam(r, "id")
	if !mustUUID(id) || !s.clientExists(r, id) {
		fail(w, http.StatusNotFound, "client not found")
		return "", false
	}
	return id, true
}

func (s *Server) listClientDocuments(w http.ResponseWriter, r *http.Request) {
	clientID, ok := s.documentClient(w, r)
	if !ok {
		return
	}
	rows, err := s.q(r).Query(r.Context(), `SELECT `+clientDocumentColumns+` FROM client_documents
		WHERE tenant_id=$1 AND client_id=$2 ORDER BY created_at, id`, claimsFrom(r.Context()).TenantID, clientID)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load documents")
		return
	}
	defer rows.Close()
	items := []ClientDocument{}
	for rows.Next() {
		d, err := scanClientDocument(rows)
		if err != nil {
			fail(w, http.StatusInternalServerError, "could not read document")
			return
		}
		items = append(items, d)
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "total": len(items)})
}

func (s *Server) downloadClientDocument(w http.ResponseWriter, r *http.Request) {
	clientID, ok := s.documentClient(w, r)
	if !ok {
		return
	}
	id := chi.URLParam(r, "documentId")
	var (
		contentType, filename string
		data                  []byte
	)
	err := s.q(r).QueryRow(r.Context(), `SELECT content_type, filename, data FROM client_documents
		WHERE tenant_id=$1 AND client_id=$2 AND id::text=$3`, claimsFrom(r.Context()).TenantID, clientID, id).
		Scan(&contentType, &filename, &data)
	if err != nil {
		fail(w, http.StatusNotFound, "document not found")
		return
	}
	serveStoredFile(w, contentType, filename, data)
}

// uploadClientDocument stores the multipart part "file" as a document of the
// kind given in the query. declarationId makes it the document of that
// Abtretungserklärung.
func (s *Server) uploadClientDocument(w http.ResponseWriter, r *http.Request) {
	clientID, ok := s.documentClient(w, r)
	if !ok {
		return
	}
	if archived, err := s.clientArchived(r, clientID); err != nil || archived {
		status, message := http.StatusConflict, "an archived client is read-only"
		if err != nil {
			status, message = http.StatusInternalServerError, "could not load client"
		}
		fail(w, status, message)
		return
	}
	kind := r.URL.Query().Get("kind")
	if !slices.Contains(documentKinds, kind) {
		failValidation(w, fieldErrors{"kind": "invalid"})
		return
	}
	declarationID := r.URL.Query().Get("declarationId")
	if declarationID != "" {
		if kind != "abtretung" {
			failValidation(w, fieldErrors{"declarationId": "invalid"})
			return
		}
		d, refusal := s.env(r).declaration(clientID, declarationID)
		if refusal == nil && d.Source == "digital" {
			refusal = refuse(http.StatusConflict, "a digital assignment declaration takes no upload")
		}
		if refusal != nil {
			refusal.write(w)
			return
		}
	}
	c := claimsFrom(r.Context())
	var existing int
	if err := s.q(r).QueryRow(r.Context(), `SELECT count(*) FROM client_documents WHERE tenant_id=$1 AND client_id=$2`,
		c.TenantID, clientID).Scan(&existing); err != nil {
		fail(w, http.StatusInternalServerError, "could not count documents")
		return
	}
	if existing >= maxDocumentsPerClient {
		failWith(w, http.StatusConflict, "a client takes at most "+strconv.Itoa(maxDocumentsPerClient)+" documents",
			userMessage{"limit", "Pro Kunde sind höchstens " + strconv.Itoa(maxDocumentsPerClient) + " Dokumente möglich."})
		return
	}
	filename, data, code, message := readUploadedFile(w, r)
	if message != "" {
		fail(w, code, message)
		return
	}
	i := slices.IndexFunc(documentTypes, func(t fileType) bool { return t.matches(data) })
	if i < 0 {
		fail(w, http.StatusUnsupportedMediaType, "only PDF documents and JPEG or PNG scans are accepted")
		return
	}
	file := documentTypes[i]
	d, err := scanClientDocument(s.q(r).QueryRow(r.Context(), `
		INSERT INTO client_documents (tenant_id, client_id, kind, content_type, filename, size_bytes, data, created_by)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
		RETURNING `+clientDocumentColumns, c.TenantID, clientID, kind, file.contentType,
		cleanFilename(filename, kind+file.extension), len(data), data, nilIfEmpty(c.UserID)))
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not store document")
		return
	}
	if declarationID != "" {
		if _, err := s.q(r).Exec(r.Context(), `UPDATE assignment_declarations SET document_id=$3, updated_at=now()
			WHERE tenant_id=$1 AND id=$2`, c.TenantID, declarationID, d.ID); err != nil {
			fail(w, http.StatusInternalServerError, "could not save assignment declaration")
			return
		}
	}
	s.audit(r, "document_add", "client", clientID, nil, map[string]any{"documentId": d.ID, "kind": kind, "sizeBytes": d.SizeBytes})
	writeJSON(w, http.StatusCreated, d)
}
