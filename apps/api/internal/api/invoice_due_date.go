package api

import (
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
)

const maxDueDateNoteRunes = 500

type dueDateRequest struct {
	DueDate string `json:"dueDate"`
	Note    string `json:"note"`
}

// setDueDate moves the due date of an issued invoice to an agreed payment
// date. The frozen PDF keeps the date the invoice was issued with.
func (s *Server) setDueDate(w http.ResponseWriter, r *http.Request) {
	var req dueDateRequest
	if err := decode(r, &req); err != nil {
		fail(w, http.StatusBadRequest, "invalid payload")
		return
	}
	item, refusal := s.env(r).setDueDate(chi.URLParam(r, "id"), req)
	if refusal != nil {
		refusal.write(w)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func dueDateFieldError(field, code, message string) *actionError {
	return &actionError{Status: http.StatusUnprocessableEntity, Message: message, Body: map[string]any{
		"error": message, "fields": map[string]string{field: code}, "messages": map[string]string{field: message},
	}}
}

func (e actionEnv) setDueDate(id string, req dueDateRequest) (Invoice, *actionError) {
	if !mustUUID(id) {
		return Invoice{}, refuse(http.StatusBadRequest, "invalid invoice id")
	}
	req.Note = strings.TrimSpace(req.Note)
	day, err := parseDate(strings.TrimSpace(req.DueDate))
	switch {
	case err != nil:
		return Invoice{}, dueDateFieldError("dueDate", "invalid", "Bitte den Zahltermin als Datum angeben.")
	case utf8.RuneCountInString(req.Note) > maxDueDateNoteRunes:
		return Invoice{}, dueDateFieldError("note", "out_of_range", "Die Notiz darf höchstens 500 Zeichen lang sein.")
	}
	var (
		status    string
		total     int
		issuedAt  *time.Time
		due, orig *time.Time
	)
	err = e.Q.QueryRow(e.Ctx, `
		SELECT status, total_cents, issued_at, due_date, original_due_date FROM invoices
		WHERE tenant_id=$1 AND id=$2 FOR UPDATE`, e.Claims.TenantID, id).Scan(&status, &total, &issuedAt, &due, &orig)
	if err != nil {
		return Invoice{}, refuse(http.StatusNotFound, "invoice not found")
	}
	_, _, open, refusal := e.lockOpenAmount(id)
	if refusal != nil {
		return Invoice{}, refusal
	}
	if status != "issued" || total <= 0 || open <= 0 || issuedAt == nil || due == nil {
		return Invoice{}, refuse(http.StatusConflict, "only open invoices have a payment date")
	}
	issued := issuedAt.In(time.Local)
	if day.Before(time.Date(issued.Year(), issued.Month(), issued.Day(), 0, 0, 0, 0, time.UTC)) {
		return Invoice{}, dueDateFieldError("dueDate", "before_issue", "Der Zahltermin liegt vor dem Ausstellungstag.")
	}
	original := due
	if orig != nil {
		original = orig
	}
	if _, err := e.Q.Exec(e.Ctx, `
		UPDATE invoices SET due_date=$3,
		       original_due_date=CASE WHEN $3::date = $4::date THEN NULL ELSE $4::date END
		WHERE tenant_id=$1 AND id=$2`, e.Claims.TenantID, id, day, original); err != nil {
		return Invoice{}, refuse(http.StatusInternalServerError, "could not move the payment date")
	}
	e.audit("due_date", "invoice", id,
		map[string]any{"dueDate": due.Format(dayLayout)},
		map[string]any{"dueDate": day.Format(dayLayout), "originalDueDate": original.Format(dayLayout), "note": req.Note})
	return e.invoiceWithLines(id), nil
}
