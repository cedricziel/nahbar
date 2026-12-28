package addressbook

import (
	"context"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"

	"matthias/api/internal/postcode"
	"matthias/api/internal/travel"
)

// Status says whether the position of an address is known and, if not, why.
type Status string

const (
	// Open means not looked up: there is no address, or the register is empty.
	Open      Status = "open"
	Found     Status = "found"
	Manual    Status = "manual"
	NotFound  Status = "not_found"
	Ambiguous Status = "ambiguous"
	Outside   Status = "outside"
)

// Known reports whether the position may be used for a distance.
func (s Status) Known() bool { return s == Found || s == Manual }

type Address struct{ Street, Zip, City string }

// Position is the outcome of a lookup; Point is set only for a known status.
type Position struct {
	travel.Point
	Status Status
}

type Querier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// Entries of one address closer together than this count as the same house.
const sameHouseKm = 0.1

// Loaded reports whether there is a register to look addresses up in.
func Loaded(ctx context.Context, q Querier) (loaded bool, err error) {
	err = q.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM address_register_state)`).Scan(&loaded)
	return loaded, err
}

// Find looks the address up. A house number the register does not know is not
// replaced by a neighbour, and of several places none is chosen.
func Find(ctx context.Context, q Querier, a Address) (Position, error) {
	if strings.TrimSpace(a.Street) == "" {
		return Position{Status: Open}, nil
	}
	if loaded, err := Loaded(ctx, q); err != nil || !loaded {
		return Position{Status: Open}, err
	}
	zip := strings.TrimSpace(a.Zip)
	if zip != "" && !zipInNRW(zip) {
		return Position{Status: Outside}, nil
	}
	places := placeKeys(zip, a.City)
	if len(places) == 0 {
		return Position{Status: NotFound}, nil
	}
	var known bool
	if err := q.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM address_register_streets WHERE place_key = ANY($1))`, places).
		Scan(&known); err != nil {
		return Position{}, err
	}
	if !known {
		return Position{Status: Outside}, nil
	}
	street, house, ok := splitHouse(a.Street)
	if !ok {
		return Position{Status: NotFound}, nil
	}
	rows, err := q.Query(ctx, `SELECT houses FROM address_register_streets WHERE place_key = ANY($1) AND street_key = $2`,
		places, streetKey(street))
	if err != nil {
		return Position{}, err
	}
	lists, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return Position{}, err
	}
	return pick(lists, house), nil
}

func pick(lists []string, house string) Position {
	var first travel.Point
	for _, list := range lists {
		for entry := range strings.SplitSeq(list, ";") {
			number, at, _ := strings.Cut(entry, ":")
			if number != house {
				continue
			}
			latText, lngText, _ := strings.Cut(at, ",")
			lat, latErr := strconv.ParseFloat(latText, 64)
			lng, lngErr := strconv.ParseFloat(lngText, 64)
			p := travel.Point{Lat: lat, Lng: lng}
			if latErr != nil || lngErr != nil || !p.Valid() {
				continue
			}
			if !first.Valid() {
				first = p
			} else if first.DistanceKm(p) > sameHouseKm {
				return Position{Status: Ambiguous}
			}
		}
	}
	if !first.Valid() {
		return Position{Status: NotFound}
	}
	return Position{Point: first, Status: Found}
}

// placeKeys names the municipalities the address may lie in: the place as
// written and the places of the postal code, which cover districts.
func placeKeys(zip, city string) []string {
	var keys []string
	for _, place := range append([]string{city}, postcode.Lookup(zip)...) {
		if key := placeKey(place); key != "" {
			keys = append(keys, key)
		}
	}
	return keys
}

// zipInNRW reports whether the postal region reaches into North
// Rhine-Westphalia. Without this check "06108 Halle" would be searched in the
// Westphalian Halle.
func zipInNRW(zip string) bool {
	if !postcode.Valid(zip) {
		return false
	}
	switch zip[:2] {
	case "32", "33", "34", "37", "40", "41", "42", "44", "45", "46", "47", "48", "49",
		"50", "51", "52", "53", "57", "58", "59":
		return true
	}
	return false
}
