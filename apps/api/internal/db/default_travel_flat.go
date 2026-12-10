package db

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// TravelFlat is a flat per-visit service of the catalogue.
type TravelFlat struct {
	Code, Name, Category, Unit string
	PriceCents                 int
}

// DefaultTravelFlat is the Anfahrtspauschale every tenant starts with. The
// migration 078_default_travel_flat.sql carries the same values as literals.
var DefaultTravelFlat = TravelFlat{Code: "AF", Name: "Anfahrtspauschale", Category: "entlastung", Unit: "Einsatz", PriceCents: 500}

// Executor is what EnsureDefaultTravelFlat needs of a transaction or pool.
type Executor interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

// EnsureDefaultTravelFlat puts the default Anfahrtspauschale into the tenant's
// catalogue, valid from today, unless the tenant already has a service with
// its code. It returns the id of the service with that code.
func EnsureDefaultTravelFlat(ctx context.Context, q Executor, tenantID string) (string, error) {
	f := DefaultTravelFlat
	var id string
	err := q.QueryRow(ctx, `
		INSERT INTO service_types (tenant_id, code, name, category, price_cents, unit, active, billing_unit)
		VALUES ($1,$2,$3,$4,$5,$6,true,'per_visit')
		ON CONFLICT (tenant_id, code) DO NOTHING RETURNING id::text`,
		tenantID, f.Code, f.Name, f.Category, f.PriceCents, f.Unit).Scan(&id)
	if err == pgx.ErrNoRows {
		err = q.QueryRow(ctx, `SELECT id::text FROM service_types WHERE tenant_id=$1 AND code=$2`, tenantID, f.Code).Scan(&id)
		return id, err
	}
	if err != nil {
		return "", err
	}
	_, err = q.Exec(ctx, `
		INSERT INTO service_price_versions (tenant_id, service_type_id, price_cents, valid_from)
		VALUES ($1,$2,$3,current_date)`, tenantID, id, f.PriceCents)
	return id, err
}
