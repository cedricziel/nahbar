package webhooks

import (
	"errors"
	"net"
	"net/netip"
	"net/url"
	"syscall"
)

var (
	// cgnat is the shared address space of carrier-grade NAT, which
	// netip.Addr.IsPrivate does not cover.
	cgnat = netip.MustParsePrefix("100.64.0.0/10")
	// thisNetwork is 0.0.0.0/8, of which only 0.0.0.0 is "unspecified".
	thisNetwork = netip.MustParsePrefix("0.0.0.0/8")
)

// ErrForbiddenAddress is returned when a target resolves to an address that
// webhooks must not reach.
var ErrForbiddenAddress = errors.New("target address is not allowed")

// ForbiddenAddress reports whether ip lies in a range an outside system must
// not make the server connect to: loopback, private, link-local, CGNAT,
// multicast, unspecified.
func ForbiddenAddress(ip net.IP) bool {
	addr, ok := netip.AddrFromSlice(ip)
	if !ok {
		return true
	}
	addr = addr.Unmap()
	return addr.IsLoopback() || addr.IsPrivate() || addr.IsLinkLocalUnicast() ||
		addr.IsLinkLocalMulticast() || addr.IsInterfaceLocalMulticast() || addr.IsMulticast() ||
		addr.IsUnspecified() || cgnat.Contains(addr) || thisNetwork.Contains(addr)
}

// ValidateURL accepts https URLs without credentials whose host is not a
// literal forbidden address. Host names are checked when connecting, see
// guardedControl. allowPrivate (tests and local development) also accepts
// http and any address.
func ValidateURL(raw string, allowPrivate bool) error {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || u.Hostname() == "" {
		return errors.New("not an absolute URL")
	}
	if u.User != nil {
		return errors.New("credentials in the URL are not allowed")
	}
	if allowPrivate {
		if u.Scheme != "https" && u.Scheme != "http" {
			return errors.New("scheme must be https")
		}
		return nil
	}
	if u.Scheme != "https" {
		return errors.New("scheme must be https")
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
