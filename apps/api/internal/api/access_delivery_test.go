package api

import "testing"

func TestInvitationFallbackDependsOnWhetherAnyChannelAccepted(t *testing.T) {
	for _, tc := range []struct {
		name         string
		delivery     linkDelivery
		wantFallback bool
	}{
		{"both sent", linkDelivery{Email: "sent", SMS: "sent"}, false},
		{"email failed", linkDelivery{Email: "failed", SMS: "sent"}, false},
		{"sms failed", linkDelivery{Email: "sent", SMS: "failed"}, false},
		{"both failed", linkDelivery{Email: "failed", SMS: "failed"}, true},
		{"neither available", linkDelivery{Email: "missing", SMS: "missing"}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.delivery.needsFallback(); got != tc.wantFallback {
				t.Fatalf("fallback = %t, want %t", got, tc.wantFallback)
			}
		})
	}
}
