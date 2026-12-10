package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"matthias/api/internal/auth"
)

type assistantMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type assistantChatRequest struct {
	Message string             `json:"message"`
	History []assistantMessage `json:"history,omitempty"`
}

type assistantToolCall struct {
	Name      string         `json:"name"`
	Arguments map[string]any `json:"arguments"`
	Result    any            `json:"result,omitempty"`
	Error     string         `json:"error,omitempty"`
}

type assistantInstruction struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	InputSchema map[string]any `json:"inputSchema"`
}

type assistantChatResponse struct {
	Reply     string              `json:"reply"`
	ToolCalls []assistantToolCall `json:"toolCalls"`
	// PendingActions are writes the model asked for; they run only after POST /assistant/confirm.
	PendingActions []assistantPendingAction `json:"pendingActions"`
	AvailableTools []assistantInstruction   `json:"availableTools"`
	// Mode is "llm" when a language model answered and "rules" for the built-in router.
	Mode string `json:"mode"`
}

func (s *Server) assistantChat(w http.ResponseWriter, r *http.Request) {
	claims := claimsFrom(r.Context())
	var req assistantChatRequest
	if err := decode(r, &req); err != nil || strings.TrimSpace(req.Message) == "" {
		fail(w, http.StatusBadRequest, "message is required")
		return
	}

	available := toolsFor(claims)
	instructions := toolInstructions(available)

	if s.llm != nil {
		if resp, ok := s.assistantLLMChat(r, req, claims.roleNames(), available); ok {
			resp.AvailableTools = instructions
			writeJSON(w, http.StatusOK, resp)
			return
		}
	}
	resp := s.ruleBasedChat(r, req.Message, claims.roleNames(), available)
	resp.PendingActions = []assistantPendingAction{}
	resp.AvailableTools = instructions
	resp.Mode = "rules"
	writeJSON(w, http.StatusOK, resp)
}

// assistantCapabilities tells the app which tools the user's role may use and
// whether a language model answers ("llm") or the built-in router ("rules").
func (s *Server) assistantCapabilities(w http.ResponseWriter, r *http.Request) {
	mode := "rules"
	if s.llm != nil {
		mode = "llm"
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"mode":  mode,
		"tools": toolInstructions(toolsFor(claimsFrom(r.Context()))),
	})
}

func toolInstructions(tools []Tool) []assistantInstruction {
	out := make([]assistantInstruction, 0, len(tools))
	for _, t := range tools {
		out = append(out, assistantInstruction{Name: t.Name, Description: t.Description, InputSchema: t.InputSchema})
	}
	return out
}

// ruleBasedChat is the default, deterministic path: one keyword-matched tool call.
func (s *Server) ruleBasedChat(r *http.Request, message, role string, available []Tool) assistantChatResponse {
	msg := strings.ToLower(message)
	if strings.Contains(msg, "hilfe") || strings.Contains(msg, "was kannst du") || strings.Contains(msg, "welche tools") {
		return assistantChatResponse{Reply: helpText(role, available), ToolCalls: []assistantToolCall{}}
	}

	name, args := routeIntent(message, available)
	result, err := s.runTool(r, name, args)
	call := assistantToolCall{Name: name, Arguments: args}
	if err != nil {
		call.Error = err.Error()
		return assistantChatResponse{
			Reply:     "Das konnte ich nicht ausführen: " + err.Error() + ". Verfügbar sind: " + toolNames(available) + ".",
			ToolCalls: []assistantToolCall{call},
		}
	}
	call.Result = result
	return assistantChatResponse{Reply: summarize(name, result), ToolCalls: []assistantToolCall{call}}
}

// routeIntent maps a message to a tool. Clients only own the list_my_* tools,
// so their invoice and visit questions route there instead of to the staff tools.
func routeIntent(message string, available []Tool) (string, map[string]any) {
	msg := strings.ToLower(message)
	args := map[string]any{}
	has := func(name string) bool {
		return slices.ContainsFunc(available, func(t Tool) bool { return t.Name == name })
	}
	switch {
	case (strings.Contains(msg, "rechnung") || strings.Contains(msg, "mahn")) && has("list_my_invoices") && !has("list_open_invoices"):
		return "list_my_invoices", args
	case (strings.Contains(msg, "termin") || strings.Contains(msg, "einsatz") || strings.Contains(msg, "einsätze")) && has("list_my_visits") && !has("list_today_visits"):
		return "list_my_visits", args
	case strings.Contains(msg, "budget"):
		return "budget_warnings", args
	case strings.Contains(msg, "urlaub") && (strings.Contains(msg, "genehm") || strings.Contains(msg, "freig")):
		args["employeeName"] = afterName(message)
		return "approve_absence", args
	case strings.Contains(msg, "urlaub") || strings.Contains(msg, "abwesen"):
		return "list_pending_absences", args
	case strings.Contains(msg, "rechnung") || strings.Contains(msg, "mahn"):
		return "list_open_invoices", args
	case strings.Contains(msg, "fahrt") || strings.Contains(msg, "kilometer"):
		return "list_trips", args
	case strings.Contains(msg, "kunde") || strings.Contains(msg, "klient"):
		return "list_clients", args
	case strings.Contains(msg, "termin") || strings.Contains(msg, "heute") || strings.Contains(msg, "einsatz"):
		return "list_today_visits", args
	case strings.Contains(msg, "auslastung") || strings.Contains(msg, "dashboard") || strings.Contains(msg, "überblick") || strings.Contains(msg, "ueberblick"):
		return "dashboard_summary", args
	default:
		return "whoami", args
	}
}

func afterName(message string) string {
	lower := strings.ToLower(message)
	for _, marker := range []string{"von ", "für ", "fuer ", "bei "} {
		if i := strings.Index(lower, marker); i >= 0 {
			name := strings.TrimSpace(message[i+len(marker):])
			name = strings.Trim(name, " .,!?\"'")
			if name != "" {
				return name
			}
		}
	}
	return ""
}

func summarize(name string, result any) string {
	m, _ := result.(map[string]any)
	switch name {
	case "whoami":
		return fmt.Sprintf("Du bist %v mit den Rollen %v im Mandanten %v.", m["name"], m["roles"], m["tenant"])
	case "dashboard_summary":
		invoices := ""
		if _, ok := m["openInvoices"]; ok {
			invoices = fmt.Sprintf("%v offene Rechnungen über %v, ", m["openInvoices"], euroFromCents(m["openInvoiceCents"]))
		}
		return fmt.Sprintf("Aktuell: %v aktive Kunden, %v Mitarbeitende, %v Ist-Stunden, %s%v offene Urlaubsanträge. %v Kunden liegen über 80 %% Budget.",
			m["activeClients"], m["activeEmployees"], m["actualHours"], invoices, m["pendingAbsences"], m["budgetWarnings"])
	case "budget_warnings":
		items := toSlice(m["warnings"])
		if len(items) == 0 {
			return "Alle Budgets sind im grünen Bereich – keine Warnungen über 80 %."
		}
		var b strings.Builder
		fmt.Fprintf(&b, "%d Kunden über 80 %% Budget:", len(items))
		for i, it := range items {
			if i >= 5 {
				break
			}
			row, _ := it.(map[string]any)
			fmt.Fprintf(&b, " %v (%v %%).", row["name"], row["percent"])
		}
		return b.String()
	case "list_today_visits":
		items := toSlice(m["visits"])
		if len(items) == 0 {
			return "Heute sind keine Einsätze geplant."
		}
		var b strings.Builder
		fmt.Fprintf(&b, "Heute stehen %d Einsätze an:", len(items))
		for i, it := range items {
			if i >= 5 {
				break
			}
			row, _ := it.(map[string]any)
			fmt.Fprintf(&b, " %v %v bei %v.", row["time"], row["service"], row["client"])
		}
		return b.String()
	case "list_pending_absences":
		items := toSlice(m["absences"])
		if len(items) == 0 {
			return "Es liegen keine offenen Urlaubsanträge vor."
		}
		var b strings.Builder
		fmt.Fprintf(&b, "%d offene Anträge:", len(items))
		for _, it := range items {
			row, _ := it.(map[string]any)
			fmt.Fprintf(&b, " %v (%v – %v).", row["employee"], row["start"], row["end"])
		}
		return b.String()
	case "approve_absence":
		return fmt.Sprintf("Der Urlaub von %v (%v – %v) wurde genehmigt.", m["employee"], m["start"], m["end"])
	case "list_open_invoices":
		items := toSlice(m["invoices"])
		if len(items) == 0 {
			return "Es sind keine Rechnungen offen."
		}
		var b strings.Builder
		fmt.Fprintf(&b, "%d offene Rechnungen:", len(items))
		for i, it := range items {
			if i >= 5 {
				break
			}
			row, _ := it.(map[string]any)
			fmt.Fprintf(&b, " %v über %v.", row["number"], euroFromCents(row["amountCents"]))
			if blocked, _ := row["dunningBlocked"].(bool); blocked {
				b.WriteString(" Gesperrt für die Mahnung.")
			}
		}
		return b.String()
	case "list_my_invoices":
		items := toSlice(m["invoices"])
		if len(items) == 0 {
			return "Es liegen keine Rechnungen für dich vor."
		}
		var b strings.Builder
		fmt.Fprintf(&b, "%d Rechnungen:", len(items))
		for i, it := range items {
			if i >= 5 {
				break
			}
			row, _ := it.(map[string]any)
			fmt.Fprintf(&b, " %v über %v.", row["number"], euroFromCents(row["totalCents"]))
		}
		return b.String()
	case "list_my_visits":
		items := toSlice(m["visits"])
		if len(items) == 0 {
			return "In den nächsten 30 Tagen sind keine Einsätze geplant."
		}
		return fmt.Sprintf("In den nächsten 30 Tagen sind %d Einsätze geplant.", len(items))
	case "list_trips":
		return fmt.Sprintf("Im laufenden Monat: %v Fahrten, %v km, %v Erstattung.", m["count"], m["kilometers"], euroFromCents(m["amountCents"]))
	case "approve_travel_statement":
		return fmt.Sprintf("Die Fahrtkostenabrechnung von %v für %v über %v wurde genehmigt.", m["employee"], m["period"], euroFromCents(m["amountCents"]))
	case "reject_absence":
		return fmt.Sprintf("Der Antrag von %v (%v – %v) wurde abgelehnt.", m["employee"], m["startDate"], m["endDate"])
	case "cancel_absence":
		return fmt.Sprintf("Die Abwesenheit von %v (%v – %v) wurde storniert.", m["employee"], m["startDate"], m["endDate"])
	case "request_absence":
		return fmt.Sprintf("Die Abwesenheit für %v (%v – %v, %v Tage) wurde angelegt, Status: %v.", m["employee"], m["startDate"], m["endDate"], m["days"], m["status"])
	case "reject_travel_statement":
		return fmt.Sprintf("Die Fahrtkostenabrechnung von %v für %v – %v wurde abgelehnt.", m["employee"], m["periodStart"], m["periodEnd"])
	case "submit_travel_statement":
		return fmt.Sprintf("Die Fahrtkostenabrechnung von %v für %v – %v über %v wurde eingereicht.", m["employee"], m["periodStart"], m["periodEnd"], euroFromCents(m["amountCents"]))
	case "plan_visit":
		return fmt.Sprintf("Der Einsatz für %v bei %v wurde für Wochentag %v, %v–%v geplant.", m["employee"], m["client"], m["weekday"], m["start"], m["end"])
	case "issue_invoice":
		return fmt.Sprintf("Die Rechnung %v über %v für %v wurde ausgestellt.", m["number"], euroFromCents(m["totalCents"]), m["client"])
	case "mark_invoice_paid":
		return fmt.Sprintf("Die Rechnung %v über %v wurde als bezahlt markiert.", m["number"], euroFromCents(m["totalCents"]))
	case "reschedule_visit":
		return "Der Einsatz wurde verschoben." + warningsText(m["warnings"])
	case "substitute_visit":
		return "Der Einsatz wurde an die Vertretung übergeben." + warningsText(m["warnings"])
	case "list_draft_invoices":
		items := toSlice(m["invoices"])
		if len(items) == 0 {
			return "Es gibt keine Rechnungsentwürfe."
		}
		var b strings.Builder
		fmt.Fprintf(&b, "%d Rechnungsentwürfe:", len(items))
		for i, it := range items {
			if i >= 5 {
				break
			}
			row, _ := it.(map[string]any)
			fmt.Fprintf(&b, " %v über %v.", row["client"], euroFromCents(row["amountCents"]))
		}
		return b.String()
	case "create_client":
		return fmt.Sprintf("%v wurde mit Pflegegrad %v in %v angelegt.", m["name"], m["careLevel"], m["city"])
	default:
		return "Erledigt."
	}
}

// warningsText appends the soft conflicts of a moved visit to the reply.
func warningsText(v any) string {
	warnings, _ := v.([]string)
	if len(warnings) == 0 {
		return ""
	}
	return " Hinweise: " + strings.Join(warnings, "; ") + "."
}

// helpExamples are phrases the rule-based router understands, each bound to the
// tool it triggers, so help offers a role only what that role may run.
var helpExamples = []struct{ tool, phrase string }{
	{"budget_warnings", "Zeige die Budget-Warnungen"},
	{"list_today_visits", "Welche Einsätze sind heute?"},
	{"approve_absence", "Genehmige den Urlaub von Sabine Vogt"},
	{"dashboard_summary", "Wie ist die Auslastung?"},
	{"list_my_invoices", "Wo sind meine Rechnungen?"},
	{"list_my_visits", "Wann kommt der nächste Einsatz?"},
	{"whoami", "Wer bin ich?"},
}

func helpText(role string, tools []Tool) string {
	var examples []string
	for _, ex := range helpExamples {
		if slices.ContainsFunc(tools, func(t Tool) bool { return t.Name == ex.tool }) {
			examples = append(examples, "„"+ex.phrase+"“")
		}
	}
	return fmt.Sprintf("Ich arbeite mit deinen Rechten als %v. Verfügbar sind: %v. Frag z. B. %s.", role, toolNames(tools), joinOr(examples))
}

// joinOr writes "a, b oder c".
func joinOr(items []string) string {
	if len(items) < 2 {
		return strings.Join(items, "")
	}
	return strings.Join(items[:len(items)-1], ", ") + " oder " + items[len(items)-1]
}

func toolNames(tools []Tool) string {
	names := make([]string, 0, len(tools))
	for _, t := range tools {
		names = append(names, t.Name)
	}
	return strings.Join(names, ", ")
}

func toSlice(v any) []any {
	if s, ok := v.([]map[string]any); ok {
		out := make([]any, len(s))
		for i := range s {
			out[i] = s[i]
		}
		return out
	}
	if s, ok := v.([]any); ok {
		return s
	}
	return nil
}

func euroFromCents(v any) string {
	var cents float64
	switch n := v.(type) {
	case int:
		cents = float64(n)
	case int64:
		cents = float64(n)
	case float64:
		cents = n
	}
	return strings.Replace(fmt.Sprintf("%.2f €", cents/100), ".", ",", 1)
}

// --- MCP (Streamable HTTP, JSON-RPC) ---

type rpcRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type rpcResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

func (s *Server) mcp(w http.ResponseWriter, r *http.Request) {
	var req rpcRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, rpcResponse{JSONRPC: "2.0", Error: &rpcError{Code: -32700, Message: "parse error"}})
		return
	}
	if req.JSONRPC != "2.0" {
		writeJSON(w, http.StatusBadRequest, rpcResponse{JSONRPC: "2.0", ID: req.ID, Error: &rpcError{Code: -32600, Message: "invalid request"}})
		return
	}
	if req.Method == "notifications/initialized" || req.Method == "notifications/cancelled" {
		w.WriteHeader(http.StatusAccepted)
		return
	}

	claims := claimsFrom(r.Context())
	switch req.Method {
	case "initialize":
		writeJSON(w, http.StatusOK, rpcResponse{JSONRPC: "2.0", ID: req.ID, Result: map[string]any{
			"protocolVersion": "2025-06-18",
			"capabilities":    map[string]any{"tools": map[string]any{"listChanged": false}},
			"serverInfo":      map[string]any{"name": "nahbar-mcp", "version": "0.1.0"},
			"instructions":    "Werkzeuge für den Betreuungsdienst. Alle Aufrufe laufen mit den Rechten des angemeldeten Benutzers.",
		}})
	case "ping":
		writeJSON(w, http.StatusOK, rpcResponse{JSONRPC: "2.0", ID: req.ID, Result: map[string]any{}})
	case "tools/list":
		tools := toolsFor(claims)
		out := make([]map[string]any, 0, len(tools))
		for _, t := range tools {
			out = append(out, map[string]any{"name": t.Name, "description": t.Description, "inputSchema": t.InputSchema, "annotations": t.annotations()})
		}
		writeJSON(w, http.StatusOK, rpcResponse{JSONRPC: "2.0", ID: req.ID, Result: map[string]any{"tools": out}})
	case "tools/call":
		var params struct {
			Name      string         `json:"name"`
			Arguments map[string]any `json:"arguments"`
		}
		if err := json.Unmarshal(req.Params, &params); err != nil || params.Name == "" {
			writeJSON(w, http.StatusOK, rpcResponse{JSONRPC: "2.0", ID: req.ID, Error: &rpcError{Code: -32602, Message: "invalid params"}})
			return
		}
		result, err := s.runTool(r, params.Name, params.Arguments)
		if err != nil {
			writeJSON(w, http.StatusOK, rpcResponse{JSONRPC: "2.0", ID: req.ID, Result: map[string]any{
				"content": []map[string]any{{"type": "text", "text": err.Error()}},
				"isError": true,
			}})
			return
		}
		body, _ := json.MarshalIndent(result, "", "  ")
		writeJSON(w, http.StatusOK, rpcResponse{JSONRPC: "2.0", ID: req.ID, Result: map[string]any{
			"content":           []map[string]any{{"type": "text", "text": string(body)}},
			"structuredContent": structuredResult(result),
			"isError":           false,
		}})
	default:
		writeJSON(w, http.StatusOK, rpcResponse{JSONRPC: "2.0", ID: req.ID, Error: &rpcError{Code: -32601, Message: "method not found"}})
	}
}

// structuredResult is the tool result as the JSON object MCP's structuredContent
// requires. A result that is not an object goes under "result".
func structuredResult(result any) map[string]any {
	if object, ok := result.(map[string]any); ok {
		return object
	}
	return map[string]any{"result": result}
}

// authenticateAny accepts user JWTs, personal API keys (nk_...) and OAuth
// access tokens (nat_...). Only this endpoint accepts the latter.
func (s *Server) authenticateAny(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header := r.Header.Get("Authorization")
		if !strings.HasPrefix(header, "Bearer ") {
			s.unauthorizedMCP(w, "missing bearer token", false)
			return
		}
		token := strings.TrimSpace(strings.TrimPrefix(header, "Bearer "))
		if claims, err := auth.ParseToken(s.cfg.JWTSecret, token); err == nil {
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), claimsKey, &Caller{Claims: *claims})))
			return
		}
		if strings.HasPrefix(token, accessTokenPrefix) {
			if claims, ok := s.authenticateOAuth(w, r, token); ok {
				noteCaller(r.Context(), claims)
				next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), claimsKey, claims)))
			}
			return
		}
		if !strings.HasPrefix(token, "nk_") {
			s.unauthorizedMCP(w, "invalid token", true)
			return
		}
		hash := hashAPIKey(token)
		var (
			keyID, tenantID, userID, name, email, team, tenantName string
			employeeID, clientID                                   string
			allowedCIDRs                                           []string
		)
		// The key acts with the rights of its login; tenantTx loads them.
		err := s.db.QueryRow(r.Context(), `
			SELECT key_id::text, tenant_id::text, user_id::text, name, email, team, tenant_name,
			       employee_id, client_id, allowed_cidrs
			FROM lookup_api_key_roles($1)`, hash).
			Scan(&keyID, &tenantID, &userID, &name, &email, &team, &tenantName, &employeeID, &clientID, &allowedCIDRs)
		if err != nil {
			s.unauthorizedMCP(w, "invalid or expired API key", true)
			return
		}
		claims := &Caller{Claims: auth.Claims{
			UserID: userID, TenantID: tenantID, TenantName: tenantName, Name: name,
			Email: email, Team: team, EmployeeID: employeeID, ClientID: clientID, APIKeyID: keyID,
		}}
		noteCaller(r.Context(), claims) // also when the key is refused below
		if !s.guardAPIKey(w, r, keyID, allowedCIDRs) {
			return
		}
		s.touchAPIKey(r.Context(), tenantID, keyID)
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), claimsKey, claims)))
	})
}

// --- API keys ---

type apiKeyRequest struct {
	Name          string   `json:"name"`
	ExpiresInDays int      `json:"expiresInDays"`
	AllowedCIDRs  []string `json:"allowedCidrs"`
}

func (s *Server) createAPIKey(w http.ResponseWriter, r *http.Request) {
	claims := claimsFrom(r.Context())
	var req apiKeyRequest
	if err := decode(r, &req); err != nil || strings.TrimSpace(req.Name) == "" {
		fail(w, http.StatusBadRequest, "name is required")
		return
	}
	allowed, err := parseAllowedCIDRs(req.AllowedCIDRs)
	if err != nil {
		failWith(w, http.StatusBadRequest, err.Error(), userMessage{text: "Mindestens eine IP-Adresse oder ein Netz ist ungültig."})
		return
	}
	key, hash, err := newAPIKey()
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not generate key")
		return
	}
	var expires any
	if req.ExpiresInDays > 0 {
		expires = time.Now().AddDate(0, 0, req.ExpiresInDays)
	}
	var id string
	err = s.q(r).QueryRow(r.Context(), `
		INSERT INTO api_keys (tenant_id, user_id, name, key_hash, expires_at, allowed_cidrs)
		VALUES ($1,$2,$3,$4,$5,$6) RETURNING id::text`,
		claims.TenantID, claims.UserID, strings.TrimSpace(req.Name), hash, expires, allowed).Scan(&id)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not create API key")
		return
	}
	s.audit(r, "create", "api_key", id, nil, map[string]any{"name": req.Name, "allowedCidrs": allowed})
	writeJSON(w, http.StatusCreated, map[string]any{"id": id, "name": req.Name, "key": key, "allowedCidrs": allowed, "note": "Der Schlüssel wird nur einmal angezeigt."})
}

func (s *Server) listAPIKeys(w http.ResponseWriter, r *http.Request) {
	claims := claimsFrom(r.Context())
	rows, err := s.q(r).Query(r.Context(), `
		SELECT id::text, name, created_at, last_used_at, expires_at, allowed_cidrs
		FROM api_keys WHERE tenant_id=$1 ORDER BY created_at DESC`, claims.TenantID)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load API keys")
		return
	}
	defer rows.Close()
	out := make([]map[string]any, 0, 10)
	for rows.Next() {
		var id, name string
		var created time.Time
		var lastUsed, expires *time.Time
		var allowed []string
		if err := rows.Scan(&id, &name, &created, &lastUsed, &expires, &allowed); err != nil {
			fail(w, http.StatusInternalServerError, "could not read API key")
			return
		}
		out = append(out, map[string]any{
			"id": id, "name": name, "createdAt": created,
			"lastUsedAt": lastUsed, "expiresAt": expires, "allowedCidrs": allowed,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out})
}

func (s *Server) deleteAPIKey(w http.ResponseWriter, r *http.Request) {
	claims := claimsFrom(r.Context())
	id := chi.URLParam(r, "id")
	tag, err := s.q(r).Exec(r.Context(), `DELETE FROM api_keys WHERE tenant_id=$1 AND id=$2`, claims.TenantID, id)
	if err != nil || tag.RowsAffected() == 0 {
		fail(w, http.StatusNotFound, "API key not found")
		return
	}
	s.audit(r, "delete", "api_key", id, nil, nil)
	w.WriteHeader(http.StatusNoContent)
}
