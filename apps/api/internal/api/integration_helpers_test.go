package api

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"matthias/api/internal/auth"
	"matthias/api/internal/config"
	"matthias/api/internal/db"
)

const (
	testSecret   = "integration-secret-32-bytes-long!!"
	testPassword = "testpass-1234"
)

// itEnv runs the real router against Postgres. The server uses the non-owner
// matthias_app role, so row-level security applies exactly as in production;
// the owner pool only prepares fixtures.
type itEnv struct {
	owner, app *pgxpool.Pool
	srv        *Server
	handler    http.Handler
	hash       string
	// now is the time requests are judged at, set by at.
	now string
}

type tenantFx struct {
	ID, PayerID, ServiceID, EmployeeID, ClientID string
	Slug                                         string
	Tokens                                       map[string]string
}

func newEnv(t *testing.T) *itEnv { return newEnvWith(t, nil) }

// newEnvWith lets a test adjust the server config, e.g. to enable the login limiter.
func newEnvWith(t *testing.T, tweak func(*config.Config)) *itEnv {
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
	hash, err := auth.HashPassword(testPassword)
	if err != nil {
		t.Fatal(err)
	}
	cfg := config.Config{JWTSecret: testSecret, TokenTTLHours: 1}
	if tweak != nil {
		tweak(&cfg)
	}
	srv := New(cfg, app)
	t.Cleanup(func() { _ = srv.Close(context.Background()) })
	return &itEnv{owner: owner, app: app, srv: srv, handler: srv.Handler(), hash: hash}
}

func (e *itEnv) exec(t *testing.T, sql string, args ...any) {
	t.Helper()
	if _, err := e.owner.Exec(context.Background(), sql, args...); err != nil {
		t.Fatalf("%v\n%s", err, sql)
	}
}

func (e *itEnv) scalar(t *testing.T, sql string, args ...any) string {
	t.Helper()
	var v string
	if err := e.owner.QueryRow(context.Background(), sql, args...).Scan(&v); err != nil {
		t.Fatalf("%v\n%s", err, sql)
	}
	return v
}

// call performs a request and returns the status plus the decoded JSON object
// (nil for non-object bodies).
func (e *itEnv) call(t *testing.T, method, path, token string, body any) (int, map[string]any) {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			t.Fatal(err)
		}
	}
	req := httptest.NewRequest(method, path, &buf)
	if e.now != "" {
		req.Header.Set(testNowHeader, e.now)
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	e.handler.ServeHTTP(rec, req)
	var out map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return rec.Code, out
}

func (e *itEnv) expect(t *testing.T, want int, method, path, token string, body any) map[string]any {
	t.Helper()
	got, out := e.call(t, method, path, token, body)
	if got != want {
		t.Fatalf("%s %s: status %d, want %d: %v", method, path, got, want, out)
	}
	return out
}

// newTenant creates an isolated tenant with one payer, service type, employee,
// client and a login per role. Everything is removed again on cleanup.
func (e *itEnv) newTenant(t *testing.T) tenantFx {
	t.Helper()
	b := make([]byte, 6)
	_, _ = rand.Read(b)
	fx := tenantFx{Slug: "it-" + hex.EncodeToString(b), Tokens: map[string]string{}}
	// Tests opt in to the monthly release by setting proof_gate_from; by default no month needs it.
	fx.ID = e.scalar(t, `INSERT INTO tenants (name, slug, proof_gate_from) VALUES ($1,$1,'2999-01-01') RETURNING id::text`, fx.Slug)
	t.Cleanup(func() { _, _ = e.owner.Exec(context.Background(), `DELETE FROM tenants WHERE id=$1`, fx.ID) })
	fx.PayerID = e.scalar(t, `INSERT INTO payers (tenant_id, name, type) VALUES ($1,'Kasse','pflegekasse') RETURNING id::text`, fx.ID)
	fx.ServiceID = e.scalar(t, `INSERT INTO service_types (tenant_id, code, name, category, price_cents)
		VALUES ($1,'EB','Einzelbetreuung','einzelbetreuung',3000) RETURNING id::text`, fx.ID)
	fx.EmployeeID = e.addEmployee(t, fx.ID, "Team A")
	fx.ClientID = e.addClient(t, fx)
	users := []struct{ role, team, emp, client string }{
		{"office", "", "", ""}, {"pdl", "", "", ""}, {"teamlead", "Team A", "", ""},
		{"field", "Team A", fx.EmployeeID, ""}, {"client", "", "", fx.ClientID},
	}
	for _, u := range users {
		email := u.role + "@" + fx.Slug + ".test"
		e.exec(t, `INSERT INTO users (tenant_id, email, password_hash, name, role, team, employee_id, client_id)
			VALUES ($1,$2,$3,$4,$5,$6,NULLIF($7,'')::uuid,NULLIF($8,'')::uuid)`,
			fx.ID, email, e.hash, u.role, u.role, u.team, u.emp, u.client)
		out := e.expect(t, 200, "POST", "/api/v1/auth/login", "", map[string]string{"email": email, "password": testPassword})
		fx.Tokens[u.role] = out["token"].(string)
	}
	return fx
}

func (e *itEnv) addEmployee(t *testing.T, tenantID, team string) string {
	return e.scalar(t, `INSERT INTO employees (tenant_id, first_name, last_name, employment_type, weekly_hours, team)
		VALUES ($1,'Erika','Muster','part_time',20,$2) RETURNING id::text`, tenantID, team)
}

// addClient inserts a client billed to the payer, with a § 45b declaration
// that has no dates and so covers every month.
func (e *itEnv) addClient(t *testing.T, fx tenantFx) string {
	t.Helper()
	id := e.scalar(t, `INSERT INTO clients (tenant_id, first_name, last_name, birth_date, payer_id, budget_cents, insurance_number, start_date)
		VALUES ($1,'Karl','Kunde','1940-01-01',$2,100000,'A123456780','2024-01-01') RETURNING id::text`, fx.ID, fx.PayerID)
	e.declareAssignment(t, id, budgetEntlastung, nil, nil)
	return id
}

// declareAssignment replaces the client's declarations for the budget by one
// signed on paper for the period.
func (e *itEnv) declareAssignment(t *testing.T, clientID, budget string, from, until any) {
	t.Helper()
	e.exec(t, `DELETE FROM assignment_declarations WHERE client_id=$1 AND budget=$2`, clientID, budget)
	e.exec(t, `INSERT INTO assignment_declarations (tenant_id, client_id, budget, valid_from, valid_until)
		SELECT tenant_id, id, $2, $3::text::date, $4::text::date FROM clients WHERE id=$1`, clientID, budget, from, until)
}

// testSignature is a 1×1 PNG as the field app sends it at check-out.
const testSignature = "data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNkYAAAAAYAAjCB0C8AAAAASUVORK5CYII="

// addVisit inserts a visit that ran for the given minutes starting at start.
// Completed visits carry a client signature.
func (e *itEnv) addVisit(t *testing.T, fx tenantFx, clientID, status string, start time.Time, minutes int) string {
	return e.scalar(t, `INSERT INTO visits (tenant_id, client_id, employee_id, service_type_id, planned_start, planned_end,
			actual_start, actual_end, status, price_cents, signature_data)
		VALUES ($1,$2,$3,$4,$5,$5::timestamptz + make_interval(mins => $6),$5,$5::timestamptz + make_interval(mins => $6),$7,3000,
			CASE WHEN $7='completed' THEN $8 ELSE '' END)
		RETURNING id::text`, fx.ID, clientID, fx.EmployeeID, fx.ServiceID, start, minutes, status, testSignature)
}

// inTenant runs fn in a rolled-back transaction on the app role with the given
// tenant context, mirroring the tenantTx middleware.
func (e *itEnv) inTenant(t *testing.T, tenantID string, fn func(tx pgx.Tx)) {
	t.Helper()
	ctx := context.Background()
	tx, err := e.app.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := db.WithActor(ctx, tx, db.Actor{TenantID: tenantID, Channel: "app"}); err != nil {
		t.Fatal(err)
	}
	fn(tx)
}

func clientBody() map[string]any {
	return map[string]any{
		"firstName": "Neu", "lastName": "Kunde", "birthDate": "1945-05-05", "careLevel": 2,
		"billingMode": "private", "budgetCents": 13100,
		"verhinderungBudgetCents": 0, "status": "active",
	}
}

func employeeBody() map[string]any {
	return map[string]any{
		"firstName": "Neu", "lastName": "Kraft", "employmentType": "part_time",
		"weeklyHours": 20, "vacationDays": 30, "active": true,
	}
}

// at fixes the time the server judges later requests at (RFC 3339).
func (e *itEnv) at(rfc3339 string) {
	e.srv.cfg.TestClock = true
	e.now = rfc3339
}
