package retention

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/url"
	"os"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"matthias/api/internal/db"
)

// Fixtures are dated relative to the real clock: other test packages share the
// database, and their rows dated in the future must stay out of reach.
var now = time.Now()

func days(n int) time.Time { return now.AddDate(0, 0, -n) }

type env struct {
	owner, app *pgxpool.Pool
}

func newEnv(t *testing.T) *env {
	t.Helper()
	ownerURL := os.Getenv("TEST_DATABASE_URL")
	if ownerURL == "" {
		t.Skip("TEST_DATABASE_URL is unset")
	}
	u, err := url.Parse(ownerURL)
	if err != nil {
		t.Fatal(err)
	}
	u.User = url.UserPassword("matthias_app", "matthias_app_dev")
	ctx := context.Background()
	owner, err := db.Open(ctx, ownerURL)
	if err != nil {
		t.Fatal(err)
	}
	app, err := db.Open(ctx, u.String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { owner.Close(); app.Close() })
	return &env{owner: owner, app: app}
}

func (e *env) scalar(t *testing.T, sql string, args ...any) string {
	t.Helper()
	var v string
	if err := e.owner.QueryRow(context.Background(), sql, args...).Scan(&v); err != nil {
		t.Fatalf("%v\n%s", err, sql)
	}
	return v
}

type tenant struct{ id, employee, client, service string }

func (e *env) newTenant(t *testing.T) tenant {
	t.Helper()
	b := make([]byte, 6)
	_, _ = rand.Read(b)
	slug := "ret-" + hex.EncodeToString(b)
	var tn tenant
	tn.id = e.scalar(t, `INSERT INTO tenants (name, slug) VALUES ($1,$1) RETURNING id::text`, slug)
	t.Cleanup(func() { _, _ = e.owner.Exec(context.Background(), `DELETE FROM tenants WHERE id=$1`, tn.id) })
	tn.service = e.scalar(t, `INSERT INTO service_types (tenant_id, code, name, category, price_cents)
		VALUES ($1,'EB','Einzelbetreuung','einzelbetreuung',3000) RETURNING id::text`, tn.id)
	tn.employee = e.scalar(t, `INSERT INTO employees (tenant_id, first_name, last_name, employment_type)
		VALUES ($1,'Erika','Muster','part_time') RETURNING id::text`, tn.id)
	tn.client = e.scalar(t, `INSERT INTO clients (tenant_id, first_name, last_name, birth_date)
		VALUES ($1,'Karl','Kunde','1940-01-01') RETURNING id::text`, tn.id)
	return tn
}

// geotaggedVisit inserts a completed, invoiced-priced visit with both geotags.
func (e *env) geotaggedVisit(t *testing.T, tn tenant, start time.Time) string {
	t.Helper()
	return e.scalar(t, `INSERT INTO visits (tenant_id, client_id, employee_id, service_type_id, planned_start, planned_end,
			actual_start, actual_end, start_lat, start_lng, start_accuracy, end_lat, end_lng, end_accuracy,
			status, price_cents)
		VALUES ($1,$2,$3,$4,$5,$5::timestamptz + interval '1 hour',$5,$5::timestamptz + interval '1 hour',
			51.2,6.7,12.5,51.3,6.8,9.5,'completed',3000)
		RETURNING id::text`, tn.id, tn.client, tn.employee, tn.service, start)
}

func (e *env) geotaggedTrip(t *testing.T, tn tenant, date time.Time) string {
	t.Helper()
	return e.scalar(t, `INSERT INTO trips (tenant_id, employee_id, trip_date, from_label, from_lat, from_lng,
			to_label, to_lat, to_lng, distance_km, rate_cents, amount_cents)
		VALUES ($1,$2,$3,'Büro',51.2,6.7,'Karl Kunde',51.3,6.8,4.2,30,126) RETURNING id::text`,
		tn.id, tn.employee, date.Format("2006-01-02"))
}

type visitRow struct {
	startLat, startLng, startAcc, endLat, endLng, endAcc *float64
	actualStart                                          *time.Time
	status                                               string
	price                                                int
}

func (e *env) visit(t *testing.T, id string) visitRow {
	t.Helper()
	var v visitRow
	err := e.owner.QueryRow(context.Background(), `
		SELECT start_lat, start_lng, start_accuracy, end_lat, end_lng, end_accuracy, actual_start, status, price_cents
		FROM visits WHERE id=$1`, id).Scan(&v.startLat, &v.startLng, &v.startAcc, &v.endLat, &v.endLng, &v.endAcc,
		&v.actualStart, &v.status, &v.price)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func (v visitRow) hasCoordinates() bool {
	return v.startLat != nil || v.startLng != nil || v.startAcc != nil ||
		v.endLat != nil || v.endLng != nil || v.endAcc != nil
}

type tripRow struct {
	fromLat, fromLng, toLat, toLng *float64
	fromLabel, toLabel             string
	km                             string
	amount                         int
}

func (e *env) trip(t *testing.T, id string) tripRow {
	t.Helper()
	var r tripRow
	err := e.owner.QueryRow(context.Background(), `
		SELECT from_lat, from_lng, to_lat, to_lng, from_label, to_label, distance_km::text, amount_cents
		FROM trips WHERE id=$1`, id).Scan(&r.fromLat, &r.fromLng, &r.toLat, &r.toLng, &r.fromLabel, &r.toLabel, &r.km, &r.amount)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func (r tripRow) hasCoordinates() bool {
	return r.fromLat != nil || r.fromLng != nil || r.toLat != nil || r.toLng != nil
}

// Story: fahrtkosten: Standortdaten löschen
// Story: fahrtkosten: Täglicher Löschjob
func TestPurgeRemovesOldCoordinatesAndKeepsBilling(t *testing.T) {
	e := newEnv(t)
	a, b := e.newTenant(t), e.newTenant(t)

	oldVisit := e.geotaggedVisit(t, a, days(100))
	newVisit := e.geotaggedVisit(t, a, days(10))
	boundaryKept := e.geotaggedVisit(t, a, days(89))
	otherTenantOld := e.geotaggedVisit(t, b, days(200))
	oldTrip := e.geotaggedTrip(t, a, days(100))
	newTrip := e.geotaggedTrip(t, a, days(10))
	otherTenantTrip := e.geotaggedTrip(t, b, days(200))
	invoice := e.scalar(t, `INSERT INTO invoices (tenant_id, client_id, period_start, period_end, status, subtotal_cents, total_cents)
		VALUES ($1,$2,'2030-01-01','2030-01-31','issued',3000,3000) RETURNING id::text`, a.id, a.client)
	e.scalar(t, `UPDATE visits SET invoice_id=$1 WHERE id=$2 RETURNING id::text`, invoice, oldVisit)
	statement := e.scalar(t, `INSERT INTO travel_statements (tenant_id, employee_id, period_start, period_end, total_km, total_cents, status)
		VALUES ($1,$2,'2030-01-01','2030-01-31',4.2,126,'approved') RETURNING id::text`, a.id, a.employee)
	e.scalar(t, `UPDATE trips SET statement_id=$1 WHERE id=$2 RETURNING id::text`, statement, oldTrip)

	res, err := Purge(context.Background(), e.app, now, 90)
	if err != nil {
		t.Fatal(err)
	}
	if res.Visits < 2 || res.Trips < 2 {
		t.Fatalf("result %+v, want at least both tenants' old rows counted", res)
	}

	old := e.visit(t, oldVisit)
	if old.hasCoordinates() {
		t.Fatalf("old visit still holds coordinates: %+v", old)
	}
	if old.status != "completed" || old.price != 3000 || old.actualStart == nil {
		t.Fatalf("billing data of old visit changed: %+v", old)
	}
	if e.scalar(t, `SELECT invoice_id::text FROM visits WHERE id=$1`, oldVisit) != invoice {
		t.Fatal("invoice link lost")
	}
	if e.visit(t, otherTenantOld).hasCoordinates() {
		t.Fatal("other tenant's old visit was not purged")
	}
	for name, id := range map[string]string{"new": newVisit, "89 days": boundaryKept} {
		v := e.visit(t, id)
		if v.startLat == nil || v.endLng == nil || v.startAcc == nil {
			t.Fatalf("%s visit lost coordinates: %+v", name, v)
		}
	}

	ot := e.trip(t, oldTrip)
	if ot.hasCoordinates() {
		t.Fatalf("old trip still holds coordinates: %+v", ot)
	}
	if ot.km != "4.2" || ot.amount != 126 || ot.fromLabel != "Büro" || ot.toLabel != "Karl Kunde" {
		t.Fatalf("billing data of old trip changed: %+v", ot)
	}
	if e.scalar(t, `SELECT statement_id::text FROM trips WHERE id=$1`, oldTrip) != statement {
		t.Fatal("statement link lost")
	}
	if e.trip(t, otherTenantTrip).hasCoordinates() {
		t.Fatal("other tenant's old trip was not purged")
	}
	nt := e.trip(t, newTrip)
	if nt.fromLat == nil || nt.toLng == nil {
		t.Fatalf("new trip lost coordinates: %+v", nt)
	}

	again, err := Purge(context.Background(), e.app, now, 90)
	if err != nil {
		t.Fatal(err)
	}
	if again.Visits != 0 || again.Trips != 0 {
		t.Fatalf("second run changed rows: %+v", again)
	}
}

func TestPurgeUsesPlannedStartWhenVisitNeverStarted(t *testing.T) {
	e := newEnv(t)
	tn := e.newTenant(t)
	id := e.scalar(t, `INSERT INTO visits (tenant_id, client_id, employee_id, service_type_id, planned_start, planned_end,
			start_lat, start_lng, status)
		VALUES ($1,$2,$3,$4,$5,$5::timestamptz + interval '1 hour',51.2,6.7,'missed') RETURNING id::text`,
		tn.id, tn.client, tn.employee, tn.service, days(120))
	if _, err := Purge(context.Background(), e.app, now, 90); err != nil {
		t.Fatal(err)
	}
	if e.visit(t, id).hasCoordinates() {
		t.Fatal("never-started visit kept its coordinates")
	}
}

func TestPurgeIgnoresNonPositiveRetention(t *testing.T) {
	e := newEnv(t)
	tn := e.newTenant(t)
	id := e.geotaggedVisit(t, tn, days(500))
	for _, d := range []int{0, -1} {
		res, err := Purge(context.Background(), e.app, now, d)
		if err != nil {
			t.Fatal(err)
		}
		if res.Visits != 0 || res.Trips != 0 {
			t.Fatalf("days=%d purged rows: %+v", d, res)
		}
	}
	if !e.visit(t, id).hasCoordinates() {
		t.Fatal("coordinates removed although retention is disabled")
	}
}

// Story: fahrtkosten: Täglicher Löschjob
func TestScheduleRunsImmediatelyAndOnEveryTick(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	var runs atomic.Int32
	done := make(chan struct{})
	go func() {
		Schedule(ctx, 5*time.Millisecond, func(context.Context) { runs.Add(1) })
		close(done)
	}()
	deadline := time.After(2 * time.Second)
	for runs.Load() < 3 {
		select {
		case <-deadline:
			t.Fatalf("only %d runs", runs.Load())
		case <-time.After(time.Millisecond):
		}
	}
	cancel()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("Schedule did not stop after cancel")
	}
}

// tripWithLabels inserts an old trip whose labels name a client and the
// employee's home, i.e. personal data that the billing record does not need.
func (e *env) tripWithLabels(t *testing.T, tn tenant, date time.Time, from, to string) string {
	t.Helper()
	return e.scalar(t, `INSERT INTO trips (tenant_id, employee_id, trip_date, from_label, to_label, distance_km, rate_cents, amount_cents)
		VALUES ($1,$2,$3,$4,$5,4.2,30,126) RETURNING id::text`, tn.id, tn.employee, date.Format("2006-01-02"), from, to)
}

func (e *env) statementFor(t *testing.T, tn tenant, tripID, status string) {
	t.Helper()
	id := e.scalar(t, `INSERT INTO travel_statements (tenant_id, employee_id, period_start, period_end, total_km, total_cents, status)
		VALUES ($1,$2,'2030-01-01','2030-01-31',4.2,126,$3) RETURNING id::text`, tn.id, tn.employee, status)
	e.scalar(t, `UPDATE trips SET statement_id=$1 WHERE id=$2 RETURNING id::text`, id, tripID)
}

func (e *env) labels(t *testing.T, id string) (string, string) {
	t.Helper()
	r := e.trip(t, id)
	return r.fromLabel, r.toLabel
}

// Story: fahrtkosten: Fahrtbezeichnungen verallgemeinern
// Story: fahrtkosten: Bezeichnungen einer laufenden oder genehmigten Abrechnung bleiben
func TestPurgeGeneralisesLabelsOfTripsOutsideActiveStatements(t *testing.T) {
	e := newEnv(t)
	tn := e.newTenant(t)
	const home, office, client = "Musterweg 1, 40210 Düsseldorf", "Bürostraße 5, 40213 Düsseldorf", "Karl Kunde, Hauptstr. 7"
	e.scalar(t, `UPDATE employees SET home_address=$1 WHERE id=$2 RETURNING id::text`, home, tn.employee)
	e.scalar(t, `UPDATE tenants SET office_address=$1 WHERE id=$2 RETURNING id::text`, office, tn.id)

	toClient := e.tripWithLabels(t, tn, days(100), home, client)
	backToOffice := e.tripWithLabels(t, tn, days(100), client, office)
	recent := e.tripWithLabels(t, tn, days(10), home, client)
	approved := e.tripWithLabels(t, tn, days(100), home, client)
	e.statementFor(t, tn, approved, "approved")
	e.scalar(t, `UPDATE trips SET from_lat=51.2, from_lng=6.7, to_lat=51.3, to_lng=6.8 WHERE id=$1 RETURNING id::text`, approved)
	submitted := e.tripWithLabels(t, tn, days(100), home, client)
	e.statementFor(t, tn, submitted, "submitted")
	rejected := e.tripWithLabels(t, tn, days(100), home, client)
	e.statementFor(t, tn, rejected, "rejected")

	res, err := Purge(context.Background(), e.app, now, 90)
	if err != nil {
		t.Fatal(err)
	}
	if res.Labels < 3 {
		t.Fatalf("result %+v, want at least the three generalisable trips counted", res)
	}

	for name, tc := range map[string]struct{ id, from, to string }{
		"home to client":   {toClient, "Wohnung", "Kunde"},
		"client to office": {backToOffice, "Kunde", "Büro"},
		"rejected":         {rejected, "Wohnung", "Kunde"},
		"recent":           {recent, home, client},
		"approved":         {approved, home, client},
		"submitted":        {submitted, home, client},
	} {
		if from, to := e.labels(t, tc.id); from != tc.from || to != tc.to {
			t.Errorf("%s: labels %q -> %q, want %q -> %q", name, from, to, tc.from, tc.to)
		}
	}
	if e.trip(t, approved).hasCoordinates() {
		t.Fatal("approved trip kept its coordinates")
	}
	if r := e.trip(t, toClient); r.km != "4.2" || r.amount != 126 {
		t.Fatalf("billing data changed: %+v", r)
	}

	again, err := Purge(context.Background(), e.app, now, 90)
	if err != nil {
		t.Fatal(err)
	}
	if again.Labels != 0 {
		t.Fatalf("second run changed %d trips", again.Labels)
	}
}

func TestPurgeDeliveriesDeletesOnlyOldLogEntries(t *testing.T) {
	e := newEnv(t)
	tn := e.newTenant(t)
	sub := e.scalar(t, `INSERT INTO webhook_subscriptions (tenant_id, url, event_types, secret)
		VALUES ($1,'https://erp.example.org/hook',ARRAY['invoice.issued'],'whsec_x') RETURNING id::text`, tn.id)
	delivery := func(age time.Time) string {
		return e.scalar(t, `INSERT INTO webhook_deliveries (tenant_id, subscription_id, source, event_type, status, created_at, updated_at)
			VALUES ($1,$2,'test','webhook.test','succeeded',$3,$3) RETURNING id::text`, tn.id, sub, age)
	}
	old, recent := delivery(days(31)), delivery(days(29))

	n, err := PurgeDeliveries(context.Background(), e.app, now, WebhookDeliveryDays)
	if err != nil {
		t.Fatal(err)
	}
	if n < 1 {
		t.Fatalf("purged %d deliveries, want at least the old one", n)
	}
	exists := func(id string) bool {
		return e.scalar(t, `SELECT EXISTS(SELECT 1 FROM webhook_deliveries WHERE id=$1)::text`, id) == "true"
	}
	if exists(old) {
		t.Error("a delivery older than 30 days is still logged")
	}
	if !exists(recent) {
		t.Error("a delivery younger than 30 days was deleted")
	}
	if e.scalar(t, `SELECT count(*)::text FROM webhook_subscriptions WHERE id=$1`, sub) != "1" {
		t.Error("the subscription was deleted")
	}
}

func TestPurgeDeliveriesIgnoresNonPositiveRetention(t *testing.T) {
	e := newEnv(t)
	if n, err := PurgeDeliveries(context.Background(), e.app, now, 0); err != nil || n != 0 {
		t.Fatalf("purged %d, %v", n, err)
	}
}

func TestPurgeNoticesKeepsReadOnesThirtyDaysAndUnreadOnesNinety(t *testing.T) {
	e := newEnv(t)
	tn := e.newTenant(t)
	user := e.scalar(t, `INSERT INTO users (tenant_id, email, password_hash, name, role, employee_id)
		VALUES ($1,'petra@ret.test','x','Petra','field',$2) RETURNING id::text`, tn.id, tn.employee)
	notice := func(created time.Time, read *time.Time) string {
		return e.scalar(t, `INSERT INTO notices (tenant_id, user_id, kind, text, created_at, read_at)
			VALUES ($1,$2,'visit_cancelled','Einsatz abgesagt',$3,$4) RETURNING id::text`, tn.id, user, created, read)
	}
	readAt := func(age int) *time.Time { d := days(age); return &d }
	oldRead, freshRead := notice(days(40), readAt(31)), notice(days(40), readAt(29))
	oldUnread, freshUnread := notice(days(91), nil), notice(days(89), nil)

	n, err := PurgeNotices(context.Background(), e.app, now)
	if err != nil {
		t.Fatal(err)
	}
	if n < 2 {
		t.Fatalf("purged %d notices, want at least the two old ones", n)
	}
	exists := func(id string) bool {
		return e.scalar(t, `SELECT EXISTS(SELECT 1 FROM notices WHERE id=$1)::text`, id) == "true"
	}
	if exists(oldRead) || exists(oldUnread) {
		t.Error("a notice past its retention is still there")
	}
	if !exists(freshRead) || !exists(freshUnread) {
		t.Error("a notice within its retention was deleted")
	}
}

// A login gets the question about a fixed term once. While the question is
// open, a purged notice would be created again, so it stays until the decision.
func TestPurgeNoticesKeepsTheNoticeOfAnOpenContractQuestion(t *testing.T) {
	e := newEnv(t)
	tn := e.newTenant(t)
	user := e.scalar(t, `INSERT INTO users (tenant_id, email, password_hash, name, role)
		VALUES ($1,'buero@ret.test','x','Büro','office') RETURNING id::text`, tn.id)
	e.scalar(t, `UPDATE employees SET start_date='2026-01-01', contract_end='2027-01-31' WHERE id=$1 RETURNING id::text`, tn.employee)
	notice := e.scalar(t, `INSERT INTO notices (tenant_id, user_id, kind, text, employee_id, contract_end, created_at, read_at)
		VALUES ($1,$2,'contract_decision_due','Befristung endet',$3,'2027-01-31',$4,$5) RETURNING id::text`,
		tn.id, user, tn.employee, days(100), days(40))
	exists := func() bool {
		return e.scalar(t, `SELECT EXISTS(SELECT 1 FROM notices WHERE id=$1)::text`, notice) == "true"
	}

	if _, err := PurgeNotices(context.Background(), e.app, now); err != nil {
		t.Fatal(err)
	}
	if !exists() {
		t.Fatal("the notice of an open question was purged, so the next read would create it again")
	}

	e.scalar(t, `INSERT INTO employee_contract_decisions (tenant_id, employee_id, contract_end, decision)
		VALUES ($1,$2,'2027-01-31','uebernehmen') RETURNING id::text`, tn.id, tn.employee)
	if _, err := PurgeNotices(context.Background(), e.app, now); err != nil {
		t.Fatal(err)
	}
	if exists() {
		t.Error("the notice of a decided question is still there after its retention")
	}
}
