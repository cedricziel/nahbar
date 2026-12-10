package api

import (
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
)

const maxDunningBlockReasonRunes = 500

// DunningBlock is the Mahnsperre of an invoice. It holds while Active: a
// reason is set and the end date, if any, is not past. The reason can name
// health or family circumstances, so only staff reading invoices see it.
type DunningBlock struct {
	Reason string  `json:"reason,omitempty"`
	Until  *string `json:"until,omitempty"`
	Active bool    `json:"active"`
}

// blockMessage is the refusal text of a blocked invoice, with the end date
// when there is one. It never carries the reason.
func (b *DunningBlock) blockMessage() string {
	msg := "Für diese Rechnung besteht eine Mahnsperre"
	if b != nil && b.Until != nil {
		msg += " bis " + deDate(*b.Until)
	}
	return msg
}

// activeDunningBlock is the SQL condition on invoices i that a block holds.
const activeDunningBlock = `(i.dunning_block_reason <> '' AND (i.dunning_block_until IS NULL OR i.dunning_block_until >= CURRENT_DATE))`

type dunningBlockRequest struct {
	Reason string `json:"reason"`
	Until  string `json:"until"`
}

func (s *Server) setDunningBlock(w http.ResponseWriter, r *http.Request) {
	var req dunningBlockRequest
	if err := decode(r, &req); err != nil {
		fail(w, http.StatusBadRequest, "invalid payload")
		return
	}
	item, refusal := s.env(r).setDunningBlock(chi.URLParam(r, "id"), req)
	if refusal != nil {
		refusal.write(w)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) clearDunningBlock(w http.ResponseWriter, r *http.Request) {
	item, refusal := s.env(r).clearDunningBlock(chi.URLParam(r, "id"))
	if refusal != nil {
		refusal.write(w)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

// lockBlockableInvoice locks the invoice and refuses what cannot be dunned:
// drafts, cancelled invoices and credit notes.
func (e actionEnv) lockBlockableInvoice(id string) *actionError {
	if !mustUUID(id) {
		return refuse(http.StatusBadRequest, "invalid invoice id")
	}
	var status string
	var total int
	if err := e.Q.QueryRow(e.Ctx, `SELECT status, total_cents FROM invoices WHERE tenant_id=$1 AND id=$2 FOR UPDATE`,
		e.Claims.TenantID, id).Scan(&status, &total); err != nil {
		return refuse(http.StatusNotFound, "invoice not found")
	}
	if (status != "issued" && status != "paid") || total <= 0 {
		return refuse(http.StatusConflict, "only issued invoices take a dunning block")
	}
	return nil
}

func (e actionEnv) setDunningBlock(id string, req dunningBlockRequest) (Invoice, *actionError) {
	req.Reason = strings.TrimSpace(req.Reason)
	var until *time.Time
	switch {
	case req.Reason == "":
		return Invoice{}, dueDateFieldError("reason", "required", "Bitte einen Grund für die Mahnsperre angeben.")
	case utf8.RuneCountInString(req.Reason) > maxDunningBlockReasonRunes:
		return Invoice{}, dueDateFieldError("reason", "out_of_range", "Der Grund darf höchstens 500 Zeichen lang sein.")
	case strings.TrimSpace(req.Until) != "":
		day, err := parseDate(strings.TrimSpace(req.Until))
		if err != nil {
			return Invoice{}, dueDateFieldError("until", "invalid", "Bitte das Enddatum als Datum angeben.")
		}
		until = &day
	}
	if refusal := e.lockBlockableInvoice(id); refusal != nil {
		return Invoice{}, refusal
	}
	var today bool
	if until != nil {
		if err := e.Q.QueryRow(e.Ctx, `SELECT $1::date < CURRENT_DATE`, *until).Scan(&today); err != nil {
			return Invoice{}, refuse(http.StatusInternalServerError, "could not set the dunning block")
		}
		if today {
			return Invoice{}, dueDateFieldError("until", "past", "Das Enddatum liegt in der Vergangenheit.")
		}
	}
	if _, err := e.Q.Exec(e.Ctx, `
		UPDATE invoices SET dunning_block_reason=$3, dunning_block_until=$4, dunning_blocked_by=$5, dunning_blocked_at=now()
		WHERE tenant_id=$1 AND id=$2`, e.Claims.TenantID, id, req.Reason, until, nilIfEmpty(e.Claims.UserID)); err != nil {
		return Invoice{}, refuse(http.StatusInternalServerError, "could not set the dunning block")
	}
	after := map[string]any{"reason": req.Reason}
	if until != nil {
		after["until"] = until.Format(dayLayout)
	}
	e.audit("dunning_block", "invoice", id, nil, after)
	return e.invoiceWithLines(id), nil
}

func (e actionEnv) clearDunningBlock(id string) (Invoice, *actionError) {
	if refusal := e.lockBlockableInvoice(id); refusal != nil {
		return Invoice{}, refusal
	}
	tag, err := e.Q.Exec(e.Ctx, `
		UPDATE invoices SET dunning_block_reason='', dunning_block_until=NULL, dunning_blocked_by=NULL, dunning_blocked_at=NULL
		WHERE tenant_id=$1 AND id=$2 AND dunning_block_reason <> ''`, e.Claims.TenantID, id)
	if err != nil {
		return Invoice{}, refuse(http.StatusInternalServerError, "could not lift the dunning block")
	}
	if tag.RowsAffected() > 0 {
		e.audit("dunning_unblock", "invoice", id, nil, nil)
	}
	return e.invoiceWithLines(id), nil
}

// blockedInvoice reports the active block of the invoice, nil when none holds.
func (e actionEnv) blockedInvoice(id string) (*DunningBlock, error) {
	var (
		reason string
		until  *time.Time
		active bool
	)
	if err := e.Q.QueryRow(e.Ctx, `
		SELECT i.dunning_block_reason, i.dunning_block_until, `+activeDunningBlock+`
		FROM invoices i WHERE i.tenant_id=$1 AND i.id=$2`, e.Claims.TenantID, id).Scan(&reason, &until, &active); err != nil {
		return nil, err
	}
	if !active {
		return nil, nil
	}
	b := &DunningBlock{Reason: reason, Active: true}
	if until != nil {
		v := until.Format(dayLayout)
		b.Until = &v
	}
	return b, nil
}
