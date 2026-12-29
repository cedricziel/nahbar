package api

import (
	"context"
	"net/http"
	"strings"
	"time"

	"matthias/api/internal/auth"
)

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	device
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := decode(r, &req); err != nil || req.Email == "" || req.Password == "" {
		fail(w, http.StatusBadRequest, "email and password are required")
		return
	}
	claims, failure := s.checkCredentials(r, req.Email, req.Password)
	if failure == nil {
		claims.DeviceID, failure = s.admitDevice(r.Context(), claims, req.normalized())
	}
	if failure != nil {
		if failure.status == http.StatusTooManyRequests {
			// The message must stay a literal: it is the key of the German text.
			failRateLimited(w, failure.retry, "too many failed login attempts, try again later")
		} else {
			fail(w, failure.status, failure.message)
		}
		return
	}
	noteCaller(r.Context(), claims)
	s.writeSession(w, claims)
}

// loginFailure says why a credential check was refused. retry is set for 429.
type loginFailure struct {
	status  int
	message string
	retry   time.Duration
}

// checkCredentials is the password check shared by the app's login and the
// OAuth authorization page: failed-login budgets, blocked and departed users,
// and the password hash comparison.
func (s *Server) checkCredentials(r *http.Request, email, password string) (*Caller, *loginFailure) {
	// Both budgets are reserved before the password check so parallel requests
	// cannot overshoot them; a successful login refunds the address slot. The
	// address comes from clientIP, which only trusts CLIENT_IP_HEADER when the
	// operator configured it; the email is normalised so case tricks do not
	// create fresh counters.
	ipKey := "ip:" + s.clientIP(r).String()
	emailKey := "email:" + strings.ToLower(strings.TrimSpace(email))
	refundIP, retry, ok := s.loginFailures.Take(ipKey)
	if ok {
		_, retry, ok = s.loginFailures.Take(emailKey)
		if !ok {
			refundIP()
		}
	}
	if !ok {
		return nil, &loginFailure{status: http.StatusTooManyRequests, message: "too many failed login attempts, try again later", retry: retry}
	}

	var (
		claims auth.Claims
		hash   *string
	)
	err := s.db.QueryRow(r.Context(), `
		SELECT user_id::text, tenant_id::text, tenant_name, name, email, team,
		       employee_id, client_id, password_hash, token_version
		FROM lookup_login_roles($1)`, email).
		Scan(&claims.UserID, &claims.TenantID, &claims.TenantName, &claims.Name, &claims.Email,
			&claims.Team, &claims.EmployeeID, &claims.ClientID, &hash, &claims.TokenVersion)
	if err != nil || hash == nil || !auth.CheckPassword(*hash, password) {
		return nil, &loginFailure{status: http.StatusUnauthorized, message: "invalid credentials"}
	}
	// Only this request's address slot is refunded: clearing the address counter
	// would let an attacker with one valid login erase the failures of their guesses.
	refundIP()
	s.loginFailures.Reset(emailKey)
	caller, ok := s.loadCaller(r.Context(), claims)
	if !ok {
		return nil, &loginFailure{status: http.StatusUnauthorized, message: "invalid credentials"}
	}
	return caller, nil
}

// writeSession answers with a fresh token for the caller and the matching user.
func (s *Server) writeSession(w http.ResponseWriter, c *Caller) {
	token, err := auth.NewToken(s.cfg.JWTSecret, c.Claims, time.Duration(s.cfg.TokenTTLHours)*time.Hour)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not create token")
		return
	}
	writeJSON(w, http.StatusOK, LoginResponse{Token: token, User: userOf(c)})
}

func (s *Server) me(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, userOf(claimsFrom(r.Context())))
}

const tenantSelect = `
	SELECT id::text, name, slug, street, zip, city, phone, email, tax_id, ik_number,
	       logo_url, office_address, office_lat, office_lng,
	       account_holder, iban, bic, bank_name, invoice_footer, payment_term_days, payment_term_payer_days,
	       care_record_retention_years, billing_record_retention_years, chat_retention_months, device_approval,
	       full_time_weekly_hours::float8, vacation_carryover_cutoff_month, vacation_carryover_cutoff_day
	FROM tenants WHERE id = $1`

func (s *Server) loadTenant(r *http.Request, id string) (Tenant, error) {
	var t Tenant
	err := s.q(r).QueryRow(r.Context(), tenantSelect, id).
		Scan(&t.ID, &t.Name, &t.Slug, &t.Street, &t.Zip, &t.City, &t.Phone, &t.Email,
			&t.TaxID, &t.IKNumber, &t.LogoURL, &t.OfficeAddress, &t.OfficeLat, &t.OfficeLng,
			&t.AccountHolder, &t.IBAN, &t.BIC, &t.BankName, &t.InvoiceFooter, &t.PaymentTermDays, &t.PayerPaymentTermDays,
			&t.CareRecordRetentionYears, &t.BillingRecordRetentionYears, &t.ChatRetentionMonths, &t.DeviceApproval, &t.FullTimeWeeklyHours,
			&t.VacationCarryoverCutoffMonth, &t.VacationCarryoverCutoffDay)
	return t, err
}

func (s *Server) getTenant(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	t, err := s.loadTenant(r, c.TenantID)
	if err != nil {
		fail(w, http.StatusNotFound, "tenant not found")
		return
	}
	// Callers who may not read invoices must not learn the payee account either.
	if !can(c, "bankverbindung.lesen") {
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
		       bank_name=$6, invoice_footer=$7, payment_term_days=COALESCE($8, payment_term_days),
		       payment_term_payer_days=COALESCE($9, payment_term_payer_days)
		WHERE id=$10`,
		req.TaxID, req.IKNumber, req.AccountHolder, req.IBAN, req.BIC, req.BankName, req.InvoiceFooter, req.PaymentTermDays, req.PayerPaymentTermDays, c.TenantID); err != nil {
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
	s.env(r).audit(action, entity, entityID, before, after)
}

// auditAs records an action by c on q, for flows such as OAuth that have no
// request-scoped transaction or claims in the context. c.OAuthGrantID names the
// OAuth grant that acted, if any.
func (s *Server) auditAs(ctx context.Context, q Querier, c *Caller, action, entity, entityID string, before, after any) {
	actionEnv{Ctx: ctx, Q: q, Claims: c}.audit(action, entity, entityID, before, after)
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
