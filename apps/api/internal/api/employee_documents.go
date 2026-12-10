package api

import (
	"context"
	"errors"
	"io"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
)

// maxDocumentsPerEmployee bounds what one personnel file can grow to.
const maxDocumentsPerEmployee = 100

// maxDocumentNoteRunes is the length of a document note, as the table checks it.
const maxDocumentNoteRunes = 500

// reminderLeadDays is how many days ahead of its date a resubmission warns, the
// same limit the staff list uses for expiring qualifications.
const reminderLeadDays = 60

// documentKind is a kind of employee document with the review interval a tenant
// without its own setting uses; nil means no interval.
type documentKind struct {
	Key            string
	DefaultMonths  *int
	inspectionOnly bool
}

func months(n int) *int { return &n }

// employeeDocumentKinds is the fixed list of kinds, in the order the app shows them.
var employeeDocumentKinds = []documentKind{
	{Key: "fuehrerschein", DefaultMonths: months(24)},
	{Key: "fuehrungszeugnis", DefaultMonths: months(24), inspectionOnly: true},
	{Key: "erste_hilfe", DefaultMonths: months(24)},
	{Key: "infektionsschutz"},
	{Key: "krankenversicherungskarte"},
	{Key: "personalausweis"},
	{Key: "berufsurkunde"},
	{Key: "schwerbehindertennachweis"},
	{Key: "rv_befreiung"},
	{Key: "geburtsurkunde_kind"},
	{Key: "sonstiges"},
}

func documentKindByKey(key string) (documentKind, bool) {
	i := slices.IndexFunc(employeeDocumentKinds, func(k documentKind) bool { return k.Key == key })
	if i < 0 {
		return documentKind{}, false
	}
	return employeeDocumentKinds[i], true
}

// addMonths adds n months and keeps the day of the month, or the last day of a
// shorter month: 31 January plus one month is 28 February, not 3 March.
func addMonths(t time.Time, n int) time.Time {
	first := time.Date(t.Year(), t.Month()+time.Month(n), 1, 0, 0, 0, 0, t.Location())
	last := first.AddDate(0, 1, -1).Day()
	return time.Date(first.Year(), first.Month(), min(t.Day(), last), 0, 0, 0, 0, t.Location())
}

// resubmissionDate is the date a document comes up again: its valid-until date,
// else the check date plus the review interval, else none.
func resubmissionDate(checkedOn time.Time, validUntil *time.Time, interval *int) *time.Time {
	switch {
	case validUntil != nil:
		return validUntil
	case interval != nil:
		due := addMonths(checkedOn, *interval)
		return &due
	}
	return nil
}

// EmployeeDocument describes a stored document; the file is only served by the
// download endpoint.
type EmployeeDocument struct {
	ID          string     `json:"id"`
	EmployeeID  string     `json:"employeeId"`
	Kind        string     `json:"kind"`
	CheckedOn   string     `json:"checkedOn"`
	ValidUntil  *string    `json:"validUntil"`
	DueOn       *string    `json:"dueOn"`
	Current     bool       `json:"current"`
	HasFile     bool       `json:"hasFile"`
	ContentType string     `json:"contentType,omitempty"`
	Filename    string     `json:"filename,omitempty"`
	SizeBytes   int        `json:"sizeBytes,omitempty"`
	Note        string     `json:"note"`
	CreatedAt   time.Time  `json:"createdAt"`
	checked     time.Time  `json:"-"`
	until       *time.Time `json:"-"`
}

const employeeDocumentColumns = `id::text, employee_id::text, kind, checked_on, valid_until, content_type, filename, size_bytes, note, created_at`

func scanEmployeeDocument(row interface{ Scan(...any) error }) (EmployeeDocument, error) {
	var (
		d                     EmployeeDocument
		until                 *time.Time
		contentType, filename *string
		size                  *int
	)
	if err := row.Scan(&d.ID, &d.EmployeeID, &d.Kind, &d.checked, &until, &contentType, &filename, &size, &d.Note, &d.CreatedAt); err != nil {
		return d, err
	}
	d.CheckedOn, d.until = d.checked.Format(dayLayout), until
	if until != nil {
		v := until.Format(dayLayout)
		d.ValidUntil = &v
	}
	if contentType != nil {
		d.HasFile, d.ContentType, d.Filename, d.SizeBytes = true, *contentType, *filename, *size
	}
	return d, nil
}

// DocumentReminder is a resubmission that is due soon or overdue.
type DocumentReminder struct {
	Kind     string `json:"kind"`
	DueOn    string `json:"dueOn"`
	DaysLeft int    `json:"daysLeft"`
	Overdue  bool   `json:"overdue"`
}

// documentIntervals returns the review interval of every kind of the tenant:
// its own setting, or the default when it made none.
func (s *Server) documentIntervals(ctx context.Context, r *http.Request) (map[string]*int, error) {
	out := map[string]*int{}
	for _, k := range employeeDocumentKinds {
		out[k.Key] = k.DefaultMonths
	}
	rows, err := s.q(r).Query(ctx, `SELECT kind, months FROM employee_document_intervals WHERE tenant_id=$1`,
		claimsFrom(ctx).TenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var (
			kind string
			n    *int
		)
		if err := rows.Scan(&kind, &n); err != nil {
			return nil, err
		}
		out[kind] = n
	}
	return out, rows.Err()
}

// attachDocumentInfo sets the resubmission warnings and the missing proofs of
// items. Reminders carry kind and date for everyone who reads employees; the
// proofs that follow from the personnel record (severe disability, release from
// pension insurance) only reach callers who may read it, because the hint alone
// would tell the disability. Employees who have left get nothing.
func (s *Server) attachDocumentInfo(r *http.Request, items []Employee) error {
	if len(items) == 0 {
		return nil
	}
	ctx, tenantID := r.Context(), claimsFrom(r.Context()).TenantID
	ids := make([]string, len(items))
	for i := range items {
		ids[i] = items[i].ID
	}
	intervals, err := s.documentIntervals(ctx, r)
	if err != nil {
		return err
	}
	rows, err := s.q(r).Query(ctx, `
		SELECT DISTINCT ON (employee_id, kind) employee_id::text, kind, checked_on, valid_until
		FROM employee_documents WHERE tenant_id=$1 AND employee_id = ANY($2::uuid[])
		ORDER BY employee_id, kind, checked_on DESC, created_at DESC`, tenantID, ids)
	if err != nil {
		return err
	}
	type latest struct {
		checked time.Time
		until   *time.Time
	}
	held := map[string]map[string]latest{}
	for rows.Next() {
		var (
			id, kind string
			l        latest
		)
		if err := rows.Scan(&id, &kind, &l.checked, &l.until); err != nil {
			rows.Close()
			return err
		}
		if held[id] == nil {
			held[id] = map[string]latest{}
		}
		held[id][kind] = l
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}

	type flags struct{ disabled, waiver bool }
	personnel := map[string]flags{}
	readsPersonnel := mayReadPersonnel(r)
	if readsPersonnel {
		prow, err := s.q(r).Query(ctx, `SELECT employee_id::text, severely_disabled, pension_insurance_waiver
			FROM employee_personnel WHERE tenant_id=$1 AND employee_id = ANY($2::uuid[])`, tenantID, ids)
		if err != nil {
			return err
		}
		for prow.Next() {
			var (
				id string
				f  flags
			)
			if err := prow.Scan(&id, &f.disabled, &f.waiver); err != nil {
				prow.Close()
				return err
			}
			personnel[id] = f
		}
		prow.Close()
		if err := prow.Err(); err != nil {
			return err
		}
	}

	now := truncateDay(time.Now())
	for i := range items {
		e := &items[i]
		if e.ExitDate != nil && daysBetween(now, *e.ExitDate) < 0 {
			continue
		}
		for _, k := range employeeDocumentKinds {
			l, ok := held[e.ID][k.Key]
			if !ok {
				continue
			}
			due := resubmissionDate(l.checked, l.until, intervals[k.Key])
			if due == nil {
				continue
			}
			if left := daysBetween(now, *due); left <= reminderLeadDays {
				e.DocumentReminders = append(e.DocumentReminders, DocumentReminder{
					Kind: k.Key, DueOn: due.Format(dayLayout), DaysLeft: left, Overdue: left < 0})
			}
		}
		missing := func(kind string) { e.MissingProofs = append(e.MissingProofs, kind) }
		has := func(kind string) bool { _, ok := held[e.ID][kind]; return ok }
		if slices.ContainsFunc(e.Qualifications, func(q Qualification) bool { return q.Name == basicQualificationName }) && !has("berufsurkunde") {
			missing("berufsurkunde")
		}
		if f := personnel[e.ID]; readsPersonnel {
			if f.disabled && !has("schwerbehindertennachweis") {
				missing("schwerbehindertennachweis")
			}
			if e.Minijob && f.waiver && !has("rv_befreiung") {
				missing("rv_befreiung")
			}
		}
	}
	return nil
}

// basicQualificationName is the qualification the employee dialog ticks as one box.
const basicQualificationName = "Basisqualifikation (§ 53b oder vergleichbar)"

// employeeForDocuments writes the refusal and returns false when the route's
// employee does not belong to the tenant.
func (s *Server) employeeForDocuments(w http.ResponseWriter, r *http.Request) (string, bool) {
	id := chi.URLParam(r, "id")
	var ok bool
	if mustUUID(id) {
		_ = s.q(r).QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM employees WHERE tenant_id=$1 AND id=$2)`,
			claimsFrom(r.Context()).TenantID, id).Scan(&ok)
	}
	if !ok {
		fail(w, http.StatusNotFound, "employee not found")
	}
	return id, ok
}

func (s *Server) listEmployeeDocuments(w http.ResponseWriter, r *http.Request) {
	employeeID, ok := s.employeeForDocuments(w, r)
	if !ok {
		return
	}
	intervals, err := s.documentIntervals(r.Context(), r)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load documents")
		return
	}
	rows, err := s.q(r).Query(r.Context(), `SELECT `+employeeDocumentColumns+` FROM employee_documents
		WHERE tenant_id=$1 AND employee_id=$2 ORDER BY kind, checked_on DESC, created_at DESC, id`,
		claimsFrom(r.Context()).TenantID, employeeID)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load documents")
		return
	}
	defer rows.Close()
	items, seen := []EmployeeDocument{}, map[string]bool{}
	for rows.Next() {
		d, err := scanEmployeeDocument(rows)
		if err != nil {
			fail(w, http.StatusInternalServerError, "could not read document")
			return
		}
		// The first document of a kind is the latest one: the one the resubmission follows.
		d.Current, seen[d.Kind] = !seen[d.Kind], true
		if due := resubmissionDate(d.checked, d.until, intervals[d.Kind]); due != nil {
			v := due.Format(dayLayout)
			d.DueOn = &v
		}
		items = append(items, d)
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "total": len(items)})
}

// documentUpload is what an upload carries: the fields of the form and, for a
// document that is more than an inspection, a file.
type documentUpload struct {
	Kind       string `json:"kind"`
	CheckedOn  string `json:"checkedOn"`
	ValidUntil string `json:"validUntil"`
	Note       string `json:"note"`
	filename   string
	data       []byte
}

// readDocumentUpload reads a JSON body (an inspection without file) or a
// multipart form with the fields kind, checkedOn, validUntil and note and the
// part "file".
func readDocumentUpload(w http.ResponseWriter, r *http.Request) (up documentUpload, code int, message string) {
	if !strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/") {
		if err := decode(r, &up); err != nil {
			return up, http.StatusBadRequest, "invalid payload"
		}
		return up, 0, ""
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxAttachmentBytes+multipartOverhead)
	form, err := r.MultipartReader()
	if err != nil {
		return up, http.StatusBadRequest, "expected a multipart/form-data upload"
	}
	for {
		part, err := form.NextPart()
		if errors.Is(err, io.EOF) {
			return up, 0, ""
		}
		if err != nil {
			return up, uploadErrorStatus(err), "could not read the upload"
		}
		if part.FormName() == "file" {
			data, err := io.ReadAll(io.LimitReader(part, maxAttachmentBytes+1))
			switch {
			case err != nil:
				return up, uploadErrorStatus(err), "could not read the upload"
			case len(data) == 0:
				return up, http.StatusBadRequest, "the file is empty"
			case len(data) > maxAttachmentBytes:
				return up, http.StatusRequestEntityTooLarge, "the file exceeds " + strconv.Itoa(maxAttachmentBytes>>20) + " MB"
			}
			up.filename, up.data = part.FileName(), data
			continue
		}
		text, err := io.ReadAll(io.LimitReader(part, 4096))
		if err != nil {
			return up, uploadErrorStatus(err), "could not read the upload"
		}
		switch part.FormName() {
		case "kind":
			up.Kind = string(text)
		case "checkedOn":
			up.CheckedOn = string(text)
		case "validUntil":
			up.ValidUntil = string(text)
		case "note":
			up.Note = string(text)
		}
	}
}

// documentDates validates the dates and the note shared by upload and correction.
func documentDates(errs fieldErrors, checkedOn, validUntil, note string) (checked time.Time, until *time.Time) {
	errs.require("checkedOn", checkedOn)
	if checkedOn != "" {
		if t, err := parseDate(checkedOn); err != nil {
			errs.add("checkedOn", "invalid")
		} else {
			checked = t
		}
	}
	if validUntil != "" {
		if t, err := parseDate(validUntil); err != nil {
			errs.add("validUntil", "invalid")
		} else {
			until = &t
			errs.ensure(checked.IsZero() || !t.Before(checked), "validUntil", "before_check")
		}
	}
	errs.ensure(utf8.RuneCountInString(note) <= maxDocumentNoteRunes, "note", "too_long")
	return checked, until
}

func (s *Server) uploadEmployeeDocument(w http.ResponseWriter, r *http.Request) {
	employeeID, ok := s.employeeForDocuments(w, r)
	if !ok {
		return
	}
	up, code, message := readDocumentUpload(w, r)
	if message != "" {
		fail(w, code, message)
		return
	}
	errs := fieldErrors{}
	kind, known := documentKindByKey(up.Kind)
	errs.ensure(known, "kind", "invalid")
	up.Note = strings.TrimSpace(up.Note)
	checked, until := documentDates(errs, up.CheckedOn, up.ValidUntil, up.Note)
	errs.ensure(up.data != nil || kind.inspectionOnly, "file", "required")
	if len(errs) > 0 {
		failValidation(w, errs)
		return
	}
	var contentType, filename *string
	var size *int
	if up.data != nil {
		i := slices.IndexFunc(documentTypes, func(t fileType) bool { return t.matches(up.data) })
		if i < 0 {
			failWith(w, http.StatusUnsupportedMediaType, "only PDF documents and JPEG or PNG scans are accepted",
				userMessage{"", "Erlaubt sind nur PDF, JPEG und PNG."})
			return
		}
		file := documentTypes[i]
		name, n := cleanFilename(up.filename, kind.Key+file.extension), len(up.data)
		contentType, filename, size = &file.contentType, &name, &n
	}
	c := claimsFrom(r.Context())
	var existing int
	if err := s.q(r).QueryRow(r.Context(), `SELECT count(*) FROM employee_documents WHERE tenant_id=$1 AND employee_id=$2`,
		c.TenantID, employeeID).Scan(&existing); err != nil {
		fail(w, http.StatusInternalServerError, "could not count documents")
		return
	}
	if existing >= maxDocumentsPerEmployee {
		failWith(w, http.StatusConflict, "an employee takes at most "+strconv.Itoa(maxDocumentsPerEmployee)+" documents",
			userMessage{"limit", "Pro Kraft sind höchstens " + strconv.Itoa(maxDocumentsPerEmployee) + " Dokumente möglich."})
		return
	}
	d, err := scanEmployeeDocument(s.q(r).QueryRow(r.Context(), `
		INSERT INTO employee_documents (tenant_id, employee_id, kind, checked_on, valid_until, content_type, filename, size_bytes, data, note, created_by)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)
		RETURNING `+employeeDocumentColumns, c.TenantID, employeeID, kind.Key, checked, until, contentType, filename, size,
		nilIfEmptyBytes(up.data), up.Note, nilIfEmpty(c.UserID)))
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not store document")
		return
	}
	s.audit(r, "add", documentEntity, d.ID, nil, map[string]any{"employeeId": employeeID, "kind": kind.Key, "hasFile": d.HasFile})
	writeJSON(w, http.StatusCreated, d)
}

// nilIfEmptyBytes stores NULL instead of an empty file.
func nilIfEmptyBytes(b []byte) any {
	if len(b) == 0 {
		return nil
	}
	return b
}

func (s *Server) downloadEmployeeDocument(w http.ResponseWriter, r *http.Request) {
	employeeID, ok := s.employeeForDocuments(w, r)
	if !ok {
		return
	}
	var (
		contentType, filename *string
		data                  []byte
	)
	err := s.q(r).QueryRow(r.Context(), `SELECT content_type, filename, data FROM employee_documents
		WHERE tenant_id=$1 AND employee_id=$2 AND id::text=$3`, claimsFrom(r.Context()).TenantID, employeeID,
		chi.URLParam(r, "documentId")).Scan(&contentType, &filename, &data)
	if err != nil || contentType == nil {
		fail(w, http.StatusNotFound, "document not found")
		return
	}
	serveStoredFile(w, *contentType, *filename, data)
}

type documentCorrection struct {
	CheckedOn  string `json:"checkedOn"`
	ValidUntil string `json:"validUntil"`
	Note       string `json:"note"`
}

// updateEmployeeDocument corrects date, valid-until date and note; the kind and
// the file stay as stored.
func (s *Server) updateEmployeeDocument(w http.ResponseWriter, r *http.Request) {
	employeeID, ok := s.employeeForDocuments(w, r)
	if !ok {
		return
	}
	var req documentCorrection
	if err := decode(r, &req); err != nil {
		fail(w, http.StatusBadRequest, "invalid payload")
		return
	}
	req.Note = strings.TrimSpace(req.Note)
	errs := fieldErrors{}
	checked, until := documentDates(errs, req.CheckedOn, req.ValidUntil, req.Note)
	if len(errs) > 0 {
		failValidation(w, errs)
		return
	}
	d, err := scanEmployeeDocument(s.q(r).QueryRow(r.Context(), `
		UPDATE employee_documents SET checked_on=$4, valid_until=$5, note=$6
		WHERE tenant_id=$1 AND employee_id=$2 AND id::text=$3
		RETURNING `+employeeDocumentColumns, claimsFrom(r.Context()).TenantID, employeeID, chi.URLParam(r, "documentId"),
		checked, until, req.Note))
	if errors.Is(err, pgx.ErrNoRows) {
		fail(w, http.StatusNotFound, "document not found")
		return
	}
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not update document")
		return
	}
	s.audit(r, "update", documentEntity, d.ID, nil, map[string]any{"employeeId": employeeID, "kind": d.Kind})
	writeJSON(w, http.StatusOK, d)
}

func (s *Server) deleteEmployeeDocument(w http.ResponseWriter, r *http.Request) {
	employeeID, ok := s.employeeForDocuments(w, r)
	if !ok {
		return
	}
	var kind string
	err := s.q(r).QueryRow(r.Context(), `DELETE FROM employee_documents
		WHERE tenant_id=$1 AND employee_id=$2 AND id::text=$3 RETURNING kind`,
		claimsFrom(r.Context()).TenantID, employeeID, chi.URLParam(r, "documentId")).Scan(&kind)
	if errors.Is(err, pgx.ErrNoRows) {
		fail(w, http.StatusNotFound, "document not found")
		return
	}
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not delete document")
		return
	}
	s.audit(r, "delete", documentEntity, chi.URLParam(r, "documentId"), nil, map[string]any{"employeeId": employeeID, "kind": kind})
	w.WriteHeader(http.StatusNoContent)
}

// DocumentInterval is the review interval of one kind in a tenant.
type DocumentInterval struct {
	Kind          string `json:"kind"`
	Months        *int   `json:"months"`
	DefaultMonths *int   `json:"defaultMonths"`
	Custom        bool   `json:"custom"`
}

func (s *Server) listDocumentIntervals(w http.ResponseWriter, r *http.Request) {
	own := map[string]bool{}
	rows, err := s.q(r).Query(r.Context(), `SELECT kind FROM employee_document_intervals WHERE tenant_id=$1`,
		claimsFrom(r.Context()).TenantID)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load the intervals")
		return
	}
	for rows.Next() {
		var kind string
		if err := rows.Scan(&kind); err != nil {
			rows.Close()
			fail(w, http.StatusInternalServerError, "could not load the intervals")
			return
		}
		own[kind] = true
	}
	rows.Close()
	intervals, err := s.documentIntervals(r.Context(), r)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load the intervals")
		return
	}
	items := make([]DocumentInterval, 0, len(employeeDocumentKinds))
	for _, k := range employeeDocumentKinds {
		items = append(items, DocumentInterval{Kind: k.Key, Months: intervals[k.Key], DefaultMonths: k.DefaultMonths, Custom: own[k.Key]})
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "total": len(items)})
}

type documentIntervalRequest struct {
	Kind   string `json:"kind"`
	Months *int   `json:"months"`
	// Reset drops the tenant's own setting, so the default applies again.
	Reset bool `json:"reset"`
}

// setDocumentInterval sets the review interval of one kind: 1 to 120 months, or
// null for none; reset returns to the default.
func (s *Server) setDocumentInterval(w http.ResponseWriter, r *http.Request) {
	var req documentIntervalRequest
	if err := decode(r, &req); err != nil {
		fail(w, http.StatusBadRequest, "invalid payload")
		return
	}
	_, known := documentKindByKey(req.Kind)
	errs := fieldErrors{}
	errs.ensure(known, "kind", "invalid")
	errs.ensure(req.Months == nil || (*req.Months >= 1 && *req.Months <= 120), "months", "out_of_range")
	if len(errs) > 0 {
		failValidation(w, errs)
		return
	}
	tenantID := claimsFrom(r.Context()).TenantID
	var err error
	if req.Reset {
		_, err = s.q(r).Exec(r.Context(), `DELETE FROM employee_document_intervals WHERE tenant_id=$1 AND kind=$2`, tenantID, req.Kind)
	} else {
		_, err = s.q(r).Exec(r.Context(), `
			INSERT INTO employee_document_intervals (tenant_id, kind, months) VALUES ($1,$2,$3)
			ON CONFLICT (tenant_id, kind) DO UPDATE SET months = EXCLUDED.months`, tenantID, req.Kind, req.Months)
	}
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not save the interval")
		return
	}
	s.listDocumentIntervals(w, r)
}
