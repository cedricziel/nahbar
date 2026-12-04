package webhooks

import (
	"errors"
	"net"
	"net/netip"
	"net/url"
	"strings"
	"syscall"
)

// reserved lists the ranges that are global unicast to the standard library
// but not public: shared address space, IPv4 special-purpose blocks, and the
// IPv6 blocks that embed an IPv4 address and so could reach an internal one.
var reserved = func() []netip.Prefix {
	var out []netip.Prefix
	for _, p := range []string{
		"0.0.0.0/8",      // this network
		"100.64.0.0/10",  // carrier-grade NAT
		"192.0.0.0/24",   // IETF protocol assignments
		"198.18.0.0/15",  // benchmarking
		"240.0.0.0/4",    // reserved, includes the broadcast address
		"::/96",          // IPv4-compatible
		"64:ff9b::/96",   // NAT64
		"64:ff9b:1::/48", // local-use NAT64
		"2002::/16",      // 6to4
		"2001::/32",      // Teredo
		"fec0::/10",      // deprecated site-local
	} {
		out = append(out, netip.MustParsePrefix(p))
	}
	return out
}()

// ErrForbiddenAddress is returned when a target resolves to an address that
// webhooks must not reach.
var ErrForbiddenAddress = errors.New("target address is not allowed")

// ForbiddenAddress reports whether ip lies in a range an outside system must
// not make the server connect to: anything but global unicast, private
// ranges, and the reserved ranges.
func ForbiddenAddress(ip net.IP) bool {
	addr, ok := netip.AddrFromSlice(ip)
	if !ok {
		return true
	}
	addr = addr.Unmap()
	if !addr.IsGlobalUnicast() || addr.IsPrivate() {
		return true
	}
	for _, p := range reserved {
		if p.Contains(addr) {
			return true
		}
	}
	return false
}

// localName reports whether host is a name that only ever refers to the local
// machine or a private network: localhost, *.localhost and *.internal.
func localName(host string) bool {
	host = strings.TrimSuffix(strings.ToLower(host), ".")
	for _, zone := range []string{"localhost", "internal"} {
		if host == zone || strings.HasSuffix(host, "."+zone) {
			return true
		}
	}
	return false
}

// ValidateURL accepts https URLs without credentials whose host is neither a
// local name nor a literal forbidden address. Other host names are checked
// when connecting, see guardedControl. allowPrivate (tests and local
// development) also accepts http and any address.
func ValidateURL(raw string, allowPrivate bool) error {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || u.Hostname() == "" {
		return errors.New("not an absolute URL")
	}
	if u.User != nil {
		return errors.New("credentials in the URL are not allowed")
	}
	if u.Scheme != "https" && !(allowPrivate && u.Scheme == "http") {
		return errors.New("scheme must be https")
	}
	if allowPrivate {
		return nil
	}
	if localName(u.Hostname()) {
		return ErrForbiddenAddress
	}
	if ip := net.ParseIP(u.Hostname()); ip != nil && ForbiddenAddress(ip) {
		return ErrForbiddenAddress
	}
	return nil
}

// guardedControl is the net.Dialer Control hook: it runs for every address a
// host name resolves to, right before the connection is made, so DNS answers
// cannot smuggle in an internal address.
func guardedControl(_, address string, _ syscall.RawConn) error {
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		return err
	}
	if ip := net.ParseIP(host); ip == nil || ForbiddenAddress(ip) {
		return ErrForbiddenAddress
	}
	return nil
}
