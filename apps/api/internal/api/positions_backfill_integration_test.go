package api

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"matthias/api/internal/addressbook"
	"matthias/api/internal/config"
)

func (e *itEnv) backfill(t *testing.T, fx tenantFx, apply bool) PositionBackfill {
	t.Helper()
	rep, err := backfillPositionsOf(context.Background(), e.app, config.Config{RouteDetourFactor: 1.3, RetentionLocationDays: 90}, fx.ID, apply)
	if err != nil {
		t.Fatal(err)
	}
	return rep
}

// openAddresses gives office, employee and client addresses of the register,
// but no position, as the migration leaves the old default.
func (e *itEnv) openAddresses(t *testing.T, fx tenantFx) {
	t.Helper()
	e.exec(t, `UPDATE tenants SET street='Musterstr. 20', zip='', city='Prüffstadt', office_lat=0, office_lng=0, geo_status='open' WHERE id=$1`, fx.ID)
	e.exec(t, `UPDATE employees SET home_address='Musterstr. 14, Prüffstadt', home_lat=0, home_lng=0, geo_status='open' WHERE id=$1`, fx.EmployeeID)
	e.exec(t, `UPDATE clients SET street='Musterstr. 12a', zip='', city='Prüffstadt', lat=0, lng=0, geo_status='open' WHERE id=$1`, fx.ClientID)
}

func (e *itEnv) finishedDay(t *testing.T, fx tenantFx, day string) (visitID string) {
	t.Helper()
	return e.addCompletedVisitFor(t, fx, fx.ClientID, day+"T06:00:00Z", 60)
}

// oldTrip stores a derived trip as it was calculated from the old default point.
func (e *itEnv) oldTrip(t *testing.T, fx tenantFx, visitID, day, leg string) string {
	t.Helper()
	return e.scalar(t, `INSERT INTO trips (tenant_id, employee_id, visit_id, leg, trip_date, from_label, from_lat, from_lng,
			to_label, to_lat, to_lng, distance_km, distance_source, rate_cents, amount_cents, status)
		VALUES ($1,$2,$3,$4,$5,'Büro',51.2277,6.7735,'Karl Kunde',51.03,6,77.7,'haversine',30,2331,'complete') RETURNING id::text`,
		fx.ID, fx.EmployeeID, visitID, leg, day)
}

func (e *itEnv) rowOf(t *testing.T, tripID string) string {
	t.Helper()
	return e.scalar(t, `SELECT to_jsonb(t)::text FROM trips t WHERE id=$1`, tripID)
}

// Story: adresskoordinaten: Probelauf zeigt die Wirkung
// Story: adresskoordinaten: Bestand übernehmen
// Story: adresskoordinaten: Offene Fahrten neu berechnen
func TestBackfillLooksUpPositionsAndRecalculatesOpenTrips(t *testing.T) {
	e := newEnv(t)
	e.newRegister(t)
	fx := e.newTenant(t)
	e.openAddresses(t, fx)
	unknown := e.addClient(t, fx)
	e.exec(t, `UPDATE clients SET street='Musterstr. 99', zip='', city='Prüffstadt', geo_status='open', lat=0, lng=0 WHERE id=$1`, unknown)
	byHand := e.addClient(t, fx)
	e.exec(t, `UPDATE clients SET street='Musterstr. 12a', city='Prüffstadt', geo_status='manual', lat=51.5, lng=7.5 WHERE id=$1`, byHand)
	visit := e.finishedDay(t, fx, "2030-06-10")
	to, back := e.oldTrip(t, fx, visit, "2030-06-10", "to"), e.oldTrip(t, fx, visit, "2030-06-10", "return")
	e.finishedDay(t, fx, "2030-06-11") // no trip was recorded
	before := e.rowOf(t, to)

	dry := e.backfill(t, fx, false)
	if dry.Clients[addressbook.Found] != 1 || dry.Clients[addressbook.NotFound] != 1 || dry.Employees[addressbook.Found] != 1 || dry.Office[addressbook.Found] != 1 {
		t.Errorf("positions: clients %v, employees %v, office %v", dry.Clients, dry.Employees, dry.Office)
	}
	// Client 51.03, home 51.04: 1.1 km as the crow flies, times 1.3.
	wantBefore := TripTotals{Trips: 2, Estimated: 2, Cents: 4662, Km: 155.4}
	wantAfter := TripTotals{Trips: 2, Estimated: 2, Cents: 84, Km: 2.8}
	if dry.Days != 1 || dry.Before != wantBefore || dry.After != wantAfter || dry.DaysWithoutTrips != 1 {
		t.Errorf("dry run %+v", dry)
	}
	if got := e.clientPosition(t, fx.ClientID); got != "0,0 open" || e.rowOf(t, to) != before {
		t.Fatalf("the dry run changed data: position %s", got)
	}

	if applied := e.backfill(t, fx, true); fmt.Sprint(applied) != fmt.Sprint(dry) {
		t.Errorf("applied %+v, the dry run said %+v", applied, dry)
	}
	for id, want := range map[string]string{fx.ClientID: "51.03,6 found", unknown: "0,0 not_found", byHand: "51.5,7.5 manual"} {
		if got := e.clientPosition(t, id); got != want {
			t.Errorf("client position %s, want %s", got, want)
		}
	}
	for _, id := range []string{to, back} {
		if got := e.scalar(t, `SELECT distance_km::float8 || ' ' || amount_cents FROM trips WHERE id=$1`, id); got != "1.4 42" {
			t.Errorf("trip %s, want 1.4 km and 42 cents", got)
		}
	}
	if n := e.scalar(t, `SELECT count(*)::text FROM trips WHERE tenant_id=$1 AND trip_date='2030-06-11'`, fx.ID); n != "0" {
		t.Errorf("%s new trips on a day that had none", n)
	}
	if got := e.newestChange(t, fx.ID, "trip"); got.ActorName != "Positionsabgleich" {
		t.Errorf("the history names %+v", got)
	}

	changes := e.scalar(t, `SELECT count(*)::text FROM entity_changes WHERE tenant_id=$1`, fx.ID)
	if again := e.backfill(t, fx, true); again.Clients[addressbook.Found] != 0 || again.Before != again.After {
		t.Errorf("the second run changed something: %+v", again)
	}
	if now := e.scalar(t, `SELECT count(*)::text FROM entity_changes WHERE tenant_id=$1`, fx.ID); now != changes {
		t.Errorf("history grew from %s to %s entries in the second run", changes, now)
	}
}

// Story: adresskoordinaten: Abgerechnete und bearbeitete Fahrten bleiben
func TestBackfillKeepsStatementCorrectedAndDiscardedTrips(t *testing.T) {
	e := newEnv(t)
	e.newRegister(t)
	fx := e.newTenant(t)
	e.openAddresses(t, fx)
	kept := map[string]string{}
	keep := func(name, day, sql string, args ...any) {
		visit := e.finishedDay(t, fx, day)
		id := e.oldTrip(t, fx, visit, day, "to")
		e.oldTrip(t, fx, visit, day, "return") // open: the day is calculated again
		e.exec(t, sql, append([]any{id}, args...)...)
		kept[name] = id
	}
	for i, status := range []string{"draft", "submitted", "approved"} {
		statement := e.scalar(t, `INSERT INTO travel_statements (tenant_id, employee_id, period_start, period_end, total_km, total_cents, status)
			VALUES ($1,$2,$3::date,$3::date + 27,77.7,2331,$4) RETURNING id::text`, fx.ID, fx.EmployeeID, fmt.Sprintf("2030-0%d-01", i+1), status)
		keep(status, fmt.Sprintf("2030-0%d-10", i+1), `UPDATE trips SET statement_id=$2 WHERE id=$1`, statement)
	}
	keep("corrected", "2030-04-10", `UPDATE trips SET distance_source='manual' WHERE id=$1`)
	keep("discarded", "2030-05-10", `UPDATE trips SET status='discarded' WHERE id=$1`)
	before := map[string]string{}
	for name, id := range kept {
		before[name] = e.rowOf(t, id)
	}

	rep := e.backfill(t, fx, true)
	if rep.Days != 5 || rep.Before.Trips != 5 || rep.After.Km != 7 || rep.FailedDays != 0 {
		t.Errorf("report %+v, want the five open trips at 1.4 km", rep)
	}
	for name, id := range kept {
		if e.rowOf(t, id) != before[name] {
			t.Errorf("%s trip changed", name)
		}
	}
}

// Story: adresskoordinaten: Fahrten anonymisierter Personen
func TestBackfillSkipsDaysOfAnonymizedPeople(t *testing.T) {
	for _, table := range []string{"clients", "employees"} {
		t.Run(table, func(t *testing.T) {
			e := newEnv(t)
			e.newRegister(t)
			fx := e.newTenant(t)
			e.openAddresses(t, fx)
			trip := e.oldTrip(t, fx, e.finishedDay(t, fx, "2030-06-10"), "2030-06-10", "to")
			before := e.rowOf(t, trip)
			e.exec(t, `UPDATE `+table+` SET archived_at=now(), anonymized_at=now() WHERE tenant_id=$1`, fx.ID)
			if rep := e.backfill(t, fx, true); rep.Days != 0 || rep.SkippedDays != 1 || e.rowOf(t, trip) != before {
				t.Errorf("report %+v, or the trip changed", rep)
			}
		})
	}
}

// Story: adresskoordinaten: Bestand ohne Verzeichnis
func TestBackfillNeedsTheRegister(t *testing.T) {
	e := newEnv(t)
	e.newRegister(t)
	ctx := context.Background()
	if err := requireRegister(ctx, e.app); err != nil {
		t.Fatalf("with a register: %v", err)
	}
	// Other tests share the register, so it is emptied in a transaction only.
	tx, err := e.owner.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, `DELETE FROM address_register_state`); err != nil {
		t.Fatal(err)
	}
	if err := requireRegister(ctx, tx); !errors.Is(err, ErrNoRegister) {
		t.Fatalf("error %v, want ErrNoRegister", err)
	}
}

// Story: adresskoordinaten: Alte Fahrten bleiben verallgemeinert
func TestBackfillKeepsOldTripsGeneralised(t *testing.T) {
	e := newEnv(t)
	e.newRegister(t)
	fx := e.newTenant(t)
	e.openAddresses(t, fx)
	trip := e.oldTrip(t, fx, e.finishedDay(t, fx, "2020-06-10"), "2020-06-10", "to")
	e.exec(t, `UPDATE trips SET from_label='Wohnung', to_label='Kunde', from_lat=NULL, from_lng=NULL, to_lat=NULL, to_lng=NULL WHERE id=$1`, trip)
	e.backfill(t, fx, true)
	got := e.scalar(t, `SELECT from_label || ' ' || to_label || ' ' || distance_km::float8 || ' ' || (num_nonnulls(from_lat, from_lng, to_lat, to_lng) = 0) FROM trips WHERE id=$1`, trip)
	if got != "Wohnung Kunde 1.4 true" {
		t.Errorf("old trip %q, want general labels, no coordinates and the new distance", got)
	}
	if n := e.scalar(t, `SELECT count(*)::text FROM entity_changes WHERE tenant_id=$1 AND entity='trip' AND after::text LIKE '%Musterstr%'`, fx.ID); n != "0" {
		t.Errorf("%s history entries hold the private address", n)
	}
}
