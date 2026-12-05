package api

import (
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/net/idna"
)

// Limits on what an unauthenticated registration may store.
const (
	maxRegistrationBody = 16 << 10
	maxClientNameLen    = 100
	maxURILen           = 512
	maxRedirectURIs     = 5
)

// registrationRequest holds the RFC 7591 fields Nahbar acts on. Others, such
// as logo_uri or contacts, are ignored: the consent page never loads remote
// images and nothing else needs them.
type registrationRequest struct {
	ClientName              string   `json:"client_name"`
	RedirectURIs            []string `json:"redirect_uris"`
	TokenEndpointAuthMethod string   `json:"token_endpoint_auth_method"`
	GrantTypes              []string `json:"grant_types"`
	ResponseTypes           []string `json:"response_types"`
	ClientURI               string   `json:"client_uri"`
}

// registerClient implements RFC 7591 for public clients. It is open by design
// (MCP clients cannot be known in advance), so it stores only bounded,
// self-declared metadata and is rate-limited per client address (an IPv6
// address counts as its /64) and across all addresses. The retention job
// removes clients that nobody used within a day.
func (s *Server) registerClient(w http.ResponseWriter, r *http.Request) {
	if ok, retry := s.registerLimiter.Allow("register:" + rateLimitKey(s.clientIP(r))); !ok {
		failRateLimited(w, retry, "rate limit exceeded")
		return
	}
	if ok, retry := s.registerAllLimiter.Allow("register"); !ok {
		failRateLimited(w, retry, "rate limit exceeded")
		return
	}
	var req registrationRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxRegistrationBody)).Decode(&req); err != nil {
		oauthError(w, http.StatusBadRequest, "invalid_client_metadata", "the body must be a JSON object of at most 16 KiB")
		return
	}
	redirects, err := validateRedirectURIs(req.RedirectURIs)
	if err != nil {
		oauthError(w, http.StatusBadRequest, "invalid_redirect_uri", err.Error())
		return
	}
	name, grantTypes, err := validateClientMetadata(req, redirects[0])
	if err != nil {
		oauthError(w, http.StatusBadRequest, "invalid_client_metadata", err.Error())
		return
	}

	var clientID string
	if err := s.db.QueryRow(r.Context(), `
		INSERT INTO oauth_clients (client_name, redirect_uris, client_uri, grant_types)
		VALUES ($1,$2,NULLIF($3,''),$4) RETURNING id::text`,
		name, redirects, req.ClientURI, grantTypes).Scan(&clientID); err != nil {
		oauthError(w, http.StatusInternalServerError, "server_error", "could not register the client")
		return
	}
	oauthJSON(w, http.StatusCreated, map[string]any{
		"client_id":                  clientID,
		"client_name":                name,
		"redirect_uris":              redirects,
		"grant_types":                grantTypes,
		"response_types":             []string{"code"},
		"token_endpoint_auth_method": "none",
	})
}

// validateClientMetadata checks everything except the redirect URIs and
// returns the display name and the grant types to register.
func validateClientMetadata(req registrationRequest, firstRedirect string) (name string, grantTypes []string, err error) {
	if method := req.TokenEndpointAuthMethod; method != "" && method != "none" {
		return "", nil, errors.New("only public clients are supported: token_endpoint_auth_method must be none")
	}
	// RFC 7591 defaults an omitted grant_types to authorization_code alone.
	// Nahbar defaults to both: claude.ai registers both, and a client that
	// stays silent about it should not need a new login every hour.
	supported := []string{"authorization_code", "refresh_token"}
	grantTypes = supported
	if len(req.GrantTypes) > 0 {
		grantTypes = req.GrantTypes
		if !slices.Contains(grantTypes, "authorization_code") {
			return "", nil, errors.New("grant_types must include authorization_code")
		}
		for _, g := range grantTypes {
			if !slices.Contains(supported, g) {
				return "", nil, errors.New("unsupported grant type " + g)
			}
		}
	}
	if len(req.ResponseTypes) > 0 && (len(req.ResponseTypes) != 1 || req.ResponseTypes[0] != "code") {
		return "", nil, errors.New("response_types must be [\"code\"]")
	}
	if req.ClientURI != "" {
		if err := validateClientURI(req.ClientURI); err != nil {
			return "", nil, err
		}
	}
	name = strings.TrimSpace(req.ClientName)
	if name == "" {
		u, _ := url.Parse(firstRedirect)
		name = u.Hostname()
	}
	if utf8.RuneCountInString(name) > maxClientNameLen {
		return "", nil, errors.New("client_name is longer than 100 characters")
	}
	// The name is shown on the consent page as the one thing a user reads, so
	// nothing that renders as nothing or reorders text may pass: that rules out
	// control, format (bidi overrides, zero-width), private-use and separator
	// characters. Everything printable, in any script, stays.
	if !utf8.ValidString(name) || strings.ContainsFunc(name, func(r rune) bool { return !unicode.IsPrint(r) }) {
		return "", nil, errors.New("client_name contains characters that do not print, such as control or direction marks")
	}
	return name, grantTypes, nil
}

func validateRedirectURIs(uris []string) ([]string, error) {
	if len(uris) == 0 {
		return nil, errors.New("redirect_uris is required")
	}
	if len(uris) > maxRedirectURIs {
		return nil, errors.New("at most 5 redirect URIs are allowed")
	}
	out := make([]string, 0, len(uris))
	for _, raw := range uris {
		normalized, err := validateRedirectURI(raw)
		if err != nil {
			return nil, err
		}
		if !slices.Contains(out, normalized) {
			out = append(out, normalized)
		}
	}
	return out, nil
}

// validateRedirectURI accepts https URIs and, for native clients, http URIs on
// a loopback host with any port (RFC 8252). It refuses fragments, credentials
// and every other scheme. It returns the URI with its host in ASCII (punycode
// for internationalized names), which is the form stored, matched and shown:
// a consent page must not display a Cyrillic "а" as a Latin one.
func validateRedirectURI(raw string) (string, error) {
	if raw == "" || len(raw) > maxURILen {
		return "", errors.New("a redirect URI is empty or longer than 512 characters")
	}
	if strings.ContainsFunc(raw, func(r rune) bool { return unicode.IsControl(r) || unicode.IsSpace(r) || r == '\\' }) {
		return "", errors.New("a redirect URI contains whitespace, control characters or a backslash")
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || u.Hostname() == "" || u.Opaque != "" {
		return "", errors.New("a redirect URI is not an absolute URI")
	}
	if u.User != nil {
		return "", errors.New("a redirect URI must not contain credentials")
	}
	if u.Fragment != "" || strings.Contains(raw, "#") {
		return "", errors.New("a redirect URI must not contain a fragment")
	}
	host, err := asciiHost(u.Hostname())
	if err != nil {
		return "", err
	}
	if !(u.Scheme == "https" || u.Scheme == "http" && isLoopbackHost(host)) {
		return "", errors.New("a redirect URI must use https, or http on 127.0.0.1, localhost or [::1]")
	}
	authority := host
	if strings.Contains(host, ":") {
		authority = "[" + host + "]"
	}
	if port := u.Port(); port != "" {
		authority += ":" + port
	}
	rest := raw[strings.Index(raw, "//")+2+len(u.Host):]
	return u.Scheme + "://" + authority + rest, nil
}

// hostProfile is IDNA for lookups plus the DNS length limits.
var hostProfile = idna.New(idna.MapForLookup(), idna.BidiRule(), idna.StrictDomainName(true), idna.VerifyDNSLength(true))

// asciiHost turns a redirect host into its canonical ASCII form: a lower-case
// IP literal or a DNS name whose labels are letters, digits and hyphens.
// Anything else (separators, quotes, angle brackets, invisible or direction
// characters, a trailing dot, a numeric top-level label) is refused.
func asciiHost(host string) (string, error) {
	errBadHost := errors.New("a redirect URI has a host that is not a valid DNS name or IP address")
	if ip := net.ParseIP(host); ip != nil {
		return ip.String(), nil
	}
	if strings.HasSuffix(host, ".") || strings.ContainsFunc(host, func(r rune) bool {
		return r != '.' && r != '-' && !unicode.IsLetter(r) && !unicode.IsDigit(r) && !unicode.IsMark(r)
	}) {
		return "", errBadHost
	}
	ascii, err := hostProfile.ToASCII(host)
	if err != nil || ascii == "" {
		return "", errBadHost
	}
	last := ascii[strings.LastIndex(ascii, ".")+1:]
	if strings.Trim(last, "0123456789") == "" {
		return "", errBadHost
	}
	return ascii, nil
}

func isLoopbackHost(host string) bool {
	return host == "127.0.0.1" || host == "localhost" || host == "::1"
}

func validateClientURI(raw string) error {
	u, err := url.Parse(raw)
	if err != nil || len(raw) > maxURILen || u.Scheme != "https" || u.Host == "" || u.User != nil {
		return errors.New("client_uri must be an https URL of at most 512 characters")
	}
	return nil
}

// rateLimitKey is the budget an address draws on: itself for IPv4, its /64 for
// IPv6, because one customer controls a whole /64 and could otherwise spread
// registrations over billions of addresses.
func rateLimitKey(addr netip.Addr) string {
	if addr.Is6() && !addr.Is4In6() {
		if prefix, err := addr.Prefix(64); err == nil {
			return prefix.String()
		}
	}
	return addr.String()
}
