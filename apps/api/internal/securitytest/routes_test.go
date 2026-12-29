// Package securitytest checks tenant isolation, roles and object access of a
// running API from the outside. The route table below is the black-box suite's
// map of the API; TestRouteTableMatchesRouter keeps it in step with the router,
// so a new route fails the build until it is classified here.
package securitytest

import (
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"matthias/api/internal/api"
	"matthias/api/internal/config"
)

var allRoles = []string{"office", "pdl", "teamlead", "field", "client"}

// route describes who may call an endpoint. Roles lists the roles the router
// lets through; nil means every authenticated role (the handler may still
// narrow the data). Kind names the resource family of the {id} parameter.
type route struct {
	Method, Pattern string
	Public          bool
	Roles           []string
	Kind            string
}

var (
	office            = []string{"office"}
	officePDL         = []string{"office", "pdl"}
	officePDLTeamlead = []string{"office", "pdl", "teamlead"}
	staff             = []string{"office", "pdl", "teamlead", "field"}
)

var routes = []route{
	{Method: "GET", Pattern: "/healthz", Public: true},
	{Method: "GET", Pattern: "/readyz", Public: true},
	{Method: "POST", Pattern: "/api/v1/auth/login", Public: true},
	{Method: "POST", Pattern: "/api/v1/auth/forgot-password", Public: true},
	{Method: "POST", Pattern: "/api/v1/auth/set-password", Public: true},
	{Method: "POST", Pattern: "/api/v1/telemetry/v1/{signal}", Public: true},
	{Method: "POST", Pattern: "/mcp"},

	{Method: "GET", Pattern: "/api/v1/me"},
	{Method: "GET", Pattern: "/api/v1/notices"},
	{Method: "POST", Pattern: "/api/v1/notices/{id}/read"},
	{Method: "GET", Pattern: "/api/v1/modules"},
	{Method: "PUT", Pattern: "/api/v1/modules/{key}", Roles: office},
	{Method: "GET", Pattern: "/api/v1/permissions"},
	{Method: "GET", Pattern: "/api/v1/roles", Roles: officePDLTeamlead},
	{Method: "POST", Pattern: "/api/v1/roles", Roles: office},
	{Method: "PUT", Pattern: "/api/v1/roles/{key}", Roles: office},
	{Method: "DELETE", Pattern: "/api/v1/roles/{key}", Roles: office},
	{Method: "POST", Pattern: "/api/v1/auth/password"},
	{Method: "GET", Pattern: "/api/v1/assistant/capabilities"},
	{Method: "POST", Pattern: "/api/v1/assistant/chat"},
	{Method: "POST", Pattern: "/api/v1/assistant/confirm"},

	{Method: "GET", Pattern: "/api/v1/users", Roles: officePDLTeamlead},
	{Method: "POST", Pattern: "/api/v1/users", Roles: officePDLTeamlead},
	{Method: "POST", Pattern: "/api/v1/users/{id}/block", Roles: officePDLTeamlead, Kind: "user"},
	{Method: "POST", Pattern: "/api/v1/users/{id}/unblock", Roles: officePDLTeamlead, Kind: "user"},
	{Method: "PUT", Pattern: "/api/v1/users/{id}/role", Roles: officePDLTeamlead, Kind: "user"},
	{Method: "PUT", Pattern: "/api/v1/users/{id}/roles", Roles: officePDLTeamlead, Kind: "user"},
	{Method: "POST", Pattern: "/api/v1/users/{id}/password-reset", Roles: officePDLTeamlead, Kind: "user"},
	{Method: "POST", Pattern: "/api/v1/users/{id}/invitation", Roles: officePDLTeamlead, Kind: "user"},
	{Method: "GET", Pattern: "/api/v1/users/{id}/devices", Roles: officePDLTeamlead, Kind: "user"},
	{Method: "POST", Pattern: "/api/v1/users/{id}/devices/{deviceId}/approve", Roles: officePDLTeamlead, Kind: "user"},
	{Method: "POST", Pattern: "/api/v1/users/{id}/devices/{deviceId}/reject", Roles: officePDLTeamlead, Kind: "user"},
	{Method: "DELETE", Pattern: "/api/v1/users/{id}/devices/{deviceId}", Roles: officePDLTeamlead, Kind: "user"},
	{Method: "GET", Pattern: "/api/v1/device-requests", Roles: officePDLTeamlead},

	{Method: "GET", Pattern: "/api/v1/changes", Roles: officePDL},
	{Method: "GET", Pattern: "/api/v1/access", Roles: officePDL},
	{Method: "GET", Pattern: "/api/v1/history/{entity}/{id}", Roles: officePDL, Kind: "client"},
	{Method: "GET", Pattern: "/api/v1/history/{entity}/{id}/{version}", Roles: officePDL, Kind: "client"},

	{Method: "GET", Pattern: "/api/v1/api-keys"},
	{Method: "POST", Pattern: "/api/v1/api-keys", Roles: officePDL},
	{Method: "DELETE", Pattern: "/api/v1/api-keys/{id}", Roles: officePDL, Kind: "apiKey"},

	{Method: "GET", Pattern: "/api/v1/dashboard", Roles: []string{"office", "pdl", "teamlead", "field"}},

	{Method: "GET", Pattern: "/api/v1/clients"},
	{Method: "POST", Pattern: "/api/v1/clients", Roles: officePDL},
	{Method: "POST", Pattern: "/api/v1/postcodes/lookup", Roles: officePDL},
	{Method: "POST", Pattern: "/api/v1/import/clients/preview", Roles: officePDL},
	{Method: "POST", Pattern: "/api/v1/import/clients", Roles: officePDL},
	{Method: "POST", Pattern: "/api/v1/import/payers/preview", Roles: officePDL},
	{Method: "POST", Pattern: "/api/v1/import/payers", Roles: officePDL},
	{Method: "GET", Pattern: "/api/v1/import/presets"},
	{Method: "POST", Pattern: "/api/v1/import/presets"},
	{Method: "DELETE", Pattern: "/api/v1/import/presets/{id}"},
	{Method: "GET", Pattern: "/api/v1/clients/{id}", Kind: "client"},
	{Method: "PUT", Pattern: "/api/v1/clients/{id}", Roles: officePDL, Kind: "client"},
	{Method: "GET", Pattern: "/api/v1/clients/{id}/care-levels", Roles: []string{"office", "pdl", "teamlead", "client"}, Kind: "client"},
	{Method: "POST", Pattern: "/api/v1/clients/{id}/care-levels", Roles: officePDL, Kind: "client"},
	{Method: "PUT", Pattern: "/api/v1/clients/{id}/care-levels/{entryId}", Roles: officePDL, Kind: "client"},
	{Method: "DELETE", Pattern: "/api/v1/clients/{id}/care-levels/{entryId}", Roles: officePDL, Kind: "client"},
	{Method: "PUT", Pattern: "/api/v1/clients/{id}/assignment-defaults", Roles: officePDL, Kind: "client"},
	{Method: "GET", Pattern: "/api/v1/clients/{id}/proof.pdf", Roles: []string{"office", "pdl", "client"}, Kind: "client"},
	{Method: "GET", Pattern: "/api/v1/clients/{id}/budget-account", Roles: []string{"office", "pdl", "teamlead", "client"}, Kind: "client"},
	{Method: "GET", Pattern: "/api/v1/clients/{id}/addon-prices", Roles: []string{"office", "pdl", "client"}, Kind: "client"},
	{Method: "POST", Pattern: "/api/v1/clients/{id}/addon-prices", Roles: office, Kind: "client"},
	{Method: "PUT", Pattern: "/api/v1/clients/{id}/addon-prices/{priceId}", Roles: office, Kind: "client"},
	{Method: "DELETE", Pattern: "/api/v1/clients/{id}/addon-prices/{priceId}", Roles: office, Kind: "client"},
	{Method: "POST", Pattern: "/api/v1/clients/{id}/budget-adjustments", Roles: officePDL, Kind: "client"},
	{Method: "DELETE", Pattern: "/api/v1/clients/{id}/budget-adjustments/{adjustmentId}", Roles: officePDL, Kind: "client"},
	{Method: "GET", Pattern: "/api/v1/clients/{id}/contract-end", Roles: officePDL, Kind: "client"},
	{Method: "GET", Pattern: "/api/v1/clients/{id}/documents", Roles: officePDL, Kind: "client"},
	{Method: "POST", Pattern: "/api/v1/clients/{id}/documents", Roles: officePDL, Kind: "client"},
	{Method: "GET", Pattern: "/api/v1/clients/{id}/documents/{documentId}", Roles: officePDL, Kind: "client"},
	{Method: "GET", Pattern: "/api/v1/clients/{id}/photo", Kind: "client"},
	{Method: "PUT", Pattern: "/api/v1/clients/{id}/photo", Roles: officePDL, Kind: "client"},
	{Method: "DELETE", Pattern: "/api/v1/clients/{id}/photo", Roles: officePDL, Kind: "client"},
	{Method: "GET", Pattern: "/api/v1/clients/{id}/export", Roles: officePDL, Kind: "client"},
	{Method: "GET", Pattern: "/api/v1/clients/{id}/erasure", Roles: officePDL, Kind: "client"},
	{Method: "POST", Pattern: "/api/v1/clients/{id}/erasure", Roles: officePDL, Kind: "client"},

	{Method: "GET", Pattern: "/api/v1/webhooks", Roles: office},
	{Method: "POST", Pattern: "/api/v1/webhooks", Roles: office},
	{Method: "GET", Pattern: "/api/v1/webhooks/event-types", Roles: office},
	{Method: "GET", Pattern: "/api/v1/webhooks/{id}", Roles: office, Kind: "webhook"},
	{Method: "PATCH", Pattern: "/api/v1/webhooks/{id}", Roles: office, Kind: "webhook"},
	{Method: "DELETE", Pattern: "/api/v1/webhooks/{id}", Roles: office, Kind: "webhook"},
	{Method: "POST", Pattern: "/api/v1/webhooks/{id}/rotate-secret", Roles: office, Kind: "webhook"},
	{Method: "POST", Pattern: "/api/v1/webhooks/{id}/test", Roles: office, Kind: "webhook"},
	{Method: "GET", Pattern: "/api/v1/webhooks/{id}/deliveries", Roles: office, Kind: "webhook"},
	{Method: "POST", Pattern: "/api/v1/webhooks/{id}/deliveries/{deliveryId}/retry", Roles: office, Kind: "webhook"},

	{Method: "GET", Pattern: "/api/v1/chat/rooms", Roles: staff},
	{Method: "POST", Pattern: "/api/v1/chat/rooms", Roles: officePDLTeamlead},
	{Method: "PATCH", Pattern: "/api/v1/chat/rooms/{id}", Roles: officePDLTeamlead, Kind: "chatRoom"},
	{Method: "POST", Pattern: "/api/v1/chat/rooms/{id}/takeover", Roles: officePDLTeamlead, Kind: "chatRoom"},
	{Method: "POST", Pattern: "/api/v1/chat/rooms/{id}/archive", Roles: officePDLTeamlead, Kind: "chatRoom"},
	{Method: "PUT", Pattern: "/api/v1/chat/rooms/{id}/mute", Roles: staff, Kind: "chatRoom"},
	{Method: "GET", Pattern: "/api/v1/chat/rooms/{id}/members", Roles: staff, Kind: "chatRoom"},
	{Method: "GET", Pattern: "/api/v1/chat/rooms/{id}/messages", Roles: staff, Kind: "chatRoom"},
	{Method: "POST", Pattern: "/api/v1/chat/rooms/{id}/messages", Roles: staff, Kind: "chatRoom"},
	{Method: "GET", Pattern: "/api/v1/chat/rooms/{id}/messages/{messageId}/replies", Roles: staff, Kind: "chatMessage"},
	{Method: "POST", Pattern: "/api/v1/chat/rooms/{id}/messages/{messageId}/replies", Roles: staff, Kind: "chatMessage"},
	{Method: "POST", Pattern: "/api/v1/chat/rooms/{id}/messages/{messageId}/reactions", Roles: staff, Kind: "chatMessage"},
	{Method: "DELETE", Pattern: "/api/v1/chat/rooms/{id}/messages/{messageId}", Roles: officePDL, Kind: "chatMessage"},
	{Method: "POST", Pattern: "/api/v1/chat/rooms/{id}/read", Roles: staff, Kind: "chatRoom"},
	{Method: "GET", Pattern: "/api/v1/chat/counters", Roles: staff},
	{Method: "GET", Pattern: "/api/v1/chat/candidates", Roles: officePDLTeamlead},

	{Method: "GET", Pattern: "/api/v1/employees"},
	{Method: "POST", Pattern: "/api/v1/employees", Roles: officePDL},
	{Method: "POST", Pattern: "/api/v1/import/employees/preview", Roles: officePDL},
	{Method: "POST", Pattern: "/api/v1/import/employees", Roles: officePDL},
	{Method: "GET", Pattern: "/api/v1/employees/{id}", Kind: "employee"},
	{Method: "PUT", Pattern: "/api/v1/employees/{id}", Roles: officePDL, Kind: "employee"},
	{Method: "GET", Pattern: "/api/v1/employees/personnel-sheets.csv", Roles: office},
	{Method: "GET", Pattern: "/api/v1/employees/{id}/personnel-sheet.pdf", Roles: office, Kind: "employee"},
	{Method: "GET", Pattern: "/api/v1/employees/{id}/wages", Roles: officePDLTeamlead, Kind: "employee"},
	{Method: "POST", Pattern: "/api/v1/employees/{id}/contract-decision", Roles: officePDL, Kind: "employee"},
	{Method: "GET", Pattern: "/api/v1/contract-decisions/open", Roles: officePDL},
	{Method: "POST", Pattern: "/api/v1/employees/{id}/wages", Roles: office, Kind: "employee"},
	{Method: "DELETE", Pattern: "/api/v1/employees/{id}/wages/{wageId}", Roles: office, Kind: "employee"},
	{Method: "GET", Pattern: "/api/v1/employees/{id}/export", Roles: officePDL, Kind: "employee"},
	{Method: "GET", Pattern: "/api/v1/employees/{id}/documents", Roles: officePDL, Kind: "employee"},
	{Method: "POST", Pattern: "/api/v1/employees/{id}/documents", Roles: office, Kind: "employee"},
	{Method: "GET", Pattern: "/api/v1/employees/{id}/documents/{documentId}", Roles: officePDL, Kind: "employee"},
	{Method: "PUT", Pattern: "/api/v1/employees/{id}/documents/{documentId}", Roles: office, Kind: "employee"},
	{Method: "DELETE", Pattern: "/api/v1/employees/{id}/documents/{documentId}", Roles: office, Kind: "employee"},
	{Method: "GET", Pattern: "/api/v1/employees/{id}/erasure", Roles: officePDL, Kind: "employee"},
	{Method: "POST", Pattern: "/api/v1/employees/{id}/erasure", Roles: officePDL, Kind: "employee"},

	{Method: "GET", Pattern: "/api/v1/service-types"},
	{Method: "POST", Pattern: "/api/v1/service-types", Roles: officePDL},
	{Method: "PUT", Pattern: "/api/v1/service-types/{id}", Roles: officePDL, Kind: "serviceType"},
	{Method: "DELETE", Pattern: "/api/v1/service-types/{id}", Roles: officePDL, Kind: "serviceType"},
	{Method: "GET", Pattern: "/api/v1/payers"},
	{Method: "GET", Pattern: "/api/v1/payers/{id}", Roles: officePDLTeamlead, Kind: "payer"},
	{Method: "POST", Pattern: "/api/v1/payers", Roles: officePDL},
	{Method: "PUT", Pattern: "/api/v1/payers/{id}", Roles: officePDL, Kind: "payer"},
	{Method: "DELETE", Pattern: "/api/v1/payers/{id}", Roles: officePDL, Kind: "payer"},
	{Method: "GET", Pattern: "/api/v1/tenant"},
	{Method: "PUT", Pattern: "/api/v1/tenant", Roles: []string{"office"}},
	{Method: "PUT", Pattern: "/api/v1/tenant/retention", Roles: []string{"office"}},
	{Method: "GET", Pattern: "/api/v1/tenant/client-numbers", Roles: []string{"office"}},
	{Method: "PUT", Pattern: "/api/v1/tenant/client-numbers", Roles: []string{"office"}},
	{Method: "PUT", Pattern: "/api/v1/tenant/full-time-hours", Roles: []string{"office"}},
	{Method: "PUT", Pattern: "/api/v1/tenant/vacation-carryover-cutoff", Roles: []string{"office"}},
	{Method: "GET", Pattern: "/api/v1/tenant/document-intervals", Roles: []string{"office"}},
	{Method: "PUT", Pattern: "/api/v1/tenant/document-intervals", Roles: []string{"office"}},
	{Method: "PUT", Pattern: "/api/v1/tenant/profile", Roles: []string{"office"}},
	{Method: "PUT", Pattern: "/api/v1/tenant/device-approval", Roles: []string{"office"}},

	{Method: "GET", Pattern: "/api/v1/schedule", Roles: officePDLTeamlead},
	{Method: "GET", Pattern: "/api/v1/assignments", Roles: officePDLTeamlead},
	{Method: "POST", Pattern: "/api/v1/assignments", Roles: officePDLTeamlead},
	{Method: "POST", Pattern: "/api/v1/import/assignments/preview", Roles: officePDLTeamlead},
	{Method: "POST", Pattern: "/api/v1/import/assignments", Roles: officePDLTeamlead},
	{Method: "PUT", Pattern: "/api/v1/assignments/{id}", Roles: officePDLTeamlead, Kind: "assignment"},
	{Method: "DELETE", Pattern: "/api/v1/assignments/{id}", Roles: officePDLTeamlead, Kind: "assignment"},
	{Method: "POST", Pattern: "/api/v1/assignments/{id}/split", Roles: officePDLTeamlead, Kind: "assignment"},
	{Method: "POST", Pattern: "/api/v1/assignments/{id}/second-employee", Roles: officePDLTeamlead, Kind: "assignment"},
	{Method: "DELETE", Pattern: "/api/v1/assignments/{id}/staffing-pair", Roles: officePDLTeamlead, Kind: "assignment"},
	{Method: "POST", Pattern: "/api/v1/schedule/publish", Roles: officePDLTeamlead},
	{Method: "GET", Pattern: "/api/v1/clients/{id}/absences", Roles: officePDLTeamlead, Kind: "client"},
	{Method: "POST", Pattern: "/api/v1/clients/{id}/absences", Roles: officePDLTeamlead, Kind: "client"},
	{Method: "PUT", Pattern: "/api/v1/clients/{id}/absences/{absenceId}", Roles: officePDLTeamlead, Kind: "client"},
	{Method: "DELETE", Pattern: "/api/v1/clients/{id}/absences/{absenceId}", Roles: officePDLTeamlead, Kind: "client"},
	{Method: "PUT", Pattern: "/api/v1/clients/{id}/care-demand", Roles: officePDLTeamlead, Kind: "client"},
	{Method: "GET", Pattern: "/api/v1/clients/{id}/care-demand/candidates", Roles: officePDLTeamlead, Kind: "client"},
	{Method: "POST", Pattern: "/api/v1/clients/{id}/care-demand/series", Roles: officePDLTeamlead, Kind: "client"},
	{Method: "POST", Pattern: "/api/v1/clients/{id}/care-demand/slots", Roles: officePDLTeamlead, Kind: "client"},
	{Method: "PUT", Pattern: "/api/v1/clients/{id}/care-demand/slots/{slotId}", Roles: officePDLTeamlead, Kind: "client"},
	{Method: "DELETE", Pattern: "/api/v1/clients/{id}/care-demand/slots/{slotId}", Roles: officePDLTeamlead, Kind: "client"},
	{Method: "GET", Pattern: "/api/v1/care-demand/open", Roles: officePDLTeamlead},
	{Method: "GET", Pattern: "/api/v1/utilization", Roles: officePDLTeamlead},
	{Method: "GET", Pattern: "/api/v1/utilization/two-weeks", Roles: officePDLTeamlead},
	{Method: "GET", Pattern: "/api/v1/utilization/board", Roles: officePDLTeamlead},
	{Method: "POST", Pattern: "/api/v1/utilization/board/suggestions", Roles: officePDLTeamlead},
	{Method: "GET", Pattern: "/api/v1/utilization/{id}", Roles: officePDLTeamlead, Kind: "employee"},

	{Method: "GET", Pattern: "/api/v1/holidays"},

	{Method: "GET", Pattern: "/api/v1/absences"},
	{Method: "POST", Pattern: "/api/v1/absences"},
	{Method: "GET", Pattern: "/api/v1/absences/balance"},
	{Method: "GET", Pattern: "/api/v1/absences/{id}/affected-visits", Kind: "absence"},
	{Method: "POST", Pattern: "/api/v1/absences/{id}/cancel", Kind: "absence"},
	{Method: "POST", Pattern: "/api/v1/absences/{id}/approve", Roles: officePDLTeamlead, Kind: "absence"},
	{Method: "POST", Pattern: "/api/v1/absences/{id}/reject", Roles: officePDLTeamlead, Kind: "absence"},

	{Method: "GET", Pattern: "/api/v1/invoices", Roles: []string{"office", "pdl", "client"}},
	{Method: "POST", Pattern: "/api/v1/invoices/generate", Roles: officePDL},
	{Method: "GET", Pattern: "/api/v1/invoices/billable", Roles: officePDL},
	{Method: "GET", Pattern: "/api/v1/invoices/billing-run", Roles: officePDL},
	{Method: "POST", Pattern: "/api/v1/invoices/billing-run", Roles: officePDL},
	{Method: "GET", Pattern: "/api/v1/invoices/billing-run/bundle", Roles: officePDL},
	{Method: "GET", Pattern: "/api/v1/invoices/billing-run/proofs.pdf", Roles: officePDL},
	{Method: "GET", Pattern: "/api/v1/invoices/export", Roles: officePDL},
	{Method: "GET", Pattern: "/api/v1/invoices/export/settings", Roles: officePDL},
	{Method: "PUT", Pattern: "/api/v1/invoices/export/settings", Roles: []string{"office"}},
	{Method: "GET", Pattern: "/api/v1/invoices/{id}", Roles: []string{"office", "pdl", "client"}, Kind: "invoice"},
	{Method: "GET", Pattern: "/api/v1/invoices/{id}/pdf", Roles: []string{"office", "pdl", "client"}, Kind: "invoice"},
	{Method: "GET", Pattern: "/api/v1/invoices/{id}/proof.pdf", Roles: []string{"office", "pdl", "client"}, Kind: "invoice"},
	{Method: "POST", Pattern: "/api/v1/invoices/{id}/issue", Roles: officePDL, Kind: "invoice"},
	{Method: "POST", Pattern: "/api/v1/invoices/{id}/pay", Roles: officePDL, Kind: "invoice"},
	{Method: "POST", Pattern: "/api/v1/invoices/{id}/payments", Roles: officePDL, Kind: "invoice"},
	{Method: "DELETE", Pattern: "/api/v1/invoices/{id}/payments/{paymentId}", Roles: officePDL, Kind: "invoice"},
	{Method: "PUT", Pattern: "/api/v1/invoices/{id}/due-date", Roles: officePDL, Kind: "invoice"},
	{Method: "PUT", Pattern: "/api/v1/invoices/{id}/dunning-block", Roles: officePDL, Kind: "invoice"},
	{Method: "DELETE", Pattern: "/api/v1/invoices/{id}/dunning-block", Roles: officePDL, Kind: "invoice"},
	{Method: "GET", Pattern: "/api/v1/clients/{id}/carryovers", Roles: officePDL, Kind: "client"},
	{Method: "POST", Pattern: "/api/v1/invoices/{id}/cancel", Roles: officePDL, Kind: "invoice"},

	{Method: "GET", Pattern: "/api/v1/dunning", Roles: officePDL},
	{Method: "PUT", Pattern: "/api/v1/dunning/fees", Roles: []string{"office"}},
	{Method: "GET", Pattern: "/api/v1/invoices/{id}/dunning", Roles: officePDL, Kind: "invoice"},
	{Method: "POST", Pattern: "/api/v1/invoices/{id}/dunning", Roles: officePDL, Kind: "invoice"},
	{Method: "GET", Pattern: "/api/v1/invoices/{id}/dunning/{level}/pdf", Roles: officePDL, Kind: "invoice"},

	{Method: "GET", Pattern: "/api/v1/visits"},
	{Method: "GET", Pattern: "/api/v1/visits/{id}", Kind: "visit"},
	{Method: "POST", Pattern: "/api/v1/visits/{id}/substitute", Roles: officePDLTeamlead, Kind: "visit"},
	{Method: "POST", Pattern: "/api/v1/visits/{id}/second-employee", Roles: officePDLTeamlead, Kind: "visit"},
	{Method: "GET", Pattern: "/api/v1/visits/{id}/substitute-suggestions", Roles: officePDLTeamlead, Kind: "visit"},
	{Method: "POST", Pattern: "/api/v1/visits/{id}/client-informed", Roles: officePDLTeamlead, Kind: "visit"},
	{Method: "PUT", Pattern: "/api/v1/visits/{id}/hint", Roles: officePDLTeamlead, Kind: "visit"},
	{Method: "PUT", Pattern: "/api/v1/visits/{id}/reschedule", Roles: officePDLTeamlead, Kind: "visit"},
	{Method: "POST", Pattern: "/api/v1/visits/{id}/resolve-unplanned", Roles: officePDLTeamlead, Kind: "visit"},
	{Method: "POST", Pattern: "/api/v1/visits", Roles: officePDL},
	{Method: "POST", Pattern: "/api/v1/visits/{id}/cancel", Roles: officePDL, Kind: "visit"},
	{Method: "PUT", Pattern: "/api/v1/visits/{id}/actual-times", Roles: officePDL, Kind: "visit"},
	{Method: "POST", Pattern: "/api/v1/visits/{id}/checkin", Kind: "visit"},
	{Method: "GET", Pattern: "/api/v1/work-days"},
	{Method: "POST", Pattern: "/api/v1/work-days/start", Roles: staff},
	{Method: "POST", Pattern: "/api/v1/work-days/{id}/end", Roles: staff, Kind: "workDay"},
	{Method: "PUT", Pattern: "/api/v1/work-days/{id}", Roles: officePDLTeamlead, Kind: "workDay"},
	{Method: "POST", Pattern: "/api/v1/visits/{id}/checkout", Kind: "visit"},
	{Method: "PUT", Pattern: "/api/v1/visits/{id}/notes", Roles: staff, Kind: "visit"},
	{Method: "GET", Pattern: "/api/v1/visits/{id}/attachments", Roles: staff, Kind: "visit"},
	{Method: "POST", Pattern: "/api/v1/visits/{id}/attachments", Roles: staff, Kind: "visit"},
	{Method: "GET", Pattern: "/api/v1/visits/{id}/attachments/{attachmentId}", Roles: staff, Kind: "visit"},
	{Method: "POST", Pattern: "/api/v1/visits/{id}/client-signature", Roles: []string{"office", "pdl", "client"}, Kind: "visit"},
	{Method: "GET", Pattern: "/api/v1/clients/{id}/care-proof", Kind: "client"},
	{Method: "POST", Pattern: "/api/v1/clients/{id}/care-proof/signature", Roles: []string{"office", "pdl", "client"}, Kind: "client"},
	{Method: "PUT", Pattern: "/api/v1/clients/{id}/care-proof/paper", Roles: officePDLTeamlead, Kind: "client"},
	{Method: "DELETE", Pattern: "/api/v1/clients/{id}/care-proof/paper", Roles: officePDLTeamlead, Kind: "client"},
	{Method: "GET", Pattern: "/api/v1/care-proofs", Roles: officePDLTeamlead},
	{Method: "GET", Pattern: "/api/v1/care-proofs/overview", Roles: officePDLTeamlead},
	{Method: "POST", Pattern: "/api/v1/care-proofs/release", Roles: officePDLTeamlead},
	{Method: "GET", Pattern: "/api/v1/visit-review", Roles: officePDLTeamlead},
	{Method: "POST", Pattern: "/api/v1/visit-review/release", Roles: officePDLTeamlead},
	{Method: "POST", Pattern: "/api/v1/visits/{id}/review", Roles: officePDLTeamlead, Kind: "visit"},
	{Method: "PUT", Pattern: "/api/v1/visits/{id}/review-times", Roles: officePDLTeamlead, Kind: "visit"},

	{Method: "GET", Pattern: "/api/v1/mileage-rates"},
	{Method: "POST", Pattern: "/api/v1/mileage-rates", Roles: officePDL},
	{Method: "GET", Pattern: "/api/v1/settings/client-choices/{kind}", Roles: []string{"office", "pdl", "teamlead", "client"}},
	{Method: "PUT", Pattern: "/api/v1/settings/client-choices/{kind}", Roles: officePDL},
	{Method: "GET", Pattern: "/api/v1/budget-rates", Roles: officePDL},
	{Method: "POST", Pattern: "/api/v1/budget-rates", Roles: officePDL},

	{Method: "GET", Pattern: "/api/v1/trips"},
	{Method: "POST", Pattern: "/api/v1/trips/{id}/correct", Roles: officePDLTeamlead, Kind: "trip"},
	{Method: "POST", Pattern: "/api/v1/trips/{id}/discard", Roles: officePDLTeamlead, Kind: "trip"},
	{Method: "GET", Pattern: "/api/v1/trips/{id}/corrections", Kind: "trip"},
	{Method: "GET", Pattern: "/api/v1/travel-statements"},
	{Method: "POST", Pattern: "/api/v1/travel-statements/generate", Roles: officePDL},
	{Method: "POST", Pattern: "/api/v1/travel-statements/{id}/submit", Kind: "travelStatement"},
	{Method: "POST", Pattern: "/api/v1/travel-statements/{id}/sign", Kind: "travelStatement"},
	{Method: "POST", Pattern: "/api/v1/travel-statements/{id}/approve", Roles: officePDLTeamlead, Kind: "travelStatement"},
	{Method: "POST", Pattern: "/api/v1/travel-statements/{id}/reject", Roles: officePDLTeamlead, Kind: "travelStatement"},
	{Method: "GET", Pattern: "/api/v1/travel-statements/{id}/export.csv", Kind: "travelStatement"},
	{Method: "GET", Pattern: "/api/v1/travel-statements/{id}/export.pdf", Kind: "travelStatement"},
	{Method: "GET", Pattern: "/api/v1/travel-statements/export.csv", Roles: officePDL},
}

// deniedRoles lists the roles the router must turn away with 403.
func (r route) deniedRoles() []string {
	if r.Roles == nil {
		return nil
	}
	var out []string
	for _, role := range allRoles {
		if !slices.Contains(r.Roles, role) {
			out = append(out, role)
		}
	}
	return out
}

// path fills the URL parameters: {id}, {deliveryId}, {deviceId}, {paymentId} and {adjustmentId} with id, {level} and
// {version} with 1, {entity} with client (the Kind of the history routes). The
// id of a message route is "room/message" and fills {id} and {messageId}.
func (r route) path(id string) string {
	room, message, ok := strings.Cut(id, "/")
	if !ok {
		message = room
	}
	return strings.NewReplacer("{id}", room, "{messageId}", message, "{deliveryId}", id, "{deviceId}", id, "{paymentId}", id, "{adjustmentId}", id, "{level}", "1", "{version}", "1", "{entity}", "client", "{kind}", "task").Replace(r.Pattern)
}

func TestRouteTableMatchesRouter(t *testing.T) {
	handler, ok := api.New(config.Config{}, nil).Handler().(chi.Routes)
	if !ok {
		t.Fatal("handler is not a chi router")
	}
	served := map[string]bool{}
	err := chi.Walk(handler, func(method, pattern string, _ http.Handler, _ ...func(http.Handler) http.Handler) error {
		served[method+" "+pattern] = true
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	listed := map[string]bool{}
	for _, r := range routes {
		key := r.Method + " " + r.Pattern
		if listed[key] {
			t.Errorf("route %s is listed twice", key)
		}
		listed[key] = true
		if !served[key] {
			t.Errorf("route %s is listed but not served", key)
		}
	}
	for key := range served {
		if !listed[key] {
			t.Errorf("route %s is served but missing from the security route table", key)
		}
	}
}
