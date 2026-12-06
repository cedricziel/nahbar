package api

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"errors"
	"html/template"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"matthias/api/internal/auth"
	"matthias/api/internal/db"
)

const (
	authCodeTTL      = 60 * time.Second
	consentTicketTTL = 5 * time.Minute
	maxAuthzForm     = 64 << 10
	maxStateLen      = 512
	csrfCookieName   = "nahbar_oauth_csrf"
	// hostCookiePrefix pins a cookie to this exact host over https: browsers
	// accept it only if Secure, Path=/ and without a Domain.
	hostCookiePrefix = "__Host-"
)

// pkceValue is the shape of a base64url SHA-256 digest (RFC 7636 4.2 allows
// 43 to 128 unreserved characters).
var pkceValue = regexp.MustCompile(`^[A-Za-z0-9._~-]{43,128}$`)

type oauthClient struct {
	ID, Name     string
	RedirectURIs []string
	GrantTypes   []string
}

// authzRequest is an authorization request whose client and redirect URI
// passed validation, so errors may be sent to the redirect URI.
type authzRequest struct {
	Client      oauthClient
	RedirectURI string
	State       string
	Challenge   string
}

func (s *Server) loadOAuthClient(ctx context.Context, id string) (oauthClient, bool) {
	c := oauthClient{ID: id}
	if !mustUUID(id) {
		return c, false
	}
	err := s.db.QueryRow(ctx, `SELECT client_name, redirect_uris, grant_types FROM oauth_clients WHERE id=$1`, id).
		Scan(&c.Name, &c.RedirectURIs, &c.GrantTypes)
	return c, err == nil
}

// validateAuthz checks an authorization request in the order RFC 9700 requires:
// client and redirect URI first, with an error page and no redirect when they
// do not check out, then the remaining parameters, whose errors go to the
// verified redirect URI. It answers the request itself and returns false on
// any error.
func (s *Server) validateAuthz(w http.ResponseWriter, r *http.Request, values url.Values) (*authzRequest, bool) {
	client, ok := s.loadOAuthClient(r.Context(), values.Get("client_id"))
	if !ok {
		renderAuthError(w, http.StatusBadRequest, "Die Anwendung ist unbekannt.")
		return nil, false
	}
	redirectURI := values.Get("redirect_uri")
	if !slices.Contains(client.RedirectURIs, redirectURI) {
		renderAuthError(w, http.StatusBadRequest, "Die Weiterleitungsadresse ist für diese Anwendung nicht registriert.")
		return nil, false
	}
	req := &authzRequest{Client: client, RedirectURI: redirectURI, State: values.Get("state"), Challenge: values.Get("code_challenge")}
	if len(req.State) > maxStateLen {
		s.redirectAuthzError(w, r, req, "invalid_request", "state is too long")
		return nil, false
	}
	switch {
	case values.Get("response_type") != "code":
		s.redirectAuthzError(w, r, req, "unsupported_response_type", "only response_type=code is supported")
	case !pkceValue.MatchString(req.Challenge) || values.Get("code_challenge_method") != "S256":
		s.redirectAuthzError(w, r, req, "invalid_request", "PKCE with code_challenge_method=S256 is required")
	case slices.ContainsFunc(values["resource"], func(res string) bool { return !s.resourceMatches(res) }):
		s.redirectAuthzError(w, r, req, "invalid_target", "resource does not identify this MCP server")
	default:
		return req, true
	}
	return nil, false
}

// redirectAuthzError reports an error to the client's verified redirect URI.
func (s *Server) redirectAuthzError(w http.ResponseWriter, r *http.Request, req *authzRequest, code, description string) {
	s.redirectAuthz(w, r, req.RedirectURI, req.State, authzError(code, description))
}

func authzError(code, description string) map[string]string {
	return map[string]string{"error": code, "error_description": description}
}

// redirectAuthz answers with 303 to redirectURI plus params, state and the
// issuer (RFC 9207). The URI must be one the client registered.
func (s *Server) redirectAuthz(w http.ResponseWriter, r *http.Request, redirectURI, state string, params map[string]string) {
	u, err := url.Parse(redirectURI)
	if err != nil {
		renderAuthError(w, http.StatusBadRequest, "Die Weiterleitungsadresse ist ungültig.")
		return
	}
	q := u.Query()
	for k, v := range params {
		q.Set(k, v)
	}
	if state != "" {
		q.Set("state", state)
	}
	q.Set("iss", s.publicBase())
	u.RawQuery = q.Encode()
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Referrer-Policy", "no-referrer")
	http.Redirect(w, r, u.String(), http.StatusSeeOther)
}

// authorizeGet shows the login form for a valid authorization request.
func (s *Server) authorizeGet(w http.ResponseWriter, r *http.Request) {
	req, ok := s.validateAuthz(w, r, r.URL.Query())
	if !ok {
		return
	}
	s.renderLogin(w, http.StatusOK, req, r.URL.RawQuery, s.newCSRF(w), "", "")
}

// renderLogin shows the login form. The form posts back to the same query
// string, so the request is validated again on submission.
func (s *Server) renderLogin(w http.ResponseWriter, status int, req *authzRequest, rawQuery, csrf, email, message string) {
	renderAuthPage(w, status, "login", "", pageData{
		Title: "Anmelden", ClientName: req.Client.Name, RedirectHost: hostOf(req.RedirectURI), CSRF: csrf, Email: email, Error: message,
		LoginAction: template.URL("/oauth/authorize?" + rawQuery),
	})
}

// authorizeSubmit handles both form posts: the login step and the consent step.
func (s *Server) authorizeSubmit(w http.ResponseWriter, r *http.Request) {
	// Sec-Fetch-Site is sent by every current browser. A page of another site
	// must not drive this form even if it somehow had the cookie.
	if site := r.Header.Get("Sec-Fetch-Site"); site != "" && site != "same-origin" && site != "none" {
		renderAuthError(w, http.StatusForbidden, "Die Anfrage kam von einer fremden Seite und wurde abgelehnt.")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxAuthzForm)
	if err := r.ParseForm(); err != nil {
		renderAuthError(w, http.StatusBadRequest, "Die Anfrage ist ungültig.")
		return
	}
	form := r.PostForm
	cookie, err := r.Cookie(s.csrfCookieName())
	if err != nil || form.Get("csrf") == "" || subtle.ConstantTimeCompare([]byte(cookie.Value), []byte(form.Get("csrf"))) != 1 {
		renderAuthError(w, http.StatusBadRequest, "Die Sitzung ist abgelaufen oder ungültig.")
		return
	}
	switch form.Get("step") {
	case "login":
		s.loginStep(w, r, cookie.Value)
	case "consent":
		s.consentStep(w, r, form, cookie.Value)
	default:
		renderAuthError(w, http.StatusBadRequest, "Die Anfrage ist ungültig.")
	}
}

// loginStep verifies the Nahbar credentials with the same rules as the app's
// login and, on success, shows the consent page.
func (s *Server) loginStep(w http.ResponseWriter, r *http.Request, csrf string) {
	req, ok := s.validateAuthz(w, r, r.URL.Query())
	if !ok {
		return
	}
	email := strings.TrimSpace(r.PostForm.Get("email"))
	claims, failure := s.checkCredentials(r, email, r.PostForm.Get("password"))
	if failure == nil {
		noteCaller(r.Context(), claims)
		// This page cannot name a device, so staff of a tenant that requires
		// device approval cannot connect apps here.
		if _, refused := s.admitDevice(r.Context(), claims, device{}); refused != nil {
			s.renderLogin(w, http.StatusForbidden, req, r.URL.RawQuery, csrf, email,
				"Solange dein Betrieb Geräte freigeben muss, lassen sich hier keine externen Anwendungen verbinden.")
			return
		}
	}
	switch {
	case failure != nil && failure.status == http.StatusTooManyRequests:
		w.Header().Set("Retry-After", retryAfterSeconds(failure.retry))
		s.renderLogin(w, http.StatusTooManyRequests, req, r.URL.RawQuery, csrf, email, "Zu viele fehlgeschlagene Anmeldungen. Bitte versuche es später erneut.")
		return
	case failure != nil:
		s.renderLogin(w, http.StatusUnauthorized, req, r.URL.RawQuery, csrf, email, "E-Mail-Adresse oder Passwort stimmen nicht.")
		return
	case !s.oauthRoleAllowed(claims.roleKeyList()):
		s.renderLogin(w, http.StatusForbidden, req, r.URL.RawQuery, csrf, email, "Für deine Rolle ist die Verbindung externer Anwendungen nicht freigegeben.")
		return
	}
	ticket, err := s.signTicket(consentTicket{
		UserID: claims.UserID, TenantID: claims.TenantID, TokenVersion: claims.TokenVersion,
		ClientID: req.Client.ID, RedirectURI: req.RedirectURI, State: req.State, Challenge: req.Challenge, CSRF: csrf,
	})
	if err != nil {
		renderAuthError(w, http.StatusInternalServerError, "Die Anmeldung konnte nicht fortgesetzt werden.")
		return
	}
	u, _ := url.Parse(req.RedirectURI) // registered, so it parses
	renderAuthPage(w, http.StatusOK, "consent", u.Scheme+"://"+u.Host, pageData{
		Title: "Zugriff erlauben", ClientName: req.Client.Name, RedirectHost: u.Host,
		UserName: claims.Name, Email: claims.Email, TenantName: claims.TenantName, RoleLabel: claims.roleNames(),
		CSRF: csrf, Ticket: ticket,
	})
}

// consentStep turns a signed ticket and the user's decision into a grant and a
// one-time code, or into access_denied.
func (s *Server) consentStep(w http.ResponseWriter, r *http.Request, form url.Values, csrf string) {
	t, err := s.verifyTicket(form.Get("ticket"))
	if err != nil || subtle.ConstantTimeCompare([]byte(t.CSRF), []byte(csrf)) != 1 {
		renderAuthError(w, http.StatusBadRequest, staleSessionMessage)
		return
	}
	noteCaller(r.Context(), &Caller{Claims: auth.Claims{UserID: t.UserID, TenantID: t.TenantID}})
	client, ok := s.loadOAuthClient(r.Context(), t.ClientID)
	if !ok || !slices.Contains(client.RedirectURIs, t.RedirectURI) {
		renderAuthError(w, http.StatusBadRequest, "Die Anwendung ist nicht mehr registriert.")
		return
	}
	if form.Get("decision") != "allow" {
		s.redirectAuthz(w, r, t.RedirectURI, t.State, authzError("access_denied", "the user denied the request"))
		return
	}

	code, codeHash, err := newOpaqueToken(authCodePrefix)
	if err != nil {
		renderAuthError(w, http.StatusInternalServerError, "Der Zugriff konnte nicht erteilt werden.")
		return
	}
	err = s.withTenantTx(r.Context(), db.Actor{TenantID: t.TenantID, Channel: "app", UserID: t.UserID}, func(tx pgx.Tx) error {
		roleKeys, err := s.activeUserRoles(r.Context(), tx, t.UserID, &t.TokenVersion)
		if err != nil {
			return errConsentRefused
		}
		var grantID string
		// ticket_id is unique: a ticket that already made a grant makes no second one.
		if err := tx.QueryRow(r.Context(), `
			INSERT INTO oauth_grants (tenant_id, user_id, client_id, resource, ticket_id)
			VALUES ($1,$2,$3,$4,$5) RETURNING id::text`, t.TenantID, t.UserID, client.ID, s.mcpResource(), t.ID).Scan(&grantID); err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23505" {
				return errTicketUsed
			}
			return err
		}
		if _, err := tx.Exec(r.Context(), `
			INSERT INTO oauth_codes (tenant_id, grant_id, code_hash, redirect_uri, code_challenge, expires_at)
			VALUES ($1,$2,$3,$4,$5,$6)`, t.TenantID, grantID, codeHash, t.RedirectURI, t.Challenge, time.Now().Add(authCodeTTL)); err != nil {
			return err
		}
		if _, err := tx.Exec(r.Context(), `UPDATE oauth_clients SET last_used_at = now() WHERE id=$1`, client.ID); err != nil {
			return err
		}
		claims := oauthActor(t.UserID, t.TenantID, grantID, roleKeys)
		s.auditAs(r.Context(), tx, claims, "oauth.consent", "oauth_grant", grantID, nil,
			map[string]any{"clientId": client.ID, "clientName": client.Name, "redirectHost": hostOf(t.RedirectURI)})
		return nil
	})
	switch {
	case errors.Is(err, errTicketUsed):
		renderAuthError(w, http.StatusBadRequest, staleSessionMessage)
	case errors.Is(err, errConsentRefused):
		renderAuthError(w, http.StatusForbidden, "Dein Zugang ist nicht mehr berechtigt. Bitte melde dich erneut an.")
	case err != nil:
		renderAuthError(w, http.StatusInternalServerError, "Der Zugriff konnte nicht erteilt werden.")
	default:
		s.redirectAuthz(w, r, t.RedirectURI, t.State, map[string]string{"code": code})
	}
}

const staleSessionMessage = "Die Sitzung ist abgelaufen oder ungültig. Bitte melde dich erneut an."

// errConsentRefused ends the consent transaction when the user may no longer
// connect apps.
var errConsentRefused = errors.New("user may no longer connect apps")

// errTicketUsed ends the consent transaction when the ticket already made a grant.
var errTicketUsed = errors.New("consent ticket was already used")

// activeUserRoles returns the role keys of a user who may still sign in and
// connect apps. With tokenVersion set it also requires that the user's sessions
// were not revoked since: the consent ticket carries the version of the login.
func (s *Server) activeUserRoles(ctx context.Context, tx pgx.Tx, userID string, tokenVersion *int) ([]string, error) {
	var roleKeys []string
	err := tx.QueryRow(ctx, `
		SELECT ARRAY(SELECT ur.role_key FROM user_roles ur WHERE ur.user_id = u.id ORDER BY ur.role_key) FROM users u
		WHERE u.id = $1 AND ($2::int IS NULL OR u.token_version = $2)
		  AND session_token_version(u.id, u.tenant_id) IS NOT NULL`, userID, tokenVersion).Scan(&roleKeys)
	if err != nil {
		return nil, err
	}
	if !s.oauthRoleAllowed(roleKeys) {
		return nil, errors.New("role not allowed")
	}
	return roleKeys, nil
}

// oauthActor is the audit identity of an OAuth flow acting for a user.
func oauthActor(userID, tenantID, grantID string, roleKeys []string) *Caller {
	return &Caller{Claims: auth.Claims{UserID: userID, TenantID: tenantID, OAuthGrantID: grantID}, Roles: roleRefs(roleKeys)}
}

func hostOf(rawURL string) string {
	u, err := url.Parse(rawURL)
	if err != nil {
		return ""
	}
	return u.Host
}

func (s *Server) publicIsHTTPS() bool { return strings.HasPrefix(s.publicBase(), "https://") }

// csrfCookieName is the double-submit cookie's name: over https it carries
// the __Host- prefix, so a sibling subdomain cannot plant a value of its own;
// over local http, where browsers refuse that prefix, it stays plain.
func (s *Server) csrfCookieName() string {
	if s.publicIsHTTPS() {
		return hostCookiePrefix + csrfCookieName
	}
	return csrfCookieName
}

// newCSRF sets a fresh double-submit cookie and returns its value. The cookie
// is bound to this site (SameSite=Strict), invisible to scripts and, over
// HTTPS, never sent in clear (and, as __Host-, bound to this host and Path=/).
func (s *Server) newCSRF(w http.ResponseWriter) string {
	value, _ := randomURLToken(24)
	path := "/oauth/"
	if s.publicIsHTTPS() {
		path = "/"
	}
	http.SetCookie(w, &http.Cookie{
		Name: s.csrfCookieName(), Value: value, Path: path, MaxAge: int(consentTicketTTL.Seconds()) * 3,
		HttpOnly: true, SameSite: http.SameSiteStrictMode, Secure: s.publicIsHTTPS(),
	})
	return value
}

// consentTicket carries the authenticated user and the request through the
// consent page without server-side state. It is a signed JWT, so neither can
// be swapped, it is bound to the CSRF value of the browser that logged in, and
// its id (jti) is recorded on the grant it creates so it works once.
type consentTicket struct {
	UserID       string `json:"u"`
	TenantID     string `json:"t"`
	TokenVersion int    `json:"v"`
	ClientID     string `json:"c"`
	RedirectURI  string `json:"r"`
	State        string `json:"s,omitempty"`
	Challenge    string `json:"h"`
	CSRF         string `json:"f"`
	jwt.RegisteredClaims
}

// ticketKeyFor derives the ticket key from JWT_SECRET, so a ticket can never
// pass as a session JWT or the other way round.
func ticketKeyFor(secret string) []byte {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte("nahbar/oauth-consent-ticket/v1"))
	return mac.Sum(nil)
}

func (s *Server) signTicket(t consentTicket) (string, error) {
	id, err := randomURLToken(16)
	if err != nil {
		return "", err
	}
	t.ID = id
	t.ExpiresAt = jwt.NewNumericDate(time.Now().Add(consentTicketTTL))
	return jwt.NewWithClaims(jwt.SigningMethodHS256, t).SignedString(s.ticketKey)
}

func (s *Server) verifyTicket(ticket string) (consentTicket, error) {
	var t consentTicket
	_, err := jwt.ParseWithClaims(ticket, &t, func(*jwt.Token) (any, error) { return s.ticketKey, nil },
		jwt.WithValidMethods([]string{"HS256"}), jwt.WithExpirationRequired())
	return t, err
}
