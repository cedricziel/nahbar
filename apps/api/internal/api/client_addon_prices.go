package api

import (
	"errors"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
)

// Abweichende Vereinbarung je Kunde (openspec change
// "anfahrtspauschale-abweichend"): the office fixes an own amount per visit for
// a client and a flat add-on. Inside its period it replaces the catalogue price
// of the add-on, see client_addon_price_at (migration 088).

const (
	addonPriceOverlapMessage = "Der Zeitraum überschneidet sich mit einer bestehenden Vereinbarung."
	addonPriceServiceMessage = "Als Zusatzleistung ist nur eine aktive Leistung möglich, die pauschal je Einsatz abgerechnet wird."
	addonPriceInvalidMessage = "Bitte Zusatzleistung, Betrag und Zeitraum der Vereinbarung prüfen."
	maxAddonPriceNote        = 500
)

type ClientAddonPrice struct {
	ID              string    `json:"id"`
	ClientID        string    `json:"clientId"`
	ServiceTypeID   string    `json:"serviceTypeId"`
	ServiceTypeName string    `json:"serviceTypeName"`
	AmountCents     int       `json:"amountCents"`
	ValidFrom       string    `json:"validFrom"`
	ValidTo         *string   `json:"validTo"`
	Note            string    `json:"note"`
	CreatedAt       time.Time `json:"createdAt"`
}

type clientAddonPriceRequest struct {
	ServiceTypeID string `json:"serviceTypeId"`
	AmountCents   *int   `json:"amountCents"`
	ValidFrom     string `json:"validFrom"`
	ValidTo       string `json:"validTo"`
	Note          string `json:"note"`
}

const clientAddonPriceSelect = `
	SELECT p.id::text, p.client_id::text, p.service_type_id::text, s.name, p.amount_cents,
	       to_char(p.valid_from,'YYYY-MM-DD'), to_char(p.valid_to,'YYYY-MM-DD'), p.note, p.created_at
	FROM client_addon_prices p JOIN service_types s ON s.tenant_id=p.tenant_id AND s.id=p.service_type_id`

func scanClientAddonPrice(row interface{ Scan(...any) error }) (ClientAddonPrice, error) {
	var p ClientAddonPrice
	err := row.Scan(&p.ID, &p.ClientID, &p.ServiceTypeID, &p.ServiceTypeName, &p.AmountCents, &p.ValidFrom, &p.ValidTo, &p.Note, &p.CreatedAt)
	return p, err
}

// listClientAddonPrices lists the agreements of a client. A client who reads
// only her own invoices sees her own agreements without the note, which may
// name another household.
func (s *Server) listClientAddonPrices(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	clientID := chi.URLParam(r, "id")
	ownOnly := ownOnly(c, "rechnungen.lesen")
	if !mustUUID(clientID) || !s.clientExists(r, clientID) || (ownOnly && c.ClientID != clientID) {
		fail(w, http.StatusNotFound, "client not found")
		return
	}
	rows, err := s.q(r).Query(r.Context(), clientAddonPriceSelect+`
		WHERE p.tenant_id=$1 AND p.client_id=$2 ORDER BY p.valid_from DESC, p.id`, c.TenantID, clientID)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load agreements")
		return
	}
	defer rows.Close()
	items := make([]ClientAddonPrice, 0, 4)
	for rows.Next() {
		p, err := scanClientAddonPrice(rows)
		if err != nil {
			fail(w, http.StatusInternalServerError, "could not load agreements")
			return
		}
		if ownOnly {
			p.Note = ""
		}
		items = append(items, p)
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "total": len(items)})
}

func (s *Server) createClientAddonPrice(w http.ResponseWriter, r *http.Request) {
	var req clientAddonPriceRequest
	if decode(r, &req) != nil {
		fail(w, http.StatusBadRequest, "invalid payload")
		return
	}
	item, refusal := s.env(r).saveClientAddonPrice(chi.URLParam(r, "id"), "", &req)
	if refusal != nil {
		refusal.write(w)
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func (s *Server) updateClientAddonPrice(w http.ResponseWriter, r *http.Request) {
	var req clientAddonPriceRequest
	if decode(r, &req) != nil {
		fail(w, http.StatusBadRequest, "invalid payload")
		return
	}
	item, refusal := s.env(r).saveClientAddonPrice(chi.URLParam(r, "id"), chi.URLParam(r, "priceId"), &req)
	if refusal != nil {
		refusal.write(w)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) deleteClientAddonPrice(w http.ResponseWriter, r *http.Request) {
	if _, refusal := s.env(r).saveClientAddonPrice(chi.URLParam(r, "id"), chi.URLParam(r, "priceId"), nil); refusal != nil {
		refusal.write(w)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// refuseClientAddonPrice is the 422 of a rejected agreement: the codes name the
// fields, the messages explain those whose rule needs it.
func refuseClientAddonPrice(fields fieldErrors) *actionError {
	messages := map[string]string{}
	if fields["serviceTypeId"] != "" {
		messages["serviceTypeId"] = addonPriceServiceMessage
	}
	if fields["validFrom"] == "overlap" {
		messages["validFrom"] = addonPriceOverlapMessage
	}
	return &actionError{Status: http.StatusUnprocessableEntity, Body: map[string]any{
		"error": addonPriceInvalidMessage, "fields": fields, "messages": messages}}
}

// validateClientAddonPrice checks what needs no database.
func validateClientAddonPrice(req clientAddonPriceRequest) (from time.Time, to *time.Time, fields fieldErrors) {
	fields = fieldErrors{}
	fields.ensure(mustUUID(req.ServiceTypeID), "serviceTypeId", "invalid")
	fields.ensure(req.AmountCents != nil && *req.AmountCents >= 0, "amountCents", "out_of_range")
	fields.ensure(utf8.RuneCountInString(req.Note) <= maxAddonPriceNote, "note", "invalid")
	from, errFrom := parseDate(req.ValidFrom)
	fields.ensure(errFrom == nil, "validFrom", "invalid")
	if strings.TrimSpace(req.ValidTo) != "" {
		end, errTo := parseDate(req.ValidTo)
		fields.ensure(errTo == nil, "validTo", "invalid")
		if errTo == nil {
			fields.ensure(errFrom != nil || !end.Before(from), "validTo", "invalid")
			to = &end
		}
	}
	return from, to, fields
}

// saveClientAddonPrice creates the agreement (priceID empty), changes it, or
// deletes it for a nil req. The client's row is locked while the periods are
// compared, so two requests cannot both pass the overlap check.
func (e actionEnv) saveClientAddonPrice(clientID, priceID string, req *clientAddonPriceRequest) (ClientAddonPrice, *actionError) {
	c := e.Claims
	var (
		from   time.Time
		to     *time.Time
		fields fieldErrors
	)
	if req != nil {
		req.Note = strings.TrimSpace(req.Note)
		if from, to, fields = validateClientAddonPrice(*req); len(fields) > 0 {
			return ClientAddonPrice{}, refuseClientAddonPrice(fields)
		}
	}
	if _, refusal := e.lockClient(clientID); refusal != nil {
		return ClientAddonPrice{}, refusal
	}
	var before ClientAddonPrice
	if priceID != "" || req == nil {
		var err error
		if !mustUUID(priceID) {
			return ClientAddonPrice{}, refuse(http.StatusNotFound, "agreement not found")
		}
		before, err = scanClientAddonPrice(e.Q.QueryRow(e.Ctx, clientAddonPriceSelect+`
			WHERE p.tenant_id=$1 AND p.client_id=$2 AND p.id=$3 FOR UPDATE OF p`, c.TenantID, clientID, priceID))
		if errors.Is(err, pgx.ErrNoRows) {
			return ClientAddonPrice{}, refuse(http.StatusNotFound, "agreement not found")
		}
		if err != nil {
			return ClientAddonPrice{}, refuse(http.StatusInternalServerError, "could not load agreement")
		}
	}
	if req == nil {
		if _, err := e.Q.Exec(e.Ctx, `DELETE FROM client_addon_prices WHERE tenant_id=$1 AND client_id=$2 AND id=$3`,
			c.TenantID, clientID, priceID); err != nil {
			return ClientAddonPrice{}, refuse(http.StatusInternalServerError, "could not delete agreement")
		}
		e.audit("delete", "client_addon_price", priceID, addonPriceAudit(before), nil)
		return before, nil
	}

	var flat bool
	if err := e.Q.QueryRow(e.Ctx, `
		SELECT EXISTS(SELECT 1 FROM service_types WHERE tenant_id=$1 AND id=$2 AND active AND billing_unit='per_visit')`,
		c.TenantID, req.ServiceTypeID).Scan(&flat); err != nil {
		return ClientAddonPrice{}, refuse(http.StatusInternalServerError, "could not check service")
	}
	if !flat {
		return ClientAddonPrice{}, refuseClientAddonPrice(fieldErrors{"serviceTypeId": "invalid"})
	}
	var overlaps bool
	if err := e.Q.QueryRow(e.Ctx, `
		SELECT EXISTS(SELECT 1 FROM client_addon_prices
		              WHERE tenant_id=$1 AND client_id=$2 AND service_type_id=$3 AND id::text <> $4
		                AND ($6::date IS NULL OR valid_from <= $6) AND (valid_to IS NULL OR valid_to >= $5))`,
		c.TenantID, clientID, req.ServiceTypeID, priceID, from, to).Scan(&overlaps); err != nil {
		return ClientAddonPrice{}, refuse(http.StatusInternalServerError, "could not check agreements")
	}
	if overlaps {
		return ClientAddonPrice{}, refuseClientAddonPrice(fieldErrors{"validFrom": "overlap"})
	}

	var id string
	var err error
	if priceID == "" {
		err = e.Q.QueryRow(e.Ctx, `
			INSERT INTO client_addon_prices (tenant_id, client_id, service_type_id, amount_cents, valid_from, valid_to, note, created_by)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8) RETURNING id::text`,
			c.TenantID, clientID, req.ServiceTypeID, *req.AmountCents, from, to, req.Note, c.UserID).Scan(&id)
	} else {
		id = priceID
		_, err = e.Q.Exec(e.Ctx, `
			UPDATE client_addon_prices SET service_type_id=$4, amount_cents=$5, valid_from=$6, valid_to=$7, note=$8, updated_at=now()
			WHERE tenant_id=$1 AND client_id=$2 AND id=$3`,
			c.TenantID, clientID, priceID, req.ServiceTypeID, *req.AmountCents, from, to, req.Note)
	}
	if err != nil {
		return ClientAddonPrice{}, refuse(http.StatusInternalServerError, "could not save agreement")
	}
	saved, err := scanClientAddonPrice(e.Q.QueryRow(e.Ctx, clientAddonPriceSelect+`
		WHERE p.tenant_id=$1 AND p.id=$2`, c.TenantID, id))
	if err != nil {
		return ClientAddonPrice{}, refuse(http.StatusInternalServerError, "could not load agreement")
	}
	if priceID == "" {
		e.audit("create", "client_addon_price", id, nil, addonPriceAudit(saved))
	} else {
		e.audit("update", "client_addon_price", id, addonPriceAudit(before), addonPriceAudit(saved))
	}
	return saved, nil
}

// addonPriceAudit is what the audit log keeps of an agreement. The note is free
// text about a household and stays in the table and its history only, where the
// anonymisation of the client empties it.
func addonPriceAudit(p ClientAddonPrice) map[string]any {
	return map[string]any{
		"clientId": p.ClientID, "serviceTypeId": p.ServiceTypeID, "amountCents": p.AmountCents,
		"validFrom": p.ValidFrom, "validTo": p.ValidTo,
	}
}
