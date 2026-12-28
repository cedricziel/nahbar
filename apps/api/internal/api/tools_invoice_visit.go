package api

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

// invoiceVisitTools issue and settle invoices and move visits. Each write tool
// runs the action the REST route runs (actions.go), so it applies the same
// rules and audit entries. A repeated call leaves the data as the first one did
// (the repetition is refused or has no further effect), so all four are
// idempotent.
func invoiceVisitTools() []Tool {
	object := func(props map[string]any, required ...string) map[string]any {
		schema := map[string]any{"type": "object", "properties": props}
		if len(required) > 0 {
			schema["required"] = required
		}
		return schema
	}
	str := func(desc string) map[string]any { return map[string]any{"type": "string", "description": desc} }
	flag := func(desc string) map[string]any { return map[string]any{"type": "boolean", "description": desc} }
	return []Tool{
		{
			Name:        "list_draft_invoices",
			Title:       "Rechnungsentwürfe auflisten",
			Description: "Listet Rechnungsentwürfe mit ID, Kunde, Zeitraum und Betrag. Die ID wird für issue_invoice gebraucht.",
			Permission:  "rechnungen.erstellen",
			InputSchema: object(map[string]any{}),
			Run:         runListDraftInvoices,
		},
		{
			Name:  "issue_invoice",
			Title: "Rechnung ausstellen",
			Description: "Stellt einen Rechnungsentwurf aus und vergibt die Rechnungsnummer. Danach ist die Rechnung unveränderlich. " +
				"Die Rechnungs-ID steht in list_draft_invoices. Fehlen Unterschriften, deckt die Abtretungserklärung den Zeitraum nicht ab " +
				"oder übersteigt die Rechnung das Budget, bricht der Aufruf mit einer Rückfrage ab. Erst nachdem die Nutzer:in sie bestätigt hat, " +
				"mit confirmUnsigned, confirmAssignment bzw. splitBudget oder overrideBudget samt overrideReason erneut aufrufen.",
			Permission: "rechnungen.ausstellen",
			Write:      true,
			Idempotent: true,
			InputSchema: object(map[string]any{
				"invoiceId":         str("ID des Rechnungsentwurfs, siehe list_draft_invoices."),
				"confirmUnsigned":   flag("Nur nach Bestätigung: Einsätze ohne Unterschrift der versicherten Person trotzdem abrechnen."),
				"confirmAssignment": flag("Nur nach Bestätigung: auch ausstellen, wenn die Abtretungserklärung den Rechnungszeitraum nicht abdeckt."),
				"overrideBudget":    flag("Nur nach Bestätigung: das verfügbare Budget der Leistungsmonate überschreiten. Erfordert overrideReason."),
				"overrideReason":    str("Begründung für die Budgetüberschreitung."),
				"splitBudget":       flag("Nur nach Bestätigung: den gedeckten Teil an die Pflegekasse und den Rest als Privatrechnung an die versicherte Person ausstellen."),
			}, "invoiceId"),
			Run: runIssueInvoice,
		},
		{
			Name:        "mark_invoice_paid",
			Title:       "Rechnung als bezahlt markieren",
			Description: "Markiert eine ausgestellte Rechnung als bezahlt, heute oder an einem angegebenen Tag. Die ID steht in list_open_invoices. Eine bereits bezahlte Rechnung bleibt unverändert.",
			Permission:  "zahlungen.erfassen",
			Write:       true,
			Idempotent:  true,
			InputSchema: object(map[string]any{
				"invoiceId": str("ID der ausgestellten Rechnung, siehe list_open_invoices."),
				"paidOn":    str("Zahlungsdatum YYYY-MM-DD. Ohne Angabe gilt heute."),
			}, "invoiceId"),
			Run: runMarkInvoicePaid,
		},
		{
			Name:  "reschedule_visit",
			Title: "Einsatz verschieben",
			Description: "Verschiebt einen geplanten Einsatz auf einen anderen Tag oder eine andere Uhrzeit innerhalb der Woche seiner Serie; die Serie bleibt unverändert. " +
				"Die Einsatz-ID steht in list_today_visits. Überschneidungen und genehmigte Abwesenheiten brechen ab, weiche Konflikte wie eine fehlende Qualifikation kommen als warnings zurück. " +
				"Ein bereits veröffentlichter Einsatz gilt danach als geändert. Teamleitungen erreichen nur Einsätze des eigenen Teams.",
			Permission: "einsaetze.umplanen",
			Write:      true,
			Idempotent: true,
			InputSchema: object(map[string]any{
				"visitId":   str("ID des geplanten Einsatzes."),
				"date":      str("Neues Datum YYYY-MM-DD, in derselben Woche wie der Einsatz der Serie."),
				"startTime": str("Neue Startzeit HH:MM"),
				"endTime":   str("Neue Endzeit HH:MM"),
			}, "visitId", "date", "startTime", "endTime"),
			Run: runRescheduleVisit,
		},
		{
			Name:  "substitute_visit",
			Title: "Einsatz an Vertretung übergeben",
			Description: "Übergibt einen geplanten Einsatz an eine andere Mitarbeiter:in. Die Einsatz-ID steht in list_today_visits. " +
				"Für die Vertretung ID oder Name angeben; bei mehreren Treffen werden die Kandidaten mit IDs gelistet. " +
				"Überschneidungen und genehmigte Abwesenheiten der Vertretung brechen ab, weiche Konflikte kommen als warnings zurück. " +
				"Teamleitungen erreichen nur Einsätze und Mitarbeitende des eigenen Teams.",
			Permission: "einsaetze.umplanen",
			Write:      true,
			Idempotent: true,
			InputSchema: object(map[string]any{
				"visitId":      str("ID des geplanten Einsatzes."),
				"employeeId":   str("ID der Vertretung. Mitarbeiter:in-ID oder Name angeben."),
				"employeeName": str("Name der Vertretung. Mitarbeiter:in-ID oder Name angeben."),
			}, "visitId"),
			Run: runSubstituteVisit,
		},
	}
}

func argBool(args map[string]any, key string) bool {
	v, _ := args[key].(bool)
	return v
}

// toolRefusal is the error a tool returns for a refused action. It names the
// arguments that confirm a refusal the caller may only override after asking the
// user, and lists every conflict rather than the first.
func toolRefusal(e *actionError) error {
	text := e.Error()
	if conflicts, _ := e.Body["conflicts"].([]string); len(conflicts) > 1 {
		text = strings.Join(conflicts, "; ")
	}
	switch e.Reason() {
	case "unsigned_visits":
		text += " Nach Rückfrage mit confirmUnsigned=true erneut aufrufen."
	case "assignment_not_covered":
		text += " Nach Rückfrage mit confirmAssignment=true erneut aufrufen."
	case "budget_exceeded":
		text += " Nach Rückfrage mit splitBudget=true (Rest privat) oder overrideBudget=true und overrideReason erneut aufrufen."
	}
	return errors.New(text)
}

func invoiceResult(inv Invoice, key string) map[string]any {
	return map[string]any{
		key: true, "id": inv.ID, "number": inv.Number, "status": inv.Status,
		"clientId": inv.ClientID, "client": inv.ClientName,
		"periodStart": inv.PeriodStart, "periodEnd": inv.PeriodEnd, "totalCents": inv.TotalCents,
		"issuedAt": inv.IssuedAt, "dueDate": inv.DueDate, "paidAt": inv.PaidAt,
	}
}

func visitMoveToolResult(result visitMoveResult, key string) map[string]any {
	return map[string]any{key: true, "visit": result.Visit, "warnings": withoutWageAmounts(result.Warnings)}
}

func runListDraftInvoices(tc *ToolContext, _ map[string]any) (any, error) {
	rows, err := tc.Q.Query(tc.Ctx, `
		SELECT i.id::text, i.client_id::text, c.first_name || ' ' || c.last_name,
		       to_char(i.period_start,'YYYY-MM-DD'), to_char(i.period_end,'YYYY-MM-DD'), i.total_cents
		FROM invoices i JOIN clients c ON c.id=i.client_id
		WHERE i.tenant_id=$1 AND i.status='draft'
		ORDER BY i.period_start, c.last_name, i.id LIMIT 50`, tc.TenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]map[string]any, 0, 20)
	for rows.Next() {
		var id, clientID, client, start, end string
		var cents int
		if err := rows.Scan(&id, &clientID, &client, &start, &end, &cents); err != nil {
			return nil, err
		}
		out = append(out, map[string]any{"id": id, "clientId": clientID, "client": client,
			"periodStart": start, "periodEnd": end, "amountCents": cents})
	}
	return map[string]any{"count": len(out), "invoices": out}, rows.Err()
}

func runIssueInvoice(tc *ToolContext, args map[string]any) (any, error) {
	id := argString(args, "invoiceId")
	if id == "" {
		return nil, fmt.Errorf("invoiceId ist erforderlich, siehe list_draft_invoices")
	}
	inv, refusal := tc.env().issueInvoice(id, issueInvoiceRequest{
		ConfirmUnsigned:   argBool(args, "confirmUnsigned"),
		ConfirmAssignment: argBool(args, "confirmAssignment"),
		OverrideBudget:    argBool(args, "overrideBudget"),
		OverrideReason:    argString(args, "overrideReason"),
		SplitBudget:       argBool(args, "splitBudget"),
	})
	if refusal != nil {
		return nil, toolRefusal(refusal)
	}
	return invoiceResult(inv, "issued"), nil
}

func runMarkInvoicePaid(tc *ToolContext, args map[string]any) (any, error) {
	id := argString(args, "invoiceId")
	if id == "" {
		return nil, fmt.Errorf("invoiceId ist erforderlich, siehe list_open_invoices")
	}
	var paidOn *time.Time
	if day := argString(args, "paidOn"); day != "" {
		at, err := localClock(day, "12:00")
		if err != nil {
			return nil, fmt.Errorf("paidOn muss ein Datum im Format YYYY-MM-DD sein")
		}
		paidOn = &at
	}
	inv, refusal := tc.env().payInvoice(id, paidOn)
	if refusal != nil {
		return nil, toolRefusal(refusal)
	}
	return invoiceResult(inv, "paid"), nil
}

func runRescheduleVisit(tc *ToolContext, args map[string]any) (any, error) {
	id := argString(args, "visitId")
	date, start, end := argString(args, "date"), argString(args, "startTime"), argString(args, "endTime")
	if id == "" || date == "" || start == "" || end == "" {
		return nil, fmt.Errorf("visitId, date, startTime und endTime sind erforderlich")
	}
	result, refusal := tc.env().rescheduleVisit(id, rescheduleRequest{Date: date, StartTime: start, EndTime: end})
	if refusal != nil {
		return nil, toolRefusal(refusal)
	}
	return visitMoveToolResult(result, "rescheduled"), nil
}

func runSubstituteVisit(tc *ToolContext, args map[string]any) (any, error) {
	id := argString(args, "visitId")
	name, employeeID := argString(args, "employeeName"), argString(args, "employeeId")
	if id == "" {
		return nil, fmt.Errorf("visitId ist erforderlich")
	}
	if name == "" && employeeID == "" {
		return nil, fmt.Errorf("employeeId oder employeeName ist erforderlich")
	}
	substitute, err := tc.resolveEmployee(name, employeeID)
	if err != nil {
		return nil, err
	}
	result, refusal := tc.env().substituteVisit(id, substituteRequest{EmployeeID: substitute.ID})
	if refusal != nil {
		return nil, toolRefusal(refusal)
	}
	return visitMoveToolResult(result, "substituted"), nil
}
