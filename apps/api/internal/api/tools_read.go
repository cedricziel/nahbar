package api

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"time"
)

// The read tools below mirror the access rules of the REST list endpoints:
// an own scope confines to the linked employee's records, a team scope to the
// led team (see scope.go), and clients see only their own published data.

const (
	// readLimit caps a list so one answer stays small enough for an LLM.
	readLimit = 200
	// maxVisitDays and maxAbsenceDays bound a date range.
	maxVisitDays   = 31
	maxAbsenceDays = 366
	// clientVisitSpanDays is how far list_my_visits looks ahead without a "to".
	clientVisitSpanDays = 30
)

// readLimitSQL fetches one row more than readLimit, which shows that a list was cut.
var readLimitSQL = " LIMIT " + strconv.Itoa(readLimit+1)

var (
	absenceStatuses   = []string{"requested", "approved", "rejected", "cancelled"}
	statementStatuses = []string{"draft", "submitted", "approved", "rejected"}
	invoiceStatuses   = []string{"draft", "issued", "paid", "cancelled"}
)

func readTools() []Tool {
	object := func(props map[string]any) map[string]any {
		return map[string]any{"type": "object", "properties": props}
	}
	str := func(desc string) map[string]any {
		return map[string]any{"type": "string", "description": desc}
	}
	num := func(desc string) map[string]any {
		return map[string]any{"type": "number", "description": desc}
	}
	staff := []string{"office", "pdl", "teamlead", "field"}
	from := str("Beginn als JJJJ-MM-TT")
	to := str("Ende als JJJJ-MM-TT, einschließlich")
	employee := map[string]any{
		"employeeId":   str("ID der Mitarbeiter:in. Mitarbeiter:in-ID oder Name angeben. Feldkräfte sehen immer nur ihre eigenen Daten."),
		"employeeName": str("Name der Mitarbeiter:in. Mitarbeiter:in-ID oder Name angeben. Feldkräfte sehen immer nur ihre eigenen Daten."),
	}
	// withEmployee adds the employee filter to a tool's own properties.
	withEmployee := func(props map[string]any) map[string]any {
		maps.Copy(props, employee)
		return props
	}
	return []Tool{
		{
			Name:  "list_visits",
			Title: "Einsätze eines Zeitraums auflisten",
			Description: "Listet Einsätze eines Zeitraums von höchstens 31 Tagen, standardmäßig den heutigen Tag. " +
				"Optional nach Mitarbeiter:in oder Kunde (Name oder ID) filtern. Feldkräfte sehen ausschließlich ihre eigenen veröffentlichten Einsätze.",
			Roles: staff,
			InputSchema: object(withEmployee(map[string]any{
				"from":       from,
				"to":         to,
				"clientId":   str("ID des Kunden. Kunden-ID oder Name angeben."),
				"clientName": str("Name des Kunden. Kunden-ID oder Name angeben."),
			})),
			Run: runListVisits,
		},
		{
			Name:  "list_travel_statements",
			Title: "Fahrtkostenabrechnungen auflisten",
			Description: "Listet Fahrtkostenabrechnungen mit ID, Zeitraum, Kilometern, Betrag und Status. Optional nach Monat und Status filtern. " +
				"Die ID dient als statementId für approve_travel_statement. Feldkräfte sehen nur ihre eigenen Abrechnungen.",
			Roles: staff,
			InputSchema: object(map[string]any{
				"month":  str("Monat als JJJJ-MM"),
				"status": str("draft, submitted, approved, rejected oder all (Standard)"),
			}),
			Run: runListTravelStatements,
		},
		{
			Name:  "list_absences",
			Title: "Abwesenheiten auflisten",
			Description: "Listet Urlaubs- und Abwesenheitsanträge aller Status, die den Zeitraum berühren. Optional nach Status, Zeitraum von höchstens 366 Tagen und Mitarbeiter:in filtern. " +
				"Feldkräfte sehen nur ihre eigenen Abwesenheiten.",
			Roles: staff,
			InputSchema: object(withEmployee(map[string]any{
				"status": str("requested, approved, rejected, cancelled oder all (Standard)"),
				"from":   from,
				"to":     to,
			})),
			Run: runListAbsences,
		},
		{
			Name:  "absence_balance",
			Title: "Urlaubskonto anzeigen",
			Description: "Zeigt Anspruch, Übertrag, genehmigte und beantragte Urlaubstage sowie den Resturlaub eines Jahres. " +
				"Feldkräfte sehen ihr eigenes Konto; sonst Mitarbeiter:in per ID oder Name angeben.",
			Roles: staff,
			InputSchema: object(withEmployee(map[string]any{
				"year": num("Jahr, Standard ist das laufende Jahr"),
			})),
			Run: runAbsenceBalance,
		},
		{
			Name:        "list_my_invoices",
			Title:       "Eigene Rechnungen auflisten",
			Description: "Listet die Rechnungen des angemeldeten Kunden. Entwürfe bleiben ausgeblendet.",
			Roles:       []string{"client"},
			InputSchema: object(map[string]any{"status": str("issued, paid, cancelled oder all (Standard)")}),
			Run:         runListMyInvoices,
		},
		{
			Name:  "list_my_visits",
			Title: "Eigene Einsätze auflisten",
			Description: "Listet die veröffentlichten Einsätze des angemeldeten Kunden mit dem Vornamen der Betreuungskraft. " +
				"Ohne Zeitraum die nächsten 30 Tage; der Zeitraum umfasst höchstens 31 Tage.",
			Roles:       []string{"client"},
			InputSchema: object(map[string]any{"from": from, "to": to}),
			Run:         runListMyVisits,
		},
	}
}

func parseDayArg(args map[string]any, key string) (*time.Time, error) {
	v := argString(args, key)
	if v == "" {
		return nil, nil
	}
	d, err := parseDate(v)
	if err != nil {
		return nil, fmt.Errorf("%s muss ein Datum im Format JJJJ-MM-TT sein", key)
	}
	return &d, nil
}

// parseDayRange reads the optional from and to arguments and rejects a range
// that ends before it starts or spans more than maxDays days.
func parseDayRange(args map[string]any, maxDays int) (from, to *time.Time, err error) {
	if from, err = parseDayArg(args, "from"); err != nil {
		return nil, nil, err
	}
	if to, err = parseDayArg(args, "to"); err != nil {
		return nil, nil, err
	}
	if from != nil && to != nil {
		if to.Before(*from) {
			return nil, nil, fmt.Errorf("to liegt vor from")
		}
		if int(to.Sub(*from).Hours()/24)+1 > maxDays {
			return nil, nil, fmt.Errorf("der Zeitraum darf höchstens %d Tage umfassen", maxDays)
		}
	}
	return from, to, nil
}

// parseMonthArg returns the first day of the month in args["month"], or nil.
func parseMonthArg(args map[string]any) (*time.Time, error) {
	v := argString(args, "month")
	if v == "" {
		return nil, nil
	}
	m, err := time.Parse("2006-01", v)
	if err != nil {
		return nil, fmt.Errorf("month muss das Format JJJJ-MM haben")
	}
	return &m, nil
}

// statusArg returns the status filter, "" for none, and rejects values the
// column cannot hold.
func statusArg(args map[string]any, allowed []string) (string, error) {
	v := argString(args, "status")
	if v == "" || v == "all" {
		return "", nil
	}
	if !slices.Contains(allowed, v) {
		return "", fmt.Errorf("status muss einer von %s oder all sein", strings.Join(allowed, ", "))
	}
	return v, nil
}

// requireOwnEmployee returns the employee a field user is linked to.
func (tc *ToolContext) requireOwnEmployee() (string, error) {
	if tc.Claims.EmployeeID == "" {
		return "", fmt.Errorf("dem Benutzer ist keine Mitarbeiter:in zugeordnet")
	}
	return tc.Claims.EmployeeID, nil
}

// employeeFilter resolves employeeId or employeeName to an employee inside the
// caller's team scope, or "" when neither is given. An own scope of permission
// always confines to the linked employee, like in the REST endpoints.
func (tc *ToolContext) employeeFilter(permission string, args map[string]any) (string, error) {
	if ownOnly(tc.Claims, permission) {
		return tc.requireOwnEmployee()
	}
	name, id := argString(args, "employeeName"), argString(args, "employeeId")
	if name == "" && id == "" {
		return "", nil
	}
	employee, err := tc.resolveEmployee(name, id)
	return employee.ID, err
}

// listResult wraps items, trimmed to readLimit, and flags a cut list.
func listResult(key string, items []map[string]any) map[string]any {
	truncated := len(items) > readLimit
	if truncated {
		items = items[:readLimit]
	}
	return map[string]any{"count": len(items), key: items, "truncated": truncated}
}

// visitQuery selects visits in the days from..to. A missing from falls back to
// to, then to today; a missing to ends spanDays after from.
type visitQuery struct {
	from, to      *time.Time
	spanDays      int
	employeeID    string
	clientID      string
	publishedOnly bool
	// forClient hides the carer's ID and surname.
	forClient bool
}

func (tc *ToolContext) queryVisits(q visitQuery) (any, error) {
	rows, err := tc.Q.Query(tc.Ctx, `
		SELECT v.id::text, v.client_id::text, v.employee_id::text, to_char(v.planned_start,'YYYY-MM-DD'), to_char(v.planned_start,'HH24:MI'),
		       c.first_name || ' ' || c.last_name,
		       CASE WHEN $8 THEN e.first_name ELSE e.first_name || ' ' || e.last_name END, s.name, v.status
		FROM visits v
		JOIN clients c ON c.id=v.client_id
		JOIN employees e ON e.id=v.employee_id
		JOIN service_types s ON s.id=v.service_type_id
		WHERE v.tenant_id=$1
		  AND v.planned_start::date >= COALESCE($2::date, $3::date, CURRENT_DATE)
		  AND v.planned_start::date <= COALESCE($3::date, COALESCE($2::date, CURRENT_DATE) + $4::int)
		  AND ($5='' OR v.employee_id::text=$5) AND ($6='' OR v.client_id::text=$6)
		  AND (NOT $7 OR v.published_at IS NOT NULL)
		  AND `+teamScopeCond("e.team", 9)+`
		ORDER BY v.planned_start, v.id `+readLimitSQL,
		tc.withTeamScope("einsaetze.lesen", tc.TenantID, q.from, q.to, q.spanDays, q.employeeID, q.clientID, q.publishedOnly, q.forClient)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]map[string]any, 0, 20)
	for rows.Next() {
		var id, clientID, employeeID, date, at, client, employee, service, status string
		if err := rows.Scan(&id, &clientID, &employeeID, &date, &at, &client, &employee, &service, &status); err != nil {
			return nil, err
		}
		visit := map[string]any{
			"id": id, "clientId": clientID, "date": date, "time": at,
			"client": client, "employee": employee, "service": service, "status": status}
		if !q.forClient {
			visit["employeeId"] = employeeID
		}
		out = append(out, visit)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return listResult("visits", out), nil
}

func runListVisits(tc *ToolContext, args map[string]any) (any, error) {
	from, to, err := parseDayRange(args, maxVisitDays)
	if err != nil {
		return nil, err
	}
	employeeID, err := tc.employeeFilter("einsaetze.durchfuehren", args)
	if err != nil {
		return nil, err
	}
	var clientID string
	if name, id := argString(args, "clientName"), argString(args, "clientId"); name != "" || id != "" {
		client, err := tc.resolveClient(name, id)
		if err != nil {
			return nil, err
		}
		clientID = client.ID
	}
	return tc.queryVisits(visitQuery{
		from: from, to: to, employeeID: employeeID, clientID: clientID,
		publishedOnly: ownOnly(tc.Claims, "einsaetze.durchfuehren"),
	})
}

func (tc *ToolContext) requireOwnClient() (string, error) {
	if tc.Claims.ClientID == "" {
		return "", fmt.Errorf("dem Benutzer ist kein Kunde zugeordnet")
	}
	return tc.Claims.ClientID, nil
}

func runListMyVisits(tc *ToolContext, args map[string]any) (any, error) {
	clientID, err := tc.requireOwnClient()
	if err != nil {
		return nil, err
	}
	from, to, err := parseDayRange(args, maxVisitDays)
	if err != nil {
		return nil, err
	}
	return tc.queryVisits(visitQuery{
		from: from, to: to, spanDays: clientVisitSpanDays, clientID: clientID,
		publishedOnly: true, forClient: true,
	})
}

func runListTravelStatements(tc *ToolContext, args map[string]any) (any, error) {
	month, err := parseMonthArg(args)
	if err != nil {
		return nil, err
	}
	status, err := statusArg(args, statementStatuses)
	if err != nil {
		return nil, err
	}
	ownEmployee, err := tc.employeeFilter("fahrtkostenabrechnungen.lesen", nil)
	if err != nil {
		return nil, err
	}
	rows, err := tc.Q.Query(tc.Ctx, `
		SELECT ts.id::text, ts.employee_id::text, e.first_name || ' ' || e.last_name,
		       to_char(ts.period_start,'YYYY-MM-DD'), to_char(ts.period_end,'YYYY-MM-DD'),
		       ts.total_km, ts.total_cents, ts.status
		FROM travel_statements ts JOIN employees e ON e.id=ts.employee_id
		WHERE ts.tenant_id=$1 AND ($2='' OR ts.employee_id::text=$2)
		  AND ($3::date IS NULL OR (ts.period_start >= $3::date AND ts.period_start < $3::date + interval '1 month'))
		  AND ($4='' OR ts.status=$4) AND `+teamScopeCond("e.team", 5)+`
		ORDER BY ts.period_start DESC, e.last_name, ts.id`,
		tc.withTeamScope("fahrtkostenabrechnungen.lesen", tc.TenantID, ownEmployee, month, status)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]map[string]any, 0, 12)
	for rows.Next() {
		var id, employeeID, employee, start, end, st string
		var km float64
		var cents int
		if err := rows.Scan(&id, &employeeID, &employee, &start, &end, &km, &cents, &st); err != nil {
			return nil, err
		}
		out = append(out, map[string]any{
			"id": id, "employeeId": employeeID, "employee": employee, "periodStart": start, "periodEnd": end,
			"totalKm": round1(km), "totalCents": cents, "status": st})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return map[string]any{"count": len(out), "statements": out}, nil
}

func runListAbsences(tc *ToolContext, args map[string]any) (any, error) {
	from, to, err := parseDayRange(args, maxAbsenceDays)
	if err != nil {
		return nil, err
	}
	status, err := statusArg(args, absenceStatuses)
	if err != nil {
		return nil, err
	}
	employeeID, err := tc.employeeFilter("abwesenheiten.lesen", args)
	if err != nil {
		return nil, err
	}
	rows, err := tc.Q.Query(tc.Ctx, `
		SELECT a.id::text, a.employee_id::text, e.first_name || ' ' || e.last_name, a.type,
		       to_char(a.start_date,'YYYY-MM-DD'), to_char(a.end_date,'YYYY-MM-DD'), a.days, a.status, a.note
		FROM absences a JOIN employees e ON e.id=a.employee_id
		WHERE a.tenant_id=$1 AND ($2='' OR a.employee_id::text=$2) AND ($3='' OR a.status=$3)
		  AND ($4::date IS NULL OR a.end_date >= $4::date) AND ($5::date IS NULL OR a.start_date <= $5::date)
		  AND `+teamScopeCond("e.team", 6)+`
		ORDER BY a.start_date DESC, e.last_name, a.id `+readLimitSQL,
		tc.withTeamScope("abwesenheiten.lesen", tc.TenantID, employeeID, status, from, to)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]map[string]any, 0, 20)
	for rows.Next() {
		var id, empID, employee, typ, start, end, st, note string
		var days float64
		if err := rows.Scan(&id, &empID, &employee, &typ, &start, &end, &days, &st, &note); err != nil {
			return nil, err
		}
		out = append(out, map[string]any{
			"id": id, "employeeId": empID, "employee": employee, "type": typ,
			"start": start, "end": end, "days": days, "status": st, "note": note})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return listResult("absences", out), nil
}

func runAbsenceBalance(tc *ToolContext, args map[string]any) (any, error) {
	year := time.Now().Year()
	if _, given := args["year"]; given {
		if year = argInt(args, "year"); year < 2000 || year > 2200 {
			return nil, fmt.Errorf("year muss ein vierstelliges Jahr sein")
		}
	}
	name, id := argString(args, "employeeName"), argString(args, "employeeId")
	if ownOnly(tc.Claims, "abwesenheiten.lesen") || (name == "" && id == "") {
		id, name = tc.Claims.EmployeeID, ""
	}
	if id == "" && name == "" {
		return nil, fmt.Errorf("employeeId oder employeeName ist erforderlich")
	}
	employee, err := tc.resolveEmployee(name, id)
	if err != nil {
		return nil, err
	}
	b, err := loadVacationBalance(tc.Ctx, tc.Q, tc.TenantID, employee.ID, year)
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"employeeId": employee.ID, "employee": employee.Name, "year": year,
		"entitlement": b.Entitlement, "carryover": b.Carryover, "approved": b.Approved, "pending": b.Pending,
		"remaining": b.Remaining(), "available": b.Available(),
	}, nil
}

func runListMyInvoices(tc *ToolContext, args map[string]any) (any, error) {
	clientID, err := tc.requireOwnClient()
	if err != nil {
		return nil, err
	}
	status, err := statusArg(args, invoiceStatuses)
	if err != nil {
		return nil, err
	}
	rows, err := tc.Q.Query(tc.Ctx, `
		SELECT i.id::text, COALESCE(i.number,''), to_char(i.period_start,'YYYY-MM-DD'), to_char(i.period_end,'YYYY-MM-DD'),
		       i.status, i.total_cents, COALESCE(to_char(i.issued_at,'YYYY-MM-DD'),''),
		       COALESCE(to_char(i.due_date,'YYYY-MM-DD'),''), COALESCE(to_char(i.paid_at,'YYYY-MM-DD'),'')
		FROM invoices i
		WHERE i.tenant_id=$1 AND i.client_id=$2 AND i.status <> 'draft' AND ($3='' OR i.status=$3)
		ORDER BY i.period_start DESC, i.created_at DESC `+readLimitSQL,
		tc.TenantID, clientID, status)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]map[string]any, 0, 12)
	for rows.Next() {
		var id, number, start, end, st, issued, due, paid string
		var cents int
		if err := rows.Scan(&id, &number, &start, &end, &st, &cents, &issued, &due, &paid); err != nil {
			return nil, err
		}
		out = append(out, map[string]any{
			"id": id, "number": number, "periodStart": start, "periodEnd": end, "status": st,
			"totalCents": cents, "issuedAt": issued, "dueDate": due, "paidAt": paid})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return listResult("invoices", out), nil
}
