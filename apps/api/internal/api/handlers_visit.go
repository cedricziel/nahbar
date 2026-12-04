package api

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
)

const visitSelect = `
	SELECT v.id::text, v.client_id::text, c.first_name || ' ' || c.last_name,
	       c.street, c.zip, c.city, c.phone,
	       v.employee_id::text, e.first_name || ' ' || e.last_name,
	       v.service_type_id::text, s.name,
	       v.planned_start, v.planned_end, v.actual_start, v.actual_end, v.status,
	       v.price_cents, v.notes, v.signature_data, v.photo_urls::text, v.voice_note_url,
	       COALESCE(v.invoice_id::text,''),
	       ` + publishStateSQL + `, v.original_employee_id::text, oe.first_name || ' ' || oe.last_name
	FROM visits v
	JOIN clients c ON c.id=v.client_id
	JOIN employees e ON e.id=v.employee_id
	JOIN service_types s ON s.id=v.service_type_id
	LEFT JOIN employees oe ON oe.id=v.original_employee_id`

type checkInRequest struct {
	Lat       *float64   `json:"lat"`
	Lng       *float64   `json:"lng"`
	Accuracy  *float64   `json:"accuracy"`
	Timestamp *time.Time `json:"timestamp"`
}

type checkOutRequest struct {
	Lat           *float64   `json:"lat"`
	Lng           *float64   `json:"lng"`
	Accuracy      *float64   `json:"accuracy"`
	Timestamp     *time.Time `json:"timestamp"`
	Notes         string     `json:"notes"`
	SignatureData string     `json:"signatureData"`
	PhotoURLs     []string   `json:"photoUrls"`
	VoiceNoteURL  string     `json:"voiceNoteUrl"`
}

func (s *Server) listVisits(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	if c.Role == "client" {
		fail(w, http.StatusForbidden, "not allowed for this role")
		return
	}
	where := []string{"v.tenant_id=$1"}
	args := []any{c.TenantID}
	if c.Role == "field" {
		if c.EmployeeID == "" {
			fail(w, http.StatusForbidden, "user is not linked to an employee")
			return
		}
		args = append(args, c.EmployeeID)
		where = append(where, "v.employee_id=$"+itoa(len(args)), "v.published_at IS NOT NULL")
	}
	if v := strings.TrimSpace(r.URL.Query().Get("date")); v != "" {
		if d, err := parseDate(v); err == nil {
			args = append(args, d, d.AddDate(0, 0, 1))
			where = append(where, fmt.Sprintf("v.planned_start >= $%d AND v.planned_start < $%d", len(args)-1, len(args)))
		}
	}
	from := strings.TrimSpace(r.URL.Query().Get("from"))
	to := strings.TrimSpace(r.URL.Query().Get("to"))
	if from != "" || to != "" {
		if from == "" {
			from = to
		}
		fromDate, err1 := parseDate(from)
		toDate := fromDate
		var err2 error
		if to != "" {
			toDate, err2 = parseDate(to)
		}
		if err1 == nil && err2 == nil {
			args = append(args, fromDate, toDate.AddDate(0, 0, 1))
			where = append(where, fmt.Sprintf("v.planned_start >= $%d AND v.planned_start < $%d", len(args)-1, len(args)))
		}
	}
	if v := strings.TrimSpace(r.URL.Query().Get("status")); v != "" && v != "all" {
		args = append(args, v)
		where = append(where, "v.status=$"+itoa(len(args)))
	}
	if v := strings.TrimSpace(r.URL.Query().Get("employeeId")); v != "" && c.Role != "field" {
		args = append(args, v)
		where = append(where, "v.employee_id=$"+itoa(len(args)))
	}
	if v := strings.TrimSpace(r.URL.Query().Get("clientId")); v != "" {
		args = append(args, v)
		where = append(where, "v.client_id=$"+itoa(len(args)))
	}
	limit := 500
	if v := strings.TrimSpace(r.URL.Query().Get("limit")); v != "" {
		if n := atoiSafe(v); n > 0 && n <= 2000 {
			limit = n
		}
	}
	args = append(args, limit)

	rows, err := s.q(r).Query(r.Context(), visitSelect+" WHERE "+strings.Join(where, " AND ")+
		" ORDER BY v.planned_start LIMIT $"+itoa(len(args)), args...)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load visits")
		return
	}
	defer rows.Close()
	items := make([]Visit, 0, 64)
	for rows.Next() {
		item, err := scanVisit(rows)
		if err != nil {
			fail(w, http.StatusInternalServerError, "could not read visit")
			return
		}
		items = append(items, item)
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "total": len(items)})
}

func (s *Server) getVisit(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	id := chi.URLParam(r, "id")
	if !mustUUID(id) {
		fail(w, http.StatusBadRequest, "invalid visit id")
		return
	}
	item, err := scanVisit(s.q(r).QueryRow(r.Context(), visitSelect+" WHERE v.tenant_id=$1 AND v.id=$2", c.TenantID, id))
	if err != nil {
		fail(w, http.StatusNotFound, "visit not found")
		return
	}
	if !visitScopeOK(c.Role, c.EmployeeID, c.ClientID, item.EmployeeID, item.ClientID) {
		fail(w, http.StatusForbidden, "visit is not yours")
		return
	}
	if c.Role == "field" && item.PublishState == "draft" {
		fail(w, http.StatusNotFound, "visit not found")
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) checkIn(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	if c.Role == "client" {
		fail(w, http.StatusForbidden, "not allowed for this role")
		return
	}
	id := chi.URLParam(r, "id")
	if !mustUUID(id) {
		fail(w, http.StatusBadRequest, "invalid visit id")
		return
	}
	var req checkInRequest
	if err := decode(r, &req); err != nil && err != io.EOF {
		fail(w, http.StatusBadRequest, "invalid payload")
		return
	}

	var (
		employeeID, clientID, status, invoiceID string
		clientLat, clientLng                    float64
		clientName                              string
		plannedStart                            time.Time
		published                               bool
	)
	err := s.q(r).QueryRow(r.Context(), `
		SELECT v.employee_id::text, v.client_id::text, v.status, COALESCE(v.invoice_id::text,''),
		       c.lat, c.lng, c.first_name || ' ' || c.last_name, v.planned_start, v.published_at IS NOT NULL
		FROM visits v JOIN clients c ON c.id=v.client_id
		WHERE v.tenant_id=$1 AND v.id=$2`, c.TenantID, id).
		Scan(&employeeID, &clientID, &status, &invoiceID, &clientLat, &clientLng, &clientName, &plannedStart, &published)
	if err != nil || (c.Role == "field" && !published) {
		fail(w, http.StatusNotFound, "visit not found")
		return
	}
	if !visitScopeOK(c.Role, c.EmployeeID, c.ClientID, employeeID, clientID) {
		fail(w, http.StatusForbidden, "visit is not yours")
		return
	}
	if invoiceID != "" {
		fail(w, http.StatusConflict, "visit is already invoiced")
		return
	}
	if status == "completed" || status == "cancelled" || status == "missed" {
		fail(w, http.StatusConflict, "visit cannot be started from status "+status)
		return
	}

	now := time.Now()
	if req.Timestamp != nil {
		now = *req.Timestamp
	}
	if status == "planned" {
		_, err = s.q(r).Exec(r.Context(), `
			UPDATE visits SET status='in_progress', actual_start=$1, start_lat=$2, start_lng=$3, start_accuracy=$4
			WHERE tenant_id=$5 AND id=$6 AND status='planned'`,
			now, req.Lat, req.Lng, req.Accuracy, c.TenantID, id)
		if err != nil {
			fail(w, http.StatusInternalServerError, "could not check in")
			return
		}
		s.audit(r, "checkin", "visit", id, map[string]any{"status": "planned"}, map[string]any{"status": "in_progress", "actualStart": now})
		// First leg: previous completed visit of the day, else shorter of home/office.
		_ = s.createCheckInTrip(r.Context(), s.q(r), c.TenantID, employeeID, id, now, clientLat, clientLng, clientName)
	}

	item, err := scanVisit(s.q(r).QueryRow(r.Context(), visitSelect+" WHERE v.tenant_id=$1 AND v.id=$2", c.TenantID, id))
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load visit")
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) checkOut(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	if c.Role == "client" {
		fail(w, http.StatusForbidden, "not allowed for this role")
		return
	}
	id := chi.URLParam(r, "id")
	if !mustUUID(id) {
		fail(w, http.StatusBadRequest, "invalid visit id")
		return
	}
	var req checkOutRequest
	if err := decode(r, &req); err != nil && err != io.EOF {
		fail(w, http.StatusBadRequest, "invalid payload")
		return
	}

	var (
		employeeID, clientID, status, invoiceID string
		clientLat, clientLng, priceCents        float64
		clientName                              string
		published                               bool
	)
	err := s.q(r).QueryRow(r.Context(), `
		SELECT v.employee_id::text, v.client_id::text, v.status, COALESCE(v.invoice_id::text,''),
		       c.lat, c.lng, c.first_name || ' ' || c.last_name, v.price_cents, v.published_at IS NOT NULL
		FROM visits v JOIN clients c ON c.id=v.client_id
		WHERE v.tenant_id=$1 AND v.id=$2`, c.TenantID, id).
		Scan(&employeeID, &clientID, &status, &invoiceID, &clientLat, &clientLng, &clientName, &priceCents, &published)
	if err != nil || (c.Role == "field" && !published) {
		fail(w, http.StatusNotFound, "visit not found")
		return
	}
	if !visitScopeOK(c.Role, c.EmployeeID, c.ClientID, employeeID, clientID) {
		fail(w, http.StatusForbidden, "visit is not yours")
		return
	}
	if invoiceID != "" {
		fail(w, http.StatusConflict, "visit is already invoiced")
		return
	}
	if status != "in_progress" {
		if status == "completed" {
			item, _ := scanVisit(s.q(r).QueryRow(r.Context(), visitSelect+" WHERE v.tenant_id=$1 AND v.id=$2", c.TenantID, id))
			writeJSON(w, http.StatusOK, item)
			return
		}
		fail(w, http.StatusConflict, "visit is not in progress")
		return
	}

	end := time.Now()
	if req.Timestamp != nil {
		end = *req.Timestamp
	}
	photos, _ := json.Marshal(defaultStrings(req.PhotoURLs))
	_, err = s.q(r).Exec(r.Context(), `
		UPDATE visits SET status='completed', actual_end=$1, end_lat=$2, end_lng=$3, end_accuracy=$4,
		       notes=CASE WHEN $5 <> '' THEN $5 ELSE notes END,
		       signature_data=CASE WHEN $6 <> '' THEN $6 ELSE signature_data END,
		       photo_urls=CASE WHEN $7::jsonb <> '[]'::jsonb THEN $7::jsonb ELSE photo_urls END,
		       voice_note_url=CASE WHEN $8 <> '' THEN $8 ELSE voice_note_url END,
		       price_cents=CASE WHEN price_cents=0 THEN
		           COALESCE((SELECT price_cents FROM service_types WHERE id=visits.service_type_id),0)
		           ELSE price_cents END
		WHERE tenant_id=$9 AND id=$10 AND status='in_progress'`,
		end, req.Lat, req.Lng, req.Accuracy, req.Notes, req.SignatureData, string(photos), req.VoiceNoteURL,
		c.TenantID, id)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not check out")
		return
	}
	s.audit(r, "checkout", "visit", id, map[string]any{"status": "in_progress"}, map[string]any{"status": "completed", "actualEnd": end})
	_ = s.createCheckOutTrip(r.Context(), s.q(r), c.TenantID, employeeID, id, end, clientLat, clientLng, clientName)

	item, err := scanVisit(s.q(r).QueryRow(r.Context(), visitSelect+" WHERE v.tenant_id=$1 AND v.id=$2", c.TenantID, id))
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load visit")
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func scanVisit(row interface{ Scan(...any) error }) (Visit, error) {
	var item Visit
	var photos string
	err := row.Scan(&item.ID, &item.ClientID, &item.ClientName, &item.ClientStreet, &item.ClientZip,
		&item.ClientCity, &item.ClientPhone, &item.EmployeeID, &item.EmployeeName,
		&item.ServiceTypeID, &item.ServiceName, &item.PlannedStart, &item.PlannedEnd,
		&item.ActualStart, &item.ActualEnd, &item.Status, &item.PriceCents, &item.Notes,
		&item.SignatureData, &photos, &item.VoiceNoteURL, &item.InvoiceID,
		&item.PublishState, &item.OriginalEmployeeID, &item.OriginalEmployeeName)
	if err != nil {
		return item, err
	}
	_ = json.Unmarshal([]byte(photos), &item.PhotoURLs)
	if item.PhotoURLs == nil {
		item.PhotoURLs = []string{}
	}
	return item, nil
}

func visitScopeOK(role, claimEmployee, claimClient, visitEmployee, visitClient string) bool {
	switch role {
	case "field":
		return claimEmployee != "" && claimEmployee == visitEmployee
	case "client":
		return claimClient != "" && claimClient == visitClient
	default:
		return true
	}
}

func defaultStrings(v []string) []string {
	if v == nil {
		return []string{}
	}
	return v
}

func (s *Server) createCheckInTrip(ctx context.Context, q Querier, tenantID, employeeID, visitID string, at time.Time, toLat, toLng float64, toName string) error {
	var (
		fromLabel string
		fromLat   float64
		fromLng   float64
		found     bool
	)
	dayStart := truncateDay(at)
	err := q.QueryRow(ctx, `
		SELECT c.first_name || ' ' || c.last_name, c.lat, c.lng
		FROM visits v JOIN clients c ON c.id=v.client_id
		WHERE v.tenant_id=$1 AND v.employee_id=$2 AND v.id<>$3 AND v.status='completed'
		  AND v.planned_start >= $4 AND v.planned_start < $5
		ORDER BY COALESCE(v.actual_end, v.planned_end) DESC LIMIT 1`,
		tenantID, employeeID, visitID, dayStart, dayStart.AddDate(0, 0, 1)).
		Scan(&fromLabel, &fromLat, &fromLng)
	if err == nil {
		found = true
	}
	if !found {
		fromLabel, fromLat, fromLng = s.shorterStart(ctx, q, tenantID, employeeID, toLat, toLng)
	}
	if fromLabel == "" {
		return nil
	}
	_, err = s.insertTrip(ctx, q, tenantID, employeeID, visitID, at, fromLabel, fromLat, fromLng, toName, toLat, toLng)
	return err
}

func (s *Server) createCheckOutTrip(ctx context.Context, q Querier, tenantID, employeeID, visitID string, at time.Time, fromLat, fromLng float64, fromName string) error {
	var (
		toLabel string
		toLat   float64
		toLng   float64
		found   bool
	)
	dayStart := truncateDay(at)
	err := q.QueryRow(ctx, `
		SELECT c.first_name || ' ' || c.last_name, c.lat, c.lng
		FROM visits v JOIN clients c ON c.id=v.client_id
		WHERE v.tenant_id=$1 AND v.employee_id=$2 AND v.id<>$3 AND v.status='planned'
		  AND v.planned_start >= $4 AND v.planned_start < $5
		ORDER BY v.planned_start LIMIT 1`,
		tenantID, employeeID, visitID, at, dayStart.AddDate(0, 0, 1)).
		Scan(&toLabel, &toLat, &toLng)
	if err == nil {
		found = true
	}
	if !found {
		toLabel, toLat, toLng = s.shorterStart(ctx, q, tenantID, employeeID, fromLat, fromLng)
	}
	if toLabel == "" {
		return nil
	}
	_, err = s.insertTrip(ctx, q, tenantID, employeeID, visitID, at, fromName, fromLat, fromLng, toLabel, toLat, toLng)
	return err
}

// shorterStart picks the shorter leg between the employee's home or the
// tenant office and the given target. It returns the origin label and coords.
func (s *Server) shorterStart(ctx context.Context, q Querier, tenantID, employeeID string, toLat, toLng float64) (string, float64, float64) {
	var (
		homeLabel, officeLabel string
		homeLat, homeLng       float64
		officeLat, officeLng   float64
	)
	_ = q.QueryRow(ctx, `
		SELECT COALESCE(NULLIF(home_address,''),'Wohnort'), home_lat, home_lng
		FROM employees WHERE tenant_id=$1 AND id=$2`, tenantID, employeeID).
		Scan(&homeLabel, &homeLat, &homeLng)
	_ = q.QueryRow(ctx, `
		SELECT COALESCE(NULLIF(office_address,''),'Büro'), office_lat, office_lng
		FROM tenants WHERE id=$1`, tenantID).
		Scan(&officeLabel, &officeLat, &officeLng)
	homeKm, _ := s.legDistance(ctx, homeLat, homeLng, toLat, toLng)
	officeKm, _ := s.legDistance(ctx, officeLat, officeLng, toLat, toLng)
	if officeKm < homeKm {
		return officeLabel, officeLat, officeLng
	}
	return homeLabel, homeLat, homeLng
}

func (s *Server) insertTrip(ctx context.Context, q Querier, tenantID, employeeID, visitID string, at time.Time, fromLabel string, fromLat, fromLng float64, toLabel string, toLat, toLng float64) (string, error) {
	km, source := s.legDistance(ctx, fromLat, fromLng, toLat, toLng)
	if km <= 0 {
		return "", nil
	}
	amount := int(math.Round(km * 30))
	var id string
	err := q.QueryRow(ctx, `
		INSERT INTO trips (tenant_id, employee_id, visit_id, trip_date, from_label, from_lat, from_lng,
			to_label, to_lat, to_lng, distance_km, distance_source, rate_cents, amount_cents, status)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,30,$13,'complete') RETURNING id::text`,
		tenantID, employeeID, nilIfEmpty(visitID), truncateDay(at), fromLabel, fromLat, fromLng,
		toLabel, toLat, toLng, km, source, amount).Scan(&id)
	return id, err
}

// legDistance prefers OSRM when configured and falls back to haversine * 1.3.
func (s *Server) legDistance(ctx context.Context, fromLat, fromLng, toLat, toLng float64) (float64, string) {
	if fromLat == 0 && fromLng == 0 || toLat == 0 && toLng == 0 {
		return 0, "haversine"
	}
	if base := strings.TrimSpace(s.cfg.OSRMURL); base != "" {
		km, err := osrmDistance(ctx, base, fromLat, fromLng, toLat, toLng)
		if err == nil && km > 0 {
			return roundKm(km), "routing"
		}
	}
	return roundKm(haversineKm(fromLat, fromLng, toLat, toLng) * 1.3), "haversine"
}

func osrmDistance(ctx context.Context, base string, fromLat, fromLng, toLat, toLng float64) (float64, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	url := fmt.Sprintf("%s/route/v1/driving/%f,%f;%f,%f?overview=false",
		strings.TrimSuffix(base, "/"), fromLng, fromLat, toLng, toLat)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return 0, err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return 0, err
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
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&out); err != nil {
		return 0, err
	}
	if out.Code != "Ok" || len(out.Routes) == 0 {
		return 0, fmt.Errorf("osrm returned %s", out.Code)
	}
	return out.Routes[0].Distance / 1000.0, nil
}

func haversineKm(lat1, lng1, lat2, lng2 float64) float64 {
	const radius = 6371.0
	toRad := func(v float64) float64 { return v * math.Pi / 180 }
	dLat := toRad(lat2 - lat1)
	dLng := toRad(lng2 - lng1)
	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(toRad(lat1))*math.Cos(toRad(lat2))*math.Sin(dLng/2)*math.Sin(dLng/2)
	return 2 * radius * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
}

func roundKm(v float64) float64 {
	return math.Round(v*10) / 10
}

func atoiSafe(s string) int {
	n := 0
	for _, r := range s {
		if r < '0' || r > '9' {
			return 0
		}
		n = n*10 + int(r-'0')
		if n > 1000000 {
			return 0
		}
	}
	return n
}
