package db

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// The simple protocol sends a time.Time as text, and pgx writes that text in
// UTC. Midnight of 1 November in Europe/Berlin then reads
// '2026-10-31 23:00:00Z', and a DATE column or ::date cast, which takes the
// date part of the literal, stores 31 October. localTimestamptzCodec writes
// the text in the value's own zone with its offset instead: the instant is
// unchanged and the date part is the day the Go code meant.
type localTimestamptzCodec struct{ *pgtype.TimestamptzCodec }

func (c localTimestamptzCodec) PlanEncode(m *pgtype.Map, oid uint32, format int16, value any) pgtype.EncodePlan {
	plan := c.TimestamptzCodec.PlanEncode(m, oid, format, value)
	if plan == nil || format != pgtype.TextFormatCode {
		return plan
	}
	return localTimestamptzTextPlan{fallback: plan}
}

type localTimestamptzTextPlan struct{ fallback pgtype.EncodePlan }

// Years outside 1..9999 and the infinities keep pgx's own encoding, which
// knows the BC era and the special values.
func (p localTimestamptzTextPlan) Encode(value any, buf []byte) ([]byte, error) {
	valuer, ok := value.(pgtype.TimestamptzValuer)
	if !ok {
		return p.fallback.Encode(value, buf)
	}
	ts, err := valuer.TimestamptzValue()
	if err != nil || !ts.Valid || ts.InfinityModifier != pgtype.Finite {
		return p.fallback.Encode(value, buf)
	}
	if year := ts.Time.Year(); year < 1 || year > 9999 {
		return p.fallback.Encode(value, buf)
	}
	return ts.Time.AppendFormat(buf, "2006-01-02 15:04:05.999999999-07:00:00"), nil
}

func registerLocalTimeArguments(_ context.Context, conn *pgx.Conn) error {
	conn.TypeMap().RegisterType(&pgtype.Type{
		Name:  "timestamptz",
		OID:   pgtype.TimestamptzOID,
		Codec: localTimestamptzCodec{&pgtype.TimestamptzCodec{}},
	})
	return nil
}
