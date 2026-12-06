// Package zone is the one place the service's time zone comes from: the TZ
// environment variable. Go code uses time.Local, SQL uses Name() in
// AT TIME ZONE, and Apply makes sure the two agree.
package zone

import (
	"fmt"
	"os"
	"strings"
	"time"
	_ "time/tzdata" // the zone must resolve on hosts without zoneinfo.
)

// Name is the IANA name in TZ, UTC when TZ is unset or empty. A leading colon
// is dropped as the Go runtime does.
func Name() string {
	if name := strings.TrimPrefix(os.Getenv("TZ"), ":"); name != "" {
		return name
	}
	return "UTC"
}

// Apply sets time.Local to Name(), so an unset TZ means UTC instead of the
// host's /etc/localtime, and rejects a zone that does not resolve. Name() goes
// into SQL text, which is safe only for a name that passed here.
func Apply() error {
	loc, err := time.LoadLocation(Name())
	if err != nil {
		return fmt.Errorf("TZ=%q is not an IANA time zone name such as Europe/Berlin or UTC: %w", os.Getenv("TZ"), err)
	}
	time.Local = loc
	return nil
}
