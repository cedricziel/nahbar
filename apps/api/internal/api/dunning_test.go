package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"matthias/api/internal/auth"
	"matthias/api/internal/config"
)

type dunningTenant struct {
	id, clientID string
	office       string
	field        string
}

type dunningEnv struct {
	t       *testing.T
	pool    *pgxpool.Pool
	handler http.Handler
	secret  string
}

func newDunningEnv(t *testing.T) *dunningEnv {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL is unset")
	}
	pool, err := pgxpool.New(context.Background(), url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	cfg := config.Config{JWTSecret: "test-secret-32-bytes-long-enough", TokenTTLHours: 1}
	return &dunningEnv{t: t, pool: pool, handler: New(cfg, pool).Handler(), secret: cfg.JWTSecret}
}

func (e *dunningEnv) exec(sql string, args ...any) {
	e.t.Helper()
	if _, err := e.pool.Exec(context.Background(), sql, args...); err != nil {
		e.t.Fatalf("%s: %v", sql, err)
	}
}

func (e *dunningEnv) newTenant() dunningTenant {
	e.t.Helper()
	ctx := context.Background()
	var tn dunningTenant
	slug := fmt.Sprintf("dunning-%d", time.Now().UnixNano())
	if err := e.pool.QueryRow(ctx, `INSERT INTO tenants (name, slug) VALUES ($1,$1) RETURNING id::text`, slug).Scan(&tn.id); err != nil {
		e.t.Fatal(err)
	}
	e.t.Cleanup(func() { _, _ = e.pool.Exec(ctx, `DELETE FROM tenants WHERE id=$1`, tn.id) })
	if err := e.pool.QueryRow(ctx, `
		INSERT INTO clients (tenant_id, first_name, last_name, birth_date) VALUES ($1,'Anna','Test','1940-01-01')
		RETURNING id::text`, tn.id).Scan(&tn.clientID); err != nil {
		e.t.Fatal(err)
	}
	for _, role := range []string{"office", "field"} {
		var userID string
		if err := e.pool.QueryRow(ctx, `
			INSERT INTO users (tenant_id, email, password_hash, name, role) VALUES ($1,$2,'x',$2,$3)
			RETURNING id::text`, tn.id, role+"@"+slug+".test", role).Scan(&userID); err != nil {
			e.t.Fatal(err)
		}
		token, err := auth.NewToken(e.secret, auth.Claims{UserID: userID, TenantID: tn.id, Role: role}, time.Hour)
		if err != nil {
			e.t.Fatal(err)
		}
		if role == "office" {
			tn.office = token
		} else {
			tn.field = token
		}
	}
	return tn
}

// invoice inserts an invoice with the given status whose due date lies daysOverdue days in the past.
func (e *dunningEnv) invoice(tn dunningTenant, status string, totalCents, daysOverdue int) string {
	e.t.Helper()
	var id string
	err := e.pool.QueryRow(context.Background(), `
		INSERT INTO invoices (tenant_id, number, client_id, period_start, period_end, status, subtotal_cents, total_cents, issued_at, due_date)
		VALUES ($1, $2, $3, CURRENT_DATE - 60, CURRENT_DATE - 30, $4, $5, $5, now() - interval '40 days', CURRENT_DATE - $6::int)
		RETURNING id::text`,
		tn.id, fmt.Sprintf("T-%d", time.Now().UnixNano()), tn.clientID, status, totalCents, daysOverdue).Scan(&id)
	if err != nil {
		e.t.Fatal(err)
	}
	return id
}

func (e *dunningEnv) call(method, path, token, body string, want int) map[string]any {
	e.t.Helper()
	req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	e.handler.ServeHTTP(rec, req)
	if rec.Code != want {
		e.t.Fatalf("%s %s: status %d, want %d: %s", method, path, rec.Code, want, rec.Body.String())
	}
	var out map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return out
}

func dunningItem(t *testing.T, list map[string]any, invoiceID string) map[string]any {
	t.Helper()
	for _, raw := range list["items"].([]any) {
		item := raw.(map[string]any)
		if item["invoiceId"] == invoiceID {
			return item
		}
	}
	return nil
}

func TestDunningEscalation(t *testing.T) {
	e := newDunningEnv(t)
	tn := e.newTenant()
	id := e.invoice(tn, "issued", 10000, 20)

	list := e.call("GET", "/api/v1/dunning", tn.office, "", 200)
	item := dunningItem(t, list, id)
	if item == nil {
		t.Fatalf("overdue invoice missing: %v", list)
	}
	if item["level"] != 0.0 || item["daysOverdue"] != 20.0 || item["openCents"] != 10000.0 || item["nextFeeCents"] != 0.0 {
		t.Fatalf("initial state: %v", item)
	}

	fees := []float64{0, 500, 1000}
	for level := 1; level <= 3; level++ {
		entry := e.call("POST", "/api/v1/invoices/"+id+"/dunning", tn.office, `{"note":"Brief verschickt"}`, 201)
		if entry["level"] != float64(level) || entry["feeCents"] != fees[level-1] || entry["note"] != "Brief verschickt" {
			t.Fatalf("level %d entry: %v", level, entry)
		}
	}

	item = dunningItem(t, e.call("GET", "/api/v1/dunning", tn.office, "", 200), id)
	if item["level"] != 3.0 || item["feesCents"] != 1500.0 || item["openCents"] != 11500.0 {
		t.Fatalf("after escalation: %v", item)
	}

	history := e.call("GET", "/api/v1/invoices/"+id+"/dunning", tn.office, "", 200)["items"].([]any)
	if len(history) != 3 || history[0].(map[string]any)["level"] != 3.0 {
		t.Fatalf("history should list newest first: %v", history)
	}
}

func TestDunningRefusedBeyondLevelThree(t *testing.T) {
	e := newDunningEnv(t)
	tn := e.newTenant()
	id := e.invoice(tn, "issued", 5000, 10)
	for range 3 {
		e.call("POST", "/api/v1/invoices/"+id+"/dunning", tn.office, "", 201)
	}
	e.call("POST", "/api/v1/invoices/"+id+"/dunning", tn.office, "", 409)
	history := e.call("GET", "/api/v1/invoices/"+id+"/dunning", tn.office, "", 200)["items"].([]any)
	if len(history) != 3 {
		t.Fatalf("refused escalation must not add history: %v", history)
	}
}

func TestDunningRefusedForNonOverdueInvoices(t *testing.T) {
	e := newDunningEnv(t)
	tn := e.newTenant()
	for name, id := range map[string]string{
		"paid":        e.invoice(tn, "paid", 5000, 10),
		"cancelled":   e.invoice(tn, "cancelled", 5000, 10),
		"draft":       e.invoice(tn, "draft", 5000, 10),
		"not due":     e.invoice(tn, "issued", 5000, -3),
		"credit note": e.invoice(tn, "issued", -5000, 10),
	} {
		t.Run(name, func(t *testing.T) {
			e.call("POST", "/api/v1/invoices/"+id+"/dunning", tn.office, "", 409)
			if item := dunningItem(t, e.call("GET", "/api/v1/dunning", tn.office, "", 200), id); item != nil {
				t.Fatalf("listed as overdue: %v", item)
			}
		})
	}
}

func TestDunningEndsWhenInvoiceIsPaid(t *testing.T) {
	e := newDunningEnv(t)
	tn := e.newTenant()
	id := e.invoice(tn, "issued", 5000, 10)
	e.call("POST", "/api/v1/invoices/"+id+"/dunning", tn.office, "", 201)
	e.call("POST", "/api/v1/invoices/"+id+"/pay", tn.office, "", 200)

	if item := dunningItem(t, e.call("GET", "/api/v1/dunning", tn.office, "", 200), id); item != nil {
		t.Fatalf("paid invoice still in dunning list: %v", item)
	}
	e.call("POST", "/api/v1/invoices/"+id+"/dunning", tn.office, "", 409)
	history := e.call("GET", "/api/v1/invoices/"+id+"/dunning", tn.office, "", 200)["items"].([]any)
	if len(history) != 1 {
		t.Fatalf("history must stay available after payment: %v", history)
	}
}

func TestDunningUsesTenantFeeSettings(t *testing.T) {
	e := newDunningEnv(t)
	tn := e.newTenant()
	e.exec(`UPDATE tenants SET dunning_fee1_cents=250, dunning_fee2_cents=750, dunning_fee3_cents=1250 WHERE id=$1`, tn.id)
	id := e.invoice(tn, "issued", 5000, 10)
	entry := e.call("POST", "/api/v1/invoices/"+id+"/dunning", tn.office, "", 201)
	if entry["feeCents"] != 250.0 {
		t.Fatalf("tenant fee ignored: %v", entry)
	}
	item := dunningItem(t, e.call("GET", "/api/v1/dunning", tn.office, "", 200), id)
	if item["nextFeeCents"] != 750.0 {
		t.Fatalf("next fee: %v", item)
	}
}

func TestDunningRoles(t *testing.T) {
	e := newDunningEnv(t)
	tn := e.newTenant()
	id := e.invoice(tn, "issued", 5000, 10)
	e.call("GET", "/api/v1/dunning", tn.field, "", 403)
	e.call("GET", "/api/v1/invoices/"+id+"/dunning", tn.field, "", 403)
	e.call("POST", "/api/v1/invoices/"+id+"/dunning", tn.field, "", 403)
	e.call("POST", "/api/v1/invoices/not-a-uuid/dunning", tn.office, "", 400)
}

func TestDunningTenantIsolation(t *testing.T) {
	e := newDunningEnv(t)
	a, b := e.newTenant(), e.newTenant()
	id := e.invoice(a, "issued", 5000, 10)
	e.call("POST", "/api/v1/invoices/"+id+"/dunning", a.office, "", 201)

	if item := dunningItem(t, e.call("GET", "/api/v1/dunning", b.office, "", 200), id); item != nil {
		t.Fatalf("tenant B sees tenant A invoice: %v", item)
	}
	e.call("POST", "/api/v1/invoices/"+id+"/dunning", b.office, "", 404)
	e.call("GET", "/api/v1/invoices/"+id+"/dunning", b.office, "", 404)
	if got := dunningItem(t, e.call("GET", "/api/v1/dunning", a.office, "", 200), id); got == nil || got["level"] != 1.0 {
		t.Fatalf("tenant A lost its entry: %v", got)
	}
}
