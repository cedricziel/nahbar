package api

import (
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"unicode/utf8"

	"matthias/api/internal/fieldcheck"
	"matthias/api/internal/pdf"
)

var (
	ibanShape = regexp.MustCompile(`^[A-Z]{2}[0-9]{2}[A-Z0-9]{11,30}$`)
	bicShape  = regexp.MustCompile(`^[A-Z]{4}[A-Z]{2}[A-Z0-9]{2}([A-Z0-9]{3})?$`)
)

const germanIBANLength = 22

// normalizeIBAN drops spaces and upper-cases, the form stored in the database.
func normalizeIBAN(s string) string {
	return strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(s), " ", ""))
}

// validIBAN checks the shape, the German length and the ISO 7064 mod-97 checksum.
func validIBAN(s string) bool {
	iban := normalizeIBAN(s)
	if !ibanShape.MatchString(iban) {
		return false
	}
	if strings.HasPrefix(iban, "DE") && len(iban) != germanIBANLength {
		return false
	}
	rearranged := iban[4:] + iban[:4]
	remainder := 0
	for _, c := range rearranged {
		if c >= 'A' {
			remainder = (remainder*100 + int(c-'A') + 10) % 97
		} else {
			remainder = (remainder*10 + int(c-'0')) % 97
		}
	}
	return remainder == 1
}

func validBIC(s string) bool {
	return bicShape.MatchString(strings.ToUpper(strings.TrimSpace(s)))
}

const (
	maxFooterRunes = 500
	maxNameRunes   = 100
	maxTaxIDRunes  = 30
)

// maxPaymentTermDays is the longest payment term a tenant can set.
const maxPaymentTermDays = 90

func validPaymentTerm(days *int) bool {
	return days == nil || (*days >= 0 && *days <= maxPaymentTermDays)
}

// paymentTermOf is the SQL for the days until an invoice to the payer is due:
// the payer's own term, else the tenant's term for payers. An invoice without a
// payer, or to a self-payer without an own term, takes the private one.
func paymentTermOf(tenantID, payerID string) string {
	return fmt.Sprintf(`(SELECT COALESCE(p.payment_term_days,
			CASE WHEN p.id IS NULL OR p.type='self_payer' THEN t.payment_term_days ELSE t.payment_term_payer_days END)
		FROM tenants t LEFT JOIN payers p ON p.tenant_id=t.id AND p.id=%s::uuid WHERE t.id=%s)::int`, payerID, tenantID)
}

// tenantBillingRequest is the editable part of the tenant: what appears in the
// invoice and dunning letter footer. Name and address are operator-managed.
type tenantBillingRequest struct {
	TaxID         string `json:"taxId"`
	IKNumber      string `json:"ikNumber"`
	AccountHolder string `json:"accountHolder"`
	IBAN          string `json:"iban"`
	BIC           string `json:"bic"`
	BankName      string `json:"bankName"`
	InvoiceFooter string `json:"invoiceFooter"`
	// PaymentTermDays counts for private invoices, PayerPaymentTermDays for
	// those to a payer. Both are left alone when omitted.
	PaymentTermDays      *int `json:"paymentTermDays"`
	PayerPaymentTermDays *int `json:"payerPaymentTermDays"`
}

func (req *tenantBillingRequest) normalize() {
	req.TaxID = strings.TrimSpace(req.TaxID)
	req.IKNumber = strings.TrimSpace(req.IKNumber)
	req.AccountHolder = strings.TrimSpace(req.AccountHolder)
	req.IBAN = normalizeIBAN(req.IBAN)
	req.BIC = strings.ToUpper(strings.TrimSpace(req.BIC))
	req.BankName = strings.TrimSpace(req.BankName)
	req.InvoiceFooter = strings.TrimSpace(req.InvoiceFooter)
}

func validateBilling(req tenantBillingRequest) fieldErrors {
	errs := fieldErrors{}
	errs.ensure(req.IKNumber == "" || fieldcheck.IK.MatchString(req.IKNumber), "ikNumber", "invalid")
	errs.ensure(req.IBAN == "" || validIBAN(req.IBAN), "iban", "invalid")
	errs.ensure(req.BIC == "" || validBIC(req.BIC), "bic", "invalid")
	if req.IBAN != "" {
		errs.require("accountHolder", req.AccountHolder)
	}
	errs.ensure(utf8.RuneCountInString(req.TaxID) <= maxTaxIDRunes, "taxId", "out_of_range")
	errs.ensure(utf8.RuneCountInString(req.AccountHolder) <= maxNameRunes, "accountHolder", "out_of_range")
	errs.ensure(utf8.RuneCountInString(req.BankName) <= maxNameRunes, "bankName", "out_of_range")
	errs.ensure(utf8.RuneCountInString(req.InvoiceFooter) <= maxFooterRunes, "invoiceFooter", "out_of_range")
	errs.ensure(validPaymentTerm(req.PaymentTermDays), "paymentTermDays", "out_of_range")
	errs.ensure(validPaymentTerm(req.PayerPaymentTermDays), "payerPaymentTermDays", "out_of_range")
	return errs
}

var billingMessages = map[string]map[string]string{
	"iban":                 {"invalid": "Die IBAN ist ungültig: Format oder Prüfsumme stimmt nicht."},
	"bic":                  {"invalid": "Die BIC ist ungültig (8 oder 11 Zeichen, z. B. COBADEFFXXX)."},
	"ikNumber":             {"invalid": "Die IK-Nummer besteht aus genau 9 Ziffern."},
	"accountHolder":        {"required": "Bitte den Kontoinhaber angeben.", "out_of_range": "Der Kontoinhaber darf höchstens 100 Zeichen lang sein."},
	"bankName":             {"out_of_range": "Der Bankname darf höchstens 100 Zeichen lang sein."},
	"paymentTermDays":      {"out_of_range": "Das Zahlungsziel liegt zwischen 0 und 90 Tagen."},
	"payerPaymentTermDays": {"out_of_range": "Das Zahlungsziel liegt zwischen 0 und 90 Tagen."},
	"taxId":                {"out_of_range": "Die Steuernummer darf höchstens 30 Zeichen lang sein."},
	"invoiceFooter":        {"out_of_range": "Der Fußtext darf höchstens 500 Zeichen lang sein."},
}

// failBillingValidation answers 422 with machine-readable codes per field and a
// German message per field for display.
func failBillingValidation(w http.ResponseWriter, fields fieldErrors) {
	messages := make(map[string]string, len(fields))
	for field, code := range fields {
		messages[field] = billingMessages[field][code]
	}
	writeGerman(w, http.StatusUnprocessableEntity, map[string]any{
		"error": "Die Rechnungsdaten sind unvollständig oder fehlerhaft.", "fields": fields, "messages": messages,
	})
}

// hasBankDetails reports whether an invoice may be issued: the PDF needs
// account holder and IBAN.
func hasBankDetails(holder, iban string) bool {
	return holder != "" && iban != ""
}

// refuseMissingInsuranceNumber is the 422 for an invoice to a payer whose
// client has no Versichertennummer; the payer could not assign the invoice.
func refuseMissingInsuranceNumber() *actionError {
	return &actionError{Status: http.StatusUnprocessableEntity, Body: map[string]any{
		"error": "Die Rechnung kann nicht ausgestellt werden: Für die Abrechnung mit der Pflegekasse fehlt die " +
			"Versichertennummer. Bitte im Kundenstamm ergänzen.",
		"reason": "insurance_number_missing",
		"fields": fieldErrors{"insuranceNumber": "required"},
	}}
}

// refuseMissingBankDetails is the 422 with a German message and a reason the app
// can react to; there is no field map so clients show the message as is.
func refuseMissingBankDetails() *actionError {
	return &actionError{Status: http.StatusUnprocessableEntity, Body: map[string]any{
		"error": "Die Rechnung kann nicht ausgestellt werden: Die Bankverbindung ist nicht hinterlegt. " +
			"Bitte Kontoinhaber und IBAN unter Einstellungen › Rechnungsdaten ergänzen.",
		"reason": "bank_details_missing",
	}}
}

// refuseBudgetExceeded is the 409 with a German message plus the total and the
// part the budget account covers in the service months, so the app can ask
// for confirmation and resend with overrideBudget.
func refuseBudgetExceeded(total, covered int) *actionError {
	return &actionError{Status: http.StatusConflict, Body: map[string]any{
		"error": fmt.Sprintf("Die Rechnung über %s übersteigt das verfügbare Budget der Leistungsmonate. Gedeckt sind %s. Bitte die Überschreitung mit Begründung freigeben.",
			centsText(total), centsText(covered)),
		"reason":      "budget_exceeded",
		"totalCents":  total,
		"budgetCents": covered,
	}}
}

// refuseUnsignedVisits is the 409 when an invoice bills visits without the
// client's signature, so the app can ask before resending with
// confirmUnsigned.
func refuseUnsignedVisits(n int) *actionError {
	return &actionError{Status: http.StatusConflict, Body: map[string]any{
		"error": pdf.Einsaetze(n) + " ohne Unterschrift der versicherten Person. " +
			"Die Pflegekasse kann die Erstattung ablehnen. Bitte bestätige, dass die Rechnung trotzdem ausgestellt werden soll.",
		"reason":        "unsigned_visits",
		"unsignedCount": n,
	}}
}

// assignmentCovers reports whether the Abtretungserklärung valid from
// validity[0] until validity[1] (nil: open on that side) covers the invoice
// period. All dates are YYYY-MM-DD.
func assignmentCovers(validity [2]*string, period [2]string) bool {
	return (validity[0] == nil || *validity[0] <= period[0]) && (validity[1] == nil || *validity[1] >= period[1])
}

func refuseAssignmentNotCovered(validity [2]*string) *actionError {
	span := "ab " + deDate(derefString(validity[0]))
	switch {
	case validity[0] == nil:
		span = "bis " + deDate(*validity[1])
	case validity[1] != nil:
		span += " bis " + deDate(*validity[1])
	}
	return &actionError{Status: http.StatusConflict, Body: map[string]any{
		"error": "Die Abtretungserklärung gilt nur " + span + " und deckt den Rechnungszeitraum nicht ab. " +
			"Bitte bestätigen, dass die Rechnung trotzdem an die Pflegekasse geht.",
		"reason":     "assignment_not_covered",
		"validFrom":  validity[0],
		"validUntil": validity[1],
	}}
}
