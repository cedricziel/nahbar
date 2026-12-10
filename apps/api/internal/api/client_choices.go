package api

import (
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
)

// The three lists of a tenant the Erstgespräch chooses from (openspec
// capability erstgespraech): tasks, health notes and where clients heard of the
// service. A client keeps the text it chose, so renaming, deactivating or
// removing an entry here never changes a client.
var choiceKinds = map[string]bool{"task": true, "health": true, "referral": true}

const (
	maxChoiceItems     = 100
	maxChoiceLabelRune = 200
)

type choiceItem struct {
	ID       string `json:"id"`
	Label    string `json:"label"`
	Active   bool   `json:"active"`
	Position int    `json:"position"`
}

type choiceRequest struct {
	Items []struct {
		ID     string `json:"id"`
		Label  string `json:"label"`
		Active *bool  `json:"active"`
	} `json:"items"`
}

var choiceMessages = map[string]string{
	"required":          "Bitte einen Text eingeben.",
	"too_long":          "Ein Eintrag darf höchstens 200 Zeichen lang sein.",
	"duplicate":         "Diesen Eintrag gibt es schon.",
	"unknown_reference": "Der Eintrag gehört nicht zu dieser Liste.",
	"too_many":          "Eine Liste hat höchstens 100 Einträge.",
}

// choiceKind reads the list of the path and answers 404 for an unknown one and
// 403 to a client's own login: the lists are no business of a client.
func choiceKind(w http.ResponseWriter, r *http.Request) (string, bool) {
	kind := chi.URLParam(r, "kind")
	switch {
	case !choiceKinds[kind]:
		fail(w, http.StatusNotFound, "unknown list")
	case ownOnly(claimsFrom(r.Context()), "klienten.lesen"):
		fail(w, http.StatusForbidden, "not allowed for this role")
	default:
		return kind, true
	}
	return "", false
}

func (s *Server) loadChoices(r *http.Request, kind string, activeOnly bool) ([]choiceItem, error) {
	rows, err := s.q(r).Query(r.Context(), `
		SELECT id::text, label, active, position FROM client_choice_lists
		WHERE tenant_id=$1 AND kind=$2 AND (active OR NOT $3)
		ORDER BY position, lower(label), id`, claimsFrom(r.Context()).TenantID, kind, activeOnly)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]choiceItem, 0, 8)
	for rows.Next() {
		var item choiceItem
		if err := rows.Scan(&item.ID, &item.Label, &item.Active, &item.Position); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

// listClientChoices answers a list in its order. With active=true it holds the
// entries the client dialog offers; without, the settings page also gets the
// deactivated ones.
func (s *Server) listClientChoices(w http.ResponseWriter, r *http.Request) {
	kind, ok := choiceKind(w, r)
	if !ok {
		return
	}
	items, err := s.loadChoices(r, kind, r.URL.Query().Get("active") == "true")
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load the list")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

// saveClientChoices replaces a list: the body names every entry in its new
// order. An entry with an id is renamed, moved or (de)activated, one without
// is added, one left out is removed.
func (s *Server) saveClientChoices(w http.ResponseWriter, r *http.Request) {
	kind, ok := choiceKind(w, r)
	if !ok {
		return
	}
	var req choiceRequest
	if err := decode(r, &req); err != nil {
		fail(w, http.StatusBadRequest, "invalid payload")
		return
	}
	tenant := claimsFrom(r.Context()).TenantID
	if _, err := s.q(r).Exec(r.Context(), `SELECT 1 FROM tenants WHERE id=$1 FOR UPDATE`, tenant); err != nil {
		fail(w, http.StatusInternalServerError, "could not lock the list")
		return
	}
	current, err := s.loadChoices(r, kind, false)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load the list")
		return
	}
	stored := make(map[string]choiceItem, len(current))
	for _, item := range current {
		stored[item.ID] = item
	}

	errs := fieldErrors{}
	errs.ensure(len(req.Items) <= maxChoiceItems, "items", "too_many")
	seenLabel, seenID := map[string]bool{}, map[string]bool{}
	for i := range req.Items {
		item, field := &req.Items[i], "items["+itoa(i)+"]"
		item.Label = strings.TrimSpace(item.Label)
		switch {
		case item.Label == "":
			errs.add(field+".label", "required")
		case utf8.RuneCountInString(item.Label) > maxChoiceLabelRune:
			errs.add(field+".label", "too_long")
		case seenLabel[strings.ToLower(item.Label)]:
			errs.add(field+".label", "duplicate")
		}
		seenLabel[strings.ToLower(item.Label)] = true
		if item.ID != "" {
			if _, known := stored[item.ID]; !known || seenID[item.ID] {
				errs.add(field+".id", "unknown_reference")
			}
			seenID[item.ID] = true
		}
	}
	if len(errs) > 0 {
		messages := make(map[string]string, len(errs))
		for field, code := range errs {
			messages[field] = choiceMessages[code]
		}
		writeJSON(w, http.StatusUnprocessableEntity, map[string]any{"error": "validation failed", "fields": errs, "messages": messages})
		return
	}

	if err := s.applyChoices(r, kind, stored, req); err != nil {
		fail(w, http.StatusInternalServerError, "could not save the list")
		return
	}
	items, err := s.loadChoices(r, kind, false)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load the list")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) applyChoices(r *http.Request, kind string, stored map[string]choiceItem, req choiceRequest) error {
	ctx, q, tenant := r.Context(), s.q(r), claimsFrom(r.Context()).TenantID
	kept := make([]string, 0, len(req.Items))
	for _, item := range req.Items {
		if item.ID != "" {
			kept = append(kept, item.ID)
		}
	}
	// An entry that takes the text another kept entry still has (a swap of two
	// names) is parked first, so the uniqueness of the labels holds at every step.
	// Parking is only for that case; it would otherwise litter the history.
	taken := make(map[string]string, len(kept))
	for _, id := range kept {
		taken[strings.ToLower(stored[id].Label)] = id
	}
	var parked []string
	for _, item := range req.Items {
		if owner, clash := taken[strings.ToLower(item.Label)]; clash && owner != item.ID {
			parked = append(parked, owner)
		}
	}
	if _, err := q.Exec(ctx, `DELETE FROM client_choice_lists WHERE tenant_id=$1 AND kind=$2 AND NOT (id::text = ANY($3))`, tenant, kind, kept); err != nil {
		return err
	}
	if _, err := q.Exec(ctx, `UPDATE client_choice_lists SET label='~' || id::text WHERE tenant_id=$1 AND id::text = ANY($2)`, tenant, parked); err != nil {
		return err
	}
	for position, item := range req.Items {
		if item.ID != "" {
			active := stored[item.ID].Active
			if item.Active != nil {
				active = *item.Active
			}
			if _, err := q.Exec(ctx, `UPDATE client_choice_lists SET label=$3, position=$4, active=$5, updated_at=now()
				WHERE tenant_id=$1 AND id=$2 AND (label, position, active) IS DISTINCT FROM ($3, $4, $5)`,
				tenant, item.ID, item.Label, position+1, active); err != nil {
				return err
			}
			continue
		}
		if _, err := q.Exec(ctx, `INSERT INTO client_choice_lists (tenant_id, kind, label, position, active) VALUES ($1,$2,$3,$4,$5)`,
			tenant, kind, item.Label, position+1, item.Active == nil || *item.Active); err != nil {
			return err
		}
	}
	return nil
}
