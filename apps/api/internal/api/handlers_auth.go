package api

import (
	"encoding/json"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	"matthias/api/internal/auth"
)

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := decode(r, &req); err != nil || req.Email == "" || req.Password == "" {
		fail(w, http.StatusBadRequest, "email and password are required")
		return
	}

	// Both budgets are reserved before the password check so parallel requests
	// cannot overshoot them; a successful login refunds the address slot. The
	// address comes from clientIP, which only trusts CLIENT_IP_HEADER when the
	// operator configured it; the email is normalised so case tricks do not
	// create fresh counters.
	ipKey := "ip:" + s.clientIP(r).String()
	emailKey := "email:" + strings.ToLower(strings.TrimSpace(req.Email))
	refundIP, retry, ok := s.loginFailures.Take(ipKey)
	if ok {
		_, retry, ok = s.loginFailures.Take(emailKey)
		if !ok {
			refundIP()
		}
	}
	if !ok {
		w.Header().Set("Retry-After", strconv.Itoa(int(math.Ceil(retry.Seconds()))))
		fail(w, http.StatusTooManyRequests, "too many failed login attempts, try again later")
		return
	}

	var (
		userID, tenantID, tenantName, name, email, role, team, employeeID, clientID, hash string
	)
	err := s.db.QueryRow(r.Context(), `
		SELECT u.id::text, u.tenant_id::text, t.name, u.name, u.email, u.role, u.team,
		       COALESCE(u.employee_id::text,''), COALESCE(u.client_id::text,''), u.password_hash
		FROM users u JOIN tenants t ON t.id = u.tenant_id
		WHERE lower(u.email) = lower($1) AND u.active = true
		ORDER BY u.created_at LIMIT 1`, req.Email).
		Scan(&userID, &tenantID, &tenantName, &name, &email, &role, &team, &employeeID, &clientID, &hash)
	if err != nil || !auth.CheckPassword(hash, req.Password) {
		fail(w, http.StatusUnauthorized, "invalid credentials")
		return
	}
	// Only this request's address slot is refunded: clearing the address counter
	// would let an attacker with one valid login erase the failures of their guesses.
	refundIP()
	s.loginFailures.Reset(emailKey)

	claims := auth.Claims{
		UserID: userID, TenantID: tenantID, TenantName: tenantName,
		Name: name, Email: email, Role: role, Team: team,
		EmployeeID: employeeID, ClientID: clientID,
	}
	token, err := auth.NewToken(s.cfg.JWTSecret, claims, time.Duration(s.cfg.TokenTTLHours)*time.Hour)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not create token")
		return
	}

	user := User{
		ID: userID, TenantID: tenantID, TenantName: tenantName, Name: name,
		Email: email, Role: role, Team: team,
	}
	if employeeID != "" {
		user.EmployeeID = &employeeID
	}
	if clientID != "" {
		user.ClientID = &clientID
	}
	writeJSON(w, http.StatusOK, LoginResponse{Token: token, User: user})
}

func (s *Server) me(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	user := User{
		ID: c.UserID, TenantID: c.TenantID, TenantName: c.TenantName, Name: c.Name,
		Email: c.Email, Role: c.Role, Team: c.Team,
	}
	if c.EmployeeID != "" {
		user.EmployeeID = &c.EmployeeID
	}
	if c.ClientID != "" {
		user.ClientID = &c.ClientID
	}
	writeJSON(w, http.StatusOK, user)
}

const tenantSelect = `
	SELECT id::text, name, slug, street, zip, city, phone, email, tax_id, ik_number,
	       logo_url, office_address, office_lat, office_lng,
	       account_holder, iban, bic, bank_name, invoice_footer
	FROM tenants WHERE id = $1`

func (s *Server) loadTenant(r *http.Request, id string) (Tenant, error) {
	var t Tenant
	err := s.q(r).QueryRow(r.Context(), tenantSelect, id).
		Scan(&t.ID, &t.Name, &t.Slug, &t.Street, &t.Zip, &t.City, &t.Phone, &t.Email,
			&t.TaxID, &t.IKNumber, &t.LogoURL, &t.OfficeAddress, &t.OfficeLat, &t.OfficeLng,
			&t.AccountHolder, &t.IBAN, &t.BIC, &t.BankName, &t.InvoiceFooter)
	return t, err
}

func (s *Server) getTenant(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	t, err := s.loadTenant(r, c.TenantID)
	if err != nil {
		fail(w, http.StatusNotFound, "tenant not found")
		return
	}
	// Roles that may not read invoices must not learn the payee account either.
	if !isBillingRole(c.Role) && c.Role != "client" {
		t.AccountHolder, t.IBAN, t.BIC, t.BankName = "", "", "", ""
	}
	writeJSON(w, http.StatusOK, t)
}

func (s *Server) updateTenant(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	var req tenantBillingRequest
	if err := decode(r, &req); err != nil {
		fail(w, http.StatusBadRequest, "invalid payload")
		return
	}
	req.normalize()
	if errs := validateBilling(req); len(errs) > 0 {
		failBillingValidation(w, errs)
		return
	}
	before, err := s.loadTenant(r, c.TenantID)
	if err != nil {
		fail(w, http.StatusNotFound, "tenant not found")
		return
	}
	if _, err := s.q(r).Exec(r.Context(), `
		UPDATE tenants SET tax_id=$1, ik_number=$2, account_holder=$3, iban=$4, bic=$5,
		       bank_name=$6, invoice_footer=$7
		WHERE id=$8`,
		req.TaxID, req.IKNumber, req.AccountHolder, req.IBAN, req.BIC, req.BankName, req.InvoiceFooter, c.TenantID); err != nil {
		fail(w, http.StatusInternalServerError, "could not update tenant")
		return
	}
	after, err := s.loadTenant(r, c.TenantID)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not reload tenant")
		return
	}
	s.audit(r, "update", "tenant", c.TenantID, before, after)
	writeJSON(w, http.StatusOK, after)
}

func (s *Server) audit(r *http.Request, action, entity, entityID string, before, after any) {
	c := claimsFrom(r.Context())
	if c == nil {
		return
	}
	b, _ := json.Marshal(before)
	a, _ := json.Marshal(after)
	_, _ = s.q(r).Exec(r.Context(), `
		INSERT INTO audit_log (tenant_id, user_id, action, entity, entity_id, before, after)
		VALUES ($1,$2,$3,$4,$5,$6,$7)`,
		c.TenantID, c.UserID, action, entity, nilIfEmpty(entityID), nullJSON(b), nullJSON(a))
}

func nullJSON(b []byte) any {
	if len(b) == 0 || string(b) == "null" {
		return nil
	}
	return string(b)
}

func nilIfEmpty(s string) any {
	if s == "" {
		return nil
	}
	return s
}
