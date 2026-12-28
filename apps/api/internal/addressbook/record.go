package addressbook

import (
	"context"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"

	"matthias/api/internal/travel"
)

type Store interface {
	Querier
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

// Record names a kind of row that has an address and a position. Both
// statements take the tenant and the row id. Loading locks the row, because
// every caller writes it next; rows that refer to it can still be added.
type Record struct{ load, save string }

var (
	Client = Record{
		load: `SELECT street, zip, city, '', lat, lng, geo_status FROM clients WHERE tenant_id=$1 AND id=$2 FOR NO KEY UPDATE`,
		save: `UPDATE clients SET lat=$3, lng=$4, geo_status=$5 WHERE tenant_id=$1 AND id=$2`,
	}
	// Employee takes the private address of the personnel record and, without
	// one, the older single-line address.
	Employee = Record{
		load: `SELECT COALESCE(p.street,''), COALESCE(p.zip,''), COALESCE(p.city,''), e.home_address, e.home_lat, e.home_lng, e.geo_status
			FROM employees e LEFT JOIN employee_personnel p ON p.tenant_id=e.tenant_id AND p.employee_id=e.id
			WHERE e.tenant_id=$1 AND e.id=$2 FOR NO KEY UPDATE OF e`,
		save: `UPDATE employees SET home_lat=$3, home_lng=$4, geo_status=$5 WHERE tenant_id=$1 AND id=$2`,
	}
	// Office is the tenant itself; its id is passed twice.
	Office = Record{
		load: `SELECT street, zip, city, '', office_lat, office_lng, geo_status FROM tenants WHERE id=$1 AND id=$2 FOR NO KEY UPDATE`,
		save: `UPDATE tenants SET office_lat=$3, office_lng=$4, geo_status=$5 WHERE id=$1 AND id=$2`,
	}
)

// Place is the stored address of a row with its position.
type Place struct {
	Address
	Position
}

func (rec Record) Load(ctx context.Context, q Querier, tenantID, id string) (Place, error) {
	var (
		p    Place
		line string
	)
	err := q.QueryRow(ctx, rec.load, tenantID, id).
		Scan(&p.Street, &p.Zip, &p.City, &line, &p.Lat, &p.Lng, &p.Status)
	if strings.TrimSpace(p.Street) == "" && line != "" {
		p.Address = ParseLine(line)
	}
	return p, err
}

func (rec Record) Save(ctx context.Context, q Store, tenantID, id string, p Position) error {
	if !p.Status.Known() {
		p.Point = travel.Point{}
	}
	_, err := q.Exec(ctx, rec.save, tenantID, id, p.Lat, p.Lng, p.Status)
	return err
}

// Refresh settles the position after the row was written. before is the row
// as it was, or the zero Place for a new one; sent are the coordinates of the
// request. New coordinates count as set by hand. Otherwise a known position
// stays as long as the address does, and any other address is looked up.
func (rec Record) Refresh(ctx context.Context, q Store, tenantID, id string, before Place, sent travel.Point) error {
	if sent.Valid() && sent != before.Point {
		return rec.Save(ctx, q, tenantID, id, Position{Point: sent, Status: Manual})
	}
	now, err := rec.Load(ctx, q, tenantID, id)
	if err != nil {
		return err
	}
	if before.Valid() && now.Address == before.Address {
		return rec.Save(ctx, q, tenantID, id, before.Position)
	}
	found, err := Find(ctx, q, now.Address)
	if err != nil {
		return err
	}
	return rec.Save(ctx, q, tenantID, id, found)
}
