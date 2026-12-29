package api

import (
	"archive/zip"
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"

	"matthias/api/internal/erasure"
)

// archivedFilter hides archived records from a list unless ?archived=true
// asks for the archive alone.
func archivedFilter(r *http.Request, alias string) string {
	if r.URL.Query().Get("archived") == "true" {
		return alias + ".archived_at IS NOT NULL"
	}
	return alias + ".archived_at IS NULL"
}

func (s *Server) clientArchived(r *http.Request, id string) (bool, error) {
	var archived bool
	err := s.q(r).QueryRow(r.Context(), `SELECT archived_at IS NOT NULL FROM clients WHERE tenant_id=$1 AND id=$2`,
		claimsFrom(r.Context()).TenantID, id).Scan(&archived)
	return archived, err
}

// wageExportFile holds the wage history of an employee's data access export.
// Only callers with verguetung.lesen get it, as the PDL may run the export
// without being allowed to see wages.
const wageExportFile = "verguetung.json"

// personnelExportFile holds the personnel record of an employee's data access
// export, for callers with personalakte.lesen only.
const personnelExportFile = "personalangaben.json"

// documentsExportFile lists the documents of an employee's data access; the
// files themselves go to dokumente/. Both are only for callers with personalakte.lesen.
const documentsExportFile = "dokumente.json"

// exportSection is one JSON file of a data access export. Its query takes
// the tenant ($1) and the person ($2) and returns one JSON value.
type exportSection struct{ file, sql string }

// loginsJSON lists the person's logins and API keys without password
// hashes, session versions or key hashes.
func loginsJSON(col string) string {
	return `SELECT COALESCE(jsonb_agg(jsonb_build_object(
			'id', u.id, 'email', u.email, 'name', u.name, 'role', u.role, 'team', u.team, 'active', u.active,
			'created_at', u.created_at, 'password_changed_at', u.password_changed_at,
			'api_keys', (SELECT COALESCE(jsonb_agg(jsonb_build_object('id', k.id, 'name', k.name, 'scopes', k.scopes,
				'allowed_cidrs', k.allowed_cidrs, 'created_at', k.created_at, 'last_used_at', k.last_used_at,
				'expires_at', k.expires_at) ORDER BY k.created_at), '[]') FROM api_keys k WHERE k.user_id=u.id))
			ORDER BY u.created_at), '[]')
		FROM users u WHERE u.tenant_id=$1 AND u.` + col + `=$2`
}

// noticesJSON lists the notices delivered to the person's logins.
func noticesJSON(col string) string {
	return `SELECT COALESCE(jsonb_agg(to_jsonb(n) - 'tenant_id' ORDER BY n.created_at, n.id), '[]')
		FROM notices n WHERE n.tenant_id=$1 AND n.user_id IN (SELECT id FROM users WHERE tenant_id=$1 AND ` + col + `=$2)`
}

// auditJSON lists the audit entries about the person and their records in
// full. Entries the person only performed keep no data copies, which may
// hold other people's data.
func auditJSON(col string, related ...string) string {
	about := `a.entity_id=$2 OR a.entity_id IN (SELECT id FROM users WHERE tenant_id=$1 AND ` + col + `=$2)`
	for _, table := range related {
		about += ` OR a.entity_id IN (SELECT id FROM ` + table + ` WHERE tenant_id=$1 AND ` + col + `=$2)`
	}
	if col == "client_id" {
		// A lifted absence or deleted agreement is gone from its table; its entries still name the client.
		about += ` OR (a.entity IN ('client_absence', 'client_addon_price') AND COALESCE(a.after, a.before) ->> 'clientId' = $2::text)`
	}
	return `SELECT COALESCE(jsonb_agg(CASE WHEN ` + about + ` THEN to_jsonb(a) ELSE to_jsonb(a) - 'before' - 'after' END
			ORDER BY a.created_at, a.id), '[]')
		FROM audit_log a
		WHERE a.tenant_id=$1 AND (` + about + `
		   OR a.user_id IN (SELECT id FROM users WHERE tenant_id=$1 AND ` + col + `=$2))`
}

var exportSections = map[erasure.Kind][]exportSection{
	erasure.Client: {
		{"stammdaten.json", `SELECT to_jsonb(c) || jsonb_build_object('payer_name', p.name)
			FROM clients c LEFT JOIN payers p ON p.id=c.payer_id
			WHERE c.tenant_id=$1 AND c.id=$2`},
		{"betreuungsbedarf.json", `SELECT COALESCE(jsonb_agg((to_jsonb(s) - 'tenant_id') || jsonb_build_object(
				'care_service_type_name', st.name, 'employee_name', e.first_name || ' ' || e.last_name)
			ORDER BY s.position), '[]')
			FROM client_care_slots s
			LEFT JOIN service_types st ON st.tenant_id=s.tenant_id AND st.id=s.care_service_type_id
			LEFT JOIN employees e ON e.tenant_id=s.tenant_id AND e.id=s.employee_id
			WHERE s.tenant_id=$1 AND s.client_id=$2`},
		{"zuordnungen.json", `SELECT COALESCE(jsonb_agg(to_jsonb(a) ORDER BY a.valid_from, a.id), '[]')
			FROM assignments a WHERE a.tenant_id=$1 AND a.client_id=$2`},
		{"einsaetze.json", `SELECT COALESCE(jsonb_agg((to_jsonb(v) - 'signature_data') || jsonb_build_object(
				'employee_name', e.first_name || ' ' || e.last_name, 'has_signature', v.signature_data <> '')
			ORDER BY v.planned_start, v.id), '[]')
			FROM visits v JOIN employees e ON e.id=v.employee_id WHERE v.tenant_id=$1 AND v.client_id=$2`},
		{"rechnungen.json", `SELECT COALESCE(jsonb_agg(to_jsonb(i) || jsonb_build_object(
				'lines', (SELECT COALESCE(jsonb_agg(to_jsonb(l) ORDER BY l.line_no), '[]') FROM invoice_lines l WHERE l.invoice_id=i.id),
				'dunning', (SELECT COALESCE(jsonb_agg(to_jsonb(d) ORDER BY d.level), '[]') FROM dunning_entries d WHERE d.invoice_id=i.id))
			ORDER BY i.created_at, i.id), '[]')
			FROM invoices i WHERE i.tenant_id=$1 AND i.client_id=$2`},
		{"leistungsnachweise.json", `SELECT COALESCE(jsonb_agg((to_jsonb(p) - 'signature_data') || jsonb_build_object(
				'has_signature', p.signature_data <> '') ORDER BY p.month, p.id), '[]')
			FROM care_proofs p WHERE p.tenant_id=$1 AND p.client_id=$2`},
		{"dokumente.json", `SELECT COALESCE(jsonb_agg(to_jsonb(d) - 'data' ORDER BY d.created_at, d.id), '[]')
			FROM client_documents d WHERE d.tenant_id=$1 AND d.client_id=$2`},
		{"foto.json", `SELECT COALESCE(to_jsonb(f) - 'data' - 'tenant_id', '{}'::jsonb)
			FROM (SELECT 1) one LEFT JOIN client_photos f ON f.tenant_id=$1 AND f.client_id=$2`},
		{"anhaenge.json", `SELECT COALESCE(jsonb_agg(to_jsonb(a) - 'data' ORDER BY a.created_at, a.id), '[]')
			FROM visit_attachments a JOIN visits v ON v.id=a.visit_id WHERE a.tenant_id=$1 AND v.client_id=$2`},
		{"zugaenge.json", loginsJSON("client_id")},
		{"abwesenheiten.json", `SELECT COALESCE(jsonb_agg(to_jsonb(a) - 'tenant_id' ORDER BY a.start_date, a.id), '[]')
			FROM client_absences a WHERE a.tenant_id=$1 AND a.client_id=$2`},
		// The agreements are listed with their note: it is stored about the
		// client like the notes in stammdaten.json.
		{"vereinbarungen.json", `SELECT COALESCE(jsonb_agg((to_jsonb(p) - 'tenant_id') || jsonb_build_object('service_type_name', st.name)
			ORDER BY p.valid_from, p.id), '[]')
			FROM client_addon_prices p
			LEFT JOIN service_types st ON st.tenant_id=p.tenant_id AND st.id=p.service_type_id
			WHERE p.tenant_id=$1 AND p.client_id=$2`},
		{"hinweise.json", noticesJSON("client_id")},
		{"protokoll.json", auditJSON("client_id", "visits", "assignments", "invoices", "client_absences", "client_addon_prices")},
	},
	// Visits leave out notes, signatures and files: they are the clients'
	// health data (Art. 15 (4) DSGVO).
	erasure.Employee: {
		{"stammdaten.json", `SELECT to_jsonb(e) FROM employees e WHERE e.tenant_id=$1 AND e.id=$2`},
		{wageExportFile, `SELECT COALESCE(jsonb_agg(to_jsonb(w) - 'tenant_id' ORDER BY w.valid_from, w.id), '[]')
			FROM employee_wages w WHERE w.tenant_id=$1 AND w.employee_id=$2`},
		{"befristungsentscheidungen.json", `SELECT COALESCE(jsonb_agg(to_jsonb(d) - 'tenant_id' ORDER BY d.decided_at, d.id), '[]')
			FROM employee_contract_decisions d WHERE d.tenant_id=$1 AND d.employee_id=$2`},
		{personnelExportFile, `SELECT COALESCE(to_jsonb(p) - 'tenant_id', '{}'::jsonb)
			FROM (SELECT 1) one LEFT JOIN employee_personnel p ON p.tenant_id=$1 AND p.employee_id=$2`},
		{documentsExportFile, `SELECT COALESCE(jsonb_agg(to_jsonb(d) - 'data' - 'tenant_id' ORDER BY d.kind, d.checked_on, d.id), '[]')
			FROM employee_documents d WHERE d.tenant_id=$1 AND d.employee_id=$2`},
		{"zuordnungen.json", `SELECT COALESCE(jsonb_agg(to_jsonb(a) - 'notes' ORDER BY a.valid_from, a.id), '[]')
			FROM assignments a WHERE a.tenant_id=$1 AND a.employee_id=$2`},
		{"einsaetze.json", `SELECT COALESCE(jsonb_agg(to_jsonb(v) - 'notes' - 'notes_by' - 'notes_at' - 'team_hint' - 'team_hint_by' - 'team_hint_at' - 'signature_data' - 'photo_urls' - 'voice_note_url' - 'status_reason'
			ORDER BY v.planned_start, v.id), '[]')
			FROM visits v WHERE v.tenant_id=$1 AND v.employee_id=$2`},
		{"abwesenheiten.json", `SELECT COALESCE(jsonb_agg(to_jsonb(a) ORDER BY a.start_date, a.id), '[]')
			FROM absences a WHERE a.tenant_id=$1 AND a.employee_id=$2`},
		{"fahrten.json", `SELECT COALESCE(jsonb_agg(to_jsonb(t) ORDER BY t.trip_date, t.id), '[]')
			FROM trips t WHERE t.tenant_id=$1 AND t.employee_id=$2`},
		{"reisekostenabrechnungen.json", `SELECT COALESCE(jsonb_agg(to_jsonb(s) ORDER BY s.period_start, s.id), '[]')
			FROM travel_statements s WHERE s.tenant_id=$1 AND s.employee_id=$2`},
		{"arbeitstage.json", `SELECT COALESCE(jsonb_agg(to_jsonb(w) - 'tenant_id' ORDER BY w.started_at, w.id), '[]')
			FROM work_days w WHERE w.tenant_id=$1 AND w.employee_id=$2`},
		{"zugaenge.json", loginsJSON("employee_id")},
		{"hinweise.json", noticesJSON("employee_id")},
		{"protokoll.json", auditJSON("employee_id", "assignments", "absences", "trips", "travel_statements", "work_days")},
	},
}

const exportReadme = `Datenauskunft nach Art. 15 DSGVO

Diese Datei enthält alle Daten, die Nahbar zum Zeitpunkt des Abrufs zu der
Person gespeichert hat. Der Abruf steht im Audit-Trail.

*.json          Je Bereich alle gespeicherten Felder (UTF-8, JSON).
zugaenge.json   Anmeldungen ohne Passwörter und Schlüssel.
personalangaben.json  Personalangaben einer Kraft (nur für Zugänge mit Recht auf die Personalakte).
befristungsentscheidungen.json  Entscheidungen über die Befristung einer Kraft.
vereinbarungen.json  Abweichende Beträge für Zusatzleistungen, die mit dem Kunden vereinbart sind, mit Notiz.
hinweise.json   Hinweise, die an die Anmeldungen der Person zugestellt wurden.
protokoll.json  Audit-Einträge zur Person und zu ihren Datensätzen.
chat.json       Eigene Chat-Nachrichten und Reaktionen und die Vermerke, die die
                Person in einem Raum nennen. Nachrichten anderer fehlen. Eigene
                Nachrichten können Angaben über Dritte enthalten, etwa über
                Kundinnen und Kunden: vor der Herausgabe prüfen.
dokumente/      Vertragsdokumente.
foto/           Das Foto der Person, falls eines gespeichert ist.
anhaenge/       Fotos und Sprachmemos der Einsätze, je Einsatz ein Ordner.
unterschriften/ Unterschriften auf den Leistungsnachweisen, je Einsatz und je Monat.
`

func (s *Server) exportPersonalData(kind erasure.Kind) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		c := claimsFrom(r.Context())
		id := chi.URLParam(r, "id")
		var found bool
		if mustUUID(id) {
			if err := s.q(r).QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM `+kind.Table()+` WHERE tenant_id=$1 AND id=$2)`,
				c.TenantID, id).Scan(&found); err != nil {
				fail(w, http.StatusInternalServerError, "could not load "+string(kind))
				return
			}
		}
		if !found {
			fail(w, http.StatusNotFound, string(kind)+" not found")
			return
		}
		wagesReach := can(c, "verguetung.lesen")
		if wagesReach && kind == erasure.Employee {
			var team string
			if err := s.q(r).QueryRow(r.Context(), `SELECT team FROM employees WHERE tenant_id=$1 AND id=$2`, c.TenantID, id).Scan(&team); err != nil {
				fail(w, http.StatusInternalServerError, "could not load "+string(kind))
				return
			}
			wagesReach = canReadWageOf(c, team)
		}
		var buf bytes.Buffer
		zw := zip.NewWriter(&buf)
		files := 0
		add := func(name string, data []byte) error {
			f, err := zw.Create(name)
			if err == nil {
				_, err = f.Write(data)
			}
			files++
			return err
		}
		err := add("LIESMICH.txt", []byte(exportReadme))
		for _, sec := range exportSections[kind] {
			if err != nil {
				break
			}
			if sec.file == wageExportFile && !wagesReach ||
				(sec.file == personnelExportFile || sec.file == documentsExportFile) && !can(c, "personalakte.lesen") {
				continue
			}
			var doc []byte
			if err = s.q(r).QueryRow(r.Context(), `SELECT jsonb_pretty((`+sec.sql+`))`, c.TenantID, id).Scan(&doc); err == nil {
				err = add(sec.file, doc)
			}
		}
		if err == nil && kind == erasure.Employee {
			err = s.exportChat(r, id, add)
		}
		if err == nil && kind == erasure.Client {
			err = s.exportClientFiles(r, id, add)
		}
		if err == nil && kind == erasure.Employee && can(c, "personalakte.lesen") {
			err = s.exportQueryFiles(r, id, add, `SELECT 'dokumente/' || id::text || '-', filename, data FROM employee_documents
				WHERE tenant_id=$1 AND employee_id=$2 AND data IS NOT NULL ORDER BY checked_on, id`)
		}
		if err == nil {
			err = zw.Close()
		}
		if err != nil {
			fail(w, http.StatusInternalServerError, "could not build the export")
			return
		}
		s.audit(r, erasure.ActionExport, string(kind), id, nil, map[string]any{"files": files})
		serveStoredFile(w, "application/zip", "auskunft-"+string(kind)+"-"+id[:8]+".zip", buf.Bytes())
	}
}

// exportClientFiles adds the contract documents, the client's photo, visit
// photos, voice memos and signatures. Stored filenames are reduced to their base name.
func (s *Server) exportClientFiles(r *http.Request, clientID string, add func(string, []byte) error) error {
	return s.exportQueryFiles(r, clientID, add,
		`SELECT 'dokumente/' || id::text || '-', filename, data FROM client_documents
		 WHERE tenant_id=$1 AND client_id=$2 ORDER BY created_at, id`,
		`SELECT 'foto/' || id::text || '-', 'foto.' || CASE content_type WHEN 'image/png' THEN 'png' ELSE 'jpg' END, data
		 FROM client_photos WHERE tenant_id=$1 AND client_id=$2`,
		`SELECT 'anhaenge/' || a.visit_id::text || '/' || a.id::text || '-', a.filename, a.data
		 FROM visit_attachments a JOIN visits v ON v.id=a.visit_id
		 WHERE a.tenant_id=$1 AND v.client_id=$2 ORDER BY a.created_at, a.id`,
		`SELECT 'unterschriften/' || id::text, '', convert_to(signature_data, 'UTF8') FROM visits
		 WHERE tenant_id=$1 AND client_id=$2 AND signature_data <> '' ORDER BY planned_start, id`,
		`SELECT 'unterschriften/monat-' || to_char(month, 'YYYY-MM'), '', convert_to(signature_data, 'UTF8') FROM care_proofs
		 WHERE tenant_id=$1 AND client_id=$2 AND signature_data <> '' ORDER BY month`)
}

// exportQueryFiles adds the files the queries select as (name prefix, file name, content)
// for the person id; an empty file name marks a signature.
func (s *Server) exportQueryFiles(r *http.Request, id string, add func(string, []byte) error, queries ...string) error {
	tenantID := claimsFrom(r.Context()).TenantID
	for _, sql := range queries {
		rows, err := s.q(r).Query(r.Context(), sql, tenantID, id)
		if err != nil {
			return err
		}
		type file struct {
			prefix, name string
			data         []byte
		}
		var batch []file
		for rows.Next() {
			var f file
			if err := rows.Scan(&f.prefix, &f.name, &f.data); err != nil {
				rows.Close()
				return err
			}
			batch = append(batch, f)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return err
		}
		for _, f := range batch {
			name, data := f.prefix+cleanFilename(f.name, "datei"), f.data
			if f.name == "" {
				name, data = signatureFile(f.prefix, string(f.data))
			}
			if err := add(name, data); err != nil {
				return err
			}
		}
	}
	return nil
}

// signatureFile decodes a PNG data URL as the field app stores it; anything
// else is kept as text.
func signatureFile(prefix, signature string) (string, []byte) {
	const pngURL = "data:image/png;base64,"
	if strings.HasPrefix(signature, pngURL) {
		if data, err := base64.StdEncoding.DecodeString(signature[len(pngURL):]); err == nil {
			return prefix + ".png", data
		}
	}
	return prefix + ".txt", []byte(signature)
}

// erasureRecord locks the record of the route and loads its plan. It
// answers the request and returns false when the record is not the
// tenant's.
func (s *Server) erasureRecord(w http.ResponseWriter, r *http.Request, kind erasure.Kind, lock bool) (erasure.Plan, bool) {
	id := chi.URLParam(r, "id")
	if !mustUUID(id) {
		fail(w, http.StatusNotFound, string(kind)+" not found")
		return erasure.Plan{}, false
	}
	if lock && !s.lockRow(w, r, kind.Table(), id, string(kind)) {
		return erasure.Plan{}, false
	}
	plan, err := erasure.Preview(r.Context(), s.q(r), claimsFrom(r.Context()).TenantID, kind, id, time.Now())
	switch {
	case errors.Is(err, erasure.ErrNotFound):
		fail(w, http.StatusNotFound, string(kind)+" not found")
		return plan, false
	case err != nil:
		fail(w, http.StatusInternalServerError, "could not plan the erasure")
		return plan, false
	}
	return plan, true
}

func (s *Server) erasurePreview(kind erasure.Kind) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if plan, ok := s.erasureRecord(w, r, kind, false); ok {
			writeJSON(w, http.StatusOK, plan)
		}
	}
}

type erasureRequest struct {
	ConfirmName string `json:"confirmName"`
}

// erase deletes or archives the record. It is irreversible, so the caller
// must repeat the full name.
func (s *Server) erase(kind erasure.Kind) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req erasureRequest
		if err := decode(r, &req); err != nil {
			fail(w, http.StatusBadRequest, "invalid payload")
			return
		}
		plan, ok := s.erasureRecord(w, r, kind, true)
		if !ok {
			return
		}
		if len(plan.Blockers) > 0 {
			const message = "erasure is blocked"
			user := userMessages[message]
			writeJSON(w, http.StatusConflict, map[string]any{
				"error": message, "message": user.text, "reason": user.reason, "blockers": plan.Blockers,
			})
			return
		}
		if strings.Join(strings.Fields(req.ConfirmName), " ") != plan.Name {
			failValidation(w, fieldErrors{"confirmName": "mismatch"})
			return
		}
		c := claimsFrom(r.Context())
		steps, err := erasure.Execute(r.Context(), s.q(r), c.TenantID, plan, erasure.Actor{UserID: c.UserID, APIKeyID: c.APIKeyID, Role: c.roleKeys()}, time.Now())
		if err != nil {
			slog.Error("erasure failed", "error", err)
			fail(w, http.StatusInternalServerError, "could not erase "+string(kind))
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"plan": plan, "steps": steps})
	}
}

type retentionRequest struct {
	CareRecordRetentionYears    int `json:"careRecordRetentionYears"`
	BillingRecordRetentionYears int `json:"billingRecordRetentionYears"`
}

// updateRetention sets the tenant's retention periods. Billing records are
// kept at least eight years (§ 147 AO, § 257 HGB).
func (s *Server) updateRetention(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	var req retentionRequest
	if err := decode(r, &req); err != nil {
		fail(w, http.StatusBadRequest, "invalid payload")
		return
	}
	errs := fieldErrors{}
	errs.ensure(req.CareRecordRetentionYears >= 1 && req.CareRecordRetentionYears <= 30, "careRecordRetentionYears", "out_of_range")
	errs.ensure(req.BillingRecordRetentionYears >= 8 && req.BillingRecordRetentionYears <= 30, "billingRecordRetentionYears", "out_of_range")
	if len(errs) > 0 {
		failValidation(w, errs)
		return
	}
	before, err := s.loadTenant(r, c.TenantID)
	if err != nil {
		fail(w, http.StatusNotFound, "tenant not found")
		return
	}
	if _, err := s.q(r).Exec(r.Context(), `
		UPDATE tenants SET care_record_retention_years=$1, billing_record_retention_years=$2 WHERE id=$3`,
		req.CareRecordRetentionYears, req.BillingRecordRetentionYears, c.TenantID); err != nil {
		fail(w, http.StatusInternalServerError, "could not save retention settings")
		return
	}
	s.audit(r, "update", "retention_settings", c.TenantID,
		retentionRequest{before.CareRecordRetentionYears, before.BillingRecordRetentionYears}, req)
	after, err := s.loadTenant(r, c.TenantID)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not reload tenant")
		return
	}
	writeJSON(w, http.StatusOK, after)
}

type chatRetentionRequest struct {
	// Months is how long chat messages are kept, null for indefinitely.
	Months json.RawMessage `json:"months"`
}

// updateChatRetention sets how long the tenant keeps chat messages. It works
// with the chat module off, as the messages stay then.
func (s *Server) updateChatRetention(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	var req chatRetentionRequest
	var months *int
	// A missing value must not pass for "indefinitely".
	if err := decode(r, &req); err != nil || req.Months == nil || json.Unmarshal(req.Months, &months) != nil {
		fail(w, http.StatusBadRequest, "invalid payload")
		return
	}
	if months != nil && (*months < 1 || *months > 360) {
		failValidation(w, fieldErrors{"months": "out_of_range"})
		return
	}
	before, err := s.loadTenant(r, c.TenantID)
	if err != nil {
		fail(w, http.StatusNotFound, "tenant not found")
		return
	}
	if _, err := s.q(r).Exec(r.Context(), `UPDATE tenants SET chat_retention_months=$1 WHERE id=$2`, months, c.TenantID); err != nil {
		fail(w, http.StatusInternalServerError, "could not save retention settings")
		return
	}
	s.audit(r, "update", "retention_settings", c.TenantID,
		map[string]any{"chatRetentionMonths": before.ChatRetentionMonths}, map[string]any{"chatRetentionMonths": months})
	after := before
	after.ChatRetentionMonths = months
	writeJSON(w, http.StatusOK, after)
}

// erasedLoginDomain ends the address of a login that was pseudonymised.
const erasedLoginDomain = "@invalid"

// anonymizeLogin pseudonymises a staff login without an employee record, which
// no erasure of a record reaches. It is irreversible, so the login must be
// blocked and the caller must repeat its name.
func (s *Server) anonymizeLogin(w http.ResponseWriter, r *http.Request) {
	var req erasureRequest
	if err := decode(r, &req); err != nil {
		fail(w, http.StatusBadRequest, "invalid payload")
		return
	}
	id := chi.URLParam(r, "id")
	c := claimsFrom(r.Context())
	var name, email string
	var active bool
	err := pgx.ErrNoRows
	if mustUUID(id) {
		err = s.q(r).QueryRow(r.Context(), `SELECT name, email, active FROM users
			WHERE tenant_id=$1 AND id=$2 AND client_id IS NULL AND employee_id IS NULL FOR UPDATE`,
			c.TenantID, id).Scan(&name, &email, &active)
	}
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		fail(w, http.StatusNotFound, "user not found")
		return
	case err != nil:
		fail(w, http.StatusInternalServerError, "could not anonymize the login")
		return
	case strings.HasSuffix(email, erasedLoginDomain):
		markReplayed(r.Context())
	case active:
		fail(w, http.StatusConflict, "the login is still active")
		return
	case strings.Join(strings.Fields(req.ConfirmName), " ") != strings.Join(strings.Fields(name), " "):
		failValidation(w, fieldErrors{"confirmName": "mismatch"})
		return
	default:
		if err := erasure.AnonymizeLogin(r.Context(), s.q(r), c.TenantID, id,
			erasure.Actor{UserID: c.UserID, APIKeyID: c.APIKeyID, Role: c.roleKeys()}); err != nil {
			slog.Error("anonymizing a login failed", "error", err)
			fail(w, http.StatusInternalServerError, "could not anonymize the login")
			return
		}
		s.audit(r, erasure.ActionAnonymize, "user", id, nil, nil)
	}
	w.WriteHeader(http.StatusNoContent)
}
