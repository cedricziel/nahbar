package api

import (
	"context"
	"fmt"
	"log/slog"
	"math"
	"net"
	"net/http"
	"net/netip"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
)

// clientAddr makes r.RemoteAddr (used by the request logger) the address the
// allow-list sees: the CLIENT_IP_HEADER value when configured and valid.
// chi's RealIP is not used because it trusts True-Client-IP and
// X-Forwarded-For from any client.
func (s *Server) clientAddr(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if s.cfg.ClientIPHeader != "" {
			if addr := s.clientIP(r); addr.IsValid() {
				r.RemoteAddr = addr.String()
			}
		}
		next.ServeHTTP(w, r)
	})
}

// clientIP returns the address the allow-list is checked against: the header
// named by CLIENT_IP_HEADER (last entry, as appended by the nearest trusted
// proxy) or, without one, the TCP peer. The zero Addr means "unknown".
func (s *Server) clientIP(r *http.Request) netip.Addr {
	raw := r.RemoteAddr
	if h := s.cfg.ClientIPHeader; h != "" {
		raw = r.Header.Get(h)
		if i := strings.LastIndex(raw, ","); i >= 0 {
			raw = raw[i+1:]
		}
	}
	raw = strings.TrimSpace(raw)
	if host, _, err := net.SplitHostPort(raw); err == nil {
		raw = host
	}
	addr, err := netip.ParseAddr(raw)
	if err != nil {
		return netip.Addr{}
	}
	return addr.Unmap()
}

// parseAllowedCIDRs validates user input and returns canonical prefixes; a bare
// address becomes a /32 or /128. Blank entries are skipped.
func parseAllowedCIDRs(in []string) ([]string, error) {
	out := make([]string, 0, len(in))
	for _, raw := range in {
		raw = strings.TrimSpace(raw)
		if raw == "" {
			continue
		}
		prefix, err := netip.ParsePrefix(raw)
		if err != nil {
			addr, addrErr := netip.ParseAddr(raw)
			if addrErr != nil {
				return nil, fmt.Errorf("invalid IP address or CIDR %q", raw)
			}
			prefix = netip.PrefixFrom(addr, addr.BitLen())
		}
		out = append(out, unmapPrefix(prefix).Masked().String())
	}
	return out, nil
}

// unmapPrefix rewrites an IPv4-mapped IPv6 prefix (::ffff:a.b.c.d/96..128) as
// the equivalent IPv4 prefix, because request addresses are matched unmapped.
func unmapPrefix(p netip.Prefix) netip.Prefix {
	if !p.Addr().Is4In6() || p.Bits() < 96 {
		return p
	}
	return netip.PrefixFrom(p.Addr().Unmap(), p.Bits()-96)
}

// ipAllowed reports whether addr may use a key with the given allow-list.
// An empty list allows everything; an unknown address never matches a list.
func ipAllowed(cidrs []string, addr netip.Addr) bool {
	if len(cidrs) == 0 {
		return true
	}
	if !addr.IsValid() {
		return false
	}
	addr = addr.Unmap()
	for _, c := range cidrs {
		if prefix, err := netip.ParsePrefix(c); err == nil && prefix.Contains(addr) {
			return true
		}
	}
	return false
}

// guardAPIKey enforces the allow-list, then the rate limit, for a resolved
// key. It answers the request itself and returns false when access is denied.
// The address check comes first so a stranger cannot drain a key's budget.
func (s *Server) guardAPIKey(w http.ResponseWriter, r *http.Request, keyID string, cidrs []string) bool {
	if addr := s.clientIP(r); !ipAllowed(cidrs, addr) {
		slog.Warn("api key rejected: address not allowed", "keyId", keyID, "addr", addr.String())
		fail(w, http.StatusForbidden, "address not allowed for this API key")
		return false
	}
	if ok, retry := s.limiter.Allow(keyID); !ok {
		w.Header().Set("Retry-After", strconv.Itoa(int(math.Ceil(retry.Seconds()))))
		fail(w, http.StatusTooManyRequests, "rate limit exceeded")
		return false
	}
	return true
}

// touchAPIKey records when a key last authenticated, at most once a minute per
// key. It runs in its own transaction so a failure never fails the request.
func (s *Server) touchAPIKey(ctx context.Context, tenantID, keyID string) {
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT set_config('app.tenant_id', $1, true)`, tenantID); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
			UPDATE api_keys SET last_used_at = now()
			WHERE id = $1 AND (last_used_at IS NULL OR last_used_at < now() - interval '1 minute')`, keyID)
		return err
	})
	if err != nil {
		slog.Warn("could not record api key use", "keyId", keyID, "error", err)
	}
}
