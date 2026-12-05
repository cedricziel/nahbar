package api

import (
	"fmt"
	"slices"
	"strings"
)

// Module is a feature area a tenant will be able to switch off. Every route,
// permission and tool belongs to exactly one module.
type Module struct {
	Key      string
	Name     string
	Requires []string
}

// Scope is how far a data permission reaches. The zero value grants nothing;
// a wider scope includes every narrower one.
type Scope uint8

const (
	ScopeNone Scope = iota
	ScopeOwn        // the employee or client the login is linked to
	ScopeTeam       // employees of the led team and their data
	ScopeAll        // the whole tenant
)

var scopeNames = map[Scope]string{ScopeOwn: "eigene", ScopeTeam: "team", ScopeAll: "alle"}

func (s Scope) String() string { return scopeNames[s] }

func parseScope(name string) (Scope, bool) {
	for s, n := range scopeNames {
		if n == name {
			return s, true
		}
	}
	return ScopeNone, false
}

// Permission is one action in the catalog. Scopes lists the scopes a grant
// may carry; a permission without scopes is granted as a whole.
type Permission struct {
	Key    string
	Module string
	Scopes []Scope
}

func (p Permission) scoped() bool { return len(p.Scopes) > 0 }

var modules = []Module{
	{Key: "kern", Name: "Kern"},
	{Key: "einsatzplanung", Name: "Einsatzplanung", Requires: []string{"kern"}},
	{Key: "einsaetze", Name: "Einsätze", Requires: []string{"kern"}},
	{Key: "abwesenheiten", Name: "Abwesenheiten", Requires: []string{"kern"}},
	{Key: "fahrtkosten", Name: "Fahrtkosten", Requires: []string{"einsaetze"}},
	{Key: "abrechnung", Name: "Abrechnung", Requires: []string{"einsaetze"}},
	{Key: "mahnwesen", Name: "Mahnwesen", Requires: []string{"abrechnung"}},
	{Key: "buchhaltungsexport", Name: "Buchhaltungsexport", Requires: []string{"abrechnung"}},
	{Key: "kundendokumente", Name: "Kundendokumente", Requires: []string{"kern"}},
	{Key: "assistent", Name: "Assistent", Requires: []string{"kern"}},
	{Key: "webhooks", Name: "Webhooks", Requires: []string{"kern"}},
}

var (
	allTeamOwn = []Scope{ScopeAll, ScopeTeam, ScopeOwn}
	allTeam    = []Scope{ScopeAll, ScopeTeam}
	allOwn     = []Scope{ScopeAll, ScopeOwn}
)

var permissions = []Permission{
	{Key: "uebersicht.lesen", Module: "kern", Scopes: allTeamOwn},
	{Key: "zugaenge.verwalten", Module: "kern"},
	{Key: "klienten.lesen", Module: "kern", Scopes: allOwn},
	{Key: "klienten.bearbeiten", Module: "kern"},
	{Key: "mitarbeitende.lesen", Module: "kern", Scopes: allOwn},
	{Key: "mitarbeitende.bearbeiten", Module: "kern"},
	{Key: "kataloge.bearbeiten", Module: "kern"},
	{Key: "mandant.verwalten", Module: "kern"},
	{Key: "module.verwalten", Module: "kern"},
	{Key: "bankverbindung.lesen", Module: "kern"},
	{Key: "datenschutz.verwalten", Module: "kern"},
	{Key: "aenderungen.lesen", Module: "kern"},
	{Key: "feiertage.lesen", Module: "kern"},

	{Key: "dienstplan.lesen", Module: "einsatzplanung", Scopes: allTeam},
	{Key: "dienstplan.bearbeiten", Module: "einsatzplanung", Scopes: allTeam},

	{Key: "einsaetze.lesen", Module: "einsaetze", Scopes: allTeamOwn},
	{Key: "einsaetze.durchfuehren", Module: "einsaetze", Scopes: allTeamOwn},
	{Key: "einsaetze.umplanen", Module: "einsaetze", Scopes: allTeam},
	{Key: "anhaenge.lesen", Module: "einsaetze", Scopes: allTeamOwn},
	{Key: "anhaenge.hochladen", Module: "einsaetze", Scopes: allTeamOwn},
	{Key: "leistungsnachweise.lesen", Module: "einsaetze", Scopes: allOwn},

	{Key: "abwesenheiten.lesen", Module: "abwesenheiten", Scopes: allTeamOwn},
	{Key: "abwesenheiten.beantragen", Module: "abwesenheiten", Scopes: allTeamOwn},
	{Key: "abwesenheiten.freigeben", Module: "abwesenheiten", Scopes: allTeam},

	{Key: "fahrten.lesen", Module: "fahrtkosten", Scopes: allTeamOwn},
	{Key: "fahrten.korrigieren", Module: "fahrtkosten", Scopes: allTeam},
	{Key: "kilometersaetze.festlegen", Module: "fahrtkosten"},
	{Key: "fahrtkostenabrechnungen.lesen", Module: "fahrtkosten", Scopes: allTeamOwn},
	{Key: "fahrtkostenabrechnungen.erstellen", Module: "fahrtkosten"},
	{Key: "fahrtkostenabrechnungen.einreichen", Module: "fahrtkosten", Scopes: allTeamOwn},
	{Key: "fahrtkostenabrechnungen.freigeben", Module: "fahrtkosten", Scopes: allTeam},
	{Key: "fahrtkostenabrechnungen.exportieren", Module: "fahrtkosten"},

	{Key: "rechnungen.lesen", Module: "abrechnung", Scopes: allOwn},
	{Key: "rechnungen.erstellen", Module: "abrechnung"},
	{Key: "rechnungen.ausstellen", Module: "abrechnung"},
	{Key: "rechnungen.stornieren", Module: "abrechnung"},
	{Key: "zahlungen.erfassen", Module: "abrechnung"},

	{Key: "mahnungen.lesen", Module: "mahnwesen"},
	{Key: "mahnungen.erstellen", Module: "mahnwesen"},
	{Key: "mahnwesen.einstellen", Module: "mahnwesen"},

	{Key: "buchhaltung.exportieren", Module: "buchhaltungsexport"},
	{Key: "buchhaltung.einstellen", Module: "buchhaltungsexport"},

	{Key: "kundendokumente.lesen", Module: "kundendokumente"},
	{Key: "kundendokumente.hochladen", Module: "kundendokumente"},

	{Key: "webhooks.verwalten", Module: "webhooks"},
}

// Account kinds: a login is linked either to an employee or to a client.
const (
	kindStaff  = "personal"
	kindClient = "kunde"
)

// SystemRole is a fixed bundle of grants. Legacy is the role name users.role
// still carries for the previous image. A grant is "<permission>" or
// "<permission>:<scope>".
type SystemRole struct {
	Key    string
	Name   string
	Legacy string
	Kind   string
	Grants []string
}

// systemRoles reproduce exactly what the old roles could reach. buero needs
// no list: it holds every permission at its widest scope.
var systemRoles = []SystemRole{
	{Key: "buero", Name: "Büro", Legacy: "office", Kind: kindStaff},
	{Key: "pdl", Name: "Pflegedienstleitung", Legacy: "pdl", Kind: kindStaff, Grants: []string{
		"uebersicht.lesen:alle", "zugaenge.verwalten", "klienten.lesen:alle", "klienten.bearbeiten",
		"mitarbeitende.lesen:alle", "mitarbeitende.bearbeiten", "kataloge.bearbeiten",
		"bankverbindung.lesen", "datenschutz.verwalten", "aenderungen.lesen", "feiertage.lesen",
		"dienstplan.lesen:alle", "dienstplan.bearbeiten:alle",
		"einsaetze.lesen:alle", "einsaetze.durchfuehren:alle", "einsaetze.umplanen:alle",
		"anhaenge.lesen:alle", "anhaenge.hochladen:alle", "leistungsnachweise.lesen:alle",
		"abwesenheiten.lesen:alle", "abwesenheiten.beantragen:alle", "abwesenheiten.freigeben:alle",
		"fahrten.lesen:alle", "fahrten.korrigieren:alle", "kilometersaetze.festlegen",
		"fahrtkostenabrechnungen.lesen:alle", "fahrtkostenabrechnungen.erstellen",
		"fahrtkostenabrechnungen.einreichen:alle", "fahrtkostenabrechnungen.freigeben:alle",
		"fahrtkostenabrechnungen.exportieren",
		"rechnungen.lesen:alle", "rechnungen.erstellen", "rechnungen.ausstellen",
		"rechnungen.stornieren", "zahlungen.erfassen",
		"mahnungen.lesen", "mahnungen.erstellen",
		"buchhaltung.exportieren",
		"kundendokumente.lesen", "kundendokumente.hochladen",
	}},
	{Key: "teamleitung", Name: "Teamleitung", Legacy: "teamlead", Kind: kindStaff, Grants: []string{
		"uebersicht.lesen:team", "klienten.lesen:alle", "mitarbeitende.lesen:alle", "feiertage.lesen",
		"dienstplan.lesen:team", "dienstplan.bearbeiten:team",
		"einsaetze.lesen:team", "einsaetze.durchfuehren:team", "einsaetze.umplanen:team",
		"anhaenge.lesen:team", "anhaenge.hochladen:team",
		"abwesenheiten.lesen:team", "abwesenheiten.beantragen:team", "abwesenheiten.freigeben:team",
		"fahrten.lesen:team", "fahrten.korrigieren:team",
		"fahrtkostenabrechnungen.lesen:team", "fahrtkostenabrechnungen.einreichen:team",
		"fahrtkostenabrechnungen.freigeben:team",
	}},
	{Key: "betreuungskraft", Name: "Betreuungskraft", Legacy: "field", Kind: kindStaff, Grants: []string{
		"uebersicht.lesen:eigene", "mitarbeitende.lesen:eigene", "feiertage.lesen",
		"einsaetze.lesen:eigene", "einsaetze.durchfuehren:eigene",
		"anhaenge.lesen:eigene", "anhaenge.hochladen:eigene",
		"abwesenheiten.lesen:eigene", "abwesenheiten.beantragen:eigene",
		"fahrten.lesen:eigene", "fahrtkostenabrechnungen.lesen:eigene",
		"fahrtkostenabrechnungen.einreichen:eigene",
	}},
	{Key: "kunde", Name: "Kunde", Legacy: "client", Kind: kindClient, Grants: []string{
		"klienten.lesen:eigene", "bankverbindung.lesen", "einsaetze.lesen:eigene",
		"leistungsnachweise.lesen:eigene", "rechnungen.lesen:eigene",
	}},
}

// Grants maps a permission to the scope it is held with.
type Grants map[string]Scope

func (g Grants) scope(permission string) Scope { return g[permission] }

func (g Grants) has(permission string) bool { return g[permission] != ScopeNone }

var (
	moduleByKey         = map[string]Module{}
	permissionByKey     = map[string]Permission{}
	systemRoleByKey     = map[string]SystemRole{}
	systemRoleByLegacy  = map[string]SystemRole{}
	systemRoleGrantsMap = map[string]Grants{}
)

func init() {
	for _, m := range modules {
		moduleByKey[m.Key] = m
	}
	for _, p := range permissions {
		permissionByKey[p.Key] = p
	}
	for _, r := range systemRoles {
		systemRoleByKey[r.Key] = r
		systemRoleByLegacy[r.Legacy] = r
		g, err := roleGrants(r)
		if err != nil {
			panic(err)
		}
		systemRoleGrantsMap[r.Key] = g
	}
}

// roleGrants parses a role's grants against the catalog. buero gets every
// permission at its widest scope.
func roleGrants(r SystemRole) (Grants, error) {
	g := Grants{}
	if r.Key == "buero" {
		for _, p := range permissions {
			g[p.Key] = ScopeAll
		}
		return g, nil
	}
	for _, grant := range r.Grants {
		key, scope, err := parseGrant(grant)
		if err != nil {
			return nil, fmt.Errorf("role %s: %w", r.Key, err)
		}
		g[key] = scope
	}
	return g, nil
}

func containsScope(scopes []Scope, s Scope) bool {
	for _, x := range scopes {
		if x == s {
			return true
		}
	}
	return false
}

// effectiveGrants is the union of the roles' grants; per permission the
// widest scope wins. Unknown role keys contribute nothing.
func effectiveGrants(roleKeys ...string) Grants {
	out := Grants{}
	for _, key := range roleKeys {
		for perm, s := range systemRoleGrantsMap[key] {
			if s > out[perm] {
				out[perm] = s
			}
		}
	}
	return out
}

// grantsOf is what the caller may do in this request.
func grantsOf(c *Caller) Grants {
	if c == nil {
		return Grants{}
	}
	return c.Grants
}

// scopeOf is how far the caller's permission reaches.
func scopeOf(c *Caller, permission string) Scope {
	return grantsOf(c).scope(permission)
}

func can(c *Caller, permission string) bool { return scopeOf(c, permission) != ScopeNone }

// isClientAccount reports whether the login is linked to a client; such logins
// see the reduced client view of shared data. The kind follows the link, not
// the role, so every other login, linked or not, is staff.
func isClientAccount(c *Caller) bool { return c.ClientID != "" }

// parseGrant reads a stored grant against the catalog: the permission and the
// scope it is held with (ScopeAll for a permission without scopes).
func parseGrant(grant string) (string, Scope, error) {
	key, scopeName, hasScope := strings.Cut(grant, ":")
	p, ok := permissionByKey[key]
	if !ok {
		return "", ScopeNone, fmt.Errorf("unknown permission %q", key)
	}
	if hasScope != p.scoped() {
		return "", ScopeNone, fmt.Errorf("permission %q needs scope=%v", key, p.scoped())
	}
	s := ScopeAll
	if hasScope {
		var ok bool
		if s, ok = parseScope(scopeName); !ok || !containsScope(p.Scopes, s) {
			return "", ScopeNone, fmt.Errorf("scope %q not allowed for %q", scopeName, key)
		}
	}
	return key, s, nil
}

// grantStrings lists the grants in catalog order, each at its scope:
// "<permission>" or "<permission>:<scope>".
func (g Grants) grantStrings() []string {
	out := []string{}
	for _, p := range permissions {
		switch s := g[p.Key]; {
		case s == ScopeNone:
		case p.scoped():
			out = append(out, p.Key+":"+s.String())
		default:
			out = append(out, p.Key)
		}
	}
	return out
}

// activeModules lists, in catalog order, the modules that are not switched
// off and whose prerequisites are all active. kern is always active.
func activeModules(disabled []string) []string {
	active := map[string]bool{}
	out := []string{}
	for _, m := range modules {
		on := m.Key == "kern" || !slices.Contains(disabled, m.Key)
		for _, req := range m.Requires {
			on = on && active[req]
		}
		if on {
			active[m.Key] = true
			out = append(out, m.Key)
		}
	}
	return out
}
