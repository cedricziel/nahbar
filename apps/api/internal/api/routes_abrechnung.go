package api

func (s *Server) abrechnungRoutes(m moduleRouter) {
	m.get("/invoices", "rechnungen.lesen", s.listInvoices)
	m.post("/invoices/generate", "rechnungen.erstellen", s.generateInvoice)
	m.get("/invoices/billable", "rechnungen.erstellen", s.billablePreview)
	m.get("/invoices/billing-run", "rechnungen.erstellen", s.billingRunPreview)
	m.post("/invoices/billing-run", "rechnungen.ausstellen", s.runBilling)
	m.get("/invoices/billing-run/bundle", "rechnungen.erstellen", s.billingBundle)
	m.get("/clients/{id}/carryovers", "zahlungen.erfassen", s.listCarryovers)
	m.get("/clients/{id}/addon-prices", "rechnungen.lesen", s.listClientAddonPrices)
	m.post("/clients/{id}/addon-prices", "kundenpreise.festlegen", s.createClientAddonPrice)
	m.put("/clients/{id}/addon-prices/{priceId}", "kundenpreise.festlegen", s.updateClientAddonPrice)
	m.delete("/clients/{id}/addon-prices/{priceId}", "kundenpreise.festlegen", s.deleteClientAddonPrice)
	m.get("/invoices/{id}", "rechnungen.lesen", s.getInvoice)
	m.get("/invoices/{id}/pdf", "rechnungen.lesen", s.invoicePDF)
	m.get("/invoices/{id}/proof.pdf", "rechnungen.lesen", s.invoiceProofPDF)
	m.post("/invoices/{id}/issue", "rechnungen.ausstellen", s.issueInvoice)
	m.post("/invoices/{id}/pay", "zahlungen.erfassen", s.payInvoice)
	m.post("/invoices/{id}/payments", "zahlungen.erfassen", s.bookPayment)
	m.delete("/invoices/{id}/payments/{paymentId}", "zahlungen.erfassen", s.deletePayment)
	m.put("/invoices/{id}/due-date", "zahlungen.erfassen", s.setDueDate)
	m.post("/invoices/{id}/cancel", "rechnungen.stornieren", s.cancelInvoice)
}
