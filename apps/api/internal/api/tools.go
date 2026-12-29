package api

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"matthias/api/internal/auth"
)

type ToolContext struct {
	Ctx      context.Context
	Q        Querier
	TenantID string
	Claims   *Caller
	// Permission is the running tool's permission; its scope narrows the data.
	Permission string
}

// withTeamScope appends the parameters teamScopeCond refers to.
func (tc *ToolContext) withTeamScope(args ...any) []any {
	return append(args, teamScopeParams(tc.Claims, tc.Permission)...)
}

type Tool struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	// Permission is what a caller needs to see and run the tool; empty means
	// every signed-in caller. The tool belongs to the permission's module.
	Permission string `json:"-"`
	// ReadPermission, when set, is the permission whose scope narrows the data
	// the tool returns instead of Permission's. The caller needs both. A read
	// tool that the permission to carry out a visit makes available uses it to
	// follow the read grant, so the tool reads what the REST list reads.
	ReadPermission string `json:"-"`
	// MinScope is the narrowest scope of Permission that suffices; tools that
	// report across employees or clients need more than an own scope.
	MinScope Scope `json:"-"`
	// MaxScope, when set, is the widest scope the tool serves: the list_my_*
	// tools answer for the linked client only, so wider grants use the general
	// tools instead.
	MaxScope Scope `json:"-"`
	// Write marks tools that change data. In LLM mode the model can only propose
	// them; they run after the user confirms (see pending_actions.go).
	Write bool `json:"-"`
	// Title is the German display name MCP clients show for the tool.
	Title string `json:"-"`
	// Idempotent marks write tools whose repetition leaves the data as the
	// first call did. Read tools are always idempotent.
	Idempotent  bool           `json:"-"`
	InputSchema map[string]any `json:"inputSchema"`
	Run         func(*ToolContext, map[string]any) (any, error)
}

// ToolAnnotations is the MCP tool annotation object. All hints are sent
// explicitly because MCP's defaults (destructive, not idempotent) are the
// cautious ones and would misdescribe the read tools.
type ToolAnnotations struct {
	Title           string `json:"title"`
	ReadOnlyHint    bool   `json:"readOnlyHint"`
	DestructiveHint bool   `json:"destructiveHint"`
	IdempotentHint  bool   `json:"idempotentHint"`
	OpenWorldHint   bool   `json:"openWorldHint"`
}

// annotations derives the hints from Write. No tool deletes data and all of
// them stay inside the tenant, so destructiveHint and openWorldHint are false.
func (t Tool) annotations() ToolAnnotations {
	return ToolAnnotations{Title: t.Title, ReadOnlyHint: !t.Write, IdempotentHint: !t.Write || t.Idempotent}
}

// Allowed reports whether grants reach the tool.
func (t Tool) Allowed(g Grants) bool {
	if t.Permission == "" {
		return true
	}
	scope := g.scope(t.Permission)
	if t.ReadPermission != "" && !g.has(t.ReadPermission) {
		return false
	}
	return scope >= max(t.MinScope, ScopeOwn) && (t.MaxScope == ScopeNone || scope <= t.MaxScope)
}

// scopePermission is the permission whose scope narrows the tool's data.
func (t Tool) scopePermission() string {
	if t.ReadPermission != "" {
		return t.ReadPermission
	}
	return t.Permission
}

// Module is the module the tool's permission belongs to; tools without a
// permission are part of the core.
func (t Tool) Module() string {
	if t.Permission == "" {
		return "kern"
	}
	return permissionByKey[t.Permission].Module
}

func allTools() []Tool { return append(coreTools(), changeTools()...) }

func coreTools() []Tool {
	object := func(props map[string]any, required ...string) map[string]any {
		schema := map[string]any{"type": "object", "properties": props}
		if len(required) > 0 {
			schema["required"] = required
		}
		return schema
	}
	str := func(desc string) map[string]any {
		return map[string]any{"type": "string", "description": desc}
	}
	num := func(desc string) map[string]any {
		return map[string]any{"type": "number", "description": desc}
	}
	tools := []Tool{
		{
			Name:        "whoami",
			Title:       "Angemeldeten Benutzer anzeigen",
			Description: "Gibt Rolle, Mandant und Team des angemeldeten Benutzers zurück.",
			InputSchema: object(map[string]any{}),
			Run: func(tc *ToolContext, _ map[string]any) (any, error) {
				return map[string]any{
					"userId": tc.Claims.UserID, "employeeId": tc.Claims.EmployeeID,
					"name": tc.Claims.Name, "roles": tc.Claims.roleNames(),
					"tenant": tc.Claims.TenantName, "team": tc.Claims.Team,
				}, nil
			},
		},
		{
			Name:        "dashboard_summary",
			Title:       "Kennzahlen anzeigen",
			Description: "Liefert Kennzahlen: aktive Kunden, Mitarbeitende, Ist-Stunden, offene Rechnungen, Urlaubsanträge und Budgetwarnungen.",
			Permission:  "uebersicht.lesen",
			MinScope:    ScopeTeam,
			InputSchema: object(map[string]any{}),
			Run:         runDashboardSummary,
		},
		{
			Name:        "list_clients",
			Title:       "Kunden auflisten",
			Description: "Listet aktive Kunden mit Pflegegrad, Budget und Verbrauch. Optional nach Name oder Ort filtern.",
			Permission:  "klienten.lesen",
			MinScope:    ScopeAll,
			InputSchema: object(map[string]any{"query": str("Name oder Ort")}),
			Run:         runListClients,
		},
		{
			Name:        "budget_warnings",
			Title:       "Budgetwarnungen anzeigen",
			Description: "Listet Kunden, deren erbrachte, noch nicht abgerechnete Einsätze 80 Prozent des verfügbaren Entlastungsbetrags erreichen, sortiert nach Anteil.",
			Permission:  "uebersicht.lesen",
			MinScope:    ScopeTeam,
			InputSchema: object(map[string]any{}),
			Run:         runBudgetWarnings,
		},
		{
			Name:        "list_today_visits",
			Title:       "Heutige Einsätze auflisten",
			Description: "Listet die heutigen Einsätze. Feldkräfte sehen ausschließlich ihre eigenen Einsätze.",
			Permission:  "einsaetze.durchfuehren",
			InputSchema: object(map[string]any{}),
			Run:         runTodayVisits,
		},
		{
			Name:        "list_pending_absences",
			Title:       "Offene Abwesenheitsanträge auflisten",
			Description: "Listet offene Urlaubs- und Abwesenheitsanträge.",
			Permission:  "abwesenheiten.freigeben",
			InputSchema: object(map[string]any{}),
			Run:         runPendingAbsences,
		},
		{
			Name:        "approve_absence",
			Title:       "Urlaubsantrag genehmigen",
			Idempotent:  true,
			Description: "Genehmigt einen offenen Urlaubsantrag. Angeben: Antrags-ID oder ID bzw. Name der Mitarbeiter:in (mindestens eines). Bei mehreren Treffen werden die Kandidaten mit IDs gelistet.",
			Permission:  "abwesenheiten.freigeben",
			Write:       true,
			InputSchema: object(map[string]any{
				"absenceId":    str("ID des Antrags, siehe list_pending_absences. Antrags-ID, Mitarbeiter:in-ID oder Name angeben."),
				"employeeId":   str("ID der Mitarbeiter:in. Antrags-ID, Mitarbeiter:in-ID oder Name angeben."),
				"employeeName": str("Name der Mitarbeiter:in, z. B. Sabine Vogt. Antrags-ID, Mitarbeiter:in-ID oder Name angeben."),
			}),
			Run: runApproveAbsence,
		},
		{
			Name:        "list_open_invoices",
			Title:       "Offene Rechnungen auflisten",
			Description: "Listet ausgestellte, noch offene Rechnungen mit Fälligkeit und Überfälligkeit.",
			Permission:  "rechnungen.lesen",
			MinScope:    ScopeAll,
			InputSchema: object(map[string]any{}),
			Run:         runOpenInvoices,
		},
		{
			Name:        "list_trips",
			Title:       "Fahrtkosten eines Monats zusammenfassen",
			Description: "Fasst Fahrtkosten eines Monats zusammen: Fahrten, Kilometer und Betrag. Ohne Angabe gilt der laufende Monat.",
			Permission:  "fahrten.lesen",
			MinScope:    ScopeTeam,
			InputSchema: object(map[string]any{"month": str("Monat als JJJJ-MM, Standard ist der laufende Monat")}),
			Run:         runListTrips,
		},
		{
			Name:        "approve_travel_statement",
			Title:       "Fahrtkostenabrechnung genehmigen",
			Idempotent:  true,
			Description: "Genehmigt die eingereichte Monatsabrechnung. Angeben: Abrechnungs-ID oder ID bzw. Name der Mitarbeiter:in (mindestens eines). Bei mehreren Treffen werden die Kandidaten mit IDs gelistet.",
			Permission:  "fahrtkostenabrechnungen.freigeben",
			Write:       true,
			InputSchema: object(map[string]any{
				"statementId":  str("ID der Abrechnung. Abrechnungs-ID, Mitarbeiter:in-ID oder Name angeben."),
				"employeeId":   str("ID der Mitarbeiter:in. Abrechnungs-ID, Mitarbeiter:in-ID oder Name angeben."),
				"employeeName": str("Name der Mitarbeiter:in. Abrechnungs-ID, Mitarbeiter:in-ID oder Name angeben."),
			}),
			Run: runApproveTravelStatement,
		},
		{
			Name:        "plan_visit",
			Title:       "Wiederkehrenden Einsatz planen",
			Description: "Plant einen wiederkehrenden Einsatz für Kunde und Mitarbeiter:in an einem Wochentag. Für Kunde und für Mitarbeiter:in je Name oder ID angeben; bei mehreren Treffen werden die Kandidaten mit IDs gelistet.",
			Permission:  "dienstplan.bearbeiten",
			Write:       true,
			InputSchema: object(map[string]any{
				"clientId":     str("ID des Kunden. Kunden-ID oder Name angeben."),
				"clientName":   str("Name des Kunden. Kunden-ID oder Name angeben."),
				"employeeId":   str("ID der Mitarbeiter:in. Mitarbeiter:in-ID oder Name angeben."),
				"employeeName": str("Name der Mitarbeiter:in. Mitarbeiter:in-ID oder Name angeben."),
				"weekday":      num("Wochentag 1=Montag bis 7=Sonntag"),
				"startTime":    str("Startzeit HH:MM"),
				"endTime":      str("Endzeit HH:MM"),
			}, "weekday", "startTime", "endTime"),
			Run: runPlanVisit,
		},
		{
			Name:        "create_client",
			Title:       "Kunden anlegen",
			Description: "Legt einen neuen Kunden mit Pflegegrad, Ort und optionalem Kostenträger (Name oder ID) an. Ein unbekannter oder mehrdeutiger Kostenträger bricht ab, statt den Kunden ohne Kostenträger anzulegen.",
			Permission:  "klienten.bearbeiten",
			Write:       true,
			InputSchema: object(map[string]any{
				"firstName": str("Vorname"),
				"lastName":  str("Nachname"),
				"careLevel": num("Pflegegrad 1 bis 5"),
				"city":      str("Ort"),
				"payerId":   str("Optionale ID des Kostenträgers"),
				"payerName": str("Optionaler Name des Kostenträgers"),
			}, "firstName", "lastName", "careLevel", "city"),
			Run: runCreateClient,
		},
	}
	tools = append(tools, invoiceVisitTools()...)
	tools = append(tools, readTools()...)
	return append(tools, absenceTravelTools()...)
}

// toolsFor lists the tools grants reach, for the assistant and MCP alike.
// toolsFor lists the tools of the caller's active modules that their
// permissions allow.
func toolsFor(c *Caller) []Tool {
	out := make([]Tool, 0, 12)
	for _, t := range allTools() {
		if c.moduleActive(t.Module()) && t.Allowed(c.Grants) {
			out = append(out, t)
		}
	}
	return out
}

func findTool(name string, c *Caller) (Tool, error) {
	for _, t := range allTools() {
		if t.Name == name {
			if !c.moduleActive(t.Module()) {
				return Tool{}, unknownToolError(name)
			}
			if !t.Allowed(c.Grants) {
				return Tool{}, &toolUnavailable{
					Status: http.StatusForbidden, Name: name,
					message: fmt.Sprintf("tool %q is not available with your permissions", name),
				}
			}
			return t, nil
		}
	}
	return Tool{}, unknownToolError(name)
}

func unknownToolError(name string) error {
	return &toolUnavailable{Status: http.StatusNotFound, message: fmt.Sprintf("unknown tool %q", name)}
}

func (s *Server) runTool(r *http.Request, name string, args map[string]any) (any, error) {
	started := time.Now()
	tool, err := findTool(name, claimsFrom(r.Context()))
	if err != nil {
		var unavailable *toolUnavailable
		logged := unknownTool
		if errors.As(err, &unavailable) && unavailable.Name != "" {
			logged = unavailable.Name
		}
		s.recordToolCall(r, logged, "", nil, err, started)
		return nil, err
	}
	return s.runFoundTool(r, tool, args)
}

// runFoundTool runs a tool that findTool approved and records the call. A
// writing tool that names no action of its own leaves the default action
// tool.<name>.
func (s *Server) runFoundTool(r *http.Request, tool Tool, args map[string]any) (any, error) {
	claims := claimsFrom(r.Context())
	buf := actionBufferFrom(r.Context())
	named := 0
	if buf != nil {
		named = buf.len()
	}
	started := time.Now()
	result, err := s.runToolIsolated(r, tool, args, claims)
	s.recordToolCall(r, tool.Name, tool.Module(), args, err, started)
	if err != nil {
		// The tool's work was rolled back, and so are the actions it named.
		if buf != nil {
			buf.truncate(named)
		}
		s.audit(r, "assistant.tool.error", "tool", "", map[string]any{"tool": tool.Name, "args": args}, map[string]any{"error": err.Error()})
		return nil, err
	}
	// Only a tool that changes data records what it returned; a read-only one
	// would copy the data it read into the audit log.
	var audited any
	if tool.Write {
		audited = result
	}
	own := buf != nil && buf.len() > named
	s.audit(r, "assistant.tool", "tool", "", map[string]any{"tool": tool.Name, "args": args}, audited)
	if tool.Write && !own {
		s.audit(r, "tool."+tool.Name, "tool", firstUUIDArg(args), nil, map[string]string{"tool": tool.Name})
	}
	return result, nil
}

// firstUUIDArg is the first argument, in name order, whose value is a UUID.
func firstUUIDArg(args map[string]any) string {
	if ids := uuidArgs(args); len(ids) > 0 {
		return ids[0]
	}
	return ""
}

// runToolIsolated runs the tool in a savepoint. A failing statement would
// otherwise abort the request transaction, so a later tool call in the same
// request (assistant loop) would fail and the audit rows would be lost.
func (s *Server) runToolIsolated(r *http.Request, tool Tool, args map[string]any, claims *Caller) (any, error) {
	q := s.q(r)
	tx, inTx := q.(pgx.Tx)
	if inTx {
		sp, err := tx.Begin(r.Context())
		if err != nil {
			return nil, err
		}
		tx, q = sp, sp
	}
	result, err := tool.Run(&ToolContext{Ctx: r.Context(), Q: q, TenantID: claims.TenantID, Claims: claims, Permission: tool.scopePermission()}, args)
	if inTx {
		if err != nil {
			_ = tx.Rollback(context.Background())
		} else if cerr := tx.Commit(r.Context()); cerr != nil {
			return nil, cerr
		}
	}
	return result, err
}

func argString(args map[string]any, key string) string {
	v, _ := args[key].(string)
	return strings.TrimSpace(v)
}

func argInt(args map[string]any, key string) int {
	switch v := args[key].(type) {
	case float64:
		return int(v)
	case int:
		return v
	}
	return 0
}

func runDashboardSummary(tc *ToolContext, _ map[string]any) (any, error) {
	var clients, employees, openInvoices, openCents, pending int
	scope := teamScopeCond("e.team", "e.id", 2)
	params := tc.withTeamScope(tc.TenantID)
	err := tc.Q.QueryRow(tc.Ctx, `
		SELECT
			(SELECT count(*) FROM clients WHERE tenant_id=$1 AND status='active'),
			(SELECT count(*) FROM employees e WHERE e.tenant_id=$1 AND e.active
			   AND (e.exit_date IS NULL OR e.exit_date >= date_trunc('month', CURRENT_DATE)) AND `+scope+`),
			(SELECT count(*) FROM invoices WHERE tenant_id=$1 AND status='issued'),
			(SELECT COALESCE(SUM(total_cents),0) FROM invoices WHERE tenant_id=$1 AND status='issued'),
			(SELECT count(*) FROM absences a JOIN employees e ON e.id=a.employee_id
			  WHERE a.tenant_id=$1 AND a.status='requested' AND `+scope+`)`,
		params...).Scan(&clients, &employees, &openInvoices, &openCents, &pending)
	if err != nil {
		return nil, err
	}
	warnings, err := budgetWarningList(tc)
	if err != nil {
		return nil, err
	}
	var actual float64
	_ = tc.Q.QueryRow(tc.Ctx, `
		SELECT COALESCE(SUM(EXTRACT(EPOCH FROM (v.actual_end-v.actual_start))/3600.0),0)
		FROM visits v JOIN employees e ON e.id=v.employee_id
		WHERE v.tenant_id=$1 AND v.status='completed'
		AND date_trunc('month',v.planned_start)=date_trunc('month',CURRENT_DATE) AND `+scope, params...).Scan(&actual)
	summary := map[string]any{
		"activeClients": clients, "activeEmployees": employees,
		"actualHours": round1(actual), "pendingAbsences": pending,
		"budgetWarnings": len(warnings),
	}
	if scopeOf(tc.Claims, "rechnungen.lesen") == ScopeAll {
		summary["openInvoices"] = openInvoices
		summary["openInvoiceCents"] = openCents
	}
	return summary, nil
}

func runListClients(tc *ToolContext, args map[string]any) (any, error) {
	query := "%" + strings.ToLower(argString(args, "query")) + "%"
	rows, err := tc.Q.Query(tc.Ctx, `
		SELECT c.id::text, c.first_name || ' ' || c.last_name, COALESCE(l.care_level, 0)
		FROM clients c LEFT JOIN LATERAL client_care_level_on(c.id, CURRENT_DATE) l ON true
		WHERE c.tenant_id=$1 AND c.status='active'
		  AND (lower(c.first_name || ' ' || c.last_name) LIKE $2 OR lower(c.city) LIKE $2)
		ORDER BY c.last_name LIMIT 25`, tc.TenantID, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]map[string]any, 0, 25)
	for rows.Next() {
		var id, name string
		var care int
		if err := rows.Scan(&id, &name, &care); err != nil {
			return nil, err
		}
		out = append(out, map[string]any{"id": id, "name": name, "careLevel": care})
	}
	rows.Close()
	budgets, err := clientBudgets(tc.Ctx, tc.Q, tc.TenantID, nil, budgetToday(), false)
	if err != nil {
		return nil, err
	}
	for _, c := range out {
		b := budgets[c["id"].(string)]
		c["availableCents"], c["usedCents"] = b.AvailableCents, b.PendingCents
	}
	return map[string]any{"count": len(out), "clients": out}, nil
}

// budgetWarningList lists active payer-billed clients whose completed,
// unbilled visits reach 80 percent of the available Entlastungsbetrag, the
// highest share first.
func budgetWarningList(tc *ToolContext) ([]map[string]any, error) {
	budgets, err := clientBudgets(tc.Ctx, tc.Q, tc.TenantID, nil, budgetToday(), false)
	if err != nil {
		return nil, err
	}
	rows, err := tc.Q.Query(tc.Ctx, `
		SELECT id::text, first_name || ' ' || last_name FROM clients
		WHERE tenant_id=$1 AND status='active' AND billing_mode='assignment'`, tc.TenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]map[string]any, 0, 10)
	for rows.Next() {
		var id, name string
		if err := rows.Scan(&id, &name); err != nil {
			return nil, err
		}
		if b := budgets[id]; b.warns() {
			out = append(out, map[string]any{"id": id, "name": name, "availableCents": b.AvailableCents,
				"usedCents": b.PendingCents, "percent": b.Percent})
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		pi, pj := out[i]["percent"].(float64), out[j]["percent"].(float64)
		return pi > pj || pi == pj && out[i]["name"].(string) < out[j]["name"].(string)
	})
	return out, rows.Err()
}

func runBudgetWarnings(tc *ToolContext, _ map[string]any) (any, error) {
	out, err := budgetWarningList(tc)
	if err != nil {
		return nil, err
	}
	return map[string]any{"count": len(out), "warnings": out}, nil
}

func runTodayVisits(tc *ToolContext, _ map[string]any) (any, error) {
	return runListVisits(tc, nil)
}

func runPendingAbsences(tc *ToolContext, _ map[string]any) (any, error) {
	rows, err := tc.Q.Query(tc.Ctx, `
		SELECT a.id::text, a.employee_id::text, e.first_name || ' ' || e.last_name, a.type,
		       to_char(a.start_date,'DD.MM.YYYY'), to_char(a.end_date,'DD.MM.YYYY'), a.days
		FROM absences a JOIN employees e ON e.id=a.employee_id
		WHERE a.tenant_id=$1 AND a.status='requested' AND `+teamScopeCond("e.team", "e.id", 2)+`
		ORDER BY a.start_date`, tc.withTeamScope(tc.TenantID)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]map[string]any, 0, 10)
	for rows.Next() {
		var id, employeeID, name, typ, start, end string
		var days float64
		if err := rows.Scan(&id, &employeeID, &name, &typ, &start, &end, &days); err != nil {
			return nil, err
		}
		out = append(out, map[string]any{"id": id, "employeeId": employeeID, "employee": name, "type": typ, "start": start, "end": end, "days": days})
	}
	return map[string]any{"count": len(out), "absences": out}, nil
}

func runApproveAbsence(tc *ToolContext, args map[string]any) (any, error) {
	name := argString(args, "employeeName")
	employeeID := argString(args, "employeeId")
	absenceID := argString(args, "absenceId")
	if name == "" && employeeID == "" && absenceID == "" {
		return nil, fmt.Errorf("absenceId, employeeId oder employeeName ist erforderlich")
	}
	absence, err := tc.pick("Offener Urlaubsantrag", "absenceId", name, `
		SELECT a.id::text, e.first_name || ' ' || e.last_name,
		       a.type || ' ' || to_char(a.start_date,'DD.MM.YYYY') || '–' || to_char(a.end_date,'DD.MM.YYYY')
		       || ', employeeId: ' || e.id::text
		FROM absences a JOIN employees e ON e.id=a.employee_id
		WHERE a.tenant_id=$1 AND a.status='requested'
		  AND ($2='' OR a.id::text=$2) AND ($3='' OR e.id::text=$3)
		  AND ($4='' OR e.first_name || ' ' || e.last_name ILIKE '%' || $4 || '%')
		  AND `+teamScopeCond("e.team", "e.id", 5)+`
		ORDER BY a.start_date, a.id`,
		tc.withTeamScope(tc.TenantID, absenceID, employeeID, name)...)
	if err != nil {
		return nil, err
	}
	item, aerr := tc.env().approveAbsence(absence.ID)
	if aerr != nil {
		return nil, toolRefusal(aerr)
	}
	return map[string]any{"approved": true, "id": item.ID, "employee": absence.Name, "start": germanDate(item.StartDate), "end": germanDate(item.EndDate)}, nil
}

func runOpenInvoices(tc *ToolContext, _ map[string]any) (any, error) {
	rows, err := tc.Q.Query(tc.Ctx, `
		SELECT i.id::text, i.client_id::text, COALESCE(i.number,'—'), c.first_name || ' ' || c.last_name, i.total_cents,
		       COALESCE(to_char(i.due_date,'DD.MM.YYYY'),''),
		       GREATEST(0, CURRENT_DATE - COALESCE(i.due_date, CURRENT_DATE))::int, `+activeDunningBlock+`
		FROM invoices i JOIN clients c ON c.id=i.client_id
		WHERE i.tenant_id=$1 AND i.status='issued'
		ORDER BY i.issued_at`, tc.TenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]map[string]any, 0, 20)
	for rows.Next() {
		var id, clientID, number, client, due string
		var cents, overdue int
		var blocked bool
		if err := rows.Scan(&id, &clientID, &number, &client, &cents, &due, &overdue, &blocked); err != nil {
			return nil, err
		}
		// The reason of a dunning block stays with the invoice; the tool only says there is one.
		out = append(out, map[string]any{"id": id, "clientId": clientID, "number": number, "client": client, "amountCents": cents, "dueDate": due, "daysOverdue": overdue, "dunningBlocked": blocked})
	}
	return map[string]any{"count": len(out), "invoices": out}, nil
}

func runListTrips(tc *ToolContext, args map[string]any) (any, error) {
	month, err := parseMonthArg(args)
	if err != nil {
		return nil, err
	}
	var label string
	var count int
	var km float64
	var cents int
	err = tc.Q.QueryRow(tc.Ctx, `
		SELECT to_char(COALESCE($2::date, CURRENT_DATE),'YYYY-MM'),
		       count(*), COALESCE(SUM(t.distance_km),0), COALESCE(SUM(t.amount_cents),0)
		FROM trips t JOIN employees e ON e.id=t.employee_id
		WHERE t.tenant_id=$1 AND t.status <> 'discarded'
		  AND date_trunc('month',t.trip_date)=date_trunc('month',COALESCE($2::date, CURRENT_DATE))
		  AND `+teamScopeCond("e.team", "e.id", 3),
		tc.withTeamScope(tc.TenantID, month)...).Scan(&label, &count, &km, &cents)
	if err != nil {
		return nil, err
	}
	return map[string]any{"month": label, "count": count, "kilometers": round1(km), "amountCents": cents}, nil
}

func runApproveTravelStatement(tc *ToolContext, args map[string]any) (any, error) {
	name := argString(args, "employeeName")
	employeeID := argString(args, "employeeId")
	statementID := argString(args, "statementId")
	if name == "" && employeeID == "" && statementID == "" {
		return nil, fmt.Errorf("statementId, employeeId oder employeeName ist erforderlich")
	}
	statement, err := tc.pick("Eingereichte Fahrtkostenabrechnung", "statementId", name, `
		SELECT ts.id::text, e.first_name || ' ' || e.last_name,
		       to_char(ts.period_start,'DD.MM.YYYY') || '–' || to_char(ts.period_end,'DD.MM.YYYY')
		       || ', employeeId: ' || e.id::text
		FROM travel_statements ts JOIN employees e ON e.id=ts.employee_id
		WHERE ts.tenant_id=$1 AND ts.status='submitted'
		  AND ($2='' OR ts.id::text=$2) AND ($3='' OR e.id::text=$3)
		  AND ($4='' OR e.first_name || ' ' || e.last_name ILIKE '%' || $4 || '%')
		  AND `+teamScopeCond("e.team", "e.id", 5)+`
		ORDER BY ts.period_start, ts.id`,
		tc.withTeamScope(tc.TenantID, statementID, employeeID, name)...)
	if err != nil {
		return nil, err
	}
	item, aerr := tc.env().approveTravelStatement(statement.ID)
	if aerr != nil {
		return nil, toolRefusal(aerr)
	}
	return map[string]any{"approved": true, "id": item.ID, "employee": statement.Name,
		"period": germanDate(item.PeriodStart) + " – " + germanDate(item.PeriodEnd), "amountCents": item.TotalCents}, nil
}

func runPlanVisit(tc *ToolContext, args map[string]any) (any, error) {
	start := argString(args, "startTime")
	end := argString(args, "endTime")
	weekday := argInt(args, "weekday")
	if weekday < 1 || weekday > 7 || start == "" || end == "" {
		return nil, fmt.Errorf("weekday, startTime und endTime sind erforderlich")
	}
	clientName, clientID := argString(args, "clientName"), argString(args, "clientId")
	employeeName, employeeID := argString(args, "employeeName"), argString(args, "employeeId")
	if clientName == "" && clientID == "" {
		return nil, fmt.Errorf("clientId oder clientName ist erforderlich")
	}
	if employeeName == "" && employeeID == "" {
		return nil, fmt.Errorf("employeeId oder employeeName ist erforderlich")
	}
	client, err := tc.resolveClient(clientName, clientID)
	if err != nil {
		return nil, err
	}
	employee, err := tc.resolveEmployee(employeeName, employeeID)
	if err != nil {
		return nil, err
	}
	// The tool plans open-ended series, which must not run past an exit.
	var exit *time.Time
	if err := tc.Q.QueryRow(tc.Ctx, `SELECT exit_date FROM employees WHERE id=$1`, employee.ID).Scan(&exit); err != nil {
		return nil, err
	}
	if exit != nil {
		return nil, fmt.Errorf("Mitarbeiter:in scheidet am %s aus – bitte die Serie in der Einsatzplanung mit Enddatum anlegen", exit.Format("02.01.2006"))
	}
	var serviceID string
	if err := tc.Q.QueryRow(tc.Ctx, `SELECT id::text FROM service_types WHERE tenant_id=$1 AND active ORDER BY price_cents DESC LIMIT 1`, tc.TenantID).Scan(&serviceID); err != nil {
		return nil, fmt.Errorf("keine Leistungsart gefunden")
	}
	var id string
	err = tc.Q.QueryRow(tc.Ctx, `
		INSERT INTO assignments (tenant_id, client_id, employee_id, service_type_id, weekday, start_time, end_time, valid_from, active)
		VALUES ($1,$2,$3,$4,$5,$6,$7,CURRENT_DATE,true) RETURNING id::text`,
		tc.TenantID, client.ID, employee.ID, serviceID, weekday, start, end).Scan(&id)
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"planned": true, "id": id, "clientId": client.ID, "client": client.Name,
		"employeeId": employee.ID, "employee": employee.Name, "weekday": weekday, "start": start, "end": end}, nil
}

func runCreateClient(tc *ToolContext, args map[string]any) (any, error) {
	first := argString(args, "firstName")
	last := argString(args, "lastName")
	city := argString(args, "city")
	care := argInt(args, "careLevel")
	if first == "" || last == "" || care < 1 || care > 5 {
		return nil, fmt.Errorf("firstName, lastName und careLevel 1-5 sind erforderlich")
	}
	var payerID any
	if name, id := argString(args, "payerName"), argString(args, "payerId"); name != "" || id != "" {
		payer, err := tc.resolvePayer(name, id)
		if err != nil {
			return nil, err
		}
		payerID = payer.ID
	}
	var id string
	err := tc.Q.QueryRow(tc.Ctx, `
		INSERT INTO clients (tenant_id, first_name, last_name, birth_date, care_level, city, payer_id, billing_mode, assignment_signed, status)
		VALUES ($1,$2,$3,'1950-01-01',$4,$5,$6,'assignment',true,'active') RETURNING id::text`,
		tc.TenantID, first, last, care, city, payerID).Scan(&id)
	if err != nil {
		return nil, err
	}
	return map[string]any{"created": true, "id": id, "name": first + " " + last, "careLevel": care, "city": city}, nil
}

func newAPIKey() (string, string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", "", err
	}
	key := "nk_" + base64.RawURLEncoding.EncodeToString(buf)
	return key, hashAPIKey(key), nil
}

func hashAPIKey(key string) string { return auth.HashToken(key) }

// germanDate turns YYYY-MM-DD into DD.MM.YYYY and leaves anything else as it is.
func germanDate(iso string) string {
	t, err := time.Parse("2006-01-02", iso)
	if err != nil {
		return iso
	}
	return t.Format("02.01.2006")
}
