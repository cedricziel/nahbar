// Package postcode answers which places a German postal code belongs to,
// from a list embedded in the binary. Nothing is asked of an outside service.
//
// plz.tsv is written by scripts/update-plz.sh from the GeoNames postal code
// list for Germany (CC BY 4.0). Lines starting with # describe the source.
package postcode

import (
	_ "embed"
	"strings"
	"sync"
)

//go:embed plz.tsv
var list string

type table struct {
	places map[string][]string
	source string
}

var load = sync.OnceValue(func() *table {
	t := &table{places: map[string][]string{}}
	var source []string
	for line := range strings.Lines(list) {
		line = strings.TrimRight(line, "\r\n")
		switch {
		case line == "":
		case strings.HasPrefix(line, "#"):
			if text := strings.TrimSpace(strings.TrimPrefix(line, "#")); strings.HasPrefix(text, "Quelle:") ||
				strings.HasPrefix(text, "Lizenz:") || strings.HasPrefix(text, "Abruf:") {
				source = append(source, text)
			}
		default:
			fields := strings.Split(line, "\t")
			t.places[fields[0]] = fields[1:]
		}
	}
	t.source = strings.Join(source, "; ")
	return t
})

// Lookup returns the places of a five-digit postal code in alphabetical
// order, or nil when the code is unknown. The caller must not change the slice.
func Lookup(plz string) []string {
	if !Valid(plz) {
		return nil
	}
	return load().places[plz]
}

// Valid reports whether plz is five ASCII digits.
func Valid(plz string) bool {
	if len(plz) != 5 {
		return false
	}
	for i := range len(plz) {
		if plz[i] < '0' || plz[i] > '9' {
			return false
		}
	}
	return true
}

// Count is the number of postal codes in the list.
func Count() int { return len(load().places) }

// Source names where the list comes from, its license and when it was fetched.
func Source() string { return load().source }
