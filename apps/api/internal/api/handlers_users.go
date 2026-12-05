package api

import (
	"crypto/rand"
	"encoding/base64"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
)

// passwordLinkTTL is how long an invitation or reset link stays valid.
const passwordLinkTTL = 72 * time.Hour

var staffRoles = []string{"office", "pdl", "teamlead", "field"}

// managedRoleKeys are the roles a holder of each role may grant and manage;
// pdl gets nothing higher, which would let it take over an account with more
// rights. Phase 3 replaces this with the subset rule.
var managedRoleKeys = map[string][]string{
	"buero": {"buero", "pdl", "teamleitung", "betreuungskraft", "kunde"},
	"pdl":   {"teamleitung", "betreuungskraft", "kunde"},
}

// mayManage reports whether actor may grant the legacy role or manage a login
// that has it.
func mayManage(actor *Caller, role string) bool {
	key := systemRoleByLegacy[role].Key
	return slices.ContainsFunc(actor.Roles, func(r RoleRef) bool { return slices.Contains(managedRoleKeys[r.Key], key) })
}

type UserAccount struct {
	ID          string     `json:"id"`
	Email       string     `json:"email"`
	Name        string     `json:"name"`
	Role        string     `json:"role"`
	Team        string     `json:"team"`
	EmployeeID  *string    `json:"employeeId"`
	ClientID    *string    `json:"clientId"`
	Active      bool       `json:"active"`
	HasPassword bool       `json:"hasPassword"`
	LinkExpires *time.Time `json:"linkExpiresAt"`
	CreatedAt   time.Time  `json:"createdAt"`
	// Manageable tells the caller whether they may change this login.
	Manageable bool `json:"manageable"`
}

type PasswordLink struct {
	Token     string    `json:"token"`
	Purpose   string    `json:"purpose"`
	ExpiresAt time.Time `json:"expiresAt"`
}

const userAccountSelect = `
	SELECT u.id::text, u.email, u.name, u.role, u.team, u.employee_id::text, u.client_id::text,
	       u.active, u.password_hash IS NOT NULL, u.created_at,
	       (SELECT max(pt.expires_at) FROM password_tokens pt
	        WHERE pt.user_id = u.id AND pt.used_at IS NULL AND pt.expires_at > now())
	FROM users u`

func scanUserAccount(row pgx.Row, actor *Caller) (UserAccount, error) {
	var u UserAccount
	err := row.Scan(&u.ID, &u.Email, &u.Name, &u.Role, &u.Team, &u.EmployeeID, &u.ClientID,
		&u.Active, &u.HasPassword, &u.CreatedAt, &u.LinkExpires)
	u.Manageable = u.ID != actor.UserID && mayManage(actor, u.Role)
	return u, err
}

// loadUser reads one login of the caller's tenant as the caller sees it.
func (s *Server) loadUser(r *http.Request, id string) (UserAccount, error) {
	c := claimsFrom(r.Context())
	return scanUserAccount(s.q(r).QueryRow(r.Context(), userAccountSelect+` WHERE u.id=$1`, id), c)
}

func (s *Server) listUsers(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	rows, err := s.q(r).Query(r.Context(), userAccountSelect+` WHERE u.tenant_id=$1 ORDER BY lower(u.name), u.id`, c.TenantID)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load users")
		return
	}
	defer rows.Close()
	items := []UserAccount{}
	for rows.Next() {
		u, err := scanUserAccount(rows, c)
		if err != nil {
			fail(w, http.StatusInternalServerError, "could not read user")
			return
		}
		items = append(items, u)
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "total": len(items)})
}

type createUserRequest struct {
	Email      string `json:"email"`
	Role       string `json:"role"`
	EmployeeID string `json:"employeeId"`
	ClientID   string `json:"clientId"`
}

// createUser adds a login without a password and returns its invitation link.
func (s *Server) createUser(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	var req createUserRequest
	if err := decode(r, &req); err != nil {
		fail(w, http.StatusBadRequest, "invalid payload")
		return
	}
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	isClient := req.Role == "client"
	f := fieldErrors{}
	f.require("email", req.Email)
	f.email("email", req.Email)
	f.ensure(isClient || slices.Contains(staffRoles, req.Role), "role", "invalid")
	// Client logins link a client, staff logins an employee, never both.
	f.ensure(isClient == (req.ClientID != ""), "clientId", "invalid")
	f.ensure(isClient != (req.EmployeeID != ""), "employeeId", "invalid")
	if len(f) > 0 {
		failValidation(w, f)
		return
	}
	if !mayManage(c, req.Role) {
		fail(w, http.StatusForbidden, "you may not grant this role")
		return
	}

	// RLS hides other tenants' records, so a foreign ID is simply not found.
	var name, team string
	var linked bool
	var err error
	linkField := "employeeId"
	if isClient {
		linkField = "clientId"
		err = s.q(r).QueryRow(r.Context(), `
			SELECT first_name || ' ' || last_name, '', EXISTS (SELECT 1 FROM users WHERE client_id = c.id)
			FROM clients c WHERE c.id = $1`, req.ClientID).Scan(&name, &team, &linked)
	} else {
		err = s.q(r).QueryRow(r.Context(), `
			SELECT first_name || ' ' || last_name, team, EXISTS (SELECT 1 FROM users WHERE employee_id = e.id)
			FROM employees e WHERE e.id = $1`, req.EmployeeID).Scan(&name, &team, &linked)
	}
	if err != nil {
		failValidation(w, fieldErrors{linkField: "unknown_reference"})
		return
	}
	if linked {
		failConflict(w, linkField, "duplicate")
		return
	}

	var id string
	err = s.q(r).QueryRow(r.Context(), `
		INSERT INTO users (tenant_id, email, name, role, team, employee_id, client_id)
		VALUES ($1, $2, $3, $4, $5, NULLIF($6,'')::uuid, NULLIF($7,'')::uuid) RETURNING id::text`,
		c.TenantID, req.Email, name, req.Role, team, req.EmployeeID, req.ClientID).Scan(&id)
	if isUniqueViolation(err) {
		failConflict(w, "email", "duplicate")
		return
	}
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not create user")
		return
	}
	s.audit(r, "create", "user", id, nil, map[string]any{
		"email": req.Email, "role": req.Role, "employeeId": req.EmployeeID, "clientId": req.ClientID,
	})
	link, err := s.issuePasswordLink(r, id, "invite")
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not create invitation")
		return
	}
	user, err := s.loadUser(r, id)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not reload user")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"user": user, "link": link})
}

// issuePasswordLink replaces the user's open links with a new one. Only its
// hash is stored; the caller hands the token over once.
func (s *Server) issuePasswordLink(r *http.Request, userID, purpose string) (PasswordLink, error) {
	c := claimsFrom(r.Context())
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return PasswordLink{}, err
	}
	link := PasswordLink{Token: base64.RawURLEncoding.EncodeToString(raw), Purpose: purpose}
	if err := s.expireOpenLinks(r, userID); err != nil {
		return PasswordLink{}, err
	}
	if err := s.q(r).QueryRow(r.Context(), `
		INSERT INTO password_tokens (tenant_id, user_id, purpose, token_hash, expires_at, created_by)
		VALUES ($1, $2, $3, $4, now() + make_interval(secs => $5), $6) RETURNING expires_at`,
		c.TenantID, userID, purpose, hashAPIKey(link.Token), passwordLinkTTL.Seconds(), c.UserID).
		Scan(&link.ExpiresAt); err != nil {
		return PasswordLink{}, err
	}
	s.audit(r, "issue_link", "user", userID, nil, map[string]any{"purpose": purpose, "expiresAt": link.ExpiresAt})
	return link, nil
}

func (s *Server) expireOpenLinks(r *http.Request, userID string) error {
	_, err := s.q(r).Exec(r.Context(), `
		UPDATE password_tokens SET expires_at = now()
		WHERE user_id = $1 AND used_at IS NULL AND expires_at > now()`, userID)
	return err
}

// managedTarget loads the login named in the URL and checks the caller may
// manage it. It answers the request itself and returns false otherwise.
func (s *Server) managedTarget(w http.ResponseWriter, r *http.Request) (UserAccount, bool) {
	c := claimsFrom(r.Context())
	id := chi.URLParam(r, "id")
	if !mustUUID(id) {
		fail(w, http.StatusNotFound, "user not found")
		return UserAccount{}, false
	}
	u, err := s.loadUser(r, id)
	if err != nil {
		fail(w, http.StatusNotFound, "user not found")
		return u, false
	}
	if u.ID == c.UserID {
		fail(w, http.StatusBadRequest, "you cannot change your own login here")
		return u, false
	}
	if !u.Manageable {
		fail(w, http.StatusForbidden, "you may not manage this login")
		return u, false
	}
	return u, true
}

// updateUser sets one column of the target login, records the change and
// answers with the reloaded login. A trigger revokes the login's sessions
// when its role, state or password changes.
func (s *Server) updateUser(w http.ResponseWriter, r *http.Request, u UserAccount, column string, value any,
	action string, before, after any) {
	if _, err := s.q(r).Exec(r.Context(), `UPDATE users SET `+column+` = $1 WHERE id = $2`, value, u.ID); err != nil {
		fail(w, http.StatusInternalServerError, "could not update user")
		return
	}
	s.audit(r, action, "user", u.ID, before, after)
	reloaded, err := s.loadUser(r, u.ID)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not reload user")
		return
	}
	writeJSON(w, http.StatusOK, reloaded)
}

// blockUser also kills open links, so unblocking does not revive them.
func (s *Server) blockUser(w http.ResponseWriter, r *http.Request) {
	u, ok := s.managedTarget(w, r)
	if !ok {
		return
	}
	if err := s.expireOpenLinks(r, u.ID); err != nil {
		fail(w, http.StatusInternalServerError, "could not block user")
		return
	}
	s.updateUser(w, r, u, "active", false, "block", nil, nil)
}

func (s *Server) unblockUser(w http.ResponseWriter, r *http.Request) {
	if u, ok := s.managedTarget(w, r); ok {
		s.updateUser(w, r, u, "active", true, "unblock", nil, nil)
	}
}

func (s *Server) changeUserRole(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Role string `json:"role"`
	}
	if err := decode(r, &req); err != nil {
		fail(w, http.StatusBadRequest, "invalid payload")
		return
	}
	u, ok := s.managedTarget(w, r)
	if !ok {
		return
	}
	if !mayManage(claimsFrom(r.Context()), req.Role) {
		fail(w, http.StatusForbidden, "you may not grant this role")
		return
	}
	if (u.Role == "client") != (req.Role == "client") {
		fail(w, http.StatusBadRequest, "client and staff roles cannot be swapped")
		return
	}
	s.updateUser(w, r, u, "role", req.Role, "change_role",
		map[string]string{"role": u.Role}, map[string]string{"role": req.Role})
}

// resetUserPassword invalidates the password and every session of the login
// and returns a link to set a new one.
func (s *Server) resetUserPassword(w http.ResponseWriter, r *http.Request) {
	u, ok := s.managedTarget(w, r)
	if !ok {
		return
	}
	if !u.Active {
		fail(w, http.StatusConflict, "login is blocked")
		return
	}
	purpose := "reset"
	if !u.HasPassword {
		purpose = "invite"
	}
	if _, err := s.q(r).Exec(r.Context(), `
		UPDATE users SET password_hash = NULL WHERE id = $1`, u.ID); err != nil {
		fail(w, http.StatusInternalServerError, "could not reset password")
		return
	}
	link, err := s.issuePasswordLink(r, u.ID, purpose)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not create link")
		return
	}
	writeJSON(w, http.StatusOK, link)
}
