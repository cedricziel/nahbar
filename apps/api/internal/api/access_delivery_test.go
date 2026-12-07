package api

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"matthias/api/internal/accessdelivery"
)

type deliverySenderFunc func(context.Context, accessdelivery.Channel, accessdelivery.Message) error

func (f deliverySenderFunc) Send(ctx context.Context, channel accessdelivery.Channel, msg accessdelivery.Message) error {
	return f(ctx, channel, msg)
}

func TestQueuedDeliveriesGetTheirOwnDeadline(t *testing.T) {
	const count = 12
	pending := make([]pendingLinkDelivery, count)
	for i := range pending {
		pending[i].email = "recipient@example.invalid"
	}
	gate := make(chan struct{})
	started := make(chan time.Time, count)
	var attempts atomic.Int32
	s := &Server{delivery: deliverySenderFunc(func(ctx context.Context, _ accessdelivery.Channel, _ accessdelivery.Message) error {
		n := attempts.Add(1)
		deadline, _ := ctx.Deadline()
		started <- deadline
		if n <= 8 {
			<-gate
			return errors.New("provider failed")
		}
		return nil
	})}
	done := make(chan []linkDelivery, 1)
	go func() { done <- s.sendLinks(t.Context(), pending) }()

	var lastFirstDeadline time.Time
	for range 8 {
		if deadline := <-started; deadline.After(lastFirstDeadline) {
			lastFirstDeadline = deadline
		}
	}
	inFlight := attempts.Load()
	close(gate)
	results := <-done
	if inFlight != 8 || attempts.Load() != count {
		t.Fatalf("attempts before releasing sender slots = %d, total attempts = %d", inFlight, attempts.Load())
	}
	for range count - 8 {
		if deadline := <-started; !deadline.After(lastFirstDeadline) {
			t.Fatal("a queued send inherited the deadline of an earlier send")
		}
	}
	if results[count-1].Email != "sent" {
		t.Fatal("the last queued recipient must get a delivery attempt")
	}
}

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
