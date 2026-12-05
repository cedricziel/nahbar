package api

import (
	"bytes"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5"
)

const maxIdempotencyKeyLen = 128

// idempotent makes a mutation safe to retry. With an Idempotency-Key header the
// first successful answer is stored per tenant and user; a retry with the same
// key replays that answer without running the handler again. Without the
// header the handler runs as usual.
func (s *Server) idempotent(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		key := strings.TrimSpace(r.Header.Get("Idempotency-Key"))
		if key == "" {
			next(w, r)
			return
		}
		if len(key) > maxIdempotencyKeyLen {
			fail(w, http.StatusBadRequest, "idempotency key is too long")
			return
		}
		c := claimsFrom(r.Context())
		q := s.q(r)
		// Concurrent retries wait here until the first request committed.
		if _, err := q.Exec(r.Context(), `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`,
			c.TenantID+"|"+c.UserID+"|"+key); err != nil {
			fail(w, http.StatusInternalServerError, "could not check the idempotency key")
			return
		}

		var path, response string
		var status int
		err := q.QueryRow(r.Context(), `
			SELECT path, status, response::text FROM idempotency_keys
			WHERE tenant_id=$1 AND user_id=$2 AND key=$3`, c.TenantID, c.UserID, key).
			Scan(&path, &status, &response)
		switch {
		case err == nil && path != r.URL.Path:
			fail(w, http.StatusUnprocessableEntity, "idempotency key was used for a different request")
		case err == nil:
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.Header().Set("Idempotent-Replayed", "true")
			markReplayed(r.Context())
			w.WriteHeader(status)
			_, _ = w.Write([]byte(response))
		case err != pgx.ErrNoRows:
			fail(w, http.StatusInternalServerError, "could not check the idempotency key")
		default:
			s.runAndRemember(w, r, next, key)
		}
	}
}

func (s *Server) runAndRemember(w http.ResponseWriter, r *http.Request, next http.HandlerFunc, key string) {
	rec := &capturedResponse{header: http.Header{}, status: http.StatusOK}
	next(rec, r)
	if rec.status >= 200 && rec.status < 300 {
		c := claimsFrom(r.Context())
		_, _ = s.q(r).Exec(r.Context(), `
			INSERT INTO idempotency_keys (tenant_id, user_id, key, path, status, response)
			VALUES ($1,$2,$3,$4,$5,$6::jsonb) ON CONFLICT DO NOTHING`,
			c.TenantID, c.UserID, key, r.URL.Path, rec.status, rec.body.String())
	}
	for name, values := range rec.header {
		w.Header()[name] = values
	}
	w.WriteHeader(rec.status)
	_, _ = w.Write(rec.body.Bytes())
}

// capturedResponse buffers a handler's answer so it can be stored before it is
// sent.
type capturedResponse struct {
	header http.Header
	status int
	body   bytes.Buffer
}

func (c *capturedResponse) Header() http.Header         { return c.header }
func (c *capturedResponse) WriteHeader(status int)      { c.status = status }
func (c *capturedResponse) Write(p []byte) (int, error) { return c.body.Write(p) }
