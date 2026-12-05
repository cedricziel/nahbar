package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

const pendingActionTTL = 10 * time.Minute

// assistantPendingAction is a write the language model asked for. Nothing has
// run yet; the user confirms it with the ID.
type assistantPendingAction struct {
	ID        string         `json:"id"`
	Tool      string         `json:"tool"`
	Arguments map[string]any `json:"arguments"`
	ExpiresAt time.Time      `json:"expiresAt"`
}

type actionProposer func(name string, args map[string]any) (assistantPendingAction, error)

// proposeAction stores a write tool call for the calling user. The tool must
// exist, be a write tool and be allowed for the caller's role.
func (s *Server) proposeAction(r *http.Request, name string, args map[string]any) (assistantPendingAction, error) {
	claims := claimsFrom(r.Context())
	tool, err := findTool(name, grantsOf(claims))
	if err != nil {
		return assistantPendingAction{}, err
	}
	if !tool.Write {
		return assistantPendingAction{}, fmt.Errorf("tool %q needs no confirmation", name)
	}
	raw, err := json.Marshal(args)
	if err != nil {
		return assistantPendingAction{}, err
	}
	q := s.q(r)
	// Housekeeping: spent and long-expired rows carry no information anymore.
	_, _ = q.Exec(r.Context(), `DELETE FROM assistant_pending_actions WHERE tenant_id=$1 AND expires_at < now() - interval '1 day'`, claims.TenantID)
	action := assistantPendingAction{Tool: name, Arguments: args}
	err = q.QueryRow(r.Context(), `
		INSERT INTO assistant_pending_actions (tenant_id, user_id, tool, args, expires_at)
		VALUES ($1,$2,$3,$4, now() + make_interval(secs => $5))
		RETURNING id::text, expires_at`,
		claims.TenantID, claims.UserID, name, string(raw), pendingActionTTL.Seconds()).Scan(&action.ID, &action.ExpiresAt)
	if err != nil {
		return assistantPendingAction{}, err
	}
	s.audit(r, "assistant.propose", "pending_action", action.ID, nil, map[string]any{"tool": name, "args": args})
	return action, nil
}

var uuidPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

type assistantConfirmRequest struct {
	ID string `json:"id"`
}

type assistantConfirmResponse struct {
	Reply    string            `json:"reply"`
	ToolCall assistantToolCall `json:"toolCall"`
}

// assistantConfirm runs a pending action once for the user who owns it. The
// claim and the run share the request transaction, and a failed run still
// consumes the token, so a repeated request never executes twice.
func (s *Server) assistantConfirm(w http.ResponseWriter, r *http.Request) {
	claims := claimsFrom(r.Context())
	var req assistantConfirmRequest
	if err := decode(r, &req); err != nil || !uuidPattern.MatchString(strings.TrimSpace(req.ID)) {
		fail(w, http.StatusBadRequest, "id is required")
		return
	}
	id := strings.TrimSpace(req.ID)

	var tool, rawArgs string
	err := s.q(r).QueryRow(r.Context(), `
		UPDATE assistant_pending_actions SET consumed_at = now()
		WHERE id=$1 AND tenant_id=$2 AND user_id=$3 AND consumed_at IS NULL AND expires_at > now()
		RETURNING tool, args::text`, id, claims.TenantID, claims.UserID).Scan(&tool, &rawArgs)
	if err == pgx.ErrNoRows {
		fail(w, http.StatusNotFound, "action not found, expired or already confirmed")
		return
	}
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not confirm action")
		return
	}
	args := map[string]any{}
	if err := json.Unmarshal([]byte(rawArgs), &args); err != nil {
		fail(w, http.StatusInternalServerError, "stored action is unreadable")
		return
	}

	call := assistantToolCall{Name: tool, Arguments: args}
	result, err := s.runTool(r, tool, args)
	s.audit(r, "assistant.confirm", "pending_action", id, map[string]any{"tool": tool, "args": args}, nil)
	if err != nil {
		call.Error = err.Error()
		writeJSON(w, http.StatusOK, assistantConfirmResponse{Reply: "Das konnte ich nicht ausführen: " + err.Error(), ToolCall: call})
		return
	}
	call.Result = result
	writeJSON(w, http.StatusOK, assistantConfirmResponse{Reply: summarize(tool, result), ToolCall: call})
}
