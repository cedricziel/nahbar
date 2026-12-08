package webhooks

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
)

// Delivery sources. Each one has a PayloadBuilder.
const SourceTest = "test"

// Delivery is a due delivery together with what is needed to send it.
type Delivery struct {
	ID             string
	TenantID       string
	SubscriptionID string
	Source         string
	// SourceSeq is the seq of the change-log row the event comes from; nil for
	// test events.
	SourceSeq *int64
	EventType string
	CreatedAt time.Time
	Attempts  int
	URL       string
	Secret    string
}

// Payload is the body of a delivery and the ID receivers deduplicate on.
type Payload struct {
	EventID string
	Body    []byte
}

// PayloadBuilder rebuilds the payload of a delivery from its source on every
// attempt. It runs in a transaction with the tenant context set. An error
// ends the delivery as failed.
type PayloadBuilder interface {
	Build(ctx context.Context, tx pgx.Tx, d Delivery) (Payload, error)
}

// NewPayload wraps data in the common envelope: type, timestamp and data.
func NewPayload(eventID, eventType string, at time.Time, data any) (Payload, error) {
	body, err := json.Marshal(struct {
		Type      string    `json:"type"`
		Timestamp time.Time `json:"timestamp"`
		Data      any       `json:"data"`
	}{eventType, at.UTC(), data})
	return Payload{EventID: eventID, Body: body}, err
}

var errNoBuilder = errors.New("no payload builder for this source")

// testBuilder builds webhook.test events. The delivery is the event, so its
// ID is the event ID.
type testBuilder struct{}

func (testBuilder) Build(_ context.Context, _ pgx.Tx, d Delivery) (Payload, error) {
	return NewPayload(d.ID, TestEventType, d.CreatedAt, map[string]any{
		"id":             d.ID,
		"tenantId":       d.TenantID,
		"subscriptionId": d.SubscriptionID,
		"message":        "Testereignis von Nahbar",
	})
}
