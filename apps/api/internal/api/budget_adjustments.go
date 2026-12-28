package api

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"matthias/api/internal/budget"
)

// BudgetAdjustment is a carry-over into a year fixed by the office, or an
// amount the client used at another provider.
type BudgetAdjustment struct {
	ID          string `json:"id"`
	Kind        string `json:"kind"`
	Fund        string `json:"fund"`
	Year        int    `json:"year"`
	Date        string `json:"date,omitempty"`
	AmountCents int    `json:"amountCents"`
	Note        string `json:"note"`
}

// maxAdjustmentCents bounds the amount of one adjustment.
const maxAdjustmentCents = 10_000_000

// loadAdjustments adds the adjustments of the given clients, or of all
// clients when clientIDs is nil, to their account inputs.
func loadAdjustments(ctx context.Context, q Querier, tenantID string, clientIDs []string, inputs map[string]*budget.Input) error {
	rows, err := q.Query(ctx, `
		SELECT client_id::text, kind, fund, year, used_on, amount_cents
		FROM client_budget_adjustments
		WHERE tenant_id=$1 AND ($2::uuid[] IS NULL OR client_id = ANY($2::uuid[]))`, tenantID, clientIDs)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var (
			clientID, kind, fund string
			year, cents          int
			usedOn               *time.Time
		)
		if err := rows.Scan(&clientID, &kind, &fund, &year, &usedOn, &cents); err != nil {
			return err
		}
		in := inputs[clientID]
		if in == nil {
			continue
		}
		if kind == "carry_over" {
			in.SetCarryOver(year, cents)
		} else if usedOn != nil {
			in.AddExternal(fund == "verhinderung", budget.Of(*usedOn), cents)
		}
	}
	return rows.Err()
}

func (s *Server) budgetAdjustments(r *http.Request, clientID string, year int) ([]BudgetAdjustment, error) {
	rows, err := s.q(r).Query(r.Context(), `
		SELECT id::text, kind, fund, year, COALESCE(to_char(used_on,'YYYY-MM-DD'),''), amount_cents, note
		FROM client_budget_adjustments WHERE tenant_id=$1 AND client_id=$2 AND year=$3
		ORDER BY kind, used_on, created_at`, claimsFrom(r.Context()).TenantID, clientID, year)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []BudgetAdjustment{}
	for rows.Next() {
		var a BudgetAdjustment
		if err := rows.Scan(&a.ID, &a.Kind, &a.Fund, &a.Year, &a.Date, &a.AmountCents, &a.Note); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

type budgetAdjustmentRequest struct {
	Kind        string `json:"kind"`
	Fund        string `json:"fund"`
	Year        int    `json:"year"`
	Date        string `json:"date"`
	AmountCents int    `json:"amountCents"`
	Note        string `json:"note"`
}

// addBudgetAdjustment stores a carry-over (replacing the year's previous one)
// or an external use and answers with the account of its year.
func (s *Server) addBudgetAdjustment(w http.ResponseWriter, r *http.Request) {
	clientID := chi.URLParam(r, "id")
	var req budgetAdjustmentRequest
	if err := decode(r, &req); err != nil {
		fail(w, http.StatusBadRequest, "invalid payload")
		return
	}
	req.Note = strings.TrimSpace(req.Note)
	var usedOn *time.Time
	switch req.Kind {
	case "carry_over":
		if req.Fund != "" && req.Fund != "entlastung" {
			fail(w, http.StatusBadRequest, "a carry-over only exists for the Entlastungsbetrag")
			return
		}
		req.Fund = "entlastung"
	case "external_use":
		day, err := parseDate(strings.TrimSpace(req.Date))
		if err != nil {
			fail(w, http.StatusBadRequest, "date must be YYYY-MM-DD")
			return
		}
		if req.Fund != "entlastung" && req.Fund != "verhinderung" {
			fail(w, http.StatusBadRequest, "fund must be entlastung or verhinderung")
			return
		}
		usedOn, req.Year = &day, day.Year()
	default:
		fail(w, http.StatusBadRequest, "kind must be carry_over or external_use")
		return
	}
	switch {
	case req.Year < 2000 || req.Year > 2100:
		fail(w, http.StatusBadRequest, "year must be YYYY")
		return
	case req.AmountCents < 0 || req.AmountCents > maxAdjustmentCents:
		fail(w, http.StatusBadRequest, "amountCents must be between 0 and 100000 EUR")
		return
	case len([]rune(req.Note)) > 500:
		fail(w, http.StatusBadRequest, "note is too long")
		return
	}
	if !mustUUID(clientID) || !s.clientExists(r, clientID) {
		fail(w, http.StatusNotFound, "client not found")
		return
	}
	if req.Kind == "carry_over" {
		accruals, err := budgetAccruals(r.Context(), s.q(r))
		if err != nil {
			fail(w, http.StatusInternalServerError, "could not store budget adjustment")
			return
		}
		if !(budget.Input{Accruals: accruals}).CarriesInto(req.Year) {
			fail(w, http.StatusBadRequest, "nothing carries over into this year")
			return
		}
	}
	id, err := s.storeBudgetAdjustment(r, clientID, req, usedOn)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not store budget adjustment")
		return
	}
	s.audit(r, "set", "budget_adjustment", id, nil, req)
	s.writeBudgetAccount(w, r, clientID, req.Year, http.StatusCreated)
}

// storeBudgetAdjustment writes a checked adjustment and returns its ID.
func (s *Server) storeBudgetAdjustment(r *http.Request, clientID string, req budgetAdjustmentRequest, usedOn *time.Time) (id string, err error) {
	c := claimsFrom(r.Context())
	err = s.q(r).QueryRow(r.Context(), `
		INSERT INTO client_budget_adjustments (tenant_id, client_id, kind, fund, year, used_on, amount_cents, note, created_by)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)
		ON CONFLICT (tenant_id, client_id, year) WHERE kind = 'carry_over'
		DO UPDATE SET amount_cents=EXCLUDED.amount_cents, note=EXCLUDED.note, created_by=EXCLUDED.created_by
		RETURNING id::text`,
		c.TenantID, clientID, req.Kind, req.Fund, req.Year, usedOn, req.AmountCents, req.Note, nilIfEmpty(c.UserID)).Scan(&id)
	return id, err
}

func (s *Server) deleteBudgetAdjustment(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	clientID, id := chi.URLParam(r, "id"), chi.URLParam(r, "adjustmentId")
	if !mustUUID(clientID) || !mustUUID(id) {
		fail(w, http.StatusBadRequest, "invalid client id")
		return
	}
	var deleted BudgetAdjustment
	err := s.q(r).QueryRow(r.Context(), `
		DELETE FROM client_budget_adjustments WHERE tenant_id=$1 AND client_id=$2 AND id=$3
		RETURNING kind, fund, year, amount_cents, note`, c.TenantID, clientID, id).
		Scan(&deleted.Kind, &deleted.Fund, &deleted.Year, &deleted.AmountCents, &deleted.Note)
	if err != nil {
		fail(w, http.StatusNotFound, "budget adjustment not found")
		return
	}
	s.audit(r, "delete", "budget_adjustment", id, deleted, nil)
	s.writeBudgetAccount(w, r, clientID, deleted.Year, http.StatusOK)
}
