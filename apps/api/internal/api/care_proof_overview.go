package api

import (
	"net/http"
	"time"
)

// careProofOverview is the monthly release as the team lead sees it at the
// start of the next month: how far the visits of the month are reviewed and
// signed, what keeps the release, and the proof of each client.
func (s *Server) careProofOverview(w http.ResponseWriter, r *http.Request) {
	month := monthStart(time.Now()).AddDate(0, -1, 0)
	if key := r.URL.Query().Get("month"); key != "" {
		var ok bool
		if month, ok = parseProofMonth(key); !ok {
			fail(w, http.StatusBadRequest, "month must be YYYY-MM")
			return
		}
	}
	e := s.env(r)
	proofs, err := e.careProofs(month, "", reviewPermission)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load service proofs")
		return
	}
	open, err := e.openVisits(month)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load visits")
		return
	}
	var visitCount, reviewedCount int
	if err := e.Q.QueryRow(e.Ctx, `
		SELECT count(*)::int, count(v.reviewed_at)::int
		FROM visits v JOIN employees e ON e.id=v.employee_id
		WHERE v.tenant_id=$1 AND v.planned_start >= $2 AND v.planned_start < $3
		  AND `+teamScopeCond("e.team", "e.id", 4),
		append([]any{e.Claims.TenantID, month, month.AddDate(0, 1, 0)}, teamScopeParams(e.Claims, reviewPermission)...)...).
		Scan(&visitCount, &reviewedCount); err != nil {
		fail(w, http.StatusInternalServerError, "could not load visits")
		return
	}

	missing := clientsMissingSignature(proofs)
	unsigned, locked := 0, len(proofs) > 0
	for _, p := range proofs {
		if p.Status == proofOpen && p.VisitCount > 0 {
			unsigned += len(p.UnsignedVisits)
		}
		locked = locked && p.Status == proofLocked
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"month":             month.Format("2006-01"),
		"visitCount":        visitCount,
		"reviewedCount":     reviewedCount,
		"unreviewedCount":   visitCount - reviewedCount,
		"unsignedCount":     unsigned,
		"locked":            locked,
		"releasable":        !locked && len(open) == 0 && len(missing) == 0,
		"proofs":            proofs,
		"openVisits":        open,
		"missingSignatures": missing,
	})
}
