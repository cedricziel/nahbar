package api

import (
	"testing"

	"matthias/api/internal/auth"
)

func TestIsClientAccountFollowsTheLink(t *testing.T) {
	for _, tc := range []struct {
		name   string
		claims auth.Claims
		want   bool
	}{
		{"client-linked client", auth.Claims{Role: "client", ClientID: "c1"}, true},
		{"unlinked client", auth.Claims{Role: "client"}, false},
		{"employee-linked field", auth.Claims{Role: "field", EmployeeID: "e1"}, false},
		{"unlinked office", auth.Claims{Role: "office"}, false},
		{"unlinked field", auth.Claims{Role: "field"}, false},
	} {
		if got := isClientAccount(&tc.claims); got != tc.want {
			t.Errorf("%s: isClientAccount = %v, want %v", tc.name, got, tc.want)
		}
	}
}
