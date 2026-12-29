package api

import (
	"time"

	"matthias/api/internal/pdf"
)

// renderInvoice renders the invoice PDF from the current data.
func (e actionEnv) renderInvoice(inv Invoice) ([]byte, error) {
	lines, err := e.invoiceLines(inv.ID)
	if err != nil {
		return nil, err
	}
	provider, rec, err := e.letterParties(inv)
	if err != nil {
		return nil, err
	}
	insured, err := e.insuredPerson(inv)
	if err != nil {
		return nil, err
	}
	basis, err := e.invoiceContractBasis(inv)
	if err != nil {
		return nil, err
	}
	docLines := make([]pdf.Line, 0, len(lines))
	for _, l := range lines {
		line := pdf.Line{
			Description:    l.Description,
			Hours:          float64(l.QuantityMinutes) / 60.0,
			UnitPriceCents: l.UnitPriceCents,
			AmountCents:    l.AmountCents,
		}
		if l.Quantity != nil {
			line.Flat, line.Visits = true, *l.Quantity
		}
		docLines = append(docLines, line)
	}
	invDate := ""
	if inv.IssuedAt != nil {
		invDate = deDay(*inv.IssuedAt)
	}
	due := ""
	if inv.DueDate != nil {
		due = deDate(*inv.DueDate)
	}
	return pdf.InvoicePDF(provider, rec, pdf.Invoice{
		Number: inv.Number, Status: inv.Status, Date: invDate, DueDate: due,
		PeriodStart: deDate(inv.PeriodStart), PeriodEnd: deDate(inv.PeriodEnd),
		Lines: docLines, TotalCents: inv.TotalCents, Note: inv.Notes, Insured: insured, ContractBasis: basis,
	})
}

// renderProof renders the Leistungsnachweis for the visits an invoice bills
// from the current data.
func (e actionEnv) renderProof(inv Invoice) ([]byte, error) {
	insured, _, err := e.clientInsured(inv.ClientID, inv.PeriodEnd)
	if err != nil {
		return nil, err
	}
	visits, err := e.proofVisits("v.invoice_id=$2", e.Claims.TenantID, inv.ID)
	if err != nil {
		return nil, err
	}
	provider, err := e.letterhead()
	if err != nil {
		return nil, err
	}
	from, _ := parseDate(inv.PeriodStart)
	to, _ := parseDate(inv.PeriodEnd)
	proof := pdf.ServiceProof{
		Insured:       insured,
		Period:        deDate(inv.PeriodStart) + " – " + deDate(inv.PeriodEnd),
		InvoiceNumber: inv.Number,
		Visits:        visits,
		From:          from,
		To:            to,
	}
	payerID := ""
	if inv.PayerID != nil {
		payerID = *inv.PayerID
	}
	if err := e.completeProof(&proof, inv.ClientID, payerID, from); err != nil {
		return nil, err
	}
	return pdf.ServiceProofPDF(provider, proof)
}

// letterParties loads the tenant letterhead and the addressee of an invoice:
// the payer when there is one, otherwise the client.
func (e actionEnv) letterParties(inv Invoice) (pdf.Provider, pdf.Recipient, error) {
	p, err := e.letterhead()
	if err != nil {
		return p, pdf.Recipient{}, err
	}
	rec := pdf.Recipient{Name: inv.ClientName}
	if inv.PayerID != nil && *inv.PayerID != "" {
		rec, err = e.payerRecipient(*inv.PayerID)
		return p, rec, err
	}
	_ = e.Q.QueryRow(e.Ctx, `SELECT street, zip, city FROM clients WHERE tenant_id=$1 AND id=$2`,
		e.Claims.TenantID, inv.ClientID).Scan(&rec.Street, &rec.Zip, &rec.City)
	return p, rec, nil
}

func (e actionEnv) payerRecipient(payerID string) (pdf.Recipient, error) {
	var rec pdf.Recipient
	err := e.Q.QueryRow(e.Ctx, `SELECT name, street, zip, city FROM payers WHERE tenant_id=$1 AND id=$2`,
		e.Claims.TenantID, payerID).Scan(&rec.Name, &rec.Street, &rec.Zip, &rec.City)
	return rec, err
}

func (e actionEnv) letterhead() (pdf.Provider, error) {
	var p pdf.Provider
	err := e.Q.QueryRow(e.Ctx, `
		SELECT name, street, zip, city, phone, email, tax_id, ik_number,
		       account_holder, iban, bic, bank_name, invoice_footer
		FROM tenants WHERE id=$1`, e.Claims.TenantID).
		Scan(&p.Name, &p.Street, &p.Zip, &p.City, &p.Phone, &p.Email, &p.TaxID, &p.IKNumber,
			&p.AccountHolder, &p.IBAN, &p.BIC, &p.BankName, &p.InvoiceFooter)
	return p, err
}

// billedPrivately says whether the invoice goes to the client herself: it has
// no payer, or its payer is the self-payer entry.
func (e actionEnv) billedPrivately(inv Invoice) (bool, error) {
	if inv.PayerID == nil || *inv.PayerID == "" {
		return true, nil
	}
	var kind string
	err := e.Q.QueryRow(e.Ctx, `SELECT type FROM payers WHERE tenant_id=$1 AND id=$2`, e.Claims.TenantID, *inv.PayerID).Scan(&kind)
	return kind == "self_payer", err
}

// invoiceContractBasis is the Vertragsgrundlage of an invoice, derived from
// its recipient and the services of the visits it bills. An invoice to a
// payer without visits (a credit note, whose visits were released) counts as
// § 45b.
func (e actionEnv) invoiceContractBasis(inv Invoice) ([]string, error) {
	private, err := e.billedPrivately(inv)
	if err != nil || private {
		return pdf.ContractBasis(private, nil), err
	}
	rows, err := e.Q.Query(e.Ctx, `
		SELECT DISTINCT s.category FROM visits v JOIN service_types s ON s.id=v.service_type_id
		WHERE v.tenant_id=$1 AND v.invoice_id=$2`, e.Claims.TenantID, inv.ID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var categories []string
	for rows.Next() {
		var c string
		if err := rows.Scan(&c); err != nil {
			return nil, err
		}
		categories = append(categories, c)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(categories) == 0 {
		categories = []string{"entlastung"}
	}
	return pdf.ContractBasis(false, categories), nil
}

// insuredPerson identifies the client on an invoice to a payer, which bills
// on the client's behalf; private invoices have none.
func (e actionEnv) insuredPerson(inv Invoice) (*pdf.Insured, error) {
	if private, err := e.billedPrivately(inv); err != nil || private {
		return nil, err
	}
	p, _, err := e.clientInsured(inv.ClientID, inv.PeriodEnd)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

// clientInsured loads the client as insured person, with the name of the
// payer on file (empty for self-payers) and the care level of day, or today's
// when the history starts later.
func (e actionEnv) clientInsured(clientID, day string) (pdf.Insured, string, error) {
	var (
		p     pdf.Insured
		born  time.Time
		payer string
	)
	err := e.Q.QueryRow(e.Ctx, `
		SELECT c.first_name || ' ' || c.last_name, c.birth_date, c.insurance_number,
		       COALESCE((SELECT l.care_level FROM client_care_level_on(c.id, nullif($3, '')::date) l),
		                (SELECT l.care_level FROM client_care_level_on(c.id, CURRENT_DATE) l), 0), COALESCE(p.name,'')
		FROM clients c LEFT JOIN payers p ON p.id=c.payer_id
		WHERE c.tenant_id=$1 AND c.id=$2`, e.Claims.TenantID, clientID, day).
		Scan(&p.Name, &born, &p.InsuranceNumber, &p.CareLevel, &payer)
	p.BirthDate = deDay(born)
	return p, payer, err
}
