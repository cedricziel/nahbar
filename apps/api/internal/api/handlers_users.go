package api

import (
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"

	"matthias/api/internal/passwordlink"
)

type UserAccount struct {
	ID          string     `json:"id"`
	Email       string     `json:"email"`
	Name        string     `json:"name"`
	Roles       []RoleRef  `json:"roles"`
	Team        string     `json:"team"`
	EmployeeID  *string    `json:"employeeId"`
	ClientID    *string    `json:"clientId"`
	Active      bool       `json:"active"`
	HasPassword bool       `json:"hasPassword"`
	LinkExpires *time.Time `json:"linkExpiresAt"`
	CreatedAt   time.Time  `json:"createdAt"`
	// Manageable tells the caller whether they may change this login.
	Manageable bool `json:"manageable"`
	roleKeys   []string
	// employeeTeam is the team of the linked employee.
	employeeTeam string
}

func (u UserAccount) kind() string { return kindOf(derefString(u.ClientID)) }

// reach is what the login gets to with roleKeys in place of its roles.
func (u UserAccount) reach(catalog roleCatalog, roleKeys []string) reach {
	return reach{Grants: catalog.grants(roleKeys), Team: u.Team, EmployeeID: derefString(u.EmployeeID),
		ClientID: derefString(u.ClientID), EmployeeTeam: u.employeeTeam, Login: true}
}

type PasswordLink struct {
	Token     string    `json:"token"`
	Purpose   string    `json:"purpose"`
	ExpiresAt time.Time `json:"expiresAt"`
}

const userAccountSelect = `
	SELECT u.id::text, u.email, u.name, u.team, u.employee_id::text, u.client_id::text,
	       u.active, u.password_hash IS NOT NULL, u.created_at,
	       (SELECT max(pt.expires_at) FROM password_tokens pt
	        WHERE pt.user_id = u.id AND pt.used_at IS NULL AND pt.expires_at > now()),
	       ARRAY(SELECT ur.role_key FROM user_roles ur WHERE ur.user_id = u.id ORDER BY ur.role_key),
	       coalesce(e.team, '')
	FROM users u LEFT JOIN employees e ON e.id = u.employee_id`

func scanUserAccount(row pgx.Row, actor *Caller, catalog roleCatalog) (UserAccount, error) {
	var u UserAccount
	err := row.Scan(&u.ID, &u.Email, &u.Name, &u.Team, &u.EmployeeID, &u.ClientID,
		&u.Active, &u.HasPassword, &u.CreatedAt, &u.LinkExpires, &u.roleKeys, &u.employeeTeam)
	u.Roles = catalog.refs(u.roleKeys)
	u.Manageable = u.ID != actor.UserID && reachOf(actor).contains(u.reach(catalog, u.roleKeys)) && withinAccessScope(actor, u)
	return u, err
}

// loadUser reads one login of the caller's tenant as the caller sees it.
func (s *Server) loadUser(r *http.Request, id string, catalog roleCatalog) (UserAccount, error) {
	c := claimsFrom(r.Context())
	return scanUserAccount(s.q(r).QueryRow(r.Context(), userAccountSelect+` WHERE u.id=$1`, id), c, catalog)
}

// reloadUser answers with the login as it is now.
func (s *Server) reloadUser(w http.ResponseWriter, r *http.Request, status int, id string, catalog roleCatalog) {
	user, err := s.loadUser(r, id, catalog)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not reload user")
		return
	}
	writeJSON(w, status, user)
}

// managesAllAccess reports whether the caller manages the access of the whole
// tenant: API keys and other people's connected apps. A team lead manages the
// logins of their team only.
func managesAllAccess(c *Caller) bool { return scopeOf(c, "zugaenge.verwalten") == ScopeAll }

// withinAccessScope reports whether the login lies within the caller's scope
// of zugaenge.verwalten: anywhere for the tenant-wide scope, and only logins
// of employees of the caller's team for the team scope. The reach check alone
// would let a team lead manage logins linked to nobody.
func withinAccessScope(c *Caller, u UserAccount) bool {
	return managesAllAccess(c) || (u.EmployeeID != nil && u.employeeTeam == c.Team)
}

// tenantWideAccess lets only callers through who manage all access.
func tenantWideAccess(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !managesAllAccess(claimsFrom(r.Context())) {
			fail(w, http.StatusForbidden, "not allowed for this role")
			return
		}
		h(w, r)
	}
}

// listUsers lists the tenant's logins; a team lead sees those they manage.
func (s *Server) listUsers(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	catalog, err := s.roleCatalog(r)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load users")
		return
	}
	rows, err := s.q(r).Query(r.Context(), userAccountSelect+` WHERE u.tenant_id=$1 ORDER BY lower(u.name), u.id`, c.TenantID)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load users")
		return
	}
	defer rows.Close()
	items := []UserAccount{}
	wholeTenant := managesAllAccess(c)
	for rows.Next() {
		u, err := scanUserAccount(rows, c, catalog)
		if err != nil {
			fail(w, http.StatusInternalServerError, "could not read user")
			return
		}
		if wholeTenant || u.Manageable {
			items = append(items, u)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "total": len(items)})
}

// roleKeysOf reads the roles of a request: the list, or the legacy role name
// or role key the app sent before it could pick several.
func roleKeysOf(roles []string, role string) []string {
	if len(roles) > 0 || role == "" {
		return roles
	}
	if legacy, ok := systemRoleByLegacy[role]; ok {
		return []string{legacy.Key}
	}
	return []string{role}
}

// validRoles reports whether keys name at least one role of the tenant, none
// twice, all of the login's kind.
func (rc roleCatalog) validRoles(keys []string, kind string) bool {
	seen := map[string]bool{}
	for _, key := range keys {
		role, ok := rc[key]
		if !ok || seen[key] || role.Kind != kind {
			return false
		}
		seen[key] = true
	}
	return len(keys) > 0
}

// lockRoles rereads the tenant's own roles among keys into catalog with a lock
// that keeps their edits (PUT /roles/{key}) waiting until the request ends, so
// the reach check and the assignment see the same grants. A role deleted in
// the meantime drops out of catalog.
func (s *Server) lockRoles(r *http.Request, catalog roleCatalog, keys []string) error {
	rows, err := s.q(r).Query(r.Context(), roleSelect+` WHERE key = ANY($1) FOR SHARE`, keys)
	if err != nil {
		return err
	}
	locked, err := pgx.CollectRows(rows, scanRole)
	if err != nil {
		return err
	}
	for _, key := range keys {
		if _, system := systemRoleByKey[key]; !system {
			delete(catalog, key)
		}
	}
	for _, role := range locked {
		catalog[role.Key] = role
	}
	return nil
}

type createUserRequest struct {
	Email      string   `json:"email"`
	Roles      []string `json:"roles"`
	Role       string   `json:"role"`
	EmployeeID string   `json:"employeeId"`
	ClientID   string   `json:"clientId"`
}

// createUser adds a login without a password and delivers its invitation.
// A login links an employee or a client, which sets its kind.
func (s *Server) createUser(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	var req createUserRequest
	if err := decode(r, &req); err != nil {
		fail(w, http.StatusBadRequest, "invalid payload")
		return
	}
	roles := roleKeysOf(req.Roles, req.Role)
	catalog, err := s.roleCatalog(r)
	if err == nil {
		err = s.lockRoles(r, catalog, roles)
	}
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not create user")
		return
	}
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	isClient := req.ClientID != ""
	f := fieldErrors{}
	f.require("email", req.Email)
	f.email("email", req.Email)
	// A login links exactly one employee or client.
	f.ensure(isClient != (req.EmployeeID != ""), "employeeId", "invalid")
	f.ensure(catalog.validRoles(roles, kindOf(req.ClientID)), "roles", "invalid")
	if len(f) > 0 {
		failValidation(w, f)
		return
	}

	// RLS hides other tenants' records, so a foreign ID is simply not found.
	target := UserAccount{}
	var linked bool
	var phone string
	linkField := "employeeId"
	if isClient {
		linkField = "clientId"
		target.ClientID = &req.ClientID
		err = s.q(r).QueryRow(r.Context(), `
			SELECT first_name || ' ' || last_name, phone, EXISTS (SELECT 1 FROM users WHERE client_id = c.id)
			FROM clients c WHERE c.id = $1`, req.ClientID).Scan(&target.Name, &phone, &linked)
	} else {
		target.EmployeeID = &req.EmployeeID
		err = s.q(r).QueryRow(r.Context(), `
			SELECT first_name || ' ' || last_name, team, phone, EXISTS (SELECT 1 FROM users WHERE employee_id = e.id)
			FROM employees e WHERE e.id = $1`, req.EmployeeID).Scan(&target.Name, &target.Team, &phone, &linked)
		target.employeeTeam = target.Team
	}
	if err != nil {
		failValidation(w, fieldErrors{linkField: "unknown_reference"})
		return
	}
	if linked {
		failConflict(w, linkField, "duplicate")
		return
	}
	if !reachOf(c).contains(target.reach(catalog, roles)) || !withinAccessScope(c, target) {
		fail(w, http.StatusForbidden, "you may not grant this role")
		return
	}

	err = s.q(r).QueryRow(r.Context(), `
		INSERT INTO users (tenant_id, email, name, role, team, employee_id, client_id)
		VALUES ($1, $2, $3, $4, $5, NULLIF($6,'')::uuid, NULLIF($7,'')::uuid) RETURNING id::text`,
		c.TenantID, req.Email, target.Name, legacyMirror(roles), target.Team, req.EmployeeID, req.ClientID).Scan(&target.ID)
	if isUniqueViolation(err) {
		failConflict(w, "email", "duplicate")
		return
	}
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not create user")
		return
	}
	if err := s.writeRoles(r, target.ID, roles); err != nil {
		fail(w, http.StatusInternalServerError, "could not create user")
		return
	}
	s.audit(r, "create", "user", target.ID, nil, map[string]any{
		"roles": roles, "employeeId": req.EmployeeID, "clientId": req.ClientID,
	})
	link, err := s.issuePasswordLink(r, target.ID, "invite")
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not create invitation")
		return
	}
	user, err := s.loadUser(r, target.ID, catalog)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not reload user")
		return
	}
	if err := s.commitBeforeDelivery(r); err != nil {
		fail(w, http.StatusInternalServerError, "could not create invitation")
		return
	}
	delivery := s.deliverLinks(r, []pendingLinkDelivery{{userID: user.ID, email: user.Email, phone: phone, link: link}})[0]
	response := map[string]any{"user": user, "delivery": delivery}
	if delivery.needsFallback() {
		response["link"] = link
	}
	writeJSON(w, http.StatusCreated, response)
}

// legacyOrder lists the legacy roles from the most rights to the fewest.
var legacyOrder = []string{"office", "pdl", "teamlead", "field", "client"}

// legacyMirror is the users.role value for the previous image. That image
// signs a login in only while it holds the matching system role
// (legacy_role_held), so the mirror is the highest legacy role whose system
// role the login holds; its rights lie within the login's. A login holding
// none gets "field", which it does not hold either, so that image refuses it.
// A client login always holds kunde, or no system role at all.
func legacyMirror(keys []string) string {
	for _, legacy := range legacyOrder {
		if slices.Contains(keys, systemRoleByLegacy[legacy].Key) {
			return legacy
		}
	}
	return "field"
}

// writeRoles sets the login's roles and their users.role mirror. The setting
// app.role_mirror keeps users_default_role from replacing the roles again; a
// trigger on user_roles revokes the login's tokens.
func (s *Server) writeRoles(r *http.Request, userID string, keys []string) error {
	q, ctx := s.q(r), r.Context()
	if _, err := q.Exec(ctx, `SELECT set_config('app.role_mirror', 'on', true)`); err != nil {
		return err
	}
	if _, err := q.Exec(ctx, `DELETE FROM user_roles WHERE user_id = $1 AND role_key <> ALL($2)`, userID, keys); err != nil {
		return err
	}
	if _, err := q.Exec(ctx, `
		INSERT INTO user_roles (tenant_id, user_id, role_key)
		SELECT tenant_id, id, unnest($2::text[]) FROM users WHERE id = $1 ON CONFLICT DO NOTHING`, userID, keys); err != nil {
		return err
	}
	if _, err := q.Exec(ctx, `UPDATE users SET role = $2 WHERE id = $1`, userID, legacyMirror(keys)); err != nil {
		return err
	}
	_, err := q.Exec(ctx, `SELECT set_config('app.role_mirror', '', true)`)
	return err
}

// issuePasswordLink replaces the user's open links with a new one. Only its
// hash is stored; the caller hands the token over once.
func (s *Server) issuePasswordLink(r *http.Request, userID, purpose string) (PasswordLink, error) {
	c := claimsFrom(r.Context())
	link, err := passwordlink.Issue(r.Context(), s.q(r), c.TenantID, userID, purpose, &c.UserID)
	if err != nil {
		return PasswordLink{}, err
	}
	s.audit(r, "issue_link", "user", userID, nil, map[string]any{"purpose": purpose, "expiresAt": link.ExpiresAt})
	return PasswordLink{Token: link.Token, Purpose: purpose, ExpiresAt: link.ExpiresAt}, nil
}

func (s *Server) expireOpenLinks(r *http.Request, userID string) error {
	return passwordlink.ExpireOpen(r.Context(), s.q(r), userID)
}

// managedTarget locks and loads the login named in the URL and checks the
// caller may manage it: nobody manages their own login, and the caller must
// reach every record the login reaches. It answers the request itself and
// returns false otherwise.
func (s *Server) managedTarget(w http.ResponseWriter, r *http.Request) (UserAccount, roleCatalog, bool) {
	c := claimsFrom(r.Context())
	id := chi.URLParam(r, "id")
	if !mustUUID(id) {
		fail(w, http.StatusNotFound, "user not found")
		return UserAccount{}, nil, false
	}
	// Changes of one login wait for each other. The lock is a statement of its
	// own, so the reads below see what the change before committed; FOR UPDATE
	// on the read itself would return the roles as they were before the wait.
	_, err := s.q(r).Exec(r.Context(), `SELECT 1 FROM users WHERE id=$1 FOR UPDATE`, id)
	var catalog roleCatalog
	if err == nil {
		catalog, err = s.roleCatalog(r)
	}
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load user")
		return UserAccount{}, nil, false
	}
	u, err := s.loadUser(r, id, catalog)
	if err != nil {
		fail(w, http.StatusNotFound, "user not found")
		return u, nil, false
	}
	if u.ID == c.UserID {
		fail(w, http.StatusBadRequest, "you cannot change your own login here")
		return u, nil, false
	}
	if !u.Manageable {
		fail(w, http.StatusForbidden, "you may not manage this login")
		return u, nil, false
	}
	return u, catalog, true
}

// keepsAnOffice refuses, with 409, to take the login out of the active ones
// holding buero when it is the last of them. managedTarget locked u, so its
// state is current. Removals in one tenant wait for each other on an advisory
// lock, so two of them cannot each remove one of the last two. Row locks on
// the other office logins would not do: the count reads them only after the
// lock, and a login can gain buero or be unblocked in the meantime.
func (s *Server) keepsAnOffice(w http.ResponseWriter, r *http.Request, u UserAccount) bool {
	if !u.Active || !slices.Contains(u.roleKeys, "buero") {
		return true
	}
	// The lock comes first: the check must see what a request that held it
	// before has committed.
	var others bool
	_, err := s.q(r).Exec(r.Context(), `SELECT pg_advisory_xact_lock(hashtextextended('office-logins:' || $1, 0))`,
		claimsFrom(r.Context()).TenantID)
	if err == nil {
		err = s.q(r).QueryRow(r.Context(), `
			SELECT EXISTS (SELECT 1 FROM users u JOIN user_roles ur ON ur.user_id = u.id AND ur.role_key = 'buero'
			               WHERE u.active AND u.id <> $1 AND u.email NOT LIKE $2)`,
			u.ID, erasedLoginPrefix+"%"+erasedLoginDomain).Scan(&others)
	}
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not update user")
		return false
	}
	if !others {
		fail(w, http.StatusConflict, "the last office login must stay")
		return false
	}
	return true
}

// updateUser sets one column of the target login, records the change and
// answers with the reloaded login. A trigger revokes the login's sessions
// when its state or password changes.
func (s *Server) updateUser(w http.ResponseWriter, r *http.Request, u UserAccount, catalog roleCatalog, column string, value any,
	action string) {
	if _, err := s.q(r).Exec(r.Context(), `UPDATE users SET `+column+` = $1 WHERE id = $2`, value, u.ID); err != nil {
		fail(w, http.StatusInternalServerError, "could not update user")
		return
	}
	s.audit(r, action, "user", u.ID, nil, nil)
	s.reloadUser(w, r, http.StatusOK, u.ID, catalog)
}

// blockUser also kills open links, so unblocking does not revive them.
func (s *Server) blockUser(w http.ResponseWriter, r *http.Request) {
	u, catalog, ok := s.managedTarget(w, r)
	if !ok || !s.keepsAnOffice(w, r, u) {
		return
	}
	if err := s.expireOpenLinks(r, u.ID); err != nil {
		fail(w, http.StatusInternalServerError, "could not block user")
		return
	}
	s.updateUser(w, r, u, catalog, "active", false, "block")
}

func (s *Server) unblockUser(w http.ResponseWriter, r *http.Request) {
	u, catalog, ok := s.managedTarget(w, r)
	if !ok {
		return
	}
	// An anonymised login belongs to nobody who could use it.
	if isErasedLogin(u.Email) {
		fail(w, http.StatusConflict, "the login is anonymised")
		return
	}
	s.updateUser(w, r, u, catalog, "active", true, "unblock")
}

// setUserRoles replaces the roles of a login. The caller must reach what the
// login reaches before and after; the kind of the login stays.
func (s *Server) setUserRoles(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Roles []string `json:"roles"`
	}
	if err := decode(r, &req); err != nil {
		fail(w, http.StatusBadRequest, "invalid payload")
		return
	}
	s.changeRoles(w, r, req.Roles)
}

// changeUserRole is the single-role form the app used before it could pick
// several roles. It takes a legacy role name or a role key.
func (s *Server) changeUserRole(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Role string `json:"role"`
	}
	if err := decode(r, &req); err != nil {
		fail(w, http.StatusBadRequest, "invalid payload")
		return
	}
	s.changeRoles(w, r, roleKeysOf(nil, req.Role))
}

func (s *Server) changeRoles(w http.ResponseWriter, r *http.Request, keys []string) {
	u, catalog, ok := s.managedTarget(w, r)
	if !ok {
		return
	}
	if err := s.lockRoles(r, catalog, keys); err != nil {
		fail(w, http.StatusInternalServerError, "could not update user")
		return
	}
	if !catalog.validRoles(keys, u.kind()) {
		fail(w, http.StatusBadRequest, "roles must exist and match the kind of the login")
		return
	}
	if !reachOf(claimsFrom(r.Context())).contains(u.reach(catalog, keys)) {
		fail(w, http.StatusForbidden, "you may not grant this role")
		return
	}
	if !slices.Contains(keys, "buero") && !s.keepsAnOffice(w, r, u) {
		return
	}
	if err := s.writeRoles(r, u.ID, keys); err != nil {
		fail(w, http.StatusInternalServerError, "could not update user")
		return
	}
	sorted := slices.Sorted(slices.Values(keys))
	s.audit(r, "change_roles", "user", u.ID, map[string]any{"roles": u.roleKeys}, map[string]any{"roles": sorted})
	s.reloadUser(w, r, http.StatusOK, u.ID, catalog)
}

// resetUserPassword invalidates the password and every session of the login
// and returns a link to set a new one.
func (s *Server) resetUserPassword(w http.ResponseWriter, r *http.Request) {
	u, _, ok := s.managedTarget(w, r)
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

func (s *Server) resendInvitation(w http.ResponseWriter, r *http.Request) {
	u, _, ok := s.managedTarget(w, r)
	if !ok {
		return
	}
	switch {
	case !u.Active:
		fail(w, http.StatusConflict, "login is blocked")
		return
	case u.HasPassword:
		fail(w, http.StatusConflict, "login has a password, reset it instead")
		return
	}
	var phone string
	if err := s.q(r).QueryRow(r.Context(), `
		SELECT coalesce((SELECT phone FROM employees WHERE id=$1), (SELECT phone FROM clients WHERE id=$2), '')`,
		u.EmployeeID, u.ClientID).Scan(&phone); err != nil {
		fail(w, http.StatusInternalServerError, "could not load user")
		return
	}
	link, err := s.issuePasswordLink(r, u.ID, "invite")
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not create link")
		return
	}
	if err := s.commitBeforeDelivery(r); err != nil {
		fail(w, http.StatusInternalServerError, "could not create link")
		return
	}
	delivery := s.deliverLinks(r, []pendingLinkDelivery{{userID: u.ID, email: u.Email, phone: phone, link: link}})[0]
	response := struct {
		*PasswordLink
		Delivery linkDelivery `json:"delivery"`
	}{Delivery: delivery}
	if delivery.needsFallback() {
		response.PasswordLink = &link
	}
	writeJSON(w, http.StatusOK, response)
}
