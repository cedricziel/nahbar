package api

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"matthias/api/internal/pdf"
)

const (
	maxDunningLevel = 3
	// dunningGraceDays is the payment term printed on a dunning letter.
	dunningGraceDays   = 7
	maxDunningFeeCents = 100000
)

type DunningItem struct {
	InvoiceID    string     `json:"invoiceId"`
	Number       string     `json:"number"`
	ClientID     string     `json:"clientId"`
	ClientName   string     `json:"clientName"`
	PayerName    string     `json:"payerName"`
	PublicPayer  bool       `json:"publicPayer"`
	DueDate      string     `json:"dueDate"`
	DaysOverdue  int        `json:"daysOverdue"`
	TotalCents   int        `json:"totalCents"`
	PaidCents    int        `json:"paidCents"`
	CutCents     int        `json:"cutCents"`
	FeesCents    int        `json:"feesCents"`
	OpenCents    int        `json:"openCents"`
	Level        int        `json:"level"`
	LastSentAt   *time.Time `json:"lastSentAt,omitempty"`
	NextLevel    int        `json:"nextLevel"`
	NextFeeCents int        `json:"nextFeeCents"`
	// DunningBlock is set while the invoice is blocked; it names the end date
	// and no reason, which stays with the invoice.
	DunningBlock *DunningBlock `json:"dunningBlock,omitempty"`
}

type DunningEntry struct {
	ID        string    `json:"id"`
	InvoiceID string    `json:"invoiceId"`
	Level     int       `json:"level"`
	FeeCents  int       `json:"feeCents"`
	SentAt    time.Time `json:"sentAt"`
	Note      string    `json:"note"`
}

type escalateDunningRequest struct {
	// FromLevel is the level the caller saw; the escalation only applies while it is still current.
	FromLevel *int   `json:"fromLevel"`
	Note      string `json:"note"`
}

// dunningFee is the fee for escalating from level; public payers pay none.
func dunningFee(fees [maxDunningLevel]int, level int, public bool) int {
	if public {
		return 0
	}
	return fees[level]
}

// dunningFees returns the fee in cents for levels 1..3 from the tenant settings.
func (s *Server) dunningFees(r *http.Request, tenantID string) ([maxDunningLevel]int, error) {
	var fees [maxDunningLevel]int
	err := s.q(r).QueryRow(r.Context(), `
		SELECT dunning_fee1_cents, dunning_fee2_cents, dunning_fee3_cents FROM tenants WHERE id=$1`, tenantID).
		Scan(&fees[0], &fees[1], &fees[2])
	return fees, err
}

type dunningFeesRequest struct {
	FeeCents []int `json:"feeCents"`
}

// updateDunningFees stores the fee for levels 1..3. It only affects escalations
// recorded afterwards; fees of earlier entries stay as they were charged.
func (s *Server) updateDunningFees(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	var req dunningFeesRequest
	if err := decode(r, &req); err != nil || len(req.FeeCents) != maxDunningLevel {
		fail(w, http.StatusBadRequest, "feeCents must list one fee per dunning level")
		return
	}
	for _, fee := range req.FeeCents {
		if fee < 0 || fee > maxDunningFeeCents {
			fail(w, http.StatusBadRequest, "fees must be between 0 and 1000 EUR")
			return
		}
	}
	before, err := s.dunningFees(r, c.TenantID)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load dunning settings")
		return
	}
	if _, err := s.q(r).Exec(r.Context(), `
		UPDATE tenants SET dunning_fee1_cents=$1, dunning_fee2_cents=$2, dunning_fee3_cents=$3 WHERE id=$4`,
		req.FeeCents[0], req.FeeCents[1], req.FeeCents[2], c.TenantID); err != nil {
		fail(w, http.StatusInternalServerError, "could not save dunning settings")
		return
	}
	s.audit(r, "update", "dunning_fees", c.TenantID, map[string]any{"feeCents": before}, req)
	writeJSON(w, http.StatusOK, map[string]any{"feeCents": req.FeeCents})
}

// listDunning returns issued invoices with an open amount whose due date has passed.
// Credit notes (negative totals) are never dunned.
func (s *Server) listDunning(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	fees, err := s.dunningFees(r, c.TenantID)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load dunning settings")
		return
	}
	filters := newListFilters(r)
	blocked := filters.oneOf("blocked", "all", "yes", "no")
	if filters.refused(w) {
		return
	}
	if blocked == "" {
		blocked = "all"
	}
	rows, err := s.q(r).Query(r.Context(), `
		SELECT i.id::text, COALESCE(i.number,''), i.client_id::text, c.first_name || ' ' || c.last_name,
		       COALESCE(p.name,''), to_char(i.due_date,'YYYY-MM-DD'), (CURRENT_DATE - i.due_date)::int,
		       i.total_cents, pay.paid, pay.cut, d.fees, d.level, d.last_sent, COALESCE(p.type,''),
		       `+activeDunningBlock+`, i.dunning_block_until
		FROM invoices i
		JOIN clients c ON c.id=i.client_id
		LEFT JOIN payers p ON p.id=i.payer_id`+invoicePaymentSums+`
		CROSS JOIN LATERAL (
			SELECT COALESCE(SUM(e.fee_cents),0)::int AS fees, COALESCE(MAX(e.level),0)::int AS level, MAX(e.sent_at) AS last_sent
			FROM dunning_entries e WHERE e.tenant_id=i.tenant_id AND e.invoice_id=i.id) d
		WHERE i.tenant_id=$1 AND i.status='issued' AND i.total_cents - pay.paid - pay.cut > 0 AND i.due_date < CURRENT_DATE
		  AND ($2 = 'all' OR ($2 = 'yes') = `+activeDunningBlock+`)
		ORDER BY i.due_date, i.number`, c.TenantID, blocked)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load dunning")
		return
	}
	defer rows.Close()
	items := make([]DunningItem, 0, 16)
	for rows.Next() {
		var (
			it         DunningItem
			payerType  string
			blocked    bool
			blockUntil *time.Time
		)
		if err := rows.Scan(&it.InvoiceID, &it.Number, &it.ClientID, &it.ClientName, &it.PayerName, &it.DueDate,
			&it.DaysOverdue, &it.TotalCents, &it.PaidCents, &it.CutCents, &it.FeesCents, &it.Level, &it.LastSentAt, &payerType,
			&blocked, &blockUntil); err != nil {
			fail(w, http.StatusInternalServerError, "could not read dunning")
			return
		}
		if blocked {
			it.DunningBlock = &DunningBlock{Active: true}
			if blockUntil != nil {
				v := blockUntil.Format(dayLayout)
				it.DunningBlock.Until = &v
			}
		}
		it.OpenCents = it.TotalCents - it.PaidCents - it.CutCents + it.FeesCents
		it.PublicPayer = isPublicPayerType(payerType)
		if it.Level < maxDunningLevel {
			it.NextLevel = it.Level + 1
			it.NextFeeCents = dunningFee(fees, it.Level, it.PublicPayer)
		}
		items = append(items, it)
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "total": len(items), "feeCents": fees})
}

func (s *Server) listInvoiceDunning(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	id := chi.URLParam(r, "id")
	if !mustUUID(id) {
		fail(w, http.StatusBadRequest, "invalid invoice id")
		return
	}
	var exists bool
	if err := s.q(r).QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM invoices WHERE tenant_id=$1 AND id=$2)`,
		c.TenantID, id).Scan(&exists); err != nil || !exists {
		fail(w, http.StatusNotFound, "invoice not found")
		return
	}
	rows, err := s.q(r).Query(r.Context(), `
		SELECT id::text, invoice_id::text, level, fee_cents, sent_at, note
		FROM dunning_entries WHERE tenant_id=$1 AND invoice_id=$2 ORDER BY level DESC`, c.TenantID, id)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load dunning history")
		return
	}
	defer rows.Close()
	items := make([]DunningEntry, 0, maxDunningLevel)
	for rows.Next() {
		var e DunningEntry
		if err := rows.Scan(&e.ID, &e.InvoiceID, &e.Level, &e.FeeCents, &e.SentAt, &e.Note); err != nil {
			fail(w, http.StatusInternalServerError, "could not read dunning history")
			return
		}
		items = append(items, e)
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "total": len(items)})
}

// escalateDunning records the next dunning level for an overdue invoice. The
// request names the level it escalates from, so a retried or duplicated request
// is refused with 409 instead of adding another reminder and fee.
func (s *Server) escalateDunning(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	id := chi.URLParam(r, "id")
	if !mustUUID(id) {
		fail(w, http.StatusBadRequest, "invalid invoice id")
		return
	}
	var req escalateDunningRequest
	if err := decodeOptional(r, &req); err != nil {
		fail(w, http.StatusBadRequest, "invalid payload")
		return
	}
	if req.FromLevel == nil || *req.FromLevel < 0 || *req.FromLevel > maxDunningLevel {
		fail(w, http.StatusBadRequest, "fromLevel must be between 0 and 3")
		return
	}
	note := strings.TrimSpace(req.Note)
	if len([]rune(note)) > 500 {
		fail(w, http.StatusBadRequest, "note is too long")
		return
	}

	status, _, open, refusal := s.env(r).lockOpenAmount(id)
	if refusal != nil {
		refusal.write(w)
		return
	}
	var (
		overdue   bool
		payerType string
	)
	if err := s.q(r).QueryRow(r.Context(), `
		SELECT COALESCE(i.due_date < CURRENT_DATE, false), COALESCE(p.type,'')
		FROM invoices i LEFT JOIN payers p ON p.id=i.payer_id
		WHERE i.tenant_id=$1 AND i.id=$2`, c.TenantID, id).Scan(&overdue, &payerType); err != nil {
		fail(w, http.StatusInternalServerError, "could not load dunning")
		return
	}
	// Read the level only after the lock is held: a statement that waited for the
	// lock would otherwise still see the level from before the competing escalation.
	var level int
	if err := s.q(r).QueryRow(r.Context(), `
		SELECT COALESCE(MAX(level),0) FROM dunning_entries WHERE tenant_id=$1 AND invoice_id=$2`,
		c.TenantID, id).Scan(&level); err != nil {
		fail(w, http.StatusInternalServerError, "could not load dunning")
		return
	}
	if block, err := s.env(r).blockedInvoice(id); err != nil {
		fail(w, http.StatusInternalServerError, "could not load dunning")
		return
	} else if block != nil {
		failWith(w, http.StatusConflict, block.blockMessage(), userMessage{reason: "dunning_blocked", text: block.blockMessage()})
		return
	}
	switch {
	case level != *req.FromLevel:
		fail(w, http.StatusConflict, "dunning level changed, reload and try again")
		return
	case status != "issued":
		fail(w, http.StatusConflict, "only issued, unpaid invoices can be dunned")
		return
	case open <= 0 || !overdue:
		fail(w, http.StatusConflict, "invoice is not overdue")
		return
	case level >= maxDunningLevel:
		fail(w, http.StatusConflict, "maximum dunning level reached")
		return
	}

	fees, err := s.dunningFees(r, c.TenantID)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load dunning settings")
		return
	}
	next := level + 1
	entry := DunningEntry{InvoiceID: id, Level: next, Note: note,
		FeeCents: dunningFee(fees, level, isPublicPayerType(payerType))}
	err = s.q(r).QueryRow(r.Context(), `
		INSERT INTO dunning_entries (tenant_id, invoice_id, level, fee_cents, note, created_by)
		VALUES ($1,$2,$3,$4,$5,$6) RETURNING id::text, sent_at`,
		c.TenantID, id, next, entry.FeeCents, note, c.UserID).Scan(&entry.ID, &entry.SentAt)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not record dunning")
		return
	}
	s.audit(r, "dunning", "invoice", id, map[string]any{"level": level},
		map[string]any{"level": next, "feeCents": entry.FeeCents})
	writeJSON(w, http.StatusCreated, entry)
}

// dunningLetterPDF renders the letter for a level that was already recorded.
// Fee and date come from the history, so a later fee change never alters a
// letter that was sent.
func (s *Server) dunningLetterPDF(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	id := chi.URLParam(r, "id")
	level, levelErr := strconv.Atoi(chi.URLParam(r, "level"))
	if !mustUUID(id) || levelErr != nil || level < 1 || level > maxDunningLevel {
		fail(w, http.StatusBadRequest, "invalid invoice id or dunning level")
		return
	}
	inv, err := scanInvoice(s.q(r).QueryRow(r.Context(), invoiceSelect+" WHERE i.tenant_id=$1 AND i.id=$2", c.TenantID, id))
	if err != nil {
		fail(w, http.StatusNotFound, "invoice not found")
		return
	}
	var (
		feeCents int
		sentAt   *time.Time
	)
	if err := s.q(r).QueryRow(r.Context(), `
		SELECT COALESCE(SUM(fee_cents) FILTER (WHERE level <= $3),0)::int, MAX(sent_at) FILTER (WHERE level = $3)
		FROM dunning_entries WHERE tenant_id=$1 AND invoice_id=$2`, c.TenantID, id, level).
		Scan(&feeCents, &sentAt); err != nil {
		fail(w, http.StatusInternalServerError, "could not load dunning history")
		return
	}
	if sentAt == nil {
		fail(w, http.StatusNotFound, "dunning level not recorded")
		return
	}
	provider, rec, err := s.env(r).letterParties(inv)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load invoice parties")
		return
	}
	var payerType string
	if inv.PayerID != nil && *inv.PayerID != "" {
		if err := s.q(r).QueryRow(r.Context(), `SELECT type FROM payers WHERE tenant_id=$1 AND id=$2`,
			c.TenantID, *inv.PayerID).Scan(&payerType); err != nil {
			fail(w, http.StatusInternalServerError, "could not load invoice parties")
			return
		}
	}
	public := isPublicPayerType(payerType)
	letter := pdf.Dunning{
		Level: level, Number: inv.Number, SentAt: deDay(*sentAt),
		Deadline:     deDay(sentAt.AddDate(0, 0, dunningGraceDays)),
		InvoiceCents: inv.TotalCents, PaidCents: inv.PaidCents, CutCents: inv.CutCents, FeeCents: feeCents,
		PublicPayer: public,
	}
	if inv.IssuedAt != nil {
		letter.InvoiceDate = deDay(*inv.IssuedAt)
	}
	if inv.DueDate != nil {
		letter.DueDate = deDate(*inv.DueDate)
	}
	body, err := pdf.DunningPDF(provider, rec, letter)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not render pdf")
		return
	}
	name := "Mahnung_"
	if public {
		name = "Zahlungserinnerung_"
	}
	writePDF(w, name+inv.Number+"_Stufe"+strconv.Itoa(level), body)
}
