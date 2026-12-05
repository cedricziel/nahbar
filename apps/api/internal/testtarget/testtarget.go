// Package testtarget keeps the black-box suites off shared instances. They
// create records in the demo tenant, so they may only run against a
// throwaway API on this machine, as the verify skill and CI start one.
package testtarget

import (
	"fmt"
	"net"
	"net/url"
	"strings"
)

// Local returns raw without a trailing slash if it is an http(s) URL on a
// loopback address, and an error otherwise.
func Local(raw string) (string, error) {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return "", fmt.Errorf("%q is not an http(s) URL", raw)
	}
	host := u.Hostname()
	if ip := net.ParseIP(host); !strings.EqualFold(host, "localhost") && (ip == nil || !ip.IsLoopback()) {
		return "", fmt.Errorf("%s is not a local throwaway instance; these suites write test data into the demo tenant", host)
	}
	return strings.TrimRight(raw, "/"), nil
}
