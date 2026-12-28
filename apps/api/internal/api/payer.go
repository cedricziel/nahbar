package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"
)

// payerBudgets are the budgets a payer can pay, in the order they are used up.
var payerBudgets = []string{"entlastung", "verhinderung", "umwandlung"}

const (
	paidBySelf  = "self"
	paidByOther = "other"
	paidByNone  = "none"

	dispatchEmail = "email"
	dispatchPost  = "post"

	maxPayerContacts = 30
)

// PayerBudget says who pays one budget and how its invoice travels. An empty
// Payment means the office has not decided yet.
type PayerBudget struct {
	Payment     string  `json:"payment"`
	RecipientID *string `json:"recipientId"`
	Dispatch    string  `json:"dispatch"`
}

// optionalDays tells a payment term that was left out (keep it) from null
// (take the tenant's).
type optionalDays struct {
	sent bool
	days *int
}

func (o *optionalDays) UnmarshalJSON(data []byte) error {
	o.sent = true
	return json.Unmarshal(data, &o.days)
}

// PayerContact is a person at the payer. At most one is the main contact.
type PayerContact struct {
	Name           string `json:"name"`
	Responsibility string `json:"responsibility"`
	Phone          string `json:"phone"`
	Email          string `json:"email"`
	Notes          string `json:"notes"`
	Main           bool   `json:"main"`
}

// PayerDetail is a payer with what only the office sees.
type PayerDetail struct {
	Payer
	Notes string `json:"notes"`
	// PaymentTermDays is the payer's own payment term; nil means the tenant's.
	PaymentTermDays *int                   `json:"paymentTermDays"`
	Contacts        []PayerContact         `json:"contacts"`
	Budgets         map[string]PayerBudget `json:"budgets"`
}

func newPayerDetail() PayerDetail {
	p := PayerDetail{Payer: Payer{Active: true}, Contacts: []PayerContact{}, Budgets: map[string]PayerBudget{}}
	for _, budget := range payerBudgets {
		p.Budgets[budget] = PayerBudget{Dispatch: dispatchPost}
	}
	return p
}

var payerDetailSelect = func() string {
	columns := ""
	for _, b := range payerBudgets {
		columns += fmt.Sprintf(", %[1]s_payment, %[1]s_recipient_id::text, %[1]s_dispatch", b)
	}
	return `SELECT id::text, name, type, ik_number, email, phone, street, zip, city, active,
		notes, payment_term_days, contacts::text` + columns + ` FROM payers`
}()

func scanPayerDetail(row pgx.Row) (PayerDetail, error) {
	p := newPayerDetail()
	var contacts string
	budgets := make([]PayerBudget, len(payerBudgets))
	dest := []any{&p.ID, &p.Name, &p.Type, &p.IKNumber, &p.Email, &p.Phone, &p.Street, &p.Zip, &p.City, &p.Active,
		&p.Notes, &p.PaymentTermDays, &contacts}
	for i := range budgets {
		dest = append(dest, &budgets[i].Payment, &budgets[i].RecipientID, &budgets[i].Dispatch)
	}
	if err := row.Scan(dest...); err != nil {
		return p, err
	}
	for i, budget := range payerBudgets {
		p.Budgets[budget] = budgets[i]
	}
	return p, json.Unmarshal([]byte(contacts), &p.Contacts)
}

func (s *Server) loadPayer(r *http.Request, id string) (PayerDetail, error) {
	return scanPayerDetail(s.q(r).QueryRow(r.Context(), payerDetailSelect+` WHERE tenant_id=$1 AND id=$2`,
		claimsFrom(r.Context()).TenantID, id))
}

// apply puts a request over the payer. Contacts, budgets and notes a client
// does not send stay as they are.
func (p *PayerDetail) apply(req payerRequest) {
	for _, field := range []struct {
		to   *string
		from string
	}{{&p.Name, req.Name}, {&p.Type, req.Type}, {&p.IKNumber, req.IKNumber}, {&p.Email, req.Email},
		{&p.Phone, req.Phone}, {&p.Street, req.Street}, {&p.Zip, req.Zip}, {&p.City, req.City}} {
		*field.to = strings.TrimSpace(field.from)
	}
	if req.Active != nil {
		p.Active = *req.Active
	}
	if req.Notes != nil {
		p.Notes = strings.TrimSpace(*req.Notes)
	}
	if req.PaymentTermDays.sent {
		p.PaymentTermDays = req.PaymentTermDays.days
	}
	if req.Contacts != nil {
		p.Contacts = make([]PayerContact, 0, len(*req.Contacts))
		for _, c := range *req.Contacts {
			p.Contacts = append(p.Contacts, PayerContact{
				Name: strings.TrimSpace(c.Name), Responsibility: strings.TrimSpace(c.Responsibility),
				Phone: strings.TrimSpace(c.Phone), Email: strings.TrimSpace(c.Email),
				Notes: strings.TrimSpace(c.Notes), Main: c.Main,
			})
		}
	}
	for budget, choice := range req.Budgets {
		if choice.Dispatch == "" {
			choice.Dispatch = dispatchPost
		}
		if choice.Payment != paidByOther {
			choice.RecipientID = nil
		}
		p.Budgets[budget] = choice
	}
	p.presetBudgets()
}

// presetBudgets lets a Pflegekasse pay every budget the office has not decided.
func (p *PayerDetail) presetBudgets() {
	if p.Type != "pflegekasse" {
		return
	}
	for budget, choice := range p.Budgets {
		if choice.Payment == "" {
			choice.Payment = paidBySelf
			p.Budgets[budget] = choice
		}
	}
}

// payerErrors validates the payer about to be stored; before is the stored one,
// or an empty one for a new payer. chosen lists the budgets of the request:
// whoever sends a budget has to decide it.
func (s *Server) payerErrors(r *http.Request, p, before PayerDetail, chosen map[string]PayerBudget) (fieldErrors, error) {
	errs := validatePayer(p.Payer, before.IKNumber)
	errs.ensure(validPaymentTerm(p.PaymentTermDays), "paymentTermDays", "out_of_range")
	mains := 0
	errs.ensure(len(p.Contacts) <= maxPayerContacts, "contacts", "out_of_range")
	for i, contact := range p.Contacts {
		field := fmt.Sprintf("contacts[%d].", i)
		errs.require(field+"name", contact.Name)
		errs.email(field+"email", contact.Email)
		if contact.Main {
			mains++
		}
	}
	errs.ensure(mains <= 1, "contacts", "invalid")
	for budget := range chosen {
		if !slices.Contains(payerBudgets, budget) {
			errs.add("budgets."+budget, "invalid")
		}
	}
	for _, budget := range payerBudgets {
		choice, field := p.Budgets[budget], "budgets."+budget+"."
		if _, sent := chosen[budget]; sent {
			errs.require(field+"payment", choice.Payment)
		}
		errs.ensure(choice.Dispatch == dispatchEmail || choice.Dispatch == dispatchPost, field+"dispatch", "invalid")
		switch choice.Payment {
		case "", paidByNone:
		case paidBySelf:
			errs.ensure(choice.Dispatch != dispatchEmail || p.Email != "", "email", "email_missing")
		case paidByOther:
			if err := s.checkPayerRecipient(r, errs, field, choice, before.Budgets[budget], p.ID); err != nil {
				return nil, err
			}
		default:
			errs.add(field+"payment", "invalid")
		}
	}
	if p.Email == "" && before.Email != "" {
		// Another payer may send invoices here by e-mail.
		used, err := s.payerIsRecipient(r, p.ID, dispatchEmail)
		if err != nil {
			return nil, err
		}
		errs.ensure(!used, "email", "email_missing")
	}
	return errs, nil
}

func (s *Server) checkPayerRecipient(r *http.Request, errs fieldErrors, field string, choice, before PayerBudget, self string) error {
	id := derefString(choice.RecipientID)
	if id == "" {
		errs.add(field+"recipientId", "required")
		return nil
	}
	if !mustUUID(id) || id == self {
		errs.add(field+"recipientId", "invalid")
		return nil
	}
	var active bool
	var email string
	// The lock keeps the recipient and its address until this payer is stored.
	err := s.q(r).QueryRow(r.Context(), `SELECT active, email FROM payers WHERE tenant_id=$1 AND id=$2 FOR SHARE`,
		claimsFrom(r.Context()).TenantID, id).Scan(&active, &email)
	if errors.Is(err, pgx.ErrNoRows) {
		errs.add(field+"recipientId", "unknown_reference")
		return nil
	}
	if err != nil {
		return err
	}
	switch {
	case !active && id != derefString(before.RecipientID):
		errs.add(field+"recipientId", "inactive")
	case choice.Dispatch == dispatchEmail && email == "":
		errs.add(field+"dispatch", "email_missing")
	}
	return nil
}

// payerIsRecipient reports whether another payer sends a budget's invoices to
// the payer, by the given way or, without one, by any.
func (s *Server) payerIsRecipient(r *http.Request, id, dispatch string) (bool, error) {
	conditions := make([]string, 0, len(payerBudgets))
	for _, budget := range payerBudgets {
		conditions = append(conditions, fmt.Sprintf(`(%[1]s_recipient_id=$2 AND ($3='' OR %[1]s_dispatch=$3))`, budget))
	}
	var used bool
	err := s.q(r).QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM payers WHERE tenant_id=$1 AND (`+
		strings.Join(conditions, " OR ")+`))`, claimsFrom(r.Context()).TenantID, id, dispatch).Scan(&used)
	return used, err
}

// storePayer inserts a payer without an ID and updates one with an ID.
func (s *Server) storePayer(r *http.Request, p PayerDetail) (string, error) {
	contacts, err := json.Marshal(p.Contacts)
	if err != nil {
		return "", err
	}
	columns := []string{"name", "type", "ik_number", "email", "phone", "street", "zip", "city", "active", "notes", "payment_term_days", "contacts"}
	args := []any{claimsFrom(r.Context()).TenantID, p.Name, p.Type, p.IKNumber, p.Email, p.Phone, p.Street, p.Zip, p.City,
		p.Active, p.Notes, p.PaymentTermDays, string(contacts)}
	for _, budget := range payerBudgets {
		choice := p.Budgets[budget]
		columns = append(columns, budget+"_payment", budget+"_recipient_id", budget+"_dispatch")
		args = append(args, choice.Payment, choice.RecipientID, choice.Dispatch)
	}
	values := make([]string, len(columns))
	for i := range columns {
		values[i] = fmt.Sprintf("$%d", i+2)
	}
	list, params := strings.Join(columns, ", "), strings.Join(values, ", ")
	statement := `INSERT INTO payers (tenant_id, ` + list + `) VALUES ($1, ` + params + `) RETURNING id::text`
	if p.ID != "" {
		args = append(args, p.ID)
		statement = fmt.Sprintf(`UPDATE payers SET (%s) = ROW(%s) WHERE tenant_id=$1 AND id=$%d RETURNING id::text`, list, params, len(args))
	}
	var id string
	err = s.q(r).QueryRow(r.Context(), statement, args...).Scan(&id)
	return id, err
}
