package api

import (
	"testing"
	"time"
)

func TestCancellationTimeToleratesClockSkewOfADeviceButNotMore(t *testing.T) {
	by := func(at time.Time) cancelVisitRequest {
		return cancelVisitRequest{Status: "cancelled", CancelledBy: "client", CancelledAt: &at}
	}

	_, when, refusal := cancellationOf(by(time.Now().Add(2 * time.Minute)))
	if refusal != nil {
		t.Fatalf("a time 2 minutes ahead was refused: %v", refusal.Body)
	}
	if when.After(time.Now()) {
		t.Fatalf("the cancellation is stored at %v, in the future", when)
	}

	if _, _, refusal := cancellationOf(by(time.Now().Add(time.Hour))); refusal == nil {
		t.Fatal("a time an hour ahead was accepted")
	}
}

func TestACarerDoesNotSeeTheReasonOfACancellation(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	start := yesterdayAt(10, 0)
	visit := e.addVisit(t, fx, fx.ClientID, "planned", start, 60)
	e.exec(t, `UPDATE visits SET published_at=now() WHERE id=$1`, visit)
	e.expect(t, 200, "POST", "/api/v1/visits/"+visit+"/cancel", fx.Tokens["office"], cancelBody("client", "Chemotherapie", start.Add(-24*time.Hour)))
	day := "?date=" + start.Format(dayLayout)

	reasonFor := func(role string) any {
		items := e.expect(t, 200, "GET", "/api/v1/visits"+day, fx.Tokens[role], nil)["items"].([]any)
		if len(items) != 1 {
			t.Fatalf("%s sees %d visits, want 1", role, len(items))
		}
		return items[0].(map[string]any)["statusReason"]
	}

	if got := reasonFor("office"); got != "Chemotherapie" {
		t.Fatalf("office sees reason %v", got)
	}
	if got := reasonFor("field"); got != "" {
		t.Fatalf("a carer sees reason %v, want none", got)
	}
}
