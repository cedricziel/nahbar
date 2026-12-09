package api

import (
	"testing"

	"matthias/api/internal/auth"
)

// Absences are read in every team by the team lead; only a team scope on the
// read grant would confine them.
func TestAbsencesVisibleToTeamLeadsInAllTeams(t *testing.T) {
	for _, tc := range []struct {
		role, ownTeam, team string
		want                bool
	}{
		{"office", "", "Team B", true},
		{"pdl", "", "Team B", true},
		{"teamlead", "Team A", "Team A", true},
		{"teamlead", "Team A", "Team B", true},
		{"teamlead", "Team A", "", true},
	} {
		c := callerAs(tc.role, auth.Claims{Team: tc.ownTeam})
		if got := absencesVisible(c, tc.team, "e2"); got != tc.want {
			t.Errorf("%s of %q looking at %q: got %v, want %v", tc.role, tc.ownTeam, tc.team, got, tc.want)
		}
	}
}
