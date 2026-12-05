package api

import (
	"fmt"
	"time"
)

// absenceTravelTools are the write tools that decline, request and cancel
// absences and that submit or decline travel statements. Each one resolves its
// target like approve_absence does and then runs the same core function as the
// REST action, so rules, side effects and audit entries are identical.
func absenceTravelTools() []Tool {
	object := func(props map[string]any, required ...string) map[string]any {
		schema := map[string]any{"type": "object", "properties": props}
		if len(required) > 0 {
			schema["required"] = required
		}
		return schema
	}
	str := func(desc string) map[string]any { return map[string]any{"type": "string", "description": desc} }
	approvers := []string{"office", "pdl", "teamlead"}
	return []Tool{
		{
			Name:        "reject_absence",
			Title:       "Urlaubsantrag ablehnen",
			Idempotent:  true,
			Description: "Lehnt einen offenen Urlaubs- oder Abwesenheitsantrag ab. Angeben: Antrags-ID oder ID bzw. Name der Mitarbeiter:in (mindestens eines), optional ein Grund. Bei mehreren Treffen werden die Kandidaten mit IDs gelistet.",
			Roles:       approvers,
			Write:       true,
			InputSchema: object(map[string]any{
				"absenceId":    str("ID des Antrags, siehe list_pending_absences. Antrags-ID, Mitarbeiter:in-ID oder Name angeben."),
				"employeeId":   str("ID der Mitarbeiter:in. Antrags-ID, Mitarbeiter:in-ID oder Name angeben."),
				"employeeName": str("Name der Mitarbeiter:in. Antrags-ID, Mitarbeiter:in-ID oder Name angeben."),
				"reason":       str("Optionaler Grund, den die Mitarbeiter:in sieht. Ohne Angabe: „Antrag abgelehnt“."),
			}),
			Run: runRejectAbsence,
		},
		{
			Name:        "cancel_absence",
			Title:       "Abwesenheit stornieren",
			Idempotent:  true,
			Description: "Zieht einen offenen Antrag zurück oder storniert eine genehmigte Abwesenheit, die noch nicht vorbei ist. Feldkräfte erreichen nur ihre eigenen Abwesenheiten, Teamleitungen nur die ihres Teams. Angeben: Antrags-ID, Mitarbeiter:in-ID oder -Name oder Beginn (mindestens eines). Bei mehreren Treffen werden die Kandidaten mit IDs gelistet.",
			Roles:       []string{"office", "pdl", "teamlead", "field"},
			Write:       true,
			InputSchema: object(map[string]any{
				"absenceId":    str("ID der Abwesenheit. Antrags-ID, Mitarbeiter:in-ID, Name oder Beginn angeben."),
				"employeeId":   str("ID der Mitarbeiter:in. Für Feldkräfte entfällt die Angabe, es zählen nur eigene Abwesenheiten."),
				"employeeName": str("Name der Mitarbeiter:in. Für Feldkräfte entfällt die Angabe, es zählen nur eigene Abwesenheiten."),
				"startDate":    str("Erster Tag der Abwesenheit, YYYY-MM-DD, um zwischen mehreren zu unterscheiden."),
			}),
			Run: runCancelAbsence,
		},
		{
			Name:        "request_absence",
			Title:       "Abwesenheit beantragen",
			Description: "Beantragt Urlaub oder eine sonstige Abwesenheit bzw. meldet Krankheit. Es gelten dieselben Regeln wie in der App: keine Überschneidung, genug Resturlaub, Urlaub nicht über den Jahreswechsel. Krankmeldungen gelten sofort, Urlaub braucht eine Genehmigung. Feldkräfte beantragen für sich selbst, Büro, PDL und Teamleitung für Mitarbeiter:innen (ID oder Name; ihres Teams bei Teamleitung).",
			Roles:       []string{"office", "pdl", "teamlead", "field"},
			Write:       true,
			InputSchema: object(map[string]any{
				"type":         map[string]any{"type": "string", "description": "vacation (Urlaub), sick (Krankheit) oder other (Sonstiges)"},
				"from":         str("Erster Tag, YYYY-MM-DD"),
				"to":           str("Letzter Tag, YYYY-MM-DD"),
				"note":         str("Optionale Notiz"),
				"employeeId":   str("ID der Mitarbeiter:in. Entfällt für Feldkräfte, sie beantragen für sich selbst."),
				"employeeName": str("Name der Mitarbeiter:in. Entfällt für Feldkräfte, sie beantragen für sich selbst."),
			}, "type", "from", "to"),
			Run: runRequestAbsence,
		},
		{
			Name:        "reject_travel_statement",
			Title:       "Fahrtkostenabrechnung ablehnen",
			Idempotent:  true,
			Description: "Lehnt die eingereichte Monatsabrechnung mit einem Grund ab. Angeben: Abrechnungs-ID oder ID bzw. Name der Mitarbeiter:in (mindestens eines) und den Grund. Bei mehreren Treffen werden die Kandidaten mit IDs gelistet.",
			Roles:       approvers,
			Write:       true,
			InputSchema: object(map[string]any{
				"statementId":  str("ID der Abrechnung. Abrechnungs-ID, Mitarbeiter:in-ID oder Name angeben."),
				"employeeId":   str("ID der Mitarbeiter:in. Abrechnungs-ID, Mitarbeiter:in-ID oder Name angeben."),
				"employeeName": str("Name der Mitarbeiter:in. Abrechnungs-ID, Mitarbeiter:in-ID oder Name angeben."),
				"reason":       str("Grund der Ablehnung, den die Mitarbeiter:in sieht"),
			}, "reason"),
			Run: runRejectTravelStatement,
		},
		{
			Name:        "submit_travel_statement",
			Title:       "Fahrtkostenabrechnung einreichen",
			Idempotent:  true,
			Description: "Reicht eine Monatsabrechnung im Status Entwurf oder abgelehnt zur Genehmigung ein. Die Summen werden aus den zugeordneten Fahrten neu berechnet. Feldkräfte reichen nur ihre eigene Abrechnung ein. Angeben: Abrechnungs-ID, Mitarbeiter:in-ID oder -Name oder Monat (mindestens eines). Bei mehreren Treffen werden die Kandidaten mit IDs gelistet.",
			Roles:       []string{"office", "pdl", "teamlead", "field"},
			Write:       true,
			InputSchema: object(map[string]any{
				"statementId":  str("ID der Abrechnung. Abrechnungs-ID, Mitarbeiter:in-ID, Name oder Monat angeben."),
				"employeeId":   str("ID der Mitarbeiter:in. Für Feldkräfte entfällt die Angabe, es zählen nur eigene Abrechnungen."),
				"employeeName": str("Name der Mitarbeiter:in. Für Feldkräfte entfällt die Angabe, es zählen nur eigene Abrechnungen."),
				"month":        str("Abrechnungsmonat YYYY-MM, um zwischen mehreren zu unterscheiden."),
			}),
			Run: runSubmitTravelStatement,
		},
	}
}

func absenceResult(flag string, a Absence) map[string]any {
	return map[string]any{
		flag: true, "id": a.ID, "employeeId": a.EmployeeID, "employee": a.EmployeeName, "type": a.Type,
		"startDate": a.StartDate, "endDate": a.EndDate, "days": a.Days, "status": a.Status, "note": a.Note,
	}
}

func statementResult(flag string, s TravelStatement) map[string]any {
	return map[string]any{
		flag: true, "id": s.ID, "employeeId": s.EmployeeID, "employee": s.EmployeeName,
		"periodStart": s.PeriodStart, "periodEnd": s.PeriodEnd, "totalKm": s.TotalKm,
		"amountCents": s.TotalCents, "status": s.Status, "note": s.Note,
	}
}

// ownEmployee is the employee the caller is limited to when permission reaches
// only their own records, "" otherwise.
func (tc *ToolContext) ownEmployee(permission string) string {
	if ownOnly(tc.Claims, permission) {
		return tc.Claims.EmployeeID
	}
	return ""
}

// pickAbsence resolves the one absence a tool refers to inside the reach of
// permission (team scope, or only the own record). An explicit ID is
// looked up whatever its status, so a wrong state is reported as such; a name
// or date only matches absences in one of the statuses, and with notOver
// also only those not yet over.
func (tc *ToolContext) pickAbsence(permission, absenceID, employeeID, name, startDate string, statuses []string, notOver bool) (candidate, error) {
	over := ""
	if notOver {
		over = " AND ($2<>'' OR a.end_date >= CURRENT_DATE)"
	}
	return tc.pick("Abwesenheit", "absenceId", name, `
		SELECT a.id::text, e.first_name || ' ' || e.last_name,
		       a.type || ' ' || to_char(a.start_date,'DD.MM.YYYY') || '–' || to_char(a.end_date,'DD.MM.YYYY')
		       || ' (' || a.status || '), employeeId: ' || e.id::text
		FROM absences a JOIN employees e ON e.id=a.employee_id
		WHERE a.tenant_id=$1 AND ($2<>'' OR a.status = ANY($3))`+over+`
		  AND ($2='' OR a.id::text=$2) AND ($4='' OR e.id::text=$4)
		  AND ($5='' OR e.first_name || ' ' || e.last_name ILIKE '%' || $5 || '%')
		  AND ($6='' OR a.start_date=NULLIF($6,'')::date) AND ($7='' OR e.id::text=$7)
		  AND `+teamScopeCond("e.team", 8)+`
		ORDER BY a.start_date, a.id`,
		tc.withTeamScope(permission, tc.TenantID, absenceID, statuses, employeeID, name, startDate, tc.ownEmployee(permission))...)
}

func (tc *ToolContext) pickStatement(permission, statementID, employeeID, name, month string, statuses []string) (candidate, error) {
	return tc.pick("Fahrtkostenabrechnung", "statementId", name, `
		SELECT ts.id::text, e.first_name || ' ' || e.last_name,
		       to_char(ts.period_start,'DD.MM.YYYY') || '–' || to_char(ts.period_end,'DD.MM.YYYY')
		       || ' (' || ts.status || '), employeeId: ' || e.id::text
		FROM travel_statements ts JOIN employees e ON e.id=ts.employee_id
		WHERE ts.tenant_id=$1 AND ($2<>'' OR ts.status = ANY($3))
		  AND ($2='' OR ts.id::text=$2) AND ($4='' OR e.id::text=$4)
		  AND ($5='' OR e.first_name || ' ' || e.last_name ILIKE '%' || $5 || '%')
		  AND ($6='' OR to_char(ts.period_start,'YYYY-MM')=$6) AND ($7='' OR e.id::text=$7)
		  AND `+teamScopeCond("e.team", 8)+`
		ORDER BY ts.period_start, ts.id`,
		tc.withTeamScope(permission, tc.TenantID, statementID, statuses, employeeID, name, month, tc.ownEmployee(permission))...)
}

func runRejectAbsence(tc *ToolContext, args map[string]any) (any, error) {
	name, employeeID, absenceID := argString(args, "employeeName"), argString(args, "employeeId"), argString(args, "absenceId")
	if name == "" && employeeID == "" && absenceID == "" {
		return nil, fmt.Errorf("absenceId, employeeId oder employeeName ist erforderlich")
	}
	absence, err := tc.pickAbsence("abwesenheiten.freigeben", absenceID, employeeID, name, "", []string{"requested"}, false)
	if err != nil {
		return nil, err
	}
	item, aerr := tc.env().rejectAbsence(absence.ID, argString(args, "reason"))
	if aerr != nil {
		return nil, toolRefusal(aerr)
	}
	return absenceResult("rejected", item), nil
}

func runCancelAbsence(tc *ToolContext, args map[string]any) (any, error) {
	name, employeeID, absenceID, start := argString(args, "employeeName"), argString(args, "employeeId"), argString(args, "absenceId"), argString(args, "startDate")
	if name == "" && employeeID == "" && absenceID == "" && start == "" {
		return nil, fmt.Errorf("absenceId, employeeId, employeeName oder startDate ist erforderlich")
	}
	if start != "" {
		if _, err := time.Parse("2006-01-02", start); err != nil {
			return nil, fmt.Errorf("startDate muss YYYY-MM-DD sein")
		}
	}
	absence, err := tc.pickAbsence("abwesenheiten.beantragen", absenceID, employeeID, name, start, []string{"requested", "approved"}, true)
	if err != nil {
		return nil, err
	}
	item, aerr := tc.env().cancelAbsence(absence.ID)
	if aerr != nil {
		return nil, toolRefusal(aerr)
	}
	return absenceResult("cancelled", item), nil
}

func runRequestAbsence(tc *ToolContext, args map[string]any) (any, error) {
	req := absenceRequest{
		Type: argString(args, "type"), StartDate: argString(args, "from"), EndDate: argString(args, "to"),
		Note: argString(args, "note"), EmployeeID: argString(args, "employeeId"),
	}
	// The core keeps own-scope callers on their own record whatever they pass.
	if name := argString(args, "employeeName"); !ownOnly(tc.Claims, "abwesenheiten.beantragen") && (name != "" || req.EmployeeID != "") {
		employee, err := tc.resolveEmployee(name, req.EmployeeID)
		if err != nil {
			return nil, err
		}
		req.EmployeeID = employee.ID
	}
	item, aerr := tc.env().requestAbsence(req)
	if aerr != nil {
		return nil, toolRefusal(aerr)
	}
	return absenceResult("created", item), nil
}

func runRejectTravelStatement(tc *ToolContext, args map[string]any) (any, error) {
	name, employeeID, statementID := argString(args, "employeeName"), argString(args, "employeeId"), argString(args, "statementId")
	if name == "" && employeeID == "" && statementID == "" {
		return nil, fmt.Errorf("statementId, employeeId oder employeeName ist erforderlich")
	}
	statement, err := tc.pickStatement("fahrtkostenabrechnungen.freigeben", statementID, employeeID, name, "", []string{"submitted"})
	if err != nil {
		return nil, err
	}
	item, aerr := tc.env().rejectTravelStatement(statement.ID, argString(args, "reason"))
	if aerr != nil {
		return nil, toolRefusal(aerr)
	}
	return statementResult("rejected", item), nil
}

func runSubmitTravelStatement(tc *ToolContext, args map[string]any) (any, error) {
	name, employeeID, statementID, month := argString(args, "employeeName"), argString(args, "employeeId"), argString(args, "statementId"), argString(args, "month")
	if name == "" && employeeID == "" && statementID == "" && month == "" {
		return nil, fmt.Errorf("statementId, employeeId, employeeName oder month ist erforderlich")
	}
	if month != "" {
		if _, err := time.Parse("2006-01", month); err != nil {
			return nil, fmt.Errorf("month muss YYYY-MM sein")
		}
	}
	statement, err := tc.pickStatement("fahrtkostenabrechnungen.einreichen", statementID, employeeID, name, month, []string{"draft", "rejected"})
	if err != nil {
		return nil, err
	}
	item, aerr := tc.env().submitTravelStatement(statement.ID)
	if aerr != nil {
		return nil, toolRefusal(aerr)
	}
	return statementResult("submitted", item), nil
}
