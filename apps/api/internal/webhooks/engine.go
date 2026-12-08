package webhooks

import (
	"bytes"
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"matthias/api/internal/db"
)

const (
	requestTimeout = 10 * time.Second
	// responseLimit is how much of a receiver's answer is read and stored.
	responseLimit = 2048
	// FailureLimit is the number of deliveries given up on in a row after
	// which a subscription is paused.
	FailureLimit = 50

	batchSize   = 50
	parallelism = 8
	// lease hides a claimed delivery from other workers while it is being
	// sent; a worker that dies mid-send delivers it again after the lease.
	lease      = 5 * time.Minute
	userAgent  = "Nahbar-Webhooks/1"
	errorLimit = 500

	// errTextForbiddenAddress is stored instead of the dial error of a refused
	// target, which would name the address a host resolved to.
	errTextForbiddenAddress = "Zieladresse nicht erlaubt"
	// errTextPaused is the reason of deliveries that were still waiting when
	// their subscription was paused.
	errTextPaused = "Abonnement pausiert"
)

// Options configure an Engine. The zero value is the production setting.
type Options struct {
	// AllowPrivateTargets lifts the https and address checks. Tests and local
	// development only.
	AllowPrivateTargets bool
	// TLSConfig replaces the default TLS settings; tests trust their server's
	// certificate through it.
	TLSConfig *tls.Config
	// Now replaces the clock.
	Now func() time.Time
}

// Engine sends due deliveries.
type Engine struct {
	pool     *pgxpool.Pool
	client   *http.Client
	opts     Options
	builders map[string]PayloadBuilder
}

// NewEngine returns an engine that sends test events and the events of the
// change log; Register adds or replaces the builder of a source.
func NewEngine(pool *pgxpool.Pool, opts Options) *Engine {
	if opts.Now == nil {
		opts.Now = time.Now
	}
	dialer := &net.Dialer{Timeout: 5 * time.Second}
	if !opts.AllowPrivateTargets {
		dialer.Control = guardedControl
	}
	return &Engine{
		pool: pool,
		opts: opts,
		client: &http.Client{
			Timeout: requestTimeout,
			Transport: &http.Transport{
				// No proxy: it would connect on the server's behalf and skip the address check.
				Proxy:               nil,
				DialContext:         dialer.DialContext,
				TLSClientConfig:     opts.TLSConfig,
				TLSHandshakeTimeout: 5 * time.Second,
				// A tenant's batch usually targets one host: keep its connections.
				MaxIdleConns:        100,
				MaxIdleConnsPerHost: parallelism,
				IdleConnTimeout:     90 * time.Second,
				ForceAttemptHTTP2:   true,
			},
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
		builders: map[string]PayloadBuilder{
			SourceTest:         testBuilder{},
			SourceEntityChange: changeBuilder{},
			SourceAuditLog:     auditBuilder{},
		},
	}
}

// Register sets the builder for the deliveries of a source.
func (e *Engine) Register(source string, b PayloadBuilder) { e.builders[source] = b }

// Run sends due deliveries every interval until ctx ends. A round that found
// work runs again straight away, because a full batch may have left more.
func (e *Engine) Run(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		for {
			n, err := e.RunOnce(ctx)
			if err != nil {
				slog.Error("webhook delivery failed", "error", err)
			}
			if n == 0 || err != nil || ctx.Err() != nil {
				break
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// RunOnce attempts the due deliveries of every tenant that uses the webhooks
// module, in tenant id order, and returns how many it attempted. Deliveries of
// a tenant that switched the module off wait until it is on again. A tenant
// that fails is logged and does not hold back the others; the returned error
// joins all failures.
func (e *Engine) RunOnce(ctx context.Context) (int, error) {
	rows, err := e.pool.Query(ctx, `
		SELECT due::text FROM webhook_tenants_with_due_deliveries() due
		JOIN tenants t ON t.id = due WHERE NOT 'webhooks' = ANY(t.disabled_modules)`)
	if err != nil {
		return 0, err
	}
	tenants, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return 0, err
	}
	slices.Sort(tenants)
	total := 0
	var errs []error
	for _, id := range tenants {
		n, err := e.RunTenant(ctx, id)
		total += n
		if err != nil {
			slog.Error("webhook delivery failed", "tenant", id, "error", err)
			errs = append(errs, fmt.Errorf("tenant %s: %w", id, err))
		}
		if ctx.Err() != nil {
			break
		}
	}
	return total, errors.Join(errs...)
}

// RunTenant attempts up to one batch of the tenant's due deliveries and
// returns how many it attempted.
func (e *Engine) RunTenant(ctx context.Context, tenantID string) (int, error) {
	claimed, finished, err := e.claim(ctx, tenantID)
	if err != nil {
		return 0, err
	}
	outcomes := e.sendAll(ctx, claimed)
	return len(claimed), e.record(ctx, tenantID, append(finished, outcomes...))
}

// outcome is the result of one attempt, or of a delivery that cannot be sent.
type outcome struct {
	id, subscriptionID string
	attempts           int // attempts made including this one, as counted by claim
	at                 time.Time
	statusCode         *int
	response, errText  string
	ok                 bool
	// unsendable ends the delivery without a retry for a reason on our side;
	// it does not count toward pausing the subscription.
	unsendable bool
}

type claimedDelivery struct {
	Delivery
	payload Payload
}

// withTenant runs fn in a transaction with the tenant context set.
func (e *Engine) withTenant(ctx context.Context, tenantID string, fn func(pgx.Tx) error) error {
	return pgx.BeginFunc(ctx, e.pool, func(tx pgx.Tx) error {
		if err := db.WithActor(ctx, tx, db.Actor{TenantID: tenantID, Channel: "system", Job: "Webhook-Zustellung"}); err != nil {
			return err
		}
		return fn(tx)
	})
}

// claim locks a batch of due deliveries with FOR UPDATE SKIP LOCKED, counts
// the attempt and pushes the next one behind the lease, so no other worker
// sends them while this one holds them. Counting up front means a worker that
// dies mid-send still uses up an attempt, and the delivery reaches its limit.
// The returned deliveries carry the new count. Deliveries whose payload cannot
// be built are returned as finished outcomes.
func (e *Engine) claim(ctx context.Context, tenantID string) (claimed []claimedDelivery, finished []outcome, err error) {
	now := e.opts.Now()
	err = e.withTenant(ctx, tenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			WITH due AS (
				SELECT id FROM webhook_deliveries
				WHERE tenant_id=$1 AND status='pending' AND next_attempt_at <= $2
				ORDER BY next_attempt_at, created_at
				LIMIT $3
				FOR UPDATE SKIP LOCKED)
			UPDATE webhook_deliveries d SET next_attempt_at=$4, attempts=d.attempts+1
			FROM due, webhook_subscriptions s
			WHERE d.id=due.id AND s.tenant_id=d.tenant_id AND s.id=d.subscription_id AND s.active
			RETURNING d.id::text, d.tenant_id::text, d.subscription_id::text, d.source, d.source_seq,
			          d.event_type, d.created_at, d.attempts, s.url, s.secret`,
			tenantID, now, batchSize, now.Add(lease))
		if err != nil {
			return err
		}
		deliveries, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (Delivery, error) {
			var d Delivery
			err := row.Scan(&d.ID, &d.TenantID, &d.SubscriptionID, &d.Source, &d.SourceSeq,
				&d.EventType, &d.CreatedAt, &d.Attempts, &d.URL, &d.Secret)
			return d, err
		})
		if err != nil {
			return err
		}
		for _, d := range deliveries {
			builder := e.builders[d.Source]
			if builder == nil {
				finished = append(finished, giveUp(d, e.opts.Now(), errNoBuilder))
				continue
			}
			payload, err := builder.Build(ctx, tx, d)
			if err != nil {
				finished = append(finished, giveUp(d, e.opts.Now(), fmt.Errorf("payload: %w", err)))
				continue
			}
			claimed = append(claimed, claimedDelivery{d, payload})
		}
		return nil
	})
	return claimed, finished, err
}

func giveUp(d Delivery, at time.Time, err error) outcome {
	return outcome{id: d.ID, subscriptionID: d.SubscriptionID, attempts: d.Attempts, at: at,
		errText: truncate(err.Error(), errorLimit), unsendable: true}
}

func (e *Engine) sendAll(ctx context.Context, claimed []claimedDelivery) []outcome {
	out := make([]outcome, len(claimed))
	sem := make(chan struct{}, parallelism)
	var wg sync.WaitGroup
	for i, c := range claimed {
		wg.Add(1)
		sem <- struct{}{}
		go func() {
			defer wg.Done()
			defer func() { <-sem }()
			out[i] = e.send(ctx, c)
		}()
	}
	wg.Wait()
	return out
}

// send makes one attempt: a signed POST that counts as delivered on 2xx.
func (e *Engine) send(ctx context.Context, c claimedDelivery) outcome {
	at := e.opts.Now()
	o := outcome{id: c.ID, subscriptionID: c.SubscriptionID, attempts: c.Attempts, at: at}
	fail := func(err error) outcome {
		if errors.Is(err, ErrForbiddenAddress) {
			o.errText = errTextForbiddenAddress
		} else {
			o.errText = truncate(err.Error(), errorLimit)
		}
		return o
	}
	if err := ValidateURL(c.URL, e.opts.AllowPrivateTargets); err != nil {
		return fail(err)
	}
	timestamp := at.Unix()
	signature, err := Sign(c.Secret, c.payload.EventID, timestamp, c.payload.Body)
	if err != nil {
		return fail(err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.URL, bytes.NewReader(c.payload.Body))
	if err != nil {
		return fail(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("webhook-id", c.payload.EventID)
	req.Header.Set("webhook-timestamp", strconv.FormatInt(timestamp, 10))
	req.Header.Set("webhook-signature", signature)
	resp, err := e.client.Do(req)
	if err != nil {
		return fail(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, responseLimit))
	o.statusCode = &resp.StatusCode
	o.response = truncate(string(body), responseLimit)
	o.ok = resp.StatusCode >= 200 && resp.StatusCode < 300
	return o
}

// record stores each outcome in its own transaction, so a failure costs one
// delivery its state, not the whole batch: that delivery stays claimed and is
// sent again after the lease. The returned error joins the failures.
func (e *Engine) record(ctx context.Context, tenantID string, outcomes []outcome) error {
	var errs []error
	for _, o := range outcomes {
		err := e.withTenant(ctx, tenantID, func(tx pgx.Tx) error {
			return recordOutcome(ctx, tx, tenantID, o)
		})
		if err != nil {
			errs = append(errs, fmt.Errorf("delivery %s: %w", o.id, err))
		}
	}
	return errors.Join(errs...)
}

func recordOutcome(ctx context.Context, tx pgx.Tx, tenantID string, o outcome) error {
	status, next, errText := "succeeded", o.at, o.errText
	// givenUp marks a delivery that used all its attempts, which counts toward
	// pausing the subscription.
	givenUp := false
	switch {
	case o.ok:
		errText = ""
	case o.unsendable:
		status = "failed"
	default:
		delay, retry := RetryDelay(o.attempts)
		if !retry {
			status, givenUp = "failed", true
			break
		}
		paused, err := subscriptionPaused(ctx, tx, tenantID, o.subscriptionID)
		if err != nil {
			return err
		}
		if paused {
			status, errText = "failed", errTextPaused
		} else {
			status, next = "pending", o.at.Add(delay)
		}
	}
	if _, err := tx.Exec(ctx, `
		UPDATE webhook_deliveries
		SET status=$3, attempts=$4, next_attempt_at=$5, last_attempt_at=$6,
		    last_status_code=$7, last_response=NULLIF($8,''), last_error=NULLIF($9,''), updated_at=$6
		WHERE tenant_id=$1 AND id=$2`,
		tenantID, o.id, status, o.attempts, next, o.at, o.statusCode, o.response, errText); err != nil {
		return err
	}
	switch {
	case o.ok:
		_, err := tx.Exec(ctx, `UPDATE webhook_subscriptions SET consecutive_failures=0, updated_at=$3
			WHERE tenant_id=$1 AND id=$2 AND consecutive_failures > 0`, tenantID, o.subscriptionID, o.at)
		return err
	case givenUp:
		var active bool
		err := tx.QueryRow(ctx, `UPDATE webhook_subscriptions
			SET consecutive_failures=consecutive_failures+1,
			    active=active AND consecutive_failures+1 < $3, updated_at=$4
			WHERE tenant_id=$1 AND id=$2 RETURNING active`,
			tenantID, o.subscriptionID, FailureLimit, o.at).Scan(&active)
		if err != nil || active {
			return err
		}
		return FailPendingDeliveries(ctx, tx, tenantID, o.subscriptionID, o.at)
	}
	return nil
}

// subscriptionPaused reads the flag with a share lock, so a concurrent pause
// either shows here or waits and then fails this delivery with the others.
func subscriptionPaused(ctx context.Context, tx pgx.Tx, tenantID, subscriptionID string) (bool, error) {
	var active bool
	err := tx.QueryRow(ctx, `SELECT active FROM webhook_subscriptions WHERE tenant_id=$1 AND id=$2 FOR SHARE`,
		tenantID, subscriptionID).Scan(&active)
	if err != nil {
		return false, err
	}
	return !active, nil
}

// Execer is what FailPendingDeliveries needs from a transaction.
type Execer interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

// FailPendingDeliveries ends the pending deliveries of a subscription that was
// paused, so nothing is sent after the resume that the receiver did not expect;
// they can be sent again by hand. It runs in a transaction with the tenant
// context set.
func FailPendingDeliveries(ctx context.Context, tx Execer, tenantID, subscriptionID string, at time.Time) error {
	_, err := tx.Exec(ctx, `UPDATE webhook_deliveries
		SET status='failed', last_error=$4, updated_at=$3
		WHERE tenant_id=$1 AND subscription_id=$2 AND status='pending'`,
		tenantID, subscriptionID, at, errTextPaused)
	return err
}

// truncate cuts s to at most n bytes and drops what Postgres text cannot hold:
// a cut-off rune and NUL bytes.
func truncate(s string, n int) string {
	if len(s) > n {
		s = s[:n]
	}
	return strings.ReplaceAll(strings.ToValidUTF8(s, ""), "\x00", "")
}
