package travel

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type fakeRouter struct {
	km  float64
	err error
}

func (f fakeRouter) RouteKm(context.Context, Point, Point) (float64, error) { return f.km, f.err }

var (
	duesseldorf = Point{Lat: 51.2277, Lng: 6.7735}
	neuss       = Point{Lat: 51.2042, Lng: 6.6879}
)

func TestCalculatorUsesRouterDistance(t *testing.T) {
	c := Calculator{Router: fakeRouter{km: 4.24}, DetourFactor: 1.3}
	got, ok := c.Distance(context.Background(), duesseldorf, neuss)
	if !ok || got.Km != 4.2 || got.Source != SourceRouting {
		t.Fatalf("got %+v ok=%v, want 4.2 km routing", got, ok)
	}
}

func TestCalculatorFallsBackToDetourEstimate(t *testing.T) {
	straight := haversineKm(duesseldorf, neuss)
	tests := []struct {
		name   string
		router Router
		detour float64
		want   float64
	}{
		{"no router", nil, 1.3, round1(straight * 1.3)},
		{"router down", fakeRouter{err: errors.New("unreachable")}, 1.5, round1(straight * 1.5)},
		{"router returns zero", fakeRouter{km: 0}, 1.3, round1(straight * 1.3)},
		{"invalid detour uses default", nil, 0.5, round1(straight * DefaultDetourFactor)},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			c := Calculator{Router: tc.router, DetourFactor: tc.detour}
			got, ok := c.Distance(context.Background(), duesseldorf, neuss)
			if !ok || got.Source != SourceEstimate || got.Km != tc.want {
				t.Fatalf("got %+v ok=%v, want %.1f km estimate", got, ok, tc.want)
			}
		})
	}
}

func TestCalculatorRejectsMissingPosition(t *testing.T) {
	c := Calculator{DetourFactor: 1.3}
	if _, ok := c.Distance(context.Background(), Point{}, neuss); ok {
		t.Fatal("origin at 0,0 must count as missing")
	}
	if _, ok := c.Distance(context.Background(), duesseldorf, Point{Lat: 123, Lng: 6}); ok {
		t.Fatal("out-of-range latitude must count as missing")
	}
}

func TestOSRMParsesRouteDistance(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/route/v1/driving/6.773500,51.227700;6.687900,51.204200" {
			t.Errorf("unexpected path %q", r.URL.Path)
		}
		_, _ = w.Write([]byte(`{"code":"Ok","routes":[{"distance":4231.5}]}`))
	}))
	defer srv.Close()
	km, err := OSRM{BaseURL: srv.URL + "/"}.RouteKm(context.Background(), duesseldorf, neuss)
	if err != nil || km != 4.2315 {
		t.Fatalf("got %v, %v", km, err)
	}
}

func TestOSRMReportsFailures(t *testing.T) {
	for name, handler := range map[string]http.HandlerFunc{
		"http error": func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusBadGateway) },
		"no route":   func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(`{"code":"NoRoute","routes":[]}`)) },
		"bad json":   func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(`<html>`)) },
	} {
		t.Run(name, func(t *testing.T) {
			srv := httptest.NewServer(handler)
			defer srv.Close()
			if _, err := (OSRM{BaseURL: srv.URL}).RouteKm(context.Background(), duesseldorf, neuss); err == nil {
				t.Fatal("expected an error")
			}
		})
	}
}

// Story: routing-dienst: Ziel jenseits der Landesgrenze
func TestOSRMRejectsARouteThatEndsAtTheEdgeOfTheMap(t *testing.T) {
	for name, tc := range map[string]struct {
		snap string
		want string
	}{
		"road nearby":     {"40.2", SourceRouting},
		"outside the map": {"322048.5", SourceEstimate},
	} {
		t.Run(name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				_, _ = w.Write([]byte(`{"code":"Ok","routes":[{"distance":4231.5}],"waypoints":[{"distance":3.1},{"distance":` + tc.snap + `}]}`))
			}))
			defer srv.Close()
			got, ok := Calculator{Router: OSRM{BaseURL: srv.URL}}.Distance(context.Background(), duesseldorf, neuss)
			if !ok || got.Source != tc.want {
				t.Fatalf("got %+v, want source %s", got, tc.want)
			}
		})
	}
}

// Story: routing-dienst: Routing-Dienst nicht erreichbar
func TestUnreachableOSRMLogsNoCoordinates(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	srv.Close()
	var logged bytes.Buffer
	before := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logged, nil)))
	defer slog.SetDefault(before)
	got, ok := Calculator{Router: OSRM{BaseURL: srv.URL}}.Distance(context.Background(), duesseldorf, neuss)
	if !ok || got.Source != SourceEstimate {
		t.Fatalf("got %+v, want an estimate", got)
	}
	if !strings.Contains(logged.String(), "estimate") || strings.Contains(logged.String(), "6.77") || strings.Contains(logged.String(), "/route/") {
		t.Fatalf("the log must name the fallback without coordinates: %s", logged.String())
	}
}
