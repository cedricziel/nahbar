package api

import "os"

// serverZoneName is the IANA name of the server's time zone for SQL
// AT TIME ZONE, taken from TZ like time.Local is. It is "UTC" when TZ is unset.
func serverZoneName() string {
	if zone := os.Getenv("TZ"); zone != "" {
		return zone
	}
	return "UTC"
}
