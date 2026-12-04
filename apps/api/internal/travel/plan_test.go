package travel

import (
	"context"
	"errors"
	"testing"
)

var errNoRoute = errors.New("no route")

// grid maps points to a fixed distance so route choice does not depend on
// geometry: the key is "fromLat>toLat".
type tableRouter map[[2]float64]float64

func (t tableRouter) RouteKm(_ context.Context, from, to Point) (float64, error) {
	if km, ok := t[[2]float64{from.Lat, to.Lat}]; ok {
		return km, nil
	}
	if km, ok := t[[2]float64{to.Lat, from.Lat}]; ok {
		return km, nil
	}
	return 0, errNoRoute
}

var (
	home   = Place{Label: "Wohnort", Point: Point{Lat: 51.1, Lng: 6.1}}
	office = Place{Label: "Büro", Point: Point{Lat: 51.2, Lng: 6.2}}
	anna   = Stop{VisitID: "v1", ClientID: "c1", Label: "Anna Alt", In: Point{Lat: 51.3, Lng: 6.3}, Out: Point{Lat: 51.3, Lng: 6.3}, Completed: true}
	bernd  = Stop{VisitID: "v2", ClientID: "c2", Label: "Bernd Bunt", In: Point{Lat: 51.4, Lng: 6.4}, Out: Point{Lat: 51.4, Lng: 6.4}, Completed: true}
)

func planner(km tableRouter) Calculator {
	return Calculator{Router: km, DetourFactor: 1.3}
}

func TestPlanDayFirstTripOfficeNearer(t *testing.T) {
	legs := PlanDay(context.Background(), planner(tableRouter{
		{office.Lat, anna.In.Lat}: 4, {home.Lat, anna.In.Lat}: 9, {anna.Out.Lat, office.Lat}: 4,
	}), home, office, []Stop{{VisitID: "v1", ClientID: "c1", Label: "Anna Alt", In: anna.In}})
	if len(legs) != 1 {
		t.Fatalf("want 1 leg, got %+v", legs)
	}
	got := legs[0]
	if got.Kind != LegTo || got.VisitID != "v1" || got.FromLabel != "Büro" || got.ToLabel != "Anna Alt" || got.Distance.Km != 4 {
		t.Fatalf("got %+v, want office→Anna 4 km", got)
	}
}

func TestPlanDayFirstTripHomeNearer(t *testing.T) {
	legs := PlanDay(context.Background(), planner(tableRouter{
		{home.Lat, anna.In.Lat}: 3, {office.Lat, anna.In.Lat}: 7,
	}), home, office, []Stop{{VisitID: "v1", ClientID: "c1", Label: "Anna Alt", In: anna.In}})
	if got := legs[0]; got.FromLabel != "Wohnort" || got.Distance.Km != 3 {
		t.Fatalf("got %+v, want home→Anna 3 km", got)
	}
}

func TestPlanDayReturnTripPicksShorterOfOfficeAndHome(t *testing.T) {
	legs := PlanDay(context.Background(), planner(tableRouter{
		{home.Lat, anna.In.Lat}: 6, {office.Lat, anna.In.Lat}: 5,
		{anna.Out.Lat, office.Lat}: 5, {anna.Out.Lat, home.Lat}: 11,
	}), home, office, []Stop{anna})
	if len(legs) != 2 {
		t.Fatalf("want first + return leg, got %+v", legs)
	}
	ret := legs[1]
	if ret.Kind != LegReturn || ret.VisitID != "v1" || ret.FromLabel != "Anna Alt" || ret.ToLabel != "Büro" || ret.Distance.Km != 5 {
		t.Fatalf("got %+v, want Anna→Büro 5 km", ret)
	}
}

func TestPlanDayNoReturnWhileLastVisitIsRunning(t *testing.T) {
	running := anna
	running.Completed = false
	legs := PlanDay(context.Background(), planner(tableRouter{{home.Lat, anna.In.Lat}: 3, {office.Lat, anna.In.Lat}: 7}),
		home, office, []Stop{running})
	if len(legs) != 1 || legs[0].Kind != LegTo {
		t.Fatalf("got %+v, want only the first leg", legs)
	}
}

func TestPlanDayChainsDistinctClients(t *testing.T) {
	legs := PlanDay(context.Background(), planner(tableRouter{
		{home.Lat, anna.In.Lat}: 3, {office.Lat, anna.In.Lat}: 7,
		{anna.Out.Lat, bernd.In.Lat}: 2.5,
		{bernd.Out.Lat, home.Lat}:    8, {bernd.Out.Lat, office.Lat}: 9,
	}), home, office, []Stop{anna, bernd})
	want := []struct {
		kind     LegKind
		visit    string
		from, to string
		km       float64
	}{
		{LegTo, "v1", "Wohnort", "Anna Alt", 3},
		{LegTo, "v2", "Anna Alt", "Bernd Bunt", 2.5},
		{LegReturn, "v2", "Bernd Bunt", "Wohnort", 8},
	}
	if len(legs) != len(want) {
		t.Fatalf("got %+v", legs)
	}
	for i, w := range want {
		g := legs[i]
		if g.Kind != w.kind || g.VisitID != w.visit || g.FromLabel != w.from || g.ToLabel != w.to || g.Distance.Km != w.km || !g.Complete {
			t.Errorf("leg %d = %+v, want %+v", i, g, w)
		}
	}
}

func TestPlanDaySkipsLegBetweenVisitsOfTheSameClient(t *testing.T) {
	again := anna
	again.VisitID = "v3"
	legs := PlanDay(context.Background(), planner(tableRouter{
		{home.Lat, anna.In.Lat}: 3, {office.Lat, anna.In.Lat}: 7,
	}), home, office, []Stop{anna, again})
	for _, l := range legs {
		if l.Kind == LegTo && l.VisitID == "v3" {
			t.Fatalf("unexpected leg between visits of the same client: %+v", l)
		}
	}
}

func TestPlanDayMarksLegIncompleteWithoutPosition(t *testing.T) {
	noFix := Stop{VisitID: "v1", ClientID: "c1", Label: "Anna Alt"}
	legs := PlanDay(context.Background(), Calculator{DetourFactor: 1.3}, home, office, []Stop{noFix})
	if len(legs) != 1 || legs[0].Complete || legs[0].Distance.Km != 0 {
		t.Fatalf("got %+v, want one incomplete leg", legs)
	}
}

func TestPlanDayWithoutStops(t *testing.T) {
	if legs := PlanDay(context.Background(), Calculator{}, home, office, nil); legs != nil {
		t.Fatalf("got %+v", legs)
	}
}
