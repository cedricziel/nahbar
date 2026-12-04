package api

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"maps"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"matthias/api/internal/auth"
)

type ToolContext struct {
	Ctx      context.Context
	Q        Querier
	TenantID string
	Claims   *auth.Claims
}

// withTeamScope appends the parameters teamScopeCond refers to.
func (tc *ToolContext) withTeamScope(args ...any) []any {
	return append(args, teamScopeParams(tc.Claims)...)
}

type Tool struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Roles       []string `json:"-"`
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

func (t Tool) Allowed(role string) bool {
	for _, r := range t.Roles {
		if r == role {
			return true
		}
	}
	return false
}

func allTools() []Tool {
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
	// with merges schema keywords into an object schema.
	with := func(schema, extra map[string]any) map[string]any {
		maps.Copy(schema, extra)
		return schema
	}
	// needsOneOf states that at least one of the keys must be given; the tool
	// accepts a name or an ID for the same record.
	needsOneOf := func(keys ...string) map[string]any {
		alternatives := make([]map[string]any, 0, len(keys))
		for _, k := range keys {
			alternatives = append(alternatives, map[string]any{"required": []string{k}})
		}
		return map[string]any{"anyOf": alternatives}
	}
	return []Tool{
		{
			Name:        "whoami",
			Title:       "Angemeldeten Benutzer anzeigen",
			Description: "Gibt Rolle, Mandant und Team des angemeldeten Benutzers zurück.",
			Roles:       []string{"office", "pdl", "teamlead", "field", "client"},
			InputSchema: object(map[string]any{}),
			Run: func(tc *ToolContext, _ map[string]any) (any, error) {
				return map[string]any{
					"userId": tc.Claims.UserID, "employeeId": tc.Claims.EmployeeID,
					"name": tc.Claims.Name, "role": tc.Claims.Role,
					"tenant": tc.Claims.TenantName, "team": tc.Claims.Team,
				}, nil
			},
		},
		{
			Name:        "dashboard_summary",
			Title:       "Kennzahlen anzeigen",
			Description: "Liefert Kennzahlen: aktive Kunden, Mitarbeitende, Ist-Stunden, offene Rechnungen, Urlaubsanträge und Budgetwarnungen.",
			Roles:       []string{"office", "pdl", "teamlead"},
			InputSchema: object(map[string]any{}),
			Run:         runDashboardSummary,
		},
		{
			Name:        "list_clients",
			Title:       "Kunden auflisten",
			Description: "Listet aktive Kunden mit Pflegegrad, Budget und Verbrauch. Optional nach Name oder Ort filtern.",
			Roles:       []string{"office", "pdl", "teamlead"},
			InputSchema: object(map[string]any{"query": str("Name oder Ort")}),
			Run:         runListClients,
		},
		{
			Name:        "budget_warnings",
			Title:       "Budgetwarnungen anzeigen",
			Description: "Listet Kunden ab 80 Prozent Budgetverbrauch, sortiert nach Verbrauch.",
			Roles:       []string{"office", "pdl", "teamlead"},
			InputSchema: object(map[string]any{}),
			Run:         runBudgetWarnings,
		},
		{
			Name:        "list_today_visits",
			Title:       "Heutige Einsätze auflisten",
			Description: "Listet die heutigen Einsätze. Feldkräfte sehen ausschließlich ihre eigenen Einsätze.",
			Roles:       []string{"office", "pdl", "teamlead", "field"},
			InputSchema: object(map[string]any{}),
			Run:         runTodayVisits,
		},
		{
			Name:        "list_pending_absences",
			Title:       "Offene Abwesenheitsanträge auflisten",
			Description: "Listet offene Urlaubs- und Abwesenheitsanträge.",
			Roles:       []string{"office", "pdl", "teamlead"},
			InputSchema: object(map[string]any{}),
			Run:         runPendingAbsences,
		},
		{
			Name:        "approve_absence",
			Title:       "Urlaubsantrag genehmigen",
			Idempotent:  true,
			Description: "Genehmigt einen offenen Urlaubsantrag über die ID des Antrags oder den Mitarbeiter (Name oder ID). Bei mehreren Treffen werden die Kandidaten mit IDs gelistet.",
			Roles:       []string{"office", "pdl", "teamlead"},
			Write:       true,
			InputSchema: with(object(map[string]any{
				"absenceId":    str("ID des Antrags, siehe list_pending_absences"),
				"employeeId":   str("ID des Mitarbeiters"),
				"employeeName": str("Name des Mitarbeiters, z. B. Sabine Vogt"),
			}), needsOneOf("absenceId", "employeeId", "employeeName")),
			Run: runApproveAbsence,
		},
		{
			Name:        "list_open_invoices",
			Title:       "Offene Rechnungen auflisten",
			Description: "Listet ausgestellte, noch offene Rechnungen mit Fälligkeit und Überfälligkeit.",
			Roles:       []string{"office", "pdl"},
			InputSchema: object(map[string]any{}),
			Run:         runOpenInvoices,
		},
		{
			Name:        "list_trips",
			Title:       "Fahrtkosten des Monats zusammenfassen",
			Description: "Fasst Fahrtkosten des laufenden Monats zusammen: Fahrten, Kilometer und Betrag.",
			Roles:       []string{"office", "pdl", "teamlead"},
			InputSchema: object(map[string]any{}),
			Run:         runListTrips,
		},
		{
			Name:        "approve_travel_statement",
			Title:       "Fahrtkostenabrechnung genehmigen",
			Idempotent:  true,
			Description: "Genehmigt die eingereichte Monatsabrechnung über die ID der Abrechnung oder den Mitarbeiter (Name oder ID). Bei mehreren Treffen werden die Kandidaten mit IDs gelistet.",
			Roles:       []string{"office", "pdl", "teamlead"},
			Write:       true,
			InputSchema: with(object(map[string]any{
				"statementId":  str("ID der Abrechnung"),
				"employeeId":   str("ID des Mitarbeiters"),
				"employeeName": str("Name des Mitarbeiters"),
			}), needsOneOf("statementId", "employeeId", "employeeName")),
			Run: runApproveTravelStatement,
		},
		{
			Name:        "plan_visit",
			Title:       "Wiederkehrenden Einsatz planen",
			Description: "Plant einen wiederkehrenden Einsatz für Kunde und Mitarbeiter an einem Wochentag. Kunde und Mitarbeiter lassen sich über Name oder ID angeben; bei mehreren Treffen werden die Kandidaten mit IDs gelistet.",
			Roles:       []string{"office", "pdl", "teamlead"},
			Write:       true,
			InputSchema: with(object(map[string]any{
				"clientId":     str("ID des Kunden"),
				"clientName":   str("Name des Kunden"),
				"employeeId":   str("ID des Mitarbeiters"),
				"employeeName": str("Name des Mitarbeiters"),
				"weekday":      num("Wochentag 1=Montag bis 7=Sonntag"),
				"startTime":    str("Startzeit HH:MM"),
				"endTime":      str("Endzeit HH:MM"),
			}, "weekday", "startTime", "endTime"), map[string]any{"allOf": []any{
				needsOneOf("clientId", "clientName"), needsOneOf("employeeId", "employeeName"),
			}}),
			Run: runPlanVisit,
		},
		{
			Name:        "create_client",
			Title:       "Kunden anlegen",
			Description: "Legt einen neuen Kunden mit Pflegegrad, Ort und optionalem Kostenträger (Name oder ID) an. Ein unbekannter oder mehrdeutiger Kostenträger bricht ab, statt den Kunden ohne Kostenträger anzulegen.",
			Roles:       []string{"office", "pdl"},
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
}

func toolsForRole(role string) []Tool {
	out := make([]Tool, 0, 12)
	for _, t := range allTools() {
		if t.Allowed(role) {
			out = append(out, t)
		}
	}
	return out
}

func findTool(name, role string) (Tool, error) {
	for _, t := range allTools() {
		if t.Name == name {
			if !t.Allowed(role) {
				return Tool{}, fmt.Errorf("tool %q is not available for role %q", name, role)
			}
			return t, nil
		}
	}
	return Tool{}, fmt.Errorf("unknown tool %q", name)
}

func (s *Server) runTool(r *http.Request, name string, args map[string]any) (any, error) {
	claims := claimsFrom(r.Context())
	tool, err := findTool(name, claims.Role)
	if err != nil {
		return nil, err
	}
	result, err := s.runToolIsolated(r, tool, args, claims)
	if err != nil {
		s.audit(r, "assistant.tool.error", "tool", "", map[string]any{"tool": name, "args": args}, map[string]any{"error": err.Error()})
		return nil, err
	}
	s.audit(r, "assistant.tool", "tool", "", map[string]any{"tool": name, "args": args}, result)
	return result, nil
}

// runToolIsolated runs the tool in a savepoint. A failing statement would
// otherwise abort the request transaction, so a later tool call in the same
// request (assistant loop) would fail and the audit rows would be lost.
func (s *Server) runToolIsolated(r *http.Request, tool Tool, args map[string]any, claims *auth.Claims) (any, error) {
	q := s.q(r)
	tx, inTx := q.(pgx.Tx)
	if inTx {
		sp, err := tx.Begin(r.Context())
		if err != nil {
			return nil, err
		}
		tx, q = sp, sp
	}
	result, err := tool.Run(&ToolContext{Ctx: r.Context(), Q: q, TenantID: claims.TenantID, Claims: claims}, args)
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
	var clients, employees, openInvoices, openCents, pending, warnings int
	scope := teamScopeCond("e.team", 2)
	params := tc.withTeamScope(tc.TenantID)
	err := tc.Q.QueryRow(tc.Ctx, `
		SELECT
			(SELECT count(*) FROM clients WHERE tenant_id=$1 AND status='active'),
			(SELECT count(*) FROM employees e WHERE e.tenant_id=$1 AND e.active
			   AND (e.exit_date IS NULL OR e.exit_date >= date_trunc('month', CURRENT_DATE)) AND `+scope+`),
			(SELECT count(*) FROM invoices WHERE tenant_id=$1 AND status='issued'),
			(SELECT COALESCE(SUM(total_cents),0) FROM invoices WHERE tenant_id=$1 AND status='issued'),
			(SELECT count(*) FROM absences a JOIN employees e ON e.id=a.employee_id
			  WHERE a.tenant_id=$1 AND a.status='requested' AND `+scope+`),
			(SELECT count(*) FROM clients WHERE tenant_id=$1 AND status='active' AND budget_cents > 0
			   AND COALESCE((SELECT SUM(ROUND(v.price_cents * EXTRACT(EPOCH FROM (v.actual_end-v.actual_start))/3600.0))
			                 FROM visits v WHERE v.client_id=clients.id AND v.status='completed'
			                 AND date_trunc('month',v.planned_start)=date_trunc('month',CURRENT_DATE)),0) >= budget_cents * 0.8)`,
		params...).Scan(&clients, &employees, &openInvoices, &openCents, &pending, &warnings)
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
		"budgetWarnings": warnings,
	}
	if isBillingRole(tc.Claims.Role) {
		summary["openInvoices"] = openInvoices
		summary["openInvoiceCents"] = openCents
	}
	return summary, nil
}

func runListClients(tc *ToolContext, args map[string]any) (any, error) {
	query := "%" + strings.ToLower(argString(args, "query")) + "%"
	rows, err := tc.Q.Query(tc.Ctx, `
		SELECT c.id::text, c.first_name || ' ' || c.last_name, c.care_level, c.budget_cents,
		       COALESCE((SELECT SUM(ROUND(v.price_cents * EXTRACT(EPOCH FROM (v.actual_end-v.actual_start))/3600.0))
		                 FROM visits v WHERE v.client_id=c.id AND v.status='completed'
		                 AND date_trunc('month',v.planned_start)=date_trunc('month',CURRENT_DATE)),0)
		FROM clients c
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
		var care, budget, used int
		if err := rows.Scan(&id, &name, &care, &budget, &used); err != nil {
			return nil, err
		}
		out = append(out, map[string]any{"id": id, "name": name, "careLevel": care, "budgetCents": budget, "usedCents": used})
	}
	return map[string]any{"count": len(out), "clients": out}, nil
}

func runBudgetWarnings(tc *ToolContext, _ map[string]any) (any, error) {
	rows, err := tc.Q.Query(tc.Ctx, `
		SELECT id, name, budget_cents, used FROM (
			SELECT c.id::text AS id, c.first_name || ' ' || c.last_name AS name, c.budget_cents,
			       COALESCE((SELECT SUM(ROUND(v.price_cents * EXTRACT(EPOCH FROM (v.actual_end-v.actual_start))/3600.0))
			                 FROM visits v WHERE v.client_id=c.id AND v.status='completed'
			                 AND date_trunc('month',v.planned_start)=date_trunc('month',CURRENT_DATE)),0)::int AS used
			FROM clients c
			WHERE c.tenant_id=$1 AND c.status='active' AND c.budget_cents > 0) usage
		WHERE used * 100 >= budget_cents * 80
		ORDER BY used::float / budget_cents DESC, name`, tc.TenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]map[string]any, 0, 10)
	for rows.Next() {
		var id, name string
		var budget, used int
		if err := rows.Scan(&id, &name, &budget, &used); err != nil {
			return nil, err
		}
		percent := float64(used) / float64(budget) * 100
		out = append(out, map[string]any{"id": id, "name": name, "budgetCents": budget, "usedCents": used, "percent": round1(percent)})
	}
	return map[string]any{"count": len(out), "warnings": out}, nil
}

func runTodayVisits(tc *ToolContext, _ map[string]any) (any, error) {
	args := []any{tc.TenantID}
	var filter string
	if tc.Claims.Role == "field" {
		if tc.Claims.EmployeeID == "" {
			return nil, fmt.Errorf("dem Benutzer ist keine Mitarbeiter:in zugeordnet")
		}
		args = append(args, tc.Claims.EmployeeID)
		filter = " AND v.employee_id=$2 AND v.published_at IS NOT NULL"
	} else {
		filter = " AND " + teamScopeCond("e.team", 2)
		args = tc.withTeamScope(args...)
	}
	rows, err := tc.Q.Query(tc.Ctx, `
		SELECT v.id::text, v.client_id::text, v.employee_id::text, to_char(v.planned_start,'HH24:MI'),
		       c.first_name || ' ' || c.last_name, e.first_name || ' ' || e.last_name, s.name, v.status
		FROM visits v
		JOIN clients c ON c.id=v.client_id
		JOIN employees e ON e.id=v.employee_id
		JOIN service_types s ON s.id=v.service_type_id
		WHERE v.tenant_id=$1 AND v.planned_start::date=CURRENT_DATE`+filter+`
		ORDER BY v.planned_start`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]map[string]any, 0, 20)
	for rows.Next() {
		var id, clientID, employeeID, at, client, employee, service, status string
		if err := rows.Scan(&id, &clientID, &employeeID, &at, &client, &employee, &service, &status); err != nil {
			return nil, err
		}
		out = append(out, map[string]any{
			"id": id, "clientId": clientID, "employeeId": employeeID,
			"time": at, "client": client, "employee": employee, "service": service, "status": status})
	}
	return map[string]any{"count": len(out), "visits": out}, nil
}

func runPendingAbsences(tc *ToolContext, _ map[string]any) (any, error) {
	rows, err := tc.Q.Query(tc.Ctx, `
		SELECT a.id::text, a.employee_id::text, e.first_name || ' ' || e.last_name, a.type,
		       to_char(a.start_date,'DD.MM.YYYY'), to_char(a.end_date,'DD.MM.YYYY'), a.days
		FROM absences a JOIN employees e ON e.id=a.employee_id
		WHERE a.tenant_id=$1 AND a.status='requested' AND `+teamScopeCond("e.team", 2)+`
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
		  AND `+teamScopeCond("e.team", 5)+`
		ORDER BY a.start_date, a.id`,
		tc.withTeamScope(tc.TenantID, absenceID, employeeID, name)...)
	if err != nil {
		return nil, err
	}
	var start, end string
	err = tc.Q.QueryRow(tc.Ctx, `
		UPDATE absences SET status='approved', decided_at=now(), decided_by=$3
		WHERE id=$1 AND tenant_id=$2 AND status='requested'
		RETURNING to_char(start_date,'DD.MM.YYYY'), to_char(end_date,'DD.MM.YYYY')`,
		absence.ID, tc.TenantID, tc.Claims.UserID).Scan(&start, &end)
	if err == pgx.ErrNoRows {
		return nil, fmt.Errorf("kein offener Urlaubsantrag gefunden")
	}
	if err != nil {
		return nil, err
	}
	return map[string]any{"approved": true, "id": absence.ID, "employee": absence.Name, "start": start, "end": end}, nil
}

func runOpenInvoices(tc *ToolContext, _ map[string]any) (any, error) {
	rows, err := tc.Q.Query(tc.Ctx, `
		SELECT i.id::text, i.client_id::text, COALESCE(i.number,'—'), c.first_name || ' ' || c.last_name, i.total_cents,
		       COALESCE(to_char(i.issued_at + interval '14 days','DD.MM.YYYY'),''),
		       GREATEST(0, EXTRACT(DAY FROM (now() - (i.issued_at + interval '14 days')))::int)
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
		if err := rows.Scan(&id, &clientID, &number, &client, &cents, &due, &overdue); err != nil {
			return nil, err
		}
		out = append(out, map[string]any{"id": id, "clientId": clientID, "number": number, "client": client, "amountCents": cents, "dueDate": due, "daysOverdue": overdue})
	}
	return map[string]any{"count": len(out), "invoices": out}, nil
}

func runListTrips(tc *ToolContext, _ map[string]any) (any, error) {
	var count int
	var km float64
	var cents int
	err := tc.Q.QueryRow(tc.Ctx, `
		SELECT count(*), COALESCE(SUM(t.distance_km),0), COALESCE(SUM(t.amount_cents),0)
		FROM trips t JOIN employees e ON e.id=t.employee_id
		WHERE t.tenant_id=$1 AND t.status <> 'discarded' AND date_trunc('month',t.trip_date)=date_trunc('month',CURRENT_DATE)
		  AND `+teamScopeCond("e.team", 2),
		tc.withTeamScope(tc.TenantID)...).Scan(&count, &km, &cents)
	if err != nil {
		return nil, err
	}
	return map[string]any{"count": count, "kilometers": round1(km), "amountCents": cents}, nil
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
		  AND `+teamScopeCond("e.team", 5)+`
		ORDER BY ts.period_start, ts.id`,
		tc.withTeamScope(tc.TenantID, statementID, employeeID, name)...)
	if err != nil {
		return nil, err
	}
	var start, end string
	var cents int
	err = tc.Q.QueryRow(tc.Ctx, `
		UPDATE travel_statements SET status='approved', approved_at=now(), approved_by=$3
		WHERE id=$1 AND tenant_id=$2 AND status='submitted'
		RETURNING to_char(period_start,'DD.MM.YYYY'), to_char(period_end,'DD.MM.YYYY'), total_cents`,
		statement.ID, tc.TenantID, tc.Claims.UserID).Scan(&start, &end, &cents)
	if err == pgx.ErrNoRows {
		return nil, fmt.Errorf("keine eingereichte Fahrtkostenabrechnung gefunden")
	}
	if err != nil {
		return nil, err
	}
	return map[string]any{"approved": true, "id": statement.ID, "employee": statement.Name, "period": start + " – " + end, "amountCents": cents}, nil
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
		INSERT INTO clients (tenant_id, first_name, last_name, birth_date, care_level, city, payer_id, billing_mode, assignment_signed, budget_cents, status)
		VALUES ($1,$2,$3,'1950-01-01',$4,$5,$6,'assignment',true,13100,'active') RETURNING id::text`,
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
	sum := sha256.Sum256([]byte(key))
	return key, hex.EncodeToString(sum[:]), nil
}

func hashAPIKey(key string) string {
	sum := sha256.Sum256([]byte(key))
	return hex.EncodeToString(sum[:])
}
