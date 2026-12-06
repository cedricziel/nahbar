package api

import (
	"context"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5"

	"matthias/api/internal/db"
)

// device is what the app reports about itself at sign-in: a random key it
// keeps and a name the person gave the device.
type device struct {
	ID   string `json:"deviceId"`
	Name string `json:"deviceName"`
}

func (d device) normalized() device {
	d.ID = strings.TrimSpace(d.ID)
	d.Name = strings.TrimSpace(d.Name)
	if r := []rune(d.Name); len(r) > 80 {
		d.Name = string(r[:80])
	}
	return d
}

func (d device) valid() bool { return len(d.ID) >= 8 && len(d.ID) <= 128 }

// deviceFailures are the refusals of a sign-in by the device approval.
var (
	errDeviceRequired = &loginFailure{status: http.StatusForbidden, message: "a device id is required"}
	errDevicePending  = &loginFailure{status: http.StatusForbidden, message: "device awaits approval"}
	errDeviceRejected = &loginFailure{status: http.StatusForbidden, message: "device was rejected"}
)

// admitDevice applies the tenant's device approval to a staff login that
// passed the password check. It returns the device row the session is bound
// to, or "" when the tenant does not require approval. An unknown or removed
// device files a request for approval, which outlives the refused sign-in.
func (s *Server) admitDevice(ctx context.Context, c *Caller, d device) (string, *loginFailure) {
	var id string
	var failure *loginFailure
	err := s.withTenantTx(ctx, db.Actor{TenantID: c.TenantID, Channel: "app", UserID: c.UserID}, func(tx pgx.Tx) error {
		var required bool
		if err := tx.QueryRow(ctx, `SELECT device_approval FROM tenants WHERE id=$1`, c.TenantID).Scan(&required); err != nil {
			return err
		}
		if !required || c.ClientID != "" {
			return nil
		}
		// The last active office login may sign in anywhere: it approves
		// devices and switches the duty off, so losing its device must not
		// lock the tenant out.
		var lastOffice bool
		if err := tx.QueryRow(ctx, `
			SELECT EXISTS (SELECT 1 FROM user_roles WHERE user_id = $1 AND role_key = 'buero')
			   AND NOT EXISTS (SELECT 1 FROM users u JOIN user_roles ur ON ur.user_id = u.id AND ur.role_key = 'buero'
			                   WHERE u.active AND u.id <> $1)`, c.UserID).Scan(&lastOffice); err != nil {
			return err
		}
		if lastOffice {
			return nil
		}
		if !d.valid() {
			failure = errDeviceRequired
			return nil
		}
		var status string
		err := tx.QueryRow(ctx, `
			INSERT INTO user_devices (tenant_id, user_id, key_hash, name, status)
			VALUES ($1, $2, $3, $4, 'pending')
			ON CONFLICT (user_id, key_hash) DO UPDATE SET
				status = CASE WHEN user_devices.status = 'removed' THEN 'pending' ELSE user_devices.status END,
				requested_at = CASE WHEN user_devices.status = 'removed' THEN now() ELSE user_devices.requested_at END,
				name = CASE WHEN user_devices.status = 'removed' THEN EXCLUDED.name ELSE user_devices.name END,
				last_login_at = CASE WHEN user_devices.status = 'approved' THEN now() ELSE user_devices.last_login_at END
			RETURNING id::text, status`,
			c.TenantID, c.UserID, hashAPIKey(d.ID), d.Name).Scan(&id, &status)
		switch {
		case err != nil:
			return err
		case status == "pending":
			failure = errDevicePending
		case status == "rejected":
			failure = errDeviceRejected
		}
		return nil
	})
	if err != nil {
		return "", &loginFailure{status: http.StatusInternalServerError, message: "could not check the device"}
	}
	if failure != nil {
		return "", failure
	}
	return id, nil
}

// approveOwnDevice records d as approved for the login, without a request.
func approveOwnDevice(ctx context.Context, q Querier, tenantID, userID string, d device) error {
	_, err := q.Exec(ctx, `
		INSERT INTO user_devices (tenant_id, user_id, key_hash, name, status, decided_at)
		VALUES ($1, $2, $3, $4, 'approved', now())
		ON CONFLICT (user_id, key_hash) DO UPDATE SET status = 'approved', decided_at = now(), name = EXCLUDED.name`,
		tenantID, userID, hashAPIKey(d.ID), d.Name)
	return err
}

// deviceSessionValid reports whether the device a token is bound to is still
// approved; a token without a device is not bound to one.
func deviceSessionValid(ctx context.Context, q Querier, c *Caller) bool {
	if c.DeviceID == "" {
		return true
	}
	var ok bool
	err := q.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM user_devices WHERE id=$1 AND user_id=$2 AND status='approved')`,
		c.DeviceID, c.UserID).Scan(&ok)
	return err == nil && ok
}

type deviceApprovalRequest struct {
	Required *bool `json:"required"`
	device
}

// setDeviceApproval switches the tenant's device approval. Switching it on
// needs the caller's device and approves it, so they keep signing in there.
func (s *Server) setDeviceApproval(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	var req deviceApprovalRequest
	if err := decode(r, &req); err != nil || req.Required == nil {
		fail(w, http.StatusBadRequest, "required is required")
		return
	}
	d := req.normalized()
	if *req.Required && !d.valid() {
		fail(w, http.StatusBadRequest, "switching on device approval needs the caller's device")
		return
	}
	if *req.Required {
		if err := approveOwnDevice(r.Context(), s.q(r), c.TenantID, c.UserID, d); err != nil {
			fail(w, http.StatusInternalServerError, "could not save the device approval")
			return
		}
	}
	if _, err := s.q(r).Exec(r.Context(), `UPDATE tenants SET device_approval=$1 WHERE id=$2`, *req.Required, c.TenantID); err != nil {
		fail(w, http.StatusInternalServerError, "could not save the device approval")
		return
	}
	s.audit(r, "update", "device_approval", c.TenantID, nil, map[string]any{"required": *req.Required})
	writeJSON(w, http.StatusOK, map[string]any{"deviceApproval": *req.Required})
}
