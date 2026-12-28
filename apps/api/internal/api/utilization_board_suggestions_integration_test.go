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

// Story: auslastungsplanung: Angaben ohne Rangfolge
func TestBoardCellsNameTheirFactsWithoutARanking(t *testing.T) {
	e := newEnv(t)
	fx := e.newTwoWeeksTenant(t)
	helga := e.petraTuesday(t, fx)
	e.exec(t, `UPDATE employees SET first_name='Petra', last_name='Zimmer' WHERE id=$1`, fx.EmployeeID)
	// Sandra's free Tuesday means 14 km: her home is 7 km from Helga Schneider.
	e.placeCarer(t, fx.sandra, 7, 6)
	e.exec(t, `UPDATE client_care_slots SET employee_id=$2 WHERE client_id=$1`, helga, fx.sandra)

	cells := e.suggest(t, fx, fx.Tokens["office"], helga, nil)

	for _, week := range []string{"a", "b"} {
		petra, sandra := cellOf(cells, fx.EmployeeID, week, 2), cellOf(cells, fx.sandra, week, 2)
		if petra == nil || petra["fits"] != true || petra["start"] != "10:15" || petra["end"] != "12:15" || petra["detourKm"] != float64(4) ||
			petra["detourMinutes"] != float64(8) || petra["remainingHours"] != float64(3) {
			t.Fatalf("Petra's Tuesday = %v, want 10:15–12:15 with 4 km (8 minutes) of detour and 3 hours left", petra)
		}
		if got, want := cellReasons(petra), []string{"noch nie bei diesem Kunden", "passt 10:15–12:15", "+4 km Umweg", "3 Std. bis Soll"}; !slices.Equal(got, want) {
			t.Errorf("facts of Petra's Tuesday = %v, want %v", got, want)
		}
		if sandra == nil || sandra["fits"] != true {
			t.Fatalf("Sandra's Tuesday = %v, want it to fit", sandra)
		}
		if got, want := cellReasons(sandra), []string{"Stammkraft", "passt 10:00–12:00", "+14 km Umweg", "20 Std. bis Soll"}; !slices.Equal(got, want) {
			t.Errorf("facts of Sandra's Tuesday = %v, want %v", got, want)
		}
	}
	for _, cell := range cells {
		if _, ranked := cell["rank"]; ranked {
			t.Fatalf("cell = %v, want no rank", cell)
		}
	}
	at := func(employee string) int {
		return slices.IndexFunc(cells, func(c map[string]any) bool { return c["employeeId"] == employee })
	}
	if at(fx.EmployeeID) > at(fx.sandra) {
		t.Errorf("Petra Zimmer comes after Sandra Sommer, want the carers by the name the list shows")
	}
	for i, cell := range cellsOfCarer(cells, fx.EmployeeID) {
		if want := []string{"a", "b"}[i/5]; cell["week"] != want || cell["weekday"] != float64(i%5+1) {
			t.Errorf("cell %d of Petra = week %v day %v, want the days in order", i, cell["week"], cell["weekday"])
		}
	}
}

func TestBoardCellsSortUmlautsLikeTheirVowels(t *testing.T) {
	e := newEnv(t)
	fx := e.newTwoWeeksTenant(t)
	helga := e.petraTuesday(t, fx)
	oezlem := e.boardCarer(t, fx, "Özlem", "Acar", "Team A")

	cells := e.suggest(t, fx, fx.Tokens["office"], helga, nil)

	at := func(employee string) int {
		return slices.IndexFunc(cells, func(c map[string]any) bool { return c["employeeId"] == employee })
	}
	if !(at(fx.melanie) < at(oezlem) && at(oezlem) < at(fx.sandra)) {
		t.Errorf("Özlem is at %d, want her between Melanie (%d) and Sandra (%d)", at(oezlem), at(fx.melanie), at(fx.sandra))
	}
}

// Story: auslastungsplanung: Wie gut die Kraft den Kunden kennt
func TestBoardCellsSayHowWellTheCarerKnowsTheClient(t *testing.T) {
	e := newEnv(t)
	fx := e.newTwoWeeksTenant(t)
	helga := e.petraTuesday(t, fx)
	e.exec(t, `UPDATE clients SET preferred_employee_ids=ARRAY[$2::uuid] WHERE id=$1`, helga, fx.melanie)
	e.exec(t, `INSERT INTO visits (tenant_id, client_id, employee_id, service_type_id, planned_start, planned_end, status, price_cents)
		SELECT $1, $2, e.id, $3, d::timestamptz, d::timestamptz + interval '1 hour', 'completed', 3000
		FROM unnest($4::uuid[]) AS e(id), unnest(ARRAY['2026-03-02 09:00', '2026-03-09 09:00']) d`,
		fx.ID, helga, fx.ServiceID, []string{fx.melanie, fx.sandra})

	cells := e.suggest(t, fx, fx.Tokens["office"], helga, nil)

	for employee, want := range map[string][]string{
		fx.melanie:    {"bevorzugt", "war 2-mal bei diesem Kunden"},
		fx.sandra:     {"war 2-mal bei diesem Kunden"},
		fx.EmployeeID: {"noch nie bei diesem Kunden"},
	} {
		if got := cellReasons(cellOf(cells, employee, "a", 2)); !slices.Equal(got[:len(want)], want) || !strings.HasPrefix(got[len(want)], "passt ") {
			t.Errorf("facts = %v, want them to begin with %v", got, want)
		}
	}
}

// Story: auslastungsplanung: Weg unbekannt
func TestBoardSuggestionsWithoutAPositionNameNoDetour(t *testing.T) {
	e := newEnv(t)
	fx := e.newTwoWeeksTenant(t)
	helga := e.petraTuesday(t, fx)
	e.exec(t, `UPDATE clients SET lat=0, lng=0 WHERE id=$1`, helga)

	cells := e.suggest(t, fx, fx.Tokens["office"], helga, nil)

	fitting := 0
	for _, cell := range cells {
		if cell["fits"] != true {
			continue
		}
		fitting++
		if cell["detourKm"] != nil || !slices.Contains(cellReasons(cell), "Weg unbekannt") {
			t.Fatalf("cell = %v, want no detour and Weg unbekannt", cell)
		}
	}
	if fitting == 0 {
		t.Error("no cell fits, want the way to be unknown and not a reason to block")
	}
}

// Story: auslastungsplanung: Ausgeschlossen, nicht verfügbar oder belegt
func TestBoardSuggestionsBlockExcludedUnavailableAndOccupiedCells(t *testing.T) {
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

	blocked := func(who string, cell map[string]any, reason string) {
		t.Helper()
		if cell == nil || cell["fits"] != false || !slices.Equal(anyStrings(cell["conflicts"]), []string{reason}) {
			t.Errorf("%s = %v, want it blocked with %q", who, cell, reason)
		}
	}
	if got := cellsOfCarer(cells, kathrin); len(got) != 10 {
		t.Errorf("%d cells of the excluded carer, want all ten named", len(got))
	}
	for _, cell := range cellsOfCarer(cells, kathrin) {
		blocked("Kathrin's cell", cell, "Der Kunde möchte diese Betreuungskraft nicht")
	}
	for _, week := range []string{"a", "b"} {
		blocked("Melanie's Friday", cellOf(cells, fx.melanie, week, 5), "Melanie ist freitags nicht verfügbar")
		blocked("Claudia's Wednesday", cellOf(cells, claudia, week, 3), "kein freies Zeitfenster zwischen 10:00 und 13:00")
	}
	if cellOf(cells, claudia, "a", 2)["fits"] != true || cellOf(cells, fx.melanie, "a", 4)["fits"] != true {
		t.Errorf("the free days of Claudia and Melanie do not fit")
	}
}

func TestBoardCellsNameDaysOutsideTheEmploymentAndUnavailableDaysOfAnAbsence(t *testing.T) {
	e := newEnv(t)
	fx := e.newTwoWeeksTenant(t)
	helga := e.petraTuesday(t, fx)
	e.exec(t, `UPDATE employees SET exit_date='2027-01-12' WHERE id=$1`, fx.sandra)
	e.exec(t, `UPDATE employees SET unavailable_weekdays=ARRAY[5] WHERE id=$1`, fx.melanie)
	e.exec(t, `INSERT INTO absences (tenant_id, employee_id, type, start_date, end_date, days, status)
		VALUES ($1,$2,'vacation','2027-01-11','2027-01-15',5,'approved')`, fx.ID, fx.melanie)

	cells := e.suggest(t, fx, fx.Tokens["office"], helga, nil)

	left, friday, absent := cellOf(cells, fx.sandra, "b", 3), cellOf(cells, fx.melanie, "b", 5), cellOf(cells, fx.melanie, "b", 4)
	if left == nil || left["fits"] != false || !slices.Equal(anyStrings(left["conflicts"]), []string{"Sandra ist an diesem Tag nicht beschäftigt"}) {
		t.Errorf("the day after Sandra left = %v, want it blocked with the reason", left)
	}
	if friday["fits"] != false || !slices.Equal(anyStrings(friday["conflicts"]), []string{"Melanie ist freitags nicht verfügbar"}) {
		t.Errorf("Melanie's Friday on leave = %v, want it blocked as not available", friday)
	}
	if absent["fits"] != true || !slices.Equal(anyStrings(absent["warnings"]), []string{"Melanie ist vom 11.01. bis 15.01.2027 abwesend"}) {
		t.Errorf("Melanie's Thursday on leave = %v, want it possible with a warning", absent)
	}
}

// Story: auslastungsplanung: Über dem Soll gleichrangig möglich
func TestBoardCellsOverTheSollWarnAndNameTheHours(t *testing.T) {
	e := newEnv(t)
	fx := e.newTwoWeeksTenant(t)
	helga := e.petraTuesday(t, fx)
	claudia := e.boardCarer(t, fx, "Claudia", "Claus", "Team A")
	other := e.boardClient(t, fx.tenantFx, "Herr", "Zander")
	e.boardSeries(t, fx.tenantFx, claudia, other, 1, "08:00", "18:00", 1, "")
	e.boardSeries(t, fx.tenantFx, claudia, other, 4, "08:00", "18:00", 1, "")
	e.boardSeries(t, fx.tenantFx, claudia, other, 5, "14:00", "15:30", 2, "2027-01-11")

	cells := e.suggest(t, fx, fx.Tokens["office"], helga, nil)

	for week, want := range map[string]string{"a": "0 Std. bis Soll", "b": "1,5 Std. über Soll"} {
		over := cellOf(cells, claudia, week, 2)
		if warnings := anyStrings(over["warnings"]); over["fits"] != true || len(warnings) != 1 || !strings.Contains(warnings[0], "Wochenstunden") {
			t.Errorf("Claudia's Tuesday of week %s = %v, want it possible with one warning about the weekly hours", week, over)
		}
		if got := cellReasons(over); !slices.Contains(got, want) {
			t.Errorf("facts of week %s = %v, want %q", week, got, want)
		}
	}
}

// Story: auslastungsplanung: Teamleitung sieht ihr Team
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

func TestBoardSuggestionsRouteEveryPossibleCell(t *testing.T) {
	e := newEnv(t)
	fx := e.newTwoWeeksTenant(t)
	helga := e.petraTuesday(t, fx)
	e.placeCarer(t, fx.sandra, 7, 6)
	e.placeCarer(t, fx.melanie, 3, 6)
	url, calls := slowRoutes(t, 0)
	e.withRouting(url, 0)

	cells := e.suggest(t, fx, fx.Tokens["office"], helga, nil)

	routed := 0
	for _, cell := range cells {
		if cell["fits"] != true || cell["detourKm"] == nil {
			continue
		}
		if cell["distanceSource"] != "routing" || slices.ContainsFunc(cellReasons(cell), func(r string) bool { return strings.HasPrefix(r, "≈") }) {
			t.Fatalf("cell = %v, want every possible cell measured by road", cell)
		}
		routed++
	}
	if routed <= 20 {
		t.Errorf("%d routed cells, want those of all three placed carers", routed)
	}
	if got := calls.Load(); got > 12 {
		t.Errorf("%d requests for %d cells, want every leg asked for once", got, routed)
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
	if petra := cellOf(cells, fx.EmployeeID, "a", 2); petra["distanceSource"] != "haversine" || !slices.Contains(cellReasons(petra), "≈ +4 km Umweg") {
		t.Errorf("Petra's Tuesday = %v, want the estimate of 4 km marked ≈", petra)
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
