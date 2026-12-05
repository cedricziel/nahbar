package api

import (
	"net/http"
	"strings"
	"unicode/utf8"
)

// tenantProfileRequest is the tenant's master data on letters and invoices
// that the office may change. Slug, modules and office location are the
// operator's (cmd/tenant).
type tenantProfileRequest struct {
	Name   string `json:"name"`
	Street string `json:"street"`
	Zip    string `json:"zip"`
	City   string `json:"city"`
	Phone  string `json:"phone"`
	Email  string `json:"email"`
}

const maxProfileRunes = 200

func (req *tenantProfileRequest) normalize() {
	for _, v := range []*string{&req.Name, &req.Street, &req.Zip, &req.City, &req.Phone, &req.Email} {
		*v = strings.TrimSpace(*v)
	}
}

func (req tenantProfileRequest) validate() fieldErrors {
	errs := fieldErrors{}
	errs.require("name", req.Name)
	errs.zip("zip", req.Zip)
	errs.email("email", req.Email)
	for field, v := range map[string]string{"name": req.Name, "street": req.Street, "city": req.City, "phone": req.Phone, "email": req.Email} {
		errs.ensure(utf8.RuneCountInString(v) <= maxProfileRunes, field, "out_of_range")
	}
	return errs
}

func (s *Server) updateTenantProfile(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	var req tenantProfileRequest
	if err := decode(r, &req); err != nil {
		fail(w, http.StatusBadRequest, "invalid payload")
		return
	}
	req.normalize()
	if errs := req.validate(); len(errs) > 0 {
		failValidation(w, errs)
		return
	}
	if _, err := s.q(r).Exec(r.Context(), `
		UPDATE tenants SET name=$1, street=$2, zip=$3, city=$4, phone=$5, email=$6 WHERE id=$7`,
		req.Name, req.Street, req.Zip, req.City, req.Phone, req.Email, c.TenantID); err != nil {
		fail(w, http.StatusInternalServerError, "could not update tenant")
		return
	}
	t, err := s.loadTenant(r, c.TenantID)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not reload tenant")
		return
	}
	writeJSON(w, http.StatusOK, t)
}
