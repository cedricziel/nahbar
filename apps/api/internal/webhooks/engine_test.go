package webhooks

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"matthias/api/internal/db"
)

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

// newOwnEnv migrates a database of its own and returns an env on it. A test
// that stalls or moves the dispatch cursor needs it: on the shared test
// database the dispatcher of a running API, or of another package's tests,
// holds and moves the same single cursor row.
func newOwnEnv(t *testing.T) *env {
	t.Helper()
	ownerURL := os.Getenv("TEST_DATABASE_URL")
	if ownerURL == "" {
		t.Skip("TEST_DATABASE_URL is unset")
	}
	ctx := context.Background()
	admin, err := db.Open(ctx, ownerURL)
	if err != nil {
		t.Fatal(err)
	}
	b := make([]byte, 6)
	_, _ = rand.Read(b)
	name := "whtest_" + hex.EncodeToString(b)
	if _, err := admin.Exec(ctx, `CREATE DATABASE `+name); err != nil {
		admin.Close()
		t.Fatal(err)
	}
	u, err := url.Parse(ownerURL)
	if err != nil {
		t.Fatal(err)
	}
	u.Path = "/" + name
	owner, err := db.Open(ctx, u.String())
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Migrate(ctx, owner); err != nil {
		t.Fatal(err)
	}
	u.User = url.UserPassword("matthias_app", "matthias_app_dev")
	app, err := db.Open(ctx, u.String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		app.Close()
		owner.Close()
		_, _ = admin.Exec(ctx, `DROP DATABASE IF EXISTS `+name+` WITH (FORCE)`)
		admin.Close()
	})
	return &env{owner: owner, app: app}
}

func (e *env) exec(t *testing.T, sql string, args ...any) {
	t.Helper()
	if _, err := e.owner.Exec(context.Background(), sql, args...); err != nil {
		t.Fatalf("%v\n%s", err, sql)
	}
}

func (e *env) scalar(t *testing.T, sql string, args ...any) string {
	t.Helper()
	var v string
	if err := e.owner.QueryRow(context.Background(), sql, args...).Scan(&v); err != nil {
		t.Fatalf("%v\n%s", err, sql)
	}
	return v
}

type fixture struct {
	tenant, sub, secret string
}

// newSubscription creates a tenant with one subscription pointing at target.
func (e *env) newSubscription(t *testing.T, target string) fixture {
	t.Helper()
	b := make([]byte, 6)
	_, _ = rand.Read(b)
	slug := "wh-" + hex.EncodeToString(b)
	fx := fixture{secret: NewSecret()}
	fx.tenant = e.scalar(t, `INSERT INTO tenants (name, slug) VALUES ($1,$1) RETURNING id::text`, slug)
	t.Cleanup(func() { _, _ = e.owner.Exec(context.Background(), `DELETE FROM tenants WHERE id=$1`, fx.tenant) })
	fx.sub = e.scalar(t, `INSERT INTO webhook_subscriptions (tenant_id, url, event_types, secret)
		VALUES ($1,$2,ARRAY['invoice.issued'],$3) RETURNING id::text`, fx.tenant, target, fx.secret)
	return fx
}

// newDelivery queues a test event that is due now.
func (e *env) newDelivery(t *testing.T, fx fixture) string {
	t.Helper()
	return e.scalar(t, `INSERT INTO webhook_deliveries (tenant_id, subscription_id, source, event_type)
		VALUES ($1,$2,$3,$4) RETURNING id::text`, fx.tenant, fx.sub, SourceTest, TestEventType)
}

type deliveryRow struct {
	Status, Response, Error string
	Attempts                int
	Code                    *int
	Next                    time.Time
}

func (e *env) delivery(t *testing.T, id string) deliveryRow {
	t.Helper()
	var d deliveryRow
	err := e.owner.QueryRow(context.Background(), `SELECT status, attempts, last_status_code,
		COALESCE(last_response,''), COALESCE(last_error,''), next_attempt_at FROM webhook_deliveries WHERE id=$1`, id).
		Scan(&d.Status, &d.Attempts, &d.Code, &d.Response, &d.Error, &d.Next)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// engine builds an engine that trusts the test server's certificate and reads
// the clock from now.
func (e *env) engine(t *testing.T, srv *httptest.Server, now *clock) *Engine {
	t.Helper()
	pool := x509.NewCertPool()
	pool.AddCert(srv.Certificate())
	return NewEngine(e.app, Options{
		AllowPrivateTargets: true,
		TLSConfig:           &tls.Config{RootCAs: pool},
		Now:                 now.Now,
	})
}

type clock struct {
	mu sync.Mutex
	t  time.Time
}

// newClock starts a minute ahead of the database clock, so rows inserted with
// the default next_attempt_at of now() are due.
func newClock() *clock { return &clock{t: time.Now().Add(time.Minute).Truncate(time.Second)} }

func (c *clock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.t
}

func (c *clock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.t = c.t.Add(d)
}

type received struct {
	header http.Header
	body   string
}

// recorder answers with the next status of its script (the last one repeats)
// and keeps what it received.
type recorder struct {
	mu     sync.Mutex
	script []int
	reqs   []received
	reply  string
}

func (r *recorder) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	buf := new(strings.Builder)
	b := make([]byte, 4096)
	for {
		n, err := req.Body.Read(b)
		buf.Write(b[:n])
		if err != nil {
			break
		}
	}
	r.mu.Lock()
	i := len(r.reqs)
	r.reqs = append(r.reqs, received{header: req.Header.Clone(), body: buf.String()})
	code := r.script[min(i, len(r.script)-1)]
	r.mu.Unlock()
	w.WriteHeader(code)
	_, _ = w.Write([]byte(r.reply))
}

func (r *recorder) count() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.reqs)
}

func TestDeliverySignsAndSucceeds(t *testing.T) {
	e := newEnv(t)
	rec := &recorder{script: []int{200}}
	srv := httptest.NewTLSServer(rec)
	defer srv.Close()
	fx := e.newSubscription(t, srv.URL+"/hook")
	id := e.newDelivery(t, fx)
	clk := newClock()

	n, err := e.engine(t, srv, clk).RunTenant(context.Background(), fx.tenant)
	if err != nil || n != 1 {
		t.Fatalf("RunTenant = %d, %v; want 1 attempt", n, err)
	}
	d := e.delivery(t, id)
	if d.Status != "succeeded" || d.Attempts != 1 || d.Code == nil || *d.Code != 200 {
		t.Fatalf("delivery %+v", d)
	}
	got := rec.reqs[0]
	if got.header.Get("webhook-id") != id {
		t.Errorf("webhook-id %q, want the event id %q", got.header.Get("webhook-id"), id)
	}
	if got.header.Get("Content-Type") != "application/json" || got.header.Get("User-Agent") != "Nahbar-Webhooks/1" {
		t.Errorf("headers %v", got.header)
	}
	ts := got.header.Get("webhook-timestamp")
	if sec, err := strconv.ParseInt(ts, 10, 64); err != nil || sec != clk.Now().Unix() {
		t.Errorf("webhook-timestamp %q, want %d", ts, clk.Now().Unix())
	}
	// Recompute the signature with plain crypto, independent of Sign.
	key, _ := base64.StdEncoding.DecodeString(strings.TrimPrefix(fx.secret, "whsec_"))
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(id + "." + ts + "." + got.body))
	want := "v1," + base64.StdEncoding.EncodeToString(mac.Sum(nil))
	if sig := got.header.Get("webhook-signature"); sig != want {
		t.Errorf("webhook-signature %q, want %q", sig, want)
	}
	if !strings.Contains(got.body, `"type":"webhook.test"`) || !strings.Contains(got.body, id) {
		t.Errorf("body %s", got.body)
	}
}

func TestTemporaryFailuresAreRetriedUntilSuccess(t *testing.T) {
	e := newEnv(t)
	rec := &recorder{script: []int{503, 503, 200}}
	srv := httptest.NewTLSServer(rec)
	defer srv.Close()
	fx := e.newSubscription(t, srv.URL)
	id := e.newDelivery(t, fx)
	clk := newClock()
	eng := e.engine(t, srv, clk)
	ctx := context.Background()

	_, _ = eng.RunTenant(ctx, fx.tenant)
	d := e.delivery(t, id)
	if d.Status != "pending" || d.Attempts != 1 || !d.Next.Equal(clk.Now().Add(time.Minute)) {
		t.Fatalf("after the first 503: %+v, clock %v", d, clk.Now())
	}
	if n, _ := eng.RunTenant(ctx, fx.tenant); n != 0 {
		t.Fatalf("a delivery that is not due was attempted (%d)", n)
	}
	clk.Advance(time.Minute)
	_, _ = eng.RunTenant(ctx, fx.tenant)
	d = e.delivery(t, id)
	if d.Status != "pending" || d.Attempts != 2 || !d.Next.Equal(clk.Now().Add(5*time.Minute)) {
		t.Fatalf("after the second 503: %+v", d)
	}
	clk.Advance(5 * time.Minute)
	_, _ = eng.RunTenant(ctx, fx.tenant)
	d = e.delivery(t, id)
	if d.Status != "succeeded" || d.Attempts != 3 || *d.Code != 200 {
		t.Fatalf("after the 200: %+v", d)
	}
	for _, r := range rec.reqs {
		if r.header.Get("webhook-id") != id {
			t.Errorf("a retry changed the webhook-id to %q", r.header.Get("webhook-id"))
		}
	}
}

func TestDeliveryFailsAfterEightAttempts(t *testing.T) {
	e := newEnv(t)
	rec := &recorder{script: []int{500}, reply: strings.Repeat("é", 3000)}
	srv := httptest.NewTLSServer(rec)
	defer srv.Close()
	fx := e.newSubscription(t, srv.URL)
	id := e.newDelivery(t, fx)
	clk := newClock()
	eng := e.engine(t, srv, clk)

	for i := 1; i <= MaxAttempts; i++ {
		if n, err := eng.RunTenant(context.Background(), fx.tenant); err != nil || n != 1 {
			t.Fatalf("attempt %d: %d, %v", i, n, err)
		}
		clk.Advance(48 * time.Hour)
	}
	d := e.delivery(t, id)
	if d.Status != "failed" || d.Attempts != MaxAttempts || *d.Code != 500 {
		t.Fatalf("delivery %+v", d)
	}
	if len(d.Response) == 0 || len(d.Response) > 2048 {
		t.Errorf("stored response is %d bytes, want 1..2048", len(d.Response))
	}
	if n, _ := eng.RunTenant(context.Background(), fx.tenant); n != 0 || rec.count() != MaxAttempts {
		t.Errorf("a failed delivery was attempted again (%d requests)", rec.count())
	}
	if got := e.scalar(t, `SELECT consecutive_failures::text FROM webhook_subscriptions WHERE id=$1`, fx.sub); got != "1" {
		t.Errorf("consecutive_failures %s, want 1", got)
	}
}

func TestSubscriptionPausesAfter50FailedDeliveries(t *testing.T) {
	e := newEnv(t)
	rec := &recorder{script: []int{500}}
	srv := httptest.NewTLSServer(rec)
	defer srv.Close()
	fx := e.newSubscription(t, srv.URL)
	e.exec(t, `UPDATE webhook_subscriptions SET consecutive_failures=48 WHERE id=$1`, fx.sub)
	eng := e.engine(t, srv, newClock())

	last := ""
	for i := 0; i < 2; i++ {
		last = e.scalar(t, `INSERT INTO webhook_deliveries (tenant_id, subscription_id, source, event_type, attempts)
			VALUES ($1,$2,'test','webhook.test',$3) RETURNING id::text`, fx.tenant, fx.sub, MaxAttempts-1)
		_, _ = eng.RunTenant(context.Background(), fx.tenant)
		if i == 0 && e.scalar(t, `SELECT active::text FROM webhook_subscriptions WHERE id=$1`, fx.sub) != "true" {
			t.Fatal("paused after 49 failures")
		}
	}
	if d := e.delivery(t, last); d.Status != "failed" {
		t.Fatalf("delivery %+v", d)
	}
	row := e.scalar(t, `SELECT active::text || ',' || consecutive_failures FROM webhook_subscriptions WHERE id=$1`, fx.sub)
	if row != "false,50" {
		t.Errorf("subscription is %s, want false,50", row)
	}
	// The pause is a change nobody requested, so the history names the job.
	if got := e.scalar(t, `SELECT channel || '|' || coalesce(actor_name, '') FROM entity_changes
		WHERE entity='webhook_subscription' AND entity_id=$1 ORDER BY seq DESC LIMIT 1`, fx.sub); got != "system|Webhook-Zustellung" {
		t.Errorf("the pause is recorded as %q, want system|Webhook-Zustellung", got)
	}
}

func TestSuccessResetsTheFailureCounter(t *testing.T) {
	e := newEnv(t)
	srv := httptest.NewTLSServer(&recorder{script: []int{204}})
	defer srv.Close()
	fx := e.newSubscription(t, srv.URL)
	e.exec(t, `UPDATE webhook_subscriptions SET consecutive_failures=30 WHERE id=$1`, fx.sub)
	e.newDelivery(t, fx)
	_, _ = e.engine(t, srv, newClock()).RunTenant(context.Background(), fx.tenant)
	if got := e.scalar(t, `SELECT consecutive_failures::text FROM webhook_subscriptions WHERE id=$1`, fx.sub); got != "0" {
		t.Errorf("consecutive_failures %s, want 0", got)
	}
}

func TestRedirectsAreNotFollowed(t *testing.T) {
	e := newEnv(t)
	var hits atomic.Int32
	target := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		hits.Add(1)
	}))
	defer target.Close()
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, target.URL, http.StatusFound)
	}))
	defer srv.Close()
	fx := e.newSubscription(t, srv.URL)
	id := e.newDelivery(t, fx)

	_, _ = e.engine(t, srv, newClock()).RunTenant(context.Background(), fx.tenant)
	d := e.delivery(t, id)
	if d.Status != "pending" || d.Code == nil || *d.Code != http.StatusFound {
		t.Errorf("delivery %+v, want a failed attempt with status 302", d)
	}
	if hits.Load() != 0 {
		t.Error("the redirect target was called")
	}
}

func TestPrivateTargetsAreRefusedByDefault(t *testing.T) {
	e := newEnv(t)
	rec := &recorder{script: []int{200}}
	srv := httptest.NewTLSServer(rec) // listens on 127.0.0.1
	defer srv.Close()
	fx := e.newSubscription(t, srv.URL)
	id := e.newDelivery(t, fx)
	pool := x509.NewCertPool()
	pool.AddCert(srv.Certificate())
	eng := NewEngine(e.app, Options{TLSConfig: &tls.Config{RootCAs: pool}})

	_, _ = eng.RunTenant(context.Background(), fx.tenant)
	d := e.delivery(t, id)
	if d.Status != "pending" || d.Error != errTextForbiddenAddress {
		t.Errorf("delivery %+v, want a refused attempt with the fixed message", d)
	}
	if rec.count() != 0 {
		t.Error("the loopback server was called")
	}
}

// A host name that resolves to a loopback address is refused when dialing; the
// stored error must not tell office users which address that was.
func TestRefusedDialDoesNotRevealTheAddress(t *testing.T) {
	e := newEnv(t)
	rec := &recorder{script: []int{200}}
	srv := httptest.NewTLSServer(rec)
	defer srv.Close()
	u, _ := url.Parse(srv.URL)
	fx := e.newSubscription(t, "https://localhost:"+u.Port()+"/hook")
	id := e.newDelivery(t, fx)
	eng := NewEngine(e.app, Options{})

	_, _ = eng.RunTenant(context.Background(), fx.tenant)
	d := e.delivery(t, id)
	if d.Error != errTextForbiddenAddress {
		t.Errorf("last_error %q, want %q", d.Error, errTextForbiddenAddress)
	}
	if rec.count() != 0 {
		t.Error("the loopback server was called")
	}
}

func TestUnknownSourceFailsWithoutCountingAgainstTheSubscription(t *testing.T) {
	e := newEnv(t)
	srv := httptest.NewTLSServer(&recorder{script: []int{200}})
	defer srv.Close()
	fx := e.newSubscription(t, srv.URL)
	id := e.scalar(t, `INSERT INTO webhook_deliveries (tenant_id, subscription_id, source, source_seq, event_type)
		VALUES ($1,$2,'nowhere',1,'invoice.issued') RETURNING id::text`, fx.tenant, fx.sub)

	_, _ = e.engine(t, srv, newClock()).RunTenant(context.Background(), fx.tenant)
	d := e.delivery(t, id)
	if d.Status != "failed" || d.Error == "" {
		t.Errorf("delivery %+v", d)
	}
	if got := e.scalar(t, `SELECT consecutive_failures::text FROM webhook_subscriptions WHERE id=$1`, fx.sub); got != "0" {
		t.Errorf("consecutive_failures %s, want 0", got)
	}
}

func TestEnginesSharingADatabaseDeliverEachEventOnce(t *testing.T) {
	e := newEnv(t)
	rec := &recorder{script: []int{200}}
	srv := httptest.NewTLSServer(rec)
	defer srv.Close()
	fx := e.newSubscription(t, srv.URL)
	const total = 40
	for i := 0; i < total; i++ {
		e.newDelivery(t, fx)
	}
	clk := newClock()
	var wg sync.WaitGroup
	for i := 0; i < 3; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _ = e.engine(t, srv, clk).RunTenant(context.Background(), fx.tenant)
		}()
	}
	wg.Wait()
	if rec.count() != total {
		t.Errorf("%d requests for %d deliveries", rec.count(), total)
	}
	if got := e.scalar(t, `SELECT count(*)::text FROM webhook_deliveries WHERE tenant_id=$1 AND status='succeeded'`, fx.tenant); got != strconv.Itoa(total) {
		t.Errorf("%s deliveries succeeded, want %d", got, total)
	}
}

// failUpdatesWhere makes every update of a delivery row fail whose column has
// the value, which stands in for a database error while recording.
func (e *env) failUpdatesWhere(t *testing.T, column, value string) {
	t.Helper()
	e.exec(t, `CREATE OR REPLACE FUNCTION webhook_test_fail() RETURNS trigger LANGUAGE plpgsql AS $$
		BEGIN
			IF to_jsonb(NEW)->>TG_ARGV[0] = TG_ARGV[1] THEN RAISE EXCEPTION 'forced failure'; END IF;
			RETURN NEW;
		END $$`)
	trigger := "webhook_test_fail_" + strings.ReplaceAll(value, "-", "")
	e.exec(t, `CREATE TRIGGER `+trigger+` BEFORE UPDATE ON webhook_deliveries
		FOR EACH ROW EXECUTE FUNCTION webhook_test_fail('`+column+`','`+value+`')`)
	t.Cleanup(func() {
		_, _ = e.owner.Exec(context.Background(), `DROP TRIGGER IF EXISTS `+trigger+` ON webhook_deliveries`)
	})
}

func TestRunOnceContinuesAfterATenantFails(t *testing.T) {
	e := newEnv(t)
	rec := &recorder{script: []int{200}}
	srv := httptest.NewTLSServer(rec)
	defer srv.Close()
	fxs := []fixture{e.newSubscription(t, srv.URL), e.newSubscription(t, srv.URL)}
	// RunOnce handles tenants in id order, so the broken one goes first.
	if fxs[0].tenant > fxs[1].tenant {
		fxs[0], fxs[1] = fxs[1], fxs[0]
	}
	e.newDelivery(t, fxs[0])
	healthy := e.newDelivery(t, fxs[1])
	e.failUpdatesWhere(t, "tenant_id", fxs[0].tenant)

	n, err := e.engine(t, srv, newClock()).RunOnce(context.Background())
	if err == nil || !strings.Contains(err.Error(), fxs[0].tenant) {
		t.Errorf("RunOnce error %v, want the failing tenant reported", err)
	}
	if n != 1 {
		t.Errorf("RunOnce attempted %d deliveries, want 1", n)
	}
	if d := e.delivery(t, healthy); d.Status != "succeeded" {
		t.Errorf("the other tenant's delivery %+v was not sent", d)
	}
}

func TestPausedSubscriptionsAreNotDelivered(t *testing.T) {
	e := newEnv(t)
	rec := &recorder{script: []int{200}}
	srv := httptest.NewTLSServer(rec)
	defer srv.Close()
	fx := e.newSubscription(t, srv.URL)
	id := e.newDelivery(t, fx)
	e.exec(t, `UPDATE webhook_subscriptions SET active=false WHERE id=$1`, fx.sub)

	n, err := e.engine(t, srv, newClock()).RunTenant(context.Background(), fx.tenant)
	if err != nil || n != 0 || rec.count() != 0 {
		t.Fatalf("RunTenant = %d, %v with %d requests, want nothing sent", n, err, rec.count())
	}
	if d := e.delivery(t, id); d.Status != "pending" || d.Attempts != 0 {
		t.Errorf("delivery %+v, want it left alone", d)
	}
}

func TestAutomaticPauseFailsThePendingDeliveries(t *testing.T) {
	e := newEnv(t)
	srv := httptest.NewTLSServer(&recorder{script: []int{500}})
	defer srv.Close()
	fx := e.newSubscription(t, srv.URL)
	e.exec(t, `UPDATE webhook_subscriptions SET consecutive_failures=$2 WHERE id=$1`, fx.sub, FailureLimit-1)
	last := e.scalar(t, `INSERT INTO webhook_deliveries (tenant_id, subscription_id, source, event_type, attempts)
		VALUES ($1,$2,'test','webhook.test',$3) RETURNING id::text`, fx.tenant, fx.sub, MaxAttempts-1)
	waiting := e.scalar(t, `INSERT INTO webhook_deliveries (tenant_id, subscription_id, source, event_type, next_attempt_at)
		VALUES ($1,$2,'test','webhook.test', now() + interval '1 day') RETURNING id::text`, fx.tenant, fx.sub)
	done := e.scalar(t, `INSERT INTO webhook_deliveries (tenant_id, subscription_id, source, event_type, status)
		VALUES ($1,$2,'test','webhook.test','succeeded') RETURNING id::text`, fx.tenant, fx.sub)

	_, _ = e.engine(t, srv, newClock()).RunTenant(context.Background(), fx.tenant)
	if e.scalar(t, `SELECT active::text FROM webhook_subscriptions WHERE id=$1`, fx.sub) != "false" {
		t.Fatal("the subscription was not paused")
	}
	if d := e.delivery(t, last); d.Status != "failed" {
		t.Errorf("last delivery %+v", d)
	}
	if d := e.delivery(t, waiting); d.Status != "failed" || d.Error != errTextPaused {
		t.Errorf("waiting delivery %+v, want failed with %q", d, errTextPaused)
	}
	if d := e.delivery(t, done); d.Status != "succeeded" || d.Error != "" {
		t.Errorf("finished delivery %+v, want it untouched", d)
	}
}

func TestFailPendingDeliveriesOnlyTouchesTheSubscription(t *testing.T) {
	e := newEnv(t)
	fx := e.newSubscription(t, "https://erp.example.org")
	other := e.scalar(t, `INSERT INTO webhook_subscriptions (tenant_id, url, event_types, secret)
		VALUES ($1,'https://erp.example.org',ARRAY['invoice.issued'],$2) RETURNING id::text`, fx.tenant, NewSecret())
	mine := e.newDelivery(t, fx)
	theirs := e.scalar(t, `INSERT INTO webhook_deliveries (tenant_id, subscription_id, source, event_type)
		VALUES ($1,$2,'test','webhook.test') RETURNING id::text`, fx.tenant, other)

	eng := NewEngine(e.app, Options{})
	err := eng.withTenant(context.Background(), fx.tenant, func(tx pgx.Tx) error {
		return FailPendingDeliveries(context.Background(), tx, fx.tenant, fx.sub, time.Now())
	})
	if err != nil {
		t.Fatal(err)
	}
	if d := e.delivery(t, mine); d.Status != "failed" || d.Error != errTextPaused {
		t.Errorf("delivery %+v, want failed with %q", d, errTextPaused)
	}
	if d := e.delivery(t, theirs); d.Status != "pending" {
		t.Errorf("another subscription's delivery %+v was touched", d)
	}
}

// A delivery in flight while its subscription is paused must not go back to
// pending when its attempt fails.
func TestFailedAttemptOfAPausedSubscriptionIsNotRetried(t *testing.T) {
	e := newEnv(t)
	srv := httptest.NewTLSServer(&recorder{script: []int{500}})
	defer srv.Close()
	fx := e.newSubscription(t, srv.URL)
	id := e.newDelivery(t, fx)
	eng := e.engine(t, srv, newClock())
	ctx := context.Background()

	claimed, finished, err := eng.claim(ctx, fx.tenant)
	if err != nil || len(claimed) != 1 {
		t.Fatalf("claim = %d, %v", len(claimed), err)
	}
	e.exec(t, `UPDATE webhook_subscriptions SET active=false WHERE id=$1`, fx.sub)
	if err := eng.record(ctx, fx.tenant, append(finished, eng.sendAll(ctx, claimed)...)); err != nil {
		t.Fatal(err)
	}
	if d := e.delivery(t, id); d.Status != "failed" || d.Error != errTextPaused {
		t.Errorf("delivery %+v, want failed with %q", d, errTextPaused)
	}
	if got := e.scalar(t, `SELECT consecutive_failures::text FROM webhook_subscriptions WHERE id=$1`, fx.sub); got != "0" {
		t.Errorf("consecutive_failures %s, want 0", got)
	}
}

// A worker that dies while sending leaves the delivery claimed. Counting the
// attempt at claim time makes such deliveries reach their limit anyway.
func TestClaimCountsTheAttempt(t *testing.T) {
	e := newEnv(t)
	srv := httptest.NewTLSServer(&recorder{script: []int{500}})
	defer srv.Close()
	fx := e.newSubscription(t, srv.URL)
	id := e.newDelivery(t, fx)
	clk := newClock()
	eng := e.engine(t, srv, clk)
	ctx := context.Background()

	for crash := 1; crash <= MaxAttempts; crash++ {
		claimed, _, err := eng.claim(ctx, fx.tenant)
		if err != nil || len(claimed) != 1 {
			t.Fatalf("claim %d = %d, %v", crash, len(claimed), err)
		}
		d := e.delivery(t, id)
		if d.Attempts != crash || d.Status != "pending" || !d.Next.Equal(clk.Now().Add(lease)) {
			t.Fatalf("after claim %d: %+v", crash, d)
		}
		clk.Advance(lease + time.Second)
	}

	if _, err := eng.RunTenant(ctx, fx.tenant); err != nil {
		t.Fatal(err)
	}
	if d := e.delivery(t, id); d.Status != "failed" {
		t.Errorf("a delivery that crashed %d times is %+v, want failed", MaxAttempts, d)
	}
}

func TestOneFailedRecordDoesNotLoseTheOtherOutcomes(t *testing.T) {
	e := newEnv(t)
	rec := &recorder{script: []int{200}}
	srv := httptest.NewTLSServer(rec)
	defer srv.Close()
	fx := e.newSubscription(t, srv.URL)
	ids := []string{e.newDelivery(t, fx), e.newDelivery(t, fx), e.newDelivery(t, fx)}
	eng := e.engine(t, srv, newClock())
	ctx := context.Background()

	claimed, finished, err := eng.claim(ctx, fx.tenant)
	if err != nil || len(claimed) != 3 {
		t.Fatalf("claim = %d, %v", len(claimed), err)
	}
	e.failUpdatesWhere(t, "id", ids[1])
	if err := eng.record(ctx, fx.tenant, append(finished, eng.sendAll(ctx, claimed)...)); err == nil {
		t.Error("record reported no error for the failing outcome")
	}
	for i, id := range ids {
		want := "succeeded"
		if i == 1 {
			want = "pending"
		}
		if d := e.delivery(t, id); d.Status != want {
			t.Errorf("delivery %d is %s, want %s", i, d.Status, want)
		}
	}
}

// The worker's tenant lookup runs with the table owner's rights, so a caller
// must not be able to shadow what it reads through the search path.
func TestTenantLookupFunctionPinsItsSearchPath(t *testing.T) {
	e := newEnv(t)
	got := e.scalar(t, `SELECT array_to_string(proconfig, ',') FROM pg_proc WHERE proname='webhook_tenants_with_due_deliveries'`)
	if got != "search_path=public, pg_temp" {
		t.Errorf("proconfig %q, want search_path=public, pg_temp", got)
	}
}

func TestTheDispatcherSkipsTenantsWithoutTheWebhookModule(t *testing.T) {
	e := newEnv(t)
	rec := &recorder{script: []int{200, 200}}
	srv := httptest.NewTLSServer(rec)
	defer srv.Close()
	off := e.newSubscription(t, srv.URL+"/off")
	on := e.newSubscription(t, srv.URL+"/on")
	e.exec(t, `UPDATE tenants SET disabled_modules='{webhooks}' WHERE id=$1`, off.tenant)
	skipped, sent := e.newDelivery(t, off), e.newDelivery(t, on)

	if _, err := e.engine(t, srv, newClock()).RunOnce(context.Background()); err != nil {
		t.Fatal(err)
	}
	if d := e.delivery(t, sent); d.Status != "succeeded" {
		t.Errorf("delivery of the enabled tenant: %+v", d)
	}
	if d := e.delivery(t, skipped); d.Status != "pending" || d.Attempts != 0 {
		t.Errorf("delivery of the tenant without webhooks: %+v", d)
	}
}
