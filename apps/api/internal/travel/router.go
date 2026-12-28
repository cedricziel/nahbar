// Package travel derives trip distances and the daily trip chain of field
// staff. Routing is pluggable so it can run offline: a Router is optional and
// the Calculator falls back to great-circle distance times a detour factor.
package travel

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	// DefaultDetourFactor converts straight-line to approximate road distance.
	DefaultDetourFactor = 1.3

	SourceRouting  = "routing"
	SourceEstimate = "haversine"

	// maxSnapMeters is how far OSRM may move a start or destination to the next
	// road. Outside its map it moves the point to the edge of the map and
	// answers a route that is too short, without an error.
	maxSnapMeters = 1000
)

type Point struct{ Lat, Lng float64 }

// Valid rejects out-of-range coordinates and the 0,0 "null island" default
// that stands in for a missing position.
func (p Point) Valid() bool {
	if p.Lat == 0 && p.Lng == 0 {
		return false
	}
	return math.Abs(p.Lat) <= 90 && math.Abs(p.Lng) <= 180
}

// DistanceKm is the straight-line distance to q.
func (p Point) DistanceKm(q Point) float64 { return haversineKm(p, q) }

// Router returns the driving distance in kilometres between two points. Its
// errors are logged, so they must not contain the coordinates.
type Router interface {
	RouteKm(ctx context.Context, from, to Point) (float64, error)
}

type Distance struct {
	Km     float64
	Source string
}

// Calculator prefers the Router and marks every fallback as an estimate.
type Calculator struct {
	Router       Router
	DetourFactor float64
}

// Distance reports false when either position is missing.
func (c Calculator) Distance(ctx context.Context, from, to Point) (Distance, bool) {
	if !from.Valid() || !to.Valid() {
		return Distance{}, false
	}
	if c.Router != nil {
		km, err := c.Router.RouteKm(ctx, from, to)
		if err == nil && km > 0 {
			return Distance{Km: round1(km), Source: SourceRouting}, true
		}
		if err != nil {
			slog.Warn("no route, the distance is an estimate", "error", err)
		}
	}
	detour := c.DetourFactor
	if detour < 1 {
		detour = DefaultDetourFactor
	}
	return Distance{Km: round1(haversineKm(from, to) * detour), Source: SourceEstimate}, true
}

// OSRM queries an OSRM-compatible HTTP routing service.
type OSRM struct {
	BaseURL string
	Client  *http.Client
}

func (o OSRM) RouteKm(ctx context.Context, from, to Point) (float64, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	target := fmt.Sprintf("%s/route/v1/driving/%f,%f;%f,%f?overview=false",
		strings.TrimSuffix(o.BaseURL, "/"), from.Lng, from.Lat, to.Lng, to.Lat)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return 0, errors.New("the OSRM address is invalid")
	}
	client := o.Client
	if client == nil {
		client = http.DefaultClient
	}
	resp, err := client.Do(req)
	if err != nil {
		// url.Error repeats the address with the coordinates.
		if wrapped := (*url.Error)(nil); errors.As(err, &wrapped) {
			err = wrapped.Err
		}
		return 0, fmt.Errorf("osrm: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("osrm status %d", resp.StatusCode)
	}
	var out struct {
		Code   string `json:"code"`
		Routes []struct {
			Distance float64 `json:"distance"`
		} `json:"routes"`
		Waypoints []struct {
			Distance float64 `json:"distance"`
		} `json:"waypoints"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&out); err != nil {
		return 0, err
	}
	if out.Code != "Ok" || len(out.Routes) == 0 {
		return 0, fmt.Errorf("osrm returned %q", out.Code)
	}
	for _, w := range out.Waypoints {
		if w.Distance > maxSnapMeters {
			return 0, fmt.Errorf("osrm knows no road within %d m of the start or destination", maxSnapMeters)
		}
	}
	return out.Routes[0].Distance / 1000, nil
}

func haversineKm(a, b Point) float64 {
	const radius = 6371.0
	rad := func(v float64) float64 { return v * math.Pi / 180 }
	dLat, dLng := rad(b.Lat-a.Lat), rad(b.Lng-a.Lng)
	h := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(rad(a.Lat))*math.Cos(rad(b.Lat))*math.Sin(dLng/2)*math.Sin(dLng/2)
	return 2 * radius * math.Atan2(math.Sqrt(h), math.Sqrt(1-h))
}

func round1(v float64) float64 { return math.Round(v*10) / 10 }
