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

// scopeLabels name the scopes for people to read.
var scopeLabels = map[Scope]string{ScopeOwn: "Nur eigene", ScopeTeam: "Eigene Teams", ScopeAll: "Alle"}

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
	Name   string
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
	{Key: "chat", Name: "Chat", Requires: []string{"kern"}},
}

var (
	allTeamOwn = []Scope{ScopeAll, ScopeTeam, ScopeOwn}
	allTeam    = []Scope{ScopeAll, ScopeTeam}
	allOwn     = []Scope{ScopeAll, ScopeOwn}
)

var permissions = []Permission{
	{Key: "uebersicht.lesen", Name: "Übersicht ansehen", Module: "kern", Scopes: allTeamOwn},
	{Key: "zugaenge.verwalten", Name: "Zugänge verwalten", Module: "kern", Scopes: allTeam},
	{Key: "rollen.verwalten", Name: "Rollen verwalten", Module: "kern"},
	{Key: "klienten.lesen", Name: "Kunden ansehen", Module: "kern", Scopes: allOwn},
	{Key: "klienten.bearbeiten", Name: "Kunden bearbeiten", Module: "kern"},
	{Key: "mitarbeitende.lesen", Name: "Mitarbeitende ansehen", Module: "kern", Scopes: allOwn},
	{Key: "mitarbeitende.bearbeiten", Name: "Mitarbeitende bearbeiten", Module: "kern"},
	{Key: "verguetung.lesen", Name: "Löhne ansehen", Module: "kern", Scopes: allTeam},
	{Key: "verguetung.bearbeiten", Name: "Löhne pflegen", Module: "kern"},
	{Key: "personalakte.lesen", Name: "Personalangaben ansehen", Module: "kern"},
	{Key: "personalakte.bearbeiten", Name: "Personalangaben pflegen", Module: "kern"},
	{Key: "personalbogen.exportieren", Name: "Personalbögen exportieren", Module: "kern"},
	{Key: "kataloge.bearbeiten", Name: "Leistungen, Kostenträger und Budgetsätze pflegen", Module: "kern"},
	{Key: "mandant.verwalten", Name: "Mandant verwalten", Module: "kern"},
	{Key: "module.verwalten", Name: "Module schalten", Module: "kern"},
	{Key: "bankverbindung.lesen", Name: "Bankverbindung ansehen", Module: "kern"},
	{Key: "datenschutz.verwalten", Name: "Datenschutz: Auskunft und Löschung", Module: "kern"},
	{Key: "aenderungen.lesen", Name: "Änderungsverlauf ansehen", Module: "kern"},
	{Key: "feiertage.lesen", Name: "Feiertage ansehen", Module: "kern"},

	{Key: "dienstplan.lesen", Name: "Dienstplan ansehen", Module: "einsatzplanung", Scopes: allTeam},
	{Key: "dienstplan.bearbeiten", Name: "Dienstplan bearbeiten", Module: "einsatzplanung", Scopes: allTeam},

	{Key: "einsaetze.lesen", Name: "Einsätze ansehen", Module: "einsaetze", Scopes: allTeamOwn},
	{Key: "einsaetze.durchfuehren", Name: "Einsätze durchführen", Module: "einsaetze", Scopes: allTeamOwn},
	{Key: "einsaetze.hinweisen", Name: "Einsatzhinweise bearbeiten", Module: "einsaetze", Scopes: allTeam},
	{Key: "einsaetze.umplanen", Name: "Einsätze umplanen und vertreten", Module: "einsaetze", Scopes: allTeam},
	{Key: "einsaetze.korrigieren", Name: "Einsätze absagen, korrigieren und nachtragen", Module: "einsaetze", Scopes: allTeam},
	{Key: "anhaenge.lesen", Name: "Anhänge ansehen", Module: "einsaetze", Scopes: allTeamOwn},
	{Key: "anhaenge.hochladen", Name: "Anhänge hochladen", Module: "einsaetze", Scopes: allTeamOwn},
	{Key: "leistungsnachweise.lesen", Name: "Leistungsnachweise ansehen", Module: "einsaetze", Scopes: allOwn},
	{Key: "leistungen.freigeben", Name: "Leistungen prüfen und freigeben", Module: "einsaetze", Scopes: allTeam},
	{Key: "arbeitszeit.korrigieren", Name: "Arbeitszeit korrigieren", Module: "einsaetze", Scopes: allTeam},

	{Key: "abwesenheiten.lesen", Name: "Abwesenheiten ansehen", Module: "abwesenheiten", Scopes: allTeamOwn},
	{Key: "abwesenheiten.beantragen", Name: "Abwesenheiten beantragen", Module: "abwesenheiten", Scopes: allTeamOwn},
	{Key: "abwesenheiten.freigeben", Name: "Abwesenheiten freigeben", Module: "abwesenheiten", Scopes: allTeam},

	{Key: "fahrten.lesen", Name: "Fahrten ansehen", Module: "fahrtkosten", Scopes: allTeamOwn},
	{Key: "fahrten.korrigieren", Name: "Fahrten korrigieren", Module: "fahrtkosten", Scopes: allTeam},
	{Key: "kilometersaetze.festlegen", Name: "Kilometersätze festlegen", Module: "fahrtkosten"},
	{Key: "fahrtkostenabrechnungen.lesen", Name: "Fahrtkostenabrechnungen ansehen", Module: "fahrtkosten", Scopes: allTeamOwn},
	{Key: "fahrtkostenabrechnungen.erstellen", Name: "Fahrtkostenabrechnungen erstellen", Module: "fahrtkosten"},
	{Key: "fahrtkostenabrechnungen.einreichen", Name: "Fahrtkostenabrechnungen einreichen", Module: "fahrtkosten", Scopes: allTeamOwn},
	{Key: "fahrtkostenabrechnungen.freigeben", Name: "Fahrtkostenabrechnungen freigeben", Module: "fahrtkosten", Scopes: allTeam},
	{Key: "fahrtkostenabrechnungen.exportieren", Name: "Fahrtkostenabrechnungen exportieren", Module: "fahrtkosten"},

	{Key: "kundenpreise.festlegen", Name: "Abweichende Zusatzleistungspreise je Kunde festlegen", Module: "abrechnung"},
	{Key: "rechnungen.lesen", Name: "Rechnungen ansehen", Module: "abrechnung", Scopes: allOwn},
	{Key: "rechnungen.erstellen", Name: "Rechnungen erstellen", Module: "abrechnung"},
	{Key: "rechnungen.ausstellen", Name: "Rechnungen ausstellen", Module: "abrechnung"},
	{Key: "rechnungen.stornieren", Name: "Rechnungen stornieren", Module: "abrechnung"},
	{Key: "zahlungen.erfassen", Name: "Zahlungen erfassen", Module: "abrechnung"},

	{Key: "mahnungen.lesen", Name: "Mahnungen ansehen", Module: "mahnwesen"},
	{Key: "mahnungen.erstellen", Name: "Mahnungen erstellen", Module: "mahnwesen"},
	{Key: "mahnwesen.einstellen", Name: "Mahnwesen einstellen", Module: "mahnwesen"},

	{Key: "buchhaltung.exportieren", Name: "Buchhaltung exportieren", Module: "buchhaltungsexport"},
	{Key: "buchhaltung.einstellen", Name: "Buchhaltungsexport einstellen", Module: "buchhaltungsexport"},

	{Key: "kundendokumente.lesen", Name: "Kundendokumente ansehen", Module: "kundendokumente"},
	{Key: "kundendokumente.hochladen", Name: "Kundendokumente hochladen", Module: "kundendokumente"},

	{Key: "webhooks.verwalten", Name: "Webhooks verwalten", Module: "webhooks"},

	{Key: "chat.nutzen", Name: "Chat nutzen", Module: "chat"},
	{Key: "chatraeume.verwalten", Name: "Chaträume verwalten", Module: "chat"},
	{Key: "chatnachrichten.loeschen", Name: "Chatnachrichten löschen", Module: "chat"},
}

// Account kinds: a login is linked either to an employee or to a client.
const (
	kindStaff  = "personal"
	kindClient = "kunde"
)

// kindOf is the kind of a login linked to clientID ("" for no client).
func kindOf(clientID string) string {
	if clientID != "" {
		return kindClient
	}
	return kindStaff
}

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

var systemRoles = []SystemRole{
	{Key: "buero", Name: "Admin", Legacy: "office", Kind: kindStaff},
	{Key: "geschaeftsfuehrung", Name: "Geschäftsführung", Kind: kindStaff},
	{Key: "verwaltung", Name: "Verwaltung", Kind: kindStaff},
	{Key: "pdl", Name: "Pflegedienstleitung", Legacy: "pdl", Kind: kindStaff, Grants: []string{
		"uebersicht.lesen:alle", "zugaenge.verwalten:alle", "klienten.lesen:alle", "klienten.bearbeiten",
		"mitarbeitende.lesen:alle", "mitarbeitende.bearbeiten", "kataloge.bearbeiten",
		"bankverbindung.lesen", "datenschutz.verwalten", "aenderungen.lesen", "feiertage.lesen",
		"personalakte.lesen", "verguetung.lesen:alle",
		"dienstplan.lesen:alle", "dienstplan.bearbeiten:alle",
		"einsaetze.lesen:alle", "einsaetze.durchfuehren:alle", "einsaetze.umplanen:alle", "einsaetze.hinweisen:alle",
		"einsaetze.korrigieren:alle", "leistungen.freigeben:alle", "arbeitszeit.korrigieren:alle",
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
		"chat.nutzen", "chatraeume.verwalten", "chatnachrichten.loeschen",
	}},
	{Key: "teamleitung", Name: "Teamleitung", Legacy: "teamlead", Kind: kindStaff, Grants: []string{
		"uebersicht.lesen:alle", "zugaenge.verwalten:team", "klienten.lesen:alle", "mitarbeitende.lesen:alle",
		"feiertage.lesen", "verguetung.lesen:team", "dienstplan.lesen:alle", "dienstplan.bearbeiten:team",
		"einsaetze.lesen:alle", "einsaetze.durchfuehren:team", "einsaetze.umplanen:team", "einsaetze.hinweisen:team",
		"leistungen.freigeben:team", "arbeitszeit.korrigieren:team",
		"anhaenge.lesen:team", "anhaenge.hochladen:team",
		"abwesenheiten.lesen:alle", "abwesenheiten.beantragen:team", "abwesenheiten.freigeben:team",
		"fahrten.lesen:team", "fahrten.korrigieren:team",
		"fahrtkostenabrechnungen.lesen:team", "fahrtkostenabrechnungen.einreichen:team",
		"fahrtkostenabrechnungen.freigeben:team",
		"chat.nutzen", "chatraeume.verwalten",
	}},
	{Key: "betreuungskraft", Name: "Betreuungskraft", Legacy: "field", Kind: kindStaff, Grants: []string{
		"uebersicht.lesen:eigene", "mitarbeitende.lesen:eigene", "feiertage.lesen",
		"einsaetze.lesen:eigene", "einsaetze.durchfuehren:eigene",
		"anhaenge.lesen:eigene", "anhaenge.hochladen:eigene",
		"abwesenheiten.lesen:eigene", "abwesenheiten.beantragen:eigene",
		"fahrten.lesen:eigene", "fahrtkostenabrechnungen.lesen:eigene",
		"fahrtkostenabrechnungen.einreichen:eigene", "chat.nutzen",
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
		if r.Legacy != "" {
			systemRoleByLegacy[r.Legacy] = r
		}
		g, err := roleGrants(r)
		if err != nil {
			panic(err)
		}
		systemRoleGrantsMap[r.Key] = g
	}
}

var (
	adminOnlyPermissions = []string{"module.verwalten", "rollen.verwalten", "webhooks.verwalten"}
	executivePermissions = []string{
		"mandant.verwalten", "kilometersaetze.festlegen", "buchhaltung.einstellen",
		"mahnwesen.einstellen", "datenschutz.verwalten", "kundenpreise.festlegen",
	}
	// Verwaltung gets every new permission except the ones listed here or above.
	notForVerwaltung = []string{"chatnachrichten.loeschen"}
)

func allGrantsExcept(excluded ...string) Grants {
	grants := Grants{}
	for _, p := range permissions {
		if !slices.Contains(excluded, p.Key) {
			grants[p.Key] = ScopeAll
		}
	}
	return grants
}

func roleGrants(r SystemRole) (Grants, error) {
	switch r.Key {
	case "buero":
		return allGrantsExcept(), nil
	case "geschaeftsfuehrung":
		return allGrantsExcept(adminOnlyPermissions...), nil
	case "verwaltung":
		return allGrantsExcept(slices.Concat(adminOnlyPermissions, executivePermissions, notForVerwaltung)...), nil
	}
	g := Grants{}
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
		out.widen(systemRoleGrantsMap[key])
	}
	return out
}

// widen adds other's grants to g; per permission the widest scope wins.
func (g Grants) widen(other Grants) {
	for perm, s := range other {
		if s > g[perm] {
			g[perm] = s
		}
	}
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

// chatPermission reports whether permission belongs to the staff chat, which no
// client role or client login may hold.
func chatPermission(permission string) bool { return permissionByKey[permission].Module == "chat" }

// scopedLater lists permissions that gained scopes after roles stored them
// without one; such a stored grant reaches the whole tenant, as it did.
var scopedLater = []string{"zugaenge.verwalten", "verguetung.lesen"}

// parseGrant reads a stored grant against the catalog: the permission and the
// scope it is held with (ScopeAll for a permission without scopes).
func parseGrant(grant string) (string, Scope, error) {
	key, scopeName, hasScope := strings.Cut(grant, ":")
	p, ok := permissionByKey[key]
	if !ok {
		return "", ScopeNone, fmt.Errorf("unknown permission %q", key)
	}
	if !hasScope && slices.Contains(scopedLater, key) {
		return key, ScopeAll, nil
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
