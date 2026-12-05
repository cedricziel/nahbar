package api

import (
	"testing"

	"matthias/api/internal/auth"
)

func TestIsClientAccountFollowsTheLink(t *testing.T) {
	for _, tc := range []struct {
		name   string
		claims *Caller
		want   bool
	}{
		{"client-linked client", callerAs("client", auth.Claims{ClientID: "c1"}), true},
		{"unlinked client", callerAs("client", auth.Claims{}), false},
		{"employee-linked field", callerAs("field", auth.Claims{EmployeeID: "e1"}), false},
		{"unlinked office", callerAs("office", auth.Claims{}), false},
		{"unlinked field", callerAs("field", auth.Claims{}), false},
	} {
		if got := isClientAccount(tc.claims); got != tc.want {
			t.Errorf("%s: isClientAccount = %v, want %v", tc.name, got, tc.want)
		}
	}
}
