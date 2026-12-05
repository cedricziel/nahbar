// Package fieldcheck holds the formats of master data fields that the API and
// the operator command both check.
package fieldcheck

import "regexp"

var (
	Email = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)
	Zip   = regexp.MustCompile(`^\d{5}$`)
	// IK is the nine-digit Institutionskennzeichen.
	IK = regexp.MustCompile(`^\d{9}$`)
)
