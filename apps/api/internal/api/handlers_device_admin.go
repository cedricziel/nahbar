package api

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
)

// UserDevice is a device of a login as the people who manage it see it.
type UserDevice struct {
	ID          string     `json:"id"`
	Name        string     `json:"name"`
	Status      string     `json:"status"`
	RequestedAt time.Time  `json:"requestedAt"`
	DecidedAt   *time.Time `json:"decidedAt"`
	DecidedBy   *string    `json:"decidedBy"`
	LastLoginAt *time.Time `json:"lastLoginAt"`
}

// DeviceRequest is an open request for approval with the login it is for.
type DeviceRequest struct {
	ID          string    `json:"id"`
	UserID      string    `json:"userId"`
	UserName    string    `json:"userName"`
	Name        string    `json:"name"`
	RequestedAt time.Time `json:"requestedAt"`
}

// listUserDevices lists the approved devices and open requests of a login.
func (s *Server) listUserDevices(w http.ResponseWriter, r *http.Request) {
	u, _, ok := s.managedTarget(w, r)
	if !ok {
		return
	}
	rows, err := s.q(r).Query(r.Context(), `
		SELECT d.id::text, d.name, d.status, d.requested_at, d.decided_at, dec.name, d.last_login_at
		FROM user_devices d LEFT JOIN users dec ON dec.id = d.decided_by
		WHERE d.user_id = $1 AND d.status IN ('approved', 'pending')
		ORDER BY d.status, d.requested_at`, u.ID)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load devices")
		return
	}
	items, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (UserDevice, error) {
		var d UserDevice
		err := row.Scan(&d.ID, &d.Name, &d.Status, &d.RequestedAt, &d.DecidedAt, &d.DecidedBy, &d.LastLoginAt)
		return d, err
	})
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load devices")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

// listDeviceRequests lists the open requests of the logins the caller manages.
func (s *Server) listDeviceRequests(w http.ResponseWriter, r *http.Request) {
	catalog, err := s.roleCatalog(r)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load device requests")
		return
	}
	rows, err := s.q(r).Query(r.Context(), `
		SELECT id::text, user_id::text, name, requested_at FROM user_devices
		WHERE status = 'pending' ORDER BY requested_at`)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load device requests")
		return
	}
	pending, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (DeviceRequest, error) {
		var d DeviceRequest
		err := row.Scan(&d.ID, &d.UserID, &d.Name, &d.RequestedAt)
		return d, err
	})
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load device requests")
		return
	}
	logins := map[string]UserAccount{}
	items := []DeviceRequest{}
	for _, req := range pending {
		u, seen := logins[req.UserID]
		if !seen {
			if u, err = s.loadUser(r, req.UserID, catalog); err != nil {
				fail(w, http.StatusInternalServerError, "could not load device requests")
				return
			}
			logins[req.UserID] = u
		}
		if u.Manageable {
			req.UserName = u.Name
			items = append(items, req)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

// deviceOf loads the device named in the URL among the login's devices.
func (s *Server) deviceOf(w http.ResponseWriter, r *http.Request, userID string) (UserDevice, bool) {
	var d UserDevice
	err := s.q(r).QueryRow(r.Context(), `
		SELECT id::text, name, status FROM user_devices WHERE id::text = $1 AND user_id = $2 FOR UPDATE`,
		chi.URLParam(r, "deviceId"), userID).Scan(&d.ID, &d.Name, &d.Status)
	if err != nil {
		fail(w, http.StatusNotFound, "device not found")
		return d, false
	}
	return d, true
}

// decideDevice sets the device's status and records who decided it.
func (s *Server) decideDevice(r *http.Request, userID, deviceID, status string) error {
	_, err := s.q(r).Exec(r.Context(), `
		UPDATE user_devices SET status = $3, decided_at = now(), decided_by = $4
		WHERE id = $1 AND user_id = $2`, deviceID, userID, status, claimsFrom(r.Context()).UserID)
	return err
}

// approveDevice approves a requested device. The devices listed in signOut
// are removed at the same time, as when a phone is replaced.
func (s *Server) approveDevice(w http.ResponseWriter, r *http.Request) {
	var req struct {
		SignOut []string `json:"signOut"`
	}
	if err := decode(r, &req); err != nil {
		fail(w, http.StatusBadRequest, "invalid payload")
		return
	}
	u, _, ok := s.managedTarget(w, r)
	if !ok {
		return
	}
	d, ok := s.deviceOf(w, r, u.ID)
	if !ok {
		return
	}
	if d.Status != "pending" {
		fail(w, http.StatusConflict, "device is not awaiting approval")
		return
	}
	for _, old := range req.SignOut {
		if !mustUUID(old) || old == d.ID {
			fail(w, http.StatusBadRequest, "invalid payload")
			return
		}
		tag, err := s.q(r).Exec(r.Context(), `
			UPDATE user_devices SET status = 'removed', decided_at = now(), decided_by = $3
			WHERE id = $1 AND user_id = $2 AND status = 'approved'`, old, u.ID, claimsFrom(r.Context()).UserID)
		if err != nil {
			fail(w, http.StatusInternalServerError, "could not approve the device")
			return
		}
		if tag.RowsAffected() == 0 {
			fail(w, http.StatusNotFound, "device not found")
			return
		}
	}
	if err := s.decideDevice(r, u.ID, d.ID, "approved"); err != nil {
		fail(w, http.StatusInternalServerError, "could not approve the device")
		return
	}
	s.audit(r, "approve_device", "user", u.ID, nil, map[string]any{"deviceId": d.ID, "name": d.Name, "signedOut": req.SignOut})
	w.WriteHeader(http.StatusNoContent)
}

// rejectDevice refuses a requested device; it stays refused when it asks again.
func (s *Server) rejectDevice(w http.ResponseWriter, r *http.Request) {
	u, _, ok := s.managedTarget(w, r)
	if !ok {
		return
	}
	d, ok := s.deviceOf(w, r, u.ID)
	if !ok {
		return
	}
	if d.Status != "pending" {
		fail(w, http.StatusConflict, "device is not awaiting approval")
		return
	}
	if err := s.decideDevice(r, u.ID, d.ID, "rejected"); err != nil {
		fail(w, http.StatusInternalServerError, "could not reject the device")
		return
	}
	s.audit(r, "reject_device", "user", u.ID, nil, map[string]any{"deviceId": d.ID, "name": d.Name})
	w.WriteHeader(http.StatusNoContent)
}

// removeDevice signs a device out: its sessions end with the next request,
// and signing in from it asks for approval again.
func (s *Server) removeDevice(w http.ResponseWriter, r *http.Request) {
	u, _, ok := s.managedTarget(w, r)
	if !ok {
		return
	}
	d, ok := s.deviceOf(w, r, u.ID)
	if !ok {
		return
	}
	if d.Status == "removed" {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if err := s.decideDevice(r, u.ID, d.ID, "removed"); err != nil {
		fail(w, http.StatusInternalServerError, "could not remove the device")
		return
	}
	s.audit(r, "remove_device", "user", u.ID, nil, map[string]any{"deviceId": d.ID, "name": d.Name})
	w.WriteHeader(http.StatusNoContent)
}
