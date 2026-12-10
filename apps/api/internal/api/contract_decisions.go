package api

import (
	"errors"
	"net/http"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
)

// The decision on a fixed-term contract (openspec change "befristung-entscheidung"):
// four calendar months before contract_end the office is asked whether the
// employee is taken on, extended or lets the contract run out. The question is
// computed when it is read; there is no job. Days follow the server's time zone (TZ).

const noticeContractDecisionDue = "contract_decision_due"

// contractDecisions are the three answers.
const (
	decisionTakeOn = "uebernehmen"
	decisionExtend = "verlaengern"
	decisionExpire = "auslaufen"
)

const maxContractNoteRunes = 500

// openContractQuestion holds for an employee e with a contract end, that has no
// exit on or before it and no decision yet, once today ($2) is four calendar
// months before the end or later. An inactive or archived employee is not asked.
const openContractQuestion = `
	e.tenant_id=$1 AND e.contract_end IS NOT NULL AND e.active AND e.archived_at IS NULL
	AND (e.exit_date IS NULL OR e.exit_date > e.contract_end)
	AND (e.contract_end - interval '4 months')::date <= $2::date
	AND NOT EXISTS (SELECT 1 FROM employee_contract_decisions d
	                WHERE d.tenant_id=e.tenant_id AND d.employee_id=e.id AND d.contract_end=e.contract_end)`

// ContractQuestion is one employee whose fixed term awaits a decision.
type ContractQuestion struct {
	EmployeeID  string `json:"employeeId"`
	FirstName   string `json:"firstName"`
	LastName    string `json:"lastName"`
	Team        string `json:"team"`
	ContractEnd string `json:"contractEnd"`
	DueSince    string `json:"dueSince"`
}

// ContractDecision is an answer on an employee's page, newest first.
type ContractDecision struct {
	Decision       string    `json:"decision"`
	ContractEnd    string    `json:"contractEnd"`
	NewContractEnd *string   `json:"newContractEnd"`
	Note           string    `json:"note"`
	DecidedBy      string    `json:"decidedBy"`
	DecidedAt      time.Time `json:"decidedAt"`
}

func (s *Server) listOpenContractDecisions(w http.ResponseWriter, r *http.Request) {
	rows, err := s.q(r).Query(r.Context(), `
		SELECT e.id::text, e.first_name, e.last_name, e.team, e.contract_end, (e.contract_end - interval '4 months')::date
		FROM employees e WHERE `+openContractQuestion+`
		ORDER BY e.contract_end, e.last_name, e.first_name, e.id`,
		claimsFrom(r.Context()).TenantID, s.now(r).In(time.Local).Format(dayLayout))
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load the contract decisions")
		return
	}
	defer rows.Close()
	items := []ContractQuestion{}
	for rows.Next() {
		var q ContractQuestion
		var end, due time.Time
		if err := rows.Scan(&q.EmployeeID, &q.FirstName, &q.LastName, &q.Team, &end, &due); err != nil {
			fail(w, http.StatusInternalServerError, "could not read the contract decisions")
			return
		}
		q.ContractEnd, q.DueSince = end.Format(dayLayout), due.Format(dayLayout)
		items = append(items, q)
	}
	if rows.Err() != nil {
		fail(w, http.StatusInternalServerError, "could not read the contract decisions")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "total": len(items)})
}

// contractDecisionNotices gives the caller a notice for each open question they
// have none for yet; a read notice stays, so the question reaches a login once.
// Only callers who may decide get them.
func (e actionEnv) contractDecisionNotices(now time.Time) error {
	if !can(e.Claims, "mitarbeitende.bearbeiten") {
		return nil
	}
	_, err := e.Q.Exec(e.Ctx, `
		INSERT INTO notices (tenant_id, user_id, kind, text, employee_id, contract_end)
		SELECT e.tenant_id, $3, $4,
		       'Befristung von ' || e.first_name || ' ' || e.last_name || ' endet am '
		       || to_char(e.contract_end, 'DD.MM.YYYY') || ': übernehmen, verlängern oder auslaufen lassen?',
		       e.id, e.contract_end
		FROM employees e WHERE `+openContractQuestion+`
		ON CONFLICT (tenant_id, user_id, employee_id, contract_end) WHERE kind = 'contract_decision_due' DO NOTHING`,
		e.Claims.TenantID, now.In(time.Local).Format(dayLayout), e.Claims.UserID, noticeContractDecisionDue)
	return err
}

type contractDecisionRequest struct {
	Decision       string  `json:"decision"`
	NewContractEnd *string `json:"newContractEnd"`
	Note           string  `json:"note"`
}

const extensionNotLaterMessage = "Die Verlängerung muss nach dem bisherigen Vertragsende liegen"

// decideContract records the answer to an open question and applies it to the
// employee, in the request's transaction.
func (s *Server) decideContract(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	id := chi.URLParam(r, "id")
	if !mustUUID(id) {
		fail(w, http.StatusNotFound, "employee not found")
		return
	}
	var req contractDecisionRequest
	if err := decode(r, &req); err != nil {
		fail(w, http.StatusBadRequest, "invalid payload")
		return
	}
	switch req.Decision {
	case decisionTakeOn, decisionExtend, decisionExpire:
	default:
		failValidation(w, fieldErrors{"decision": "invalid"})
		return
	}
	if utf8.RuneCountInString(req.Note) > maxContractNoteRunes {
		failValidation(w, fieldErrors{"note": "out_of_range"})
		return
	}
	if !s.lockRow(w, r, "employees", id, "employee") {
		return
	}
	var end time.Time
	err := s.q(r).QueryRow(r.Context(), `
		SELECT e.contract_end FROM employees e WHERE `+openContractQuestion+` AND e.id=$3`,
		c.TenantID, s.now(r).In(time.Local).Format(dayLayout), id).Scan(&end)
	if errors.Is(err, pgx.ErrNoRows) {
		fail(w, http.StatusConflict, "the contract has no open question")
		return
	}
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load the contract")
		return
	}
	var newEnd *time.Time
	if req.Decision == decisionExtend {
		if req.NewContractEnd == nil || *req.NewContractEnd == "" {
			failValidation(w, fieldErrors{"newContractEnd": "required"})
			return
		}
		parsed, perr := parseDate(*req.NewContractEnd)
		if perr != nil {
			failValidation(w, fieldErrors{"newContractEnd": "invalid"})
			return
		}
		if !parsed.After(end) {
			writeGerman(w, http.StatusUnprocessableEntity, map[string]any{
				"error": extensionNotLaterMessage, "fields": fieldErrors{"newContractEnd": "not_after_contract_end"},
			})
			return
		}
		newEnd = &parsed
	}
	var decisionID string
	if err := s.q(r).QueryRow(r.Context(), `
		INSERT INTO employee_contract_decisions (tenant_id, employee_id, contract_end, decision, new_contract_end, note, decided_by)
		VALUES ($1,$2,$3,$4,$5,$6,$7) RETURNING id::text`,
		c.TenantID, id, end, req.Decision, newEnd, req.Note, c.UserID).Scan(&decisionID); err != nil {
		fail(w, http.StatusInternalServerError, "could not save the decision")
		return
	}
	resp := employeeResponse{}
	switch req.Decision {
	case decisionTakeOn:
		err = s.setContractEnd(r, id, nil)
	case decisionExtend:
		err = s.setContractEnd(r, id, newEnd)
	case decisionExpire:
		if _, err = s.q(r).Exec(r.Context(), `UPDATE employees SET exit_date=$3 WHERE tenant_id=$1 AND id=$2`, c.TenantID, id, end); err == nil {
			if resp.ExitPlanning, err = s.endPlanningAtExit(r, id, end); err == nil {
				s.audit(r, "end_planning_at_exit", "employee", id, nil, resp.ExitPlanning)
			}
		}
	}
	if err == nil {
		// The question is closed for every login; their notices are done.
		_, err = s.q(r).Exec(r.Context(), `
			UPDATE notices SET read_at=COALESCE(read_at, now())
			WHERE tenant_id=$1 AND kind=$2 AND employee_id=$3 AND contract_end=$4`,
			c.TenantID, noticeContractDecisionDue, id, end)
	}
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not apply the decision")
		return
	}
	s.audit(r, "decide", "employee_contract_decision", decisionID, nil, map[string]any{"employeeId": id, "decision": req.Decision})
	resp.Employee, _ = s.employeeByID(r, id)
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) setContractEnd(r *http.Request, employeeID string, end *time.Time) error {
	_, err := s.q(r).Exec(r.Context(), `UPDATE employees SET contract_end=$3 WHERE tenant_id=$1 AND id=$2`,
		claimsFrom(r.Context()).TenantID, employeeID, end)
	return err
}

// attachContractDecisions sets ContractDecisions of items, newest first, for
// callers who may read employees; the key stays out of everyone else's answer.
func (s *Server) attachContractDecisions(r *http.Request, items []Employee) error {
	c := claimsFrom(r.Context())
	if !can(c, "mitarbeitende.lesen") || len(items) == 0 {
		return nil
	}
	ids := make([]string, len(items))
	for i, e := range items {
		ids[i] = e.ID
	}
	rows, err := s.q(r).Query(r.Context(), `
		SELECT d.employee_id::text, d.decision, d.contract_end, d.new_contract_end, d.note, COALESCE(u.name, ''), d.decided_at
		FROM employee_contract_decisions d LEFT JOIN users u ON u.tenant_id=d.tenant_id AND u.id=d.decided_by
		WHERE d.tenant_id=$1 AND d.employee_id = ANY($2::uuid[])
		ORDER BY d.decided_at DESC, d.id`, c.TenantID, ids)
	if err != nil {
		return err
	}
	defer rows.Close()
	byEmployee := map[string][]ContractDecision{}
	for rows.Next() {
		var id string
		var d ContractDecision
		var end time.Time
		var newEnd *time.Time
		if err := rows.Scan(&id, &d.Decision, &end, &newEnd, &d.Note, &d.DecidedBy, &d.DecidedAt); err != nil {
			return err
		}
		d.ContractEnd = end.Format(dayLayout)
		if newEnd != nil {
			s := newEnd.Format(dayLayout)
			d.NewContractEnd = &s
		}
		byEmployee[id] = append(byEmployee[id], d)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for i := range items {
		items[i].ContractDecisions = byEmployee[items[i].ID]
		if items[i].ContractDecisions == nil {
			items[i].ContractDecisions = []ContractDecision{}
		}
	}
	return nil
}
