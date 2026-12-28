package api

import (
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"matthias/api/internal/travel"
)

// The positions of the suggestion tests are given in kilometres east and north
// of one origin, as the routes measure them: Luftlinie times the detour factor.
const (
	originLat = 51.2277
	originLng = 6.7735
)

func placeAt(east, north float64) (lat, lng float64) {
	perDegree := 111.195 * travel.DefaultDetourFactor
	lat = originLat + north/perDegree
	return lat, originLng + east/(perDegree*math.Cos(lat*math.Pi/180))
}

func (e *itEnv) placeClient(t *testing.T, client string, east, north float64) {
	t.Helper()
	lat, lng := placeAt(east, north)
	e.exec(t, `UPDATE clients SET lat=$2, lng=$3 WHERE id=$1`, client, lat, lng)
}

func (e *itEnv) placeCarer(t *testing.T, employee string, east, north float64) {
	t.Helper()
	lat, lng := placeAt(east, north)
	e.exec(t, `UPDATE employees SET home_lat=$2, home_lng=$3 WHERE id=$1`, employee, lat, lng)
}

// boardCarer adds a carer of the team with 20 weekly hours.
func (e *itEnv) boardCarer(t *testing.T, fx twoWeeksFx, first, last, team string) string {
	t.Helper()
	return e.scalar(t, `INSERT INTO employees (tenant_id, first_name, last_name, employment_type, weekly_hours, team, start_date)
		VALUES ($1,$2,$3,'part_time',20,$4,'2020-01-01') RETURNING id::text`, fx.ID, first, last, team)
}

// suggest asks for the cells of the card "vormittags" of the client.
func (e *itEnv) suggest(t *testing.T, fx twoWeeksFx, token string, client string, extra map[string]any) []map[string]any {
	t.Helper()
	body := map[string]any{"slotId": e.scalar(t, `SELECT id::text FROM client_care_slots WHERE client_id=$1 ORDER BY position LIMIT 1`, client), "week": "2027-01-04"}
	for key, value := range extra {
		body[key] = value
	}
	out := e.expect(t, 200, "POST", "/api/v1/utilization/board/suggestions", token, body)
	cells := []map[string]any{}
	for _, raw := range out["cells"].([]any) {
		cells = append(cells, raw.(map[string]any))
	}
	return cells
}

func cellOf(cells []map[string]any, employee, week string, weekday int) map[string]any {
	for _, cell := range cells {
		if cell["employeeId"] == employee && cell["week"] == week && cell["weekday"] == float64(weekday) {
			return cell
		}
	}
	return nil
}

func cellsOfCarer(cells []map[string]any, employee string) []map[string]any {
	var out []map[string]any
	for _, cell := range cells {
		if cell["employeeId"] == employee {
			out = append(out, cell)
		}
	}
	return out
}

func cellReasons(cell map[string]any) []string {
	out := []string{}
	for _, reason := range cell["reasons"].([]any) {
		out = append(out, reason.(string))
	}
	return out
}

// petraTuesday is the tour of the first story: Petra (Erika Muster, 20 hours)
// has 17 hours in both weeks, on Tuesday 08:00–10:00 at Frau Meier, and Helga
// Schneider needs two hours in the morning. Frau Meier is 6 km from Helga
// Schneider, Helga Schneider 5 km from Petra's home and Frau Meier 7 km.
func (e *itEnv) petraTuesday(t *testing.T, fx twoWeeksFx) (helga string) {
	t.Helper()
	meier := e.boardClient(t, fx.tenantFx, "Frau", "Meier")
	helga = e.boardClient(t, fx.tenantFx, "Helga", "Schneider")
	e.placeClient(t, meier, 0, 0)
	e.placeClient(t, helga, 0, 6)
	e.placeCarer(t, fx.EmployeeID, math.Sqrt(24), 5)
	e.boardSeries(t, fx.tenantFx, fx.EmployeeID, meier, 1, "08:00", "18:00", 1, "")
	e.boardSeries(t, fx.tenantFx, fx.EmployeeID, meier, 2, "08:00", "10:00", 1, "")
	e.boardSeries(t, fx.tenantFx, fx.EmployeeID, meier, 3, "08:00", "13:00", 1, "")
	e.boardSlot(t, fx.tenantFx, helga, "vormittags", "weekly", 120, "10:00", "13:00")
	return helga
}

// Story: auslastungsplanung: Vorschläge mit Gründen
func TestBoardSuggestionsNameTheirReasons(t *testing.T) {
	e := newEnv(t)
	fx := e.newTwoWeeksTenant(t)
	helga := e.petraTuesday(t, fx)
	// Sandra's free Tuesday means 14 km: her home is 7 km from Helga Schneider.
	e.placeCarer(t, fx.sandra, 7, 6)

	cells := e.suggest(t, fx, fx.Tokens["office"], helga, nil)

	for i, week := range []string{"a", "b"} {
		cell := cells[i]
		if cell["employeeId"] != fx.EmployeeID || cell["week"] != week || cell["weekday"] != float64(2) || cell["rank"] != float64(i+1) {
			t.Fatalf("cell %d = %v, want Petra's Tuesday of week %s at rank %d", i, cell, week, i+1)
		}
		if got, want := cellReasons(cell), []string{"passt 10:15–12:15", "+4 km Umweg", "3 Std. bis Soll"}; !slices.Equal(got, want) {
			t.Errorf("reasons of week %s = %v, want %v", week, got, want)
		}
		if cell["start"] != "10:15" || cell["end"] != "12:15" || cell["detourKm"] != float64(4) || cell["detourMinutes"] != float64(8) ||
			cell["remainingHours"] != float64(3) || cell["fits"] != true {
			t.Errorf("cell = %v, want 10:15–12:15 with 4 km (8 minutes) of detour and 3 hours left", cell)
		}
	}
	sandra := cellOf(cells, fx.sandra, "a", 2)
	if sandra == nil || !slices.Contains(cellReasons(sandra), "+14 km Umweg") || sandra["rank"].(float64) <= 2 {
		t.Errorf("Sandra's Tuesday = %v, want a place behind Petra's with +14 km Umweg", sandra)
	}
}

// Story: auslastungsplanung: Weg unbekannt
func TestBoardSuggestionsWithoutAPositionNameNoDetour(t *testing.T) {
	e := newEnv(t)
	fx := e.newTwoWeeksTenant(t)
	helga := e.petraTuesday(t, fx)
	e.exec(t, `UPDATE clients SET lat=0, lng=0 WHERE id=$1`, helga)

	cells := e.suggest(t, fx, fx.Tokens["office"], helga, nil)

	var hours []float64
	for _, cell := range cells {
		if cell["fits"] != true {
			continue
		}
		if cell["detourKm"] != nil || !slices.Contains(cellReasons(cell), "Weg unbekannt") {
			t.Fatalf("cell = %v, want no detour and the reason Weg unbekannt", cell)
		}
		hours = append(hours, cell["remainingHours"].(float64))
	}
	if len(hours) < 2 || !slices.IsSortedFunc(hours, func(a, b float64) int { return int(b - a) }) {
		t.Errorf("remaining hours in order = %v, want the cells sorted by hours to the Soll, most first", hours)
	}
	if first := cells[0]; first["employeeId"] == fx.EmployeeID {
		t.Errorf("first cell = %v, want a carer with more hours to the Soll than Petra's 3", first)
	}
}

// Story: auslastungsplanung: Ausgeschlossen, nicht verfügbar oder belegt
func TestBoardSuggestionsLeaveOutExcludedUnavailableAndOccupiedCells(t *testing.T) {
	e := newEnv(t)
	fx := e.newTwoWeeksTenant(t)
	helga := e.boardClient(t, fx.tenantFx, "Helga", "Schneider")
	e.boardSlot(t, fx.tenantFx, helga, "vormittags", "weekly", 120, "10:00", "13:00")
	kathrin := e.boardCarer(t, fx, "Kathrin", "Kurz", "Team A")
	claudia := e.boardCarer(t, fx, "Claudia", "Claus", "Team A")
	e.exec(t, `UPDATE clients SET excluded_employee_ids=ARRAY[$2::uuid] WHERE id=$1`, helga, kathrin)
	e.exec(t, `UPDATE employees SET unavailable_weekdays=ARRAY[5] WHERE id=$1`, fx.melanie)
	other := e.boardClient(t, fx.tenantFx, "Herr", "Zander")
	e.boardSeries(t, fx.tenantFx, claudia, other, 3, "08:00", "18:00", 1, "")

	cells := e.suggest(t, fx, fx.Tokens["office"], helga, nil)

	if got := cellsOfCarer(cells, kathrin); len(got) != 0 {
		t.Errorf("cells of the excluded carer = %v, want none", got)
	}
	for _, week := range []string{"a", "b"} {
		if cell := cellOf(cells, fx.melanie, week, 5); cell != nil {
			t.Errorf("Melanie's Friday of week %s = %v, want no cell on a day she is not available", week, cell)
		}
		wednesday := cellOf(cells, claudia, week, 3)
		if wednesday == nil || wednesday["fits"] != false || wednesday["rank"] != float64(0) {
			t.Fatalf("Claudia's Wednesday of week %s = %v, want a cell that does not fit and has no rank", week, wednesday)
		}
		if conflicts := wednesday["conflicts"].([]any); len(conflicts) != 1 || conflicts[0] != "kein freies Zeitfenster zwischen 10:00 und 13:00" {
			t.Errorf("conflicts = %v, want the reason kein freies Zeitfenster zwischen 10:00 und 13:00", conflicts)
		}
	}
	if cellOf(cells, claudia, "a", 2) == nil || cellOf(cells, fx.melanie, "a", 4) == nil {
		t.Errorf("the free days of Claudia and Melanie are missing from the cells")
	}
}

// Story: auslastungsplanung: Stammkraft zuerst
func TestBoardSuggestionsPutTheRegularCarerFirst(t *testing.T) {
	e := newEnv(t)
	fx := e.newTwoWeeksTenant(t)
	helga := e.petraTuesday(t, fx)
	e.placeCarer(t, fx.sandra, 7, 6)
	e.exec(t, `UPDATE client_care_slots SET employee_id=$2 WHERE client_id=$1`, helga, fx.sandra)

	cells := e.suggest(t, fx, fx.Tokens["office"], helga, nil)

	if cells[0]["employeeId"] != fx.sandra || cells[0]["rank"] != float64(1) || cellReasons(cells[0])[0] != "Stammkraft" {
		t.Fatalf("first cell = %v, want Sandra's best cell with the reason Stammkraft", cells[0])
	}
	petra := cellOf(cells, fx.EmployeeID, "a", 2)
	for _, cell := range cellsOfCarer(cells, fx.sandra) {
		if cell["fits"] == true && cell["rank"].(float64) > petra["rank"].(float64) {
			t.Errorf("Sandra's cell %v is behind Petra's Tuesday %v, want the regular carer before everyone else", cell, petra)
		}
	}
}

// Story: auslastungsplanung: Über dem Soll nachrangig
func TestBoardSuggestionsRankCellsOverTheSollBehind(t *testing.T) {
	e := newEnv(t)
	fx := e.newTwoWeeksTenant(t)
	helga := e.petraTuesday(t, fx)
	claudia := e.boardCarer(t, fx, "Claudia", "Claus", "Team A")
	e.placeCarer(t, claudia, 1, 6)
	other := e.boardClient(t, fx.tenantFx, "Herr", "Zander")
	e.boardSeries(t, fx.tenantFx, claudia, other, 1, "08:00", "18:00", 1, "")
	e.boardSeries(t, fx.tenantFx, claudia, other, 4, "08:00", "18:00", 1, "")

	cells := e.suggest(t, fx, fx.Tokens["office"], helga, nil)

	petra, over := cellOf(cells, fx.EmployeeID, "a", 2), cellOf(cells, claudia, "a", 2)
	if petra == nil || over == nil || over["detourKm"] != float64(2) || petra["detourKm"] != float64(4) {
		t.Fatalf("Petra's Tuesday %v, Claudia's Tuesday %v, want 4 km and 2 km of detour", petra, over)
	}
	if petra["rank"].(float64) >= over["rank"].(float64) {
		t.Errorf("Petra's Tuesday has rank %v, Claudia's %v, want Petra's first although Claudia has less detour", petra["rank"], over["rank"])
	}
	warnings := over["warnings"].([]any)
	if len(warnings) != 1 || !strings.Contains(warnings[0].(string), "Wochenstunden") {
		t.Errorf("warnings = %v, want one about the weekly hours", warnings)
	}
}

// Story: auslastungsplanung: Teamleitung bekommt ihr Team vorgeschlagen
func TestBoardSuggestionsShowATeamLeadOnlyTheirTeam(t *testing.T) {
	e := newEnv(t)
	fx := e.newTwoWeeksTenant(t)
	helga := e.petraTuesday(t, fx)
	claudia := e.boardCarer(t, fx, "Claudia", "Claus", "Team B")

	lead := e.suggest(t, fx, fx.Tokens["teamlead"], helga, nil)
	office := e.suggest(t, fx, fx.Tokens["office"], helga, nil)

	team := map[string]string{fx.EmployeeID: "Team A", fx.sandra: "Team A", fx.melanie: "Team B", claudia: "Team B"}
	for _, cell := range lead {
		if team[cell["employeeId"].(string)] == "Team B" || cell["employeeId"] == fx.teamBEmployee {
			t.Fatalf("the team lead is offered %v, want only carers of Team A", cell)
		}
	}
	if len(cellsOfCarer(lead, fx.EmployeeID)) == 0 || len(cellsOfCarer(lead, fx.sandra)) == 0 {
		t.Errorf("the team lead misses cells of Petra and Sandra")
	}
	if len(cellsOfCarer(office, claudia)) == 0 {
		t.Errorf("the office misses the cells of Claudia in Team B")
	}
	e.expect(t, 403, "POST", "/api/v1/utilization/board/suggestions", fx.Tokens["field"],
		map[string]any{"slotId": e.scalar(t, `SELECT id::text FROM client_care_slots WHERE client_id=$1 LIMIT 1`, helga), "week": "2027-01-04"})
}

func TestBoardSuggestionsCheckOnlyTheChosenStart(t *testing.T) {
	e := newEnv(t)
	fx := e.newTwoWeeksTenant(t)
	helga := e.petraTuesday(t, fx)

	tooEarly := cellOf(e.suggest(t, fx, fx.Tokens["office"], helga, map[string]any{"start": "10:00"}), fx.EmployeeID, "a", 2)
	fitting := cellOf(e.suggest(t, fx, fx.Tokens["office"], helga, map[string]any{"start": "10:15"}), fx.EmployeeID, "a", 2)

	if tooEarly["fits"] != false || tooEarly["conflicts"].([]any)[0] != "kein freies Zeitfenster um 10:00" {
		t.Errorf("10:00 = %v, want it not to fit, as Petra needs 15 minutes to get there", tooEarly)
	}
	if fitting["fits"] != true || fitting["start"] != "10:15" {
		t.Errorf("10:15 = %v, want it to fit", fitting)
	}
}

func TestBoardSuggestionsRefuseAnUnknownOrUndraggableCard(t *testing.T) {
	e := newEnv(t)
	fx := e.newTwoWeeksTenant(t)
	meier := e.boardClient(t, fx.tenantFx, "Frau", "Meier")
	e.boardSlot(t, fx.tenantFx, meier, "abends", "daily", 30, "", "")
	slot := e.scalar(t, `SELECT id::text FROM client_care_slots WHERE client_id=$1`, meier)

	e.expect(t, 422, "POST", "/api/v1/utilization/board/suggestions", fx.Tokens["office"], map[string]any{"slotId": slot, "week": "2027-01-04"})
	e.expect(t, 404, "POST", "/api/v1/utilization/board/suggestions", fx.Tokens["office"],
		map[string]any{"slotId": "00000000-0000-0000-0000-000000000000", "week": "2027-01-04"})
	e.expect(t, 400, "POST", "/api/v1/utilization/board/suggestions", fx.Tokens["office"], map[string]any{"slotId": slot, "week": "morgen"})
}

// slowRoutes is a routing service that answers every leg with 10 km after
// delay (0 km between equal points) and counts the requests.
func slowRoutes(t *testing.T, delay time.Duration) (url string, calls *atomic.Int32) {
	t.Helper()
	calls = &atomic.Int32{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		select {
		case <-time.After(delay):
		case <-r.Context().Done():
			return
		}
		pair := strings.Split(strings.TrimPrefix(r.URL.Path, "/route/v1/driving/"), ";")
		km := 10.0
		if len(pair) == 2 && pair[0] == pair[1] {
			km = 0
		}
		fmt.Fprintf(w, `{"code":"Ok","routes":[{"distance":%f}]}`, km*1000)
	}))
	t.Cleanup(srv.Close)
	return srv.URL, calls
}

// Story: auslastungsplanung: Vorschläge mit Gründen
func TestBoardSuggestionsRouteOnlyTheBestTenCells(t *testing.T) {
	e := newEnv(t)
	fx := e.newTwoWeeksTenant(t)
	helga := e.petraTuesday(t, fx)
	e.exec(t, `UPDATE employees SET home_lat=$2, home_lng=$3 WHERE tenant_id=$1 AND home_lat=0`, fx.ID, originLat, originLng)
	url, _ := slowRoutes(t, 0)
	e.withRouting(url, 0)

	cells := e.suggest(t, fx, fx.Tokens["office"], helga, nil)

	var routed, estimated int
	for i, cell := range cells {
		if cell["fits"] != true {
			continue
		}
		reasons := cellReasons(cell)
		switch {
		case cell["distanceSource"] == "routing" && !slices.ContainsFunc(reasons, func(r string) bool { return strings.HasPrefix(r, "≈") }):
			routed++
		case cell["distanceSource"] == "haversine" && slices.ContainsFunc(reasons, func(r string) bool { return strings.HasPrefix(r, "≈ ") }):
			estimated++
		default:
			t.Fatalf("cell %d = %v, want it routed or marked ≈", i, cell)
		}
	}
	if routed != 10 || estimated == 0 {
		t.Errorf("%d routed and %d estimated cells, want ten routed and the rest estimated with ≈", routed, estimated)
	}
}

func TestBoardSuggestionsKeepTheEstimateWhenRoutingIsTooSlow(t *testing.T) {
	e := newEnv(t)
	fx := e.newTwoWeeksTenant(t)
	helga := e.petraTuesday(t, fx)
	url, _ := slowRoutes(t, 5*time.Second)
	e.withRouting(url, 0)

	started := time.Now()
	cells := e.suggest(t, fx, fx.Tokens["office"], helga, nil)

	if took := time.Since(started); took > 2*time.Second {
		t.Errorf("answered after %v, want the routing budget of 600 ms to cut it off", took)
	}
	if cells[0]["distanceSource"] != "haversine" || !slices.Contains(cellReasons(cells[0]), "≈ +4 km Umweg") {
		t.Errorf("first cell = %v, want the estimate of 4 km marked ≈", cells[0])
	}
}

// Story: auslastungsplanung: Antwortzeit bei voller Tafel
func TestBoardSuggestionsUnderOneSecond(t *testing.T) {
	e := newEnv(t)
	fx := e.newTwoWeeksTenant(t)
	helga := e.boardClient(t, fx.tenantFx, "Helga", "Schneider")
	e.boardSlot(t, fx.tenantFx, helga, "vormittags", "weekly", 120, "10:00", "13:00")
	stops := []string{e.boardClient(t, fx.tenantFx, "Frau", "Meier"), e.boardClient(t, fx.tenantFx, "Herr", "Zander"), e.boardClient(t, fx.tenantFx, "Frau", "Wolf")}
	for i, stop := range stops {
		e.placeClient(t, stop, float64(i*3), float64(i*2))
	}
	// 30 carers with three visits on every weekday of both weeks.
	e.exec(t, `INSERT INTO employees (tenant_id, first_name, last_name, employment_type, weekly_hours, team, start_date, home_lat, home_lng)
		SELECT $1, 'Kraft', 'Nr' || n, 'part_time', 20, 'Team A', '2020-01-01', 51.2277 + n / 1000.0, 6.7735 FROM generate_series(1, 30) n`, fx.ID)
	for i, start := range []string{"08:00", "14:00", "16:00"} {
		e.exec(t, `INSERT INTO assignments (tenant_id, client_id, employee_id, service_type_id, weekday, weekdays, start_time, end_time, valid_from, interval_weeks)
			SELECT $1, $2, e.id, $3, d, ARRAY[d::smallint], $4::time, $4::time + interval '1 hour', '2026-01-05', 1
			FROM employees e, generate_series(1, 5) d WHERE e.tenant_id=$1 AND e.last_name LIKE 'Nr%'`, fx.ID, stops[i], fx.ServiceID, start)
	}
	url, _ := slowRoutes(t, 50*time.Millisecond)
	e.withRouting(url, 0)

	started := time.Now()
	cells := e.suggest(t, fx, fx.Tokens["office"], helga, nil)
	took := time.Since(started)

	fitting := 0
	for _, cell := range cells {
		if cell["fits"] == true {
			fitting++
		}
	}
	if fitting < 30*10 {
		t.Fatalf("%d cells fit, want at least the 300 of the 30 carers", fitting)
	}
	if took > time.Second {
		t.Errorf("suggestions for %d cells took %v, want under a second", len(cells), took)
	}
}

// dropOn asks how a drop of the card onto one cell is judged.
func (e *itEnv) dropOn(t *testing.T, fx twoWeeksFx, client, employee, week string, weekday int, extra map[string]any) map[string]any {
	t.Helper()
	body := map[string]any{"cell": map[string]any{"employeeId": employee, "week": week, "weekday": weekday}}
	for key, value := range extra {
		body[key] = value
	}
	cells := e.suggest(t, fx, fx.Tokens["office"], client, body)
	if len(cells) != 1 {
		t.Fatalf("%d cells answered, want the one that was asked for", len(cells))
	}
	return cells[0]
}

// Story: auslastungsplanung: Überschneidung verhindert das Anlegen
func TestDropOnACellThatOverlapsIsBlocked(t *testing.T) {
	e := newEnv(t)
	fx := e.newTwoWeeksTenant(t)
	otto := e.boardClient(t, fx.tenantFx, "Otto", "Brandt")
	e.boardSlot(t, fx.tenantFx, otto, "morgens", "weekly", 60, "09:00", "")
	other := e.boardClient(t, fx.tenantFx, "Frau", "Meier")
	e.boardSeries(t, fx.tenantFx, fx.EmployeeID, other, 3, "08:30", "10:00", 1, "")

	cell := e.dropOn(t, fx, otto, fx.EmployeeID, "a", 3, nil)

	if cell["fits"] != false || !slices.Equal(anyStrings(cell["conflicts"]), []string{"Erika ist um 09:00 schon eingeplant"}) {
		t.Errorf("cell = %v, want it blocked with Erika ist um 09:00 schon eingeplant", cell)
	}
}

func anyStrings(raw any) []string {
	out := []string{}
	for _, item := range raw.([]any) {
		out = append(out, item.(string))
	}
	return out
}

// Story: auslastungsplanung: Ausgeschlossene Kraft
func TestDropOnAnExcludedCarerWarns(t *testing.T) {
	e := newEnv(t)
	fx := e.newTwoWeeksTenant(t)
	helga := e.boardClient(t, fx.tenantFx, "Helga", "Schneider")
	e.boardSlot(t, fx.tenantFx, helga, "vormittags", "weekly", 120, "10:00", "13:00")
	kathrin := e.boardCarer(t, fx, "Kathrin", "Kurz", "Team A")
	e.exec(t, `UPDATE clients SET excluded_employee_ids=ARRAY[$2::uuid] WHERE id=$1`, helga, kathrin)

	cell := e.dropOn(t, fx, helga, kathrin, "a", 2, nil)

	if cell["fits"] != true || !slices.Equal(anyStrings(cell["warnings"]), []string{"Der Kunde möchte diese Betreuungskraft nicht"}) {
		t.Errorf("cell = %v, want it to fit with the warning Der Kunde möchte diese Betreuungskraft nicht", cell)
	}
}

// Story: auslastungsplanung: Befristung und Abwesenheit
func TestDropOnACellWarnsAboutContractEndAndAbsenceInTheOtherWeek(t *testing.T) {
	e := newEnv(t)
	fx := e.newTwoWeeksTenant(t)
	helga := e.boardClient(t, fx.tenantFx, "Helga", "Schneider")
	e.boardSlot(t, fx.tenantFx, helga, "vormittags", "weekly", 120, "10:00", "13:00")
	e.exec(t, `UPDATE employees SET contract_end='2027-03-31' WHERE id=$1`, fx.sandra)
	e.exec(t, `INSERT INTO absences (tenant_id, employee_id, type, start_date, end_date, days, status)
		VALUES ($1,$2,'vacation','2027-01-11','2027-01-15',5,'approved')`, fx.ID, fx.sandra)

	weekly := e.dropOn(t, fx, helga, fx.sandra, "a", 2, nil)
	single := e.dropOn(t, fx, helga, fx.sandra, "a", 2, map[string]any{"intervalWeeks": 2})

	want := []string{"Die Befristung von Sandra endet am 31.03.2027", "Sandra ist vom 11.01. bis 15.01.2027 abwesend"}
	got := anyStrings(weekly["warnings"])
	for _, warning := range want {
		if !slices.Contains(got, warning) {
			t.Errorf("warnings = %v, want %q", got, warning)
		}
	}
	if slices.ContainsFunc(anyStrings(single["warnings"]), func(w string) bool { return strings.Contains(w, "abwesend") }) {
		t.Errorf("warnings of a series for week A only = %v, want no absence of week B", single["warnings"])
	}
}

func TestDropOnADayThatIsNotAvailableWarns(t *testing.T) {
	e := newEnv(t)
	fx := e.newTwoWeeksTenant(t)
	helga := e.boardClient(t, fx.tenantFx, "Helga", "Schneider")
	e.boardSlot(t, fx.tenantFx, helga, "vormittags", "weekly", 120, "10:00", "13:00")
	e.exec(t, `UPDATE employees SET unavailable_weekdays=ARRAY[5] WHERE id=$1`, fx.melanie)

	cell := e.dropOn(t, fx, helga, fx.melanie, "a", 5, nil)

	if cell["fits"] != true || !slices.Equal(anyStrings(cell["warnings"]), []string{"Melanie ist freitags nicht verfügbar"}) {
		t.Errorf("cell = %v, want it to fit with the warning Melanie ist freitags nicht verfügbar", cell)
	}
}
