package webhooks

import (
	"context"
	"encoding/json"
	"errors"
	"regexp"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// eventData is the data of a change event. object is the state after the
// change (null after a deletion), previous the state before it.
type eventData struct {
	ID            string          `json:"id"`
	Seq           int64           `json:"seq"`
	TenantID      string          `json:"tenantId"`
	Entity        string          `json:"entity"`
	EntityID      *string         `json:"entityId"`
	Version       *int            `json:"version"`
	Actor         eventActor      `json:"actor"`
	Object        json.RawMessage `json:"object"`
	Previous      json.RawMessage `json:"previous"`
	ChangedFields []string        `json:"changedFields"`
}

type eventActor struct {
	UserID   *string `json:"userId"`
	APIKeyID *string `json:"apiKeyId"`
}

// changeBuilder builds the events of entity_changes rows.
type changeBuilder struct{}

func (changeBuilder) Build(ctx context.Context, tx pgx.Tx, d Delivery) (Payload, error) {
	if d.SourceSeq == nil {
		return Payload{}, errors.New("delivery has no source row")
	}
	data := eventData{ID: d.ID, Seq: *d.SourceSeq, TenantID: d.TenantID}
	var at time.Time
	var before, after []byte
	err := tx.QueryRow(ctx, `
		SELECT entity, entity_id::text, version, before, after, changed_fields,
		       actor_user_id::text, api_key_id::text, created_at
		FROM entity_changes WHERE tenant_id=$1 AND seq=$2`, d.TenantID, *d.SourceSeq).
		Scan(&data.Entity, &data.EntityID, &data.Version, &before, &after, &data.ChangedFields,
			&data.Actor.UserID, &data.Actor.APIKeyID, &at)
	if err != nil {
		return Payload{}, err
	}
	return finish(d, data, before, after, at)
}

// auditBuilder builds the events of audit_log rows. A business event carries
// the state of its entity from the row change of the same transaction; without
// one, the state the event itself recorded.
type auditBuilder struct{}

func (auditBuilder) Build(ctx context.Context, tx pgx.Tx, d Delivery) (Payload, error) {
	if d.SourceSeq == nil {
		return Payload{}, errors.New("delivery has no source row")
	}
	data := eventData{ID: d.ID, Seq: *d.SourceSeq, TenantID: d.TenantID}
	var at time.Time
	var before, after, recorded []byte
	err := tx.QueryRow(ctx, `
		SELECT a.entity, a.entity_id::text, a.user_id::text, a.api_key_id::text, a.after, a.created_at,
		       c.version, c.before, c.after, c.changed_fields
		FROM audit_log a
		LEFT JOIN LATERAL (
			SELECT version, before, after, changed_fields FROM entity_changes c
			WHERE c.tenant_id=a.tenant_id AND c.tx_id=a.tx_id AND c.entity=a.entity AND c.entity_id=a.entity_id
			ORDER BY c.seq DESC LIMIT 1) c ON true
		WHERE a.tenant_id=$1 AND a.seq=$2`, d.TenantID, *d.SourceSeq).
		Scan(&data.Entity, &data.EntityID, &data.Actor.UserID, &data.Actor.APIKeyID, &recorded, &at,
			&data.Version, &before, &after, &data.ChangedFields)
	if err != nil {
		return Payload{}, err
	}
	if after == nil {
		after = recorded
	}
	return finish(d, data, before, after, at)
}

func finish(d Delivery, data eventData, before, after []byte, at time.Time) (Payload, error) {
	var err error
	if data.Object, err = withoutLocation(after); err != nil {
		return Payload{}, err
	}
	if data.Previous, err = withoutLocation(before); err != nil {
		return Payload{}, err
	}
	return NewPayload(d.ID, d.EventType, at, data)
}

// locationWords name a location in a column or a JSON field, as a whole word:
// lat, start_lng, homeLat, geo_status. The change log leaves these
// columns out already; this list keeps a column added later from leaking.
var locationWords = map[string]bool{"lat": true, "latitude": true, "lng": true, "lon": true, "longitude": true, "accuracy": true, "geo": true}

var wordStart = regexp.MustCompile(`[A-Z]`)

// withoutLocation drops the location keys of a JSON object. null and absent
// states stay null.
func withoutLocation(state []byte) (json.RawMessage, error) {
	if len(state) == 0 {
		return json.RawMessage("null"), nil
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(state, &fields); err != nil || fields == nil {
		return json.RawMessage("null"), err
	}
	for key := range fields {
		for _, word := range strings.Split(strings.ToLower(wordStart.ReplaceAllString(key, "_$0")), "_") {
			if locationWords[word] {
				delete(fields, key)
				break
			}
		}
	}
	return json.Marshal(fields)
}
