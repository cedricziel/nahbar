package api

import "net/http"

type datevSettings struct {
	ConsultantNumber int `json:"consultantNumber"`
	ClientNumber     int `json:"clientNumber"`
	RevenueAccount   int `json:"revenueAccount"`
	DebtorAccount    int `json:"debtorAccount"`
}

// validate mirrors the DATEV ranges: Beraternummer 1001–9999999, Mandant
// 1–99999, four-digit G/L accounts and five-digit debtor accounts.
func (d datevSettings) validate() string {
	switch {
	case d.ConsultantNumber < 1001 || d.ConsultantNumber > 9999999:
		return "consultantNumber must be between 1001 and 9999999"
	case d.ClientNumber < 1 || d.ClientNumber > 99999:
		return "clientNumber must be between 1 and 99999"
	case d.RevenueAccount < 1000 || d.RevenueAccount > 9999:
		return "revenueAccount must have four digits"
	case d.DebtorAccount < 10000 || d.DebtorAccount > 99999:
		return "debtorAccount must have five digits"
	}
	return ""
}

func (s *Server) loadDATEVSettings(r *http.Request, tenantID string) (datevSettings, error) {
	var d datevSettings
	err := s.q(r).QueryRow(r.Context(), `
		SELECT datev_consultant_number, datev_client_number, datev_revenue_account, datev_debtor_account
		FROM tenants WHERE id=$1`, tenantID).
		Scan(&d.ConsultantNumber, &d.ClientNumber, &d.RevenueAccount, &d.DebtorAccount)
	return d, err
}

func (s *Server) getDATEVSettings(w http.ResponseWriter, r *http.Request) {
	d, err := s.loadDATEVSettings(r, claimsFrom(r.Context()).TenantID)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load export settings")
		return
	}
	writeJSON(w, http.StatusOK, d)
}

func (s *Server) updateDATEVSettings(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	var req datevSettings
	if err := decode(r, &req); err != nil {
		fail(w, http.StatusBadRequest, "invalid payload")
		return
	}
	if msg := req.validate(); msg != "" {
		failWith(w, http.StatusBadRequest, msg, userMessages[msg])
		return
	}
	before, err := s.loadDATEVSettings(r, c.TenantID)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load export settings")
		return
	}
	if _, err := s.q(r).Exec(r.Context(), `
		UPDATE tenants SET datev_consultant_number=$1, datev_client_number=$2, datev_revenue_account=$3,
		       datev_debtor_account=$4
		WHERE id=$5`, req.ConsultantNumber, req.ClientNumber, req.RevenueAccount, req.DebtorAccount, c.TenantID); err != nil {
		fail(w, http.StatusInternalServerError, "could not save export settings")
		return
	}
	s.audit(r, "update", "datev_settings", c.TenantID, before, req)
	writeJSON(w, http.StatusOK, req)
}
