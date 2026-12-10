package api

import (
	"fmt"
	"sort"
)

// suggestionCandidate is an employee who can take on a visit or a series,
// before the ranking puts them in order. The substitute suggestion and the
// suggestion for a care demand share this ranking.
type suggestionCandidate struct {
	substituteSuggestion
	preferred bool
	// known is the number of completed visits the employee had at the client.
	known int
}

const reasonPreferred = "bevorzugt"

// knownReason is the reason for an employee who worked for the client before,
// "" for one who did not.
func knownReason(known int) string {
	if known <= 0 {
		return ""
	}
	return fmt.Sprintf("war %d-mal bei diesem Kunden", known)
}

func newSuggestionCandidate(id, name string, known int, preferred bool, warnings []string) suggestionCandidate {
	c := suggestionCandidate{
		substituteSuggestion: substituteSuggestion{EmployeeID: id, EmployeeName: name, Reasons: []string{}, Warnings: warnings},
		preferred:            preferred,
		known:                known,
	}
	if c.Warnings == nil {
		c.Warnings = []string{}
	}
	if preferred {
		c.Reasons = append(c.Reasons, reasonPreferred)
	}
	if reason := knownReason(known); reason != "" {
		c.Reasons = append(c.Reasons, reason)
	}
	return c
}

// rankSuggestions orders the candidates: preferred first, then those who
// already worked for the client (more visits first), then the rest; within a
// group those without warnings come first, then by name. Excluded employees
// and those with a hard conflict are not candidates, the callers leave them out.
func rankSuggestions(candidates []suggestionCandidate) []substituteSuggestion {
	sort.SliceStable(candidates, func(i, j int) bool {
		a, b := candidates[i], candidates[j]
		if a.preferred != b.preferred {
			return a.preferred
		}
		// Only the group that is not preferred sorts by the number of visits.
		if !a.preferred && a.known != b.known {
			return a.known > b.known
		}
		if warned := len(a.Warnings) > 0; warned != (len(b.Warnings) > 0) {
			return !warned
		}
		return a.EmployeeName < b.EmployeeName
	})
	items := make([]substituteSuggestion, 0, len(candidates))
	for _, candidate := range candidates {
		items = append(items, candidate.substituteSuggestion)
	}
	return items
}
