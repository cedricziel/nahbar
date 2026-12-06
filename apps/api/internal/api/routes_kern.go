package api

import "matthias/api/internal/erasure"

func (s *Server) kernRoutes(m moduleRouter) {
	m.get("/me", "", s.me)
	m.get("/modules", "", s.listModules)
	m.put("/modules/{key}", "module.verwalten", s.switchModule)
	m.get("/permissions", "", s.listPermissions)
	m.get("/roles", "", s.listRoles)
	m.post("/roles", "rollen.verwalten", s.createRole)
	m.put("/roles/{key}", "rollen.verwalten", s.updateRole)
	m.delete("/roles/{key}", "rollen.verwalten", s.deleteRole)
	m.post("/auth/password", "", s.changePassword)

	m.get("/users", "zugaenge.verwalten", s.listUsers)
	m.post("/users", "zugaenge.verwalten", s.createUser)
	m.post("/users/{id}/block", "zugaenge.verwalten", s.blockUser)
	m.post("/users/{id}/unblock", "zugaenge.verwalten", s.unblockUser)
	m.put("/users/{id}/role", "zugaenge.verwalten", s.changeUserRole)
	m.put("/users/{id}/roles", "zugaenge.verwalten", s.setUserRoles)
	m.post("/users/{id}/password-reset", "zugaenge.verwalten", s.resetUserPassword)
	m.post("/users/{id}/invitation", "zugaenge.verwalten", s.resendInvitation)
	m.get("/users/{id}/devices", "zugaenge.verwalten", s.listUserDevices)
	m.post("/users/{id}/devices/{deviceId}/approve", "zugaenge.verwalten", s.approveDevice)
	m.post("/users/{id}/devices/{deviceId}/reject", "zugaenge.verwalten", s.rejectDevice)
	m.delete("/users/{id}/devices/{deviceId}", "zugaenge.verwalten", s.removeDevice)
	m.get("/device-requests", "zugaenge.verwalten", s.listDeviceRequests)
	m.get("/api-keys", "zugaenge.verwalten", tenantWideAccess(s.listAPIKeys))
	m.post("/api-keys", "zugaenge.verwalten", tenantWideAccess(s.createAPIKey))
	m.delete("/api-keys/{id}", "zugaenge.verwalten", tenantWideAccess(s.deleteAPIKey))

	m.get("/notices", "", s.listNotices)
	m.post("/notices/{id}/read", "", s.readNotice)

	m.get("/oauth/grants", "", s.listOAuthGrants)
	m.delete("/oauth/grants/{id}", "", s.deleteOAuthGrant)

	m.get("/changes", "aenderungen.lesen", s.listChanges)
	m.get("/access", "aenderungen.lesen", s.listAccess)
	m.get("/history/{entity}/{id}", "aenderungen.lesen", s.entityHistory)
	m.get("/history/{entity}/{id}/{version}", "aenderungen.lesen", s.entityVersion)

	m.get("/dashboard", "uebersicht.lesen", s.dashboard)

	m.get("/clients", "", s.listClients)
	m.post("/clients", "klienten.bearbeiten", s.createClient)
	m.get("/clients/{id}", "", s.getClient)
	m.put("/clients/{id}", "klienten.bearbeiten", s.updateClient)
	m.get("/clients/{id}/budget-account", "klienten.lesen", s.getBudgetAccount)
	m.post("/clients/{id}/budget-adjustments", "klienten.bearbeiten", s.addBudgetAdjustment)
	m.delete("/clients/{id}/budget-adjustments/{adjustmentId}", "klienten.bearbeiten", s.deleteBudgetAdjustment)
	m.get("/clients/{id}/contract-end", "klienten.bearbeiten", s.contractEndPreview)
	m.get("/clients/{id}/export", "datenschutz.verwalten", s.exportPersonalData(erasure.Client))
	m.get("/clients/{id}/erasure", "datenschutz.verwalten", s.erasurePreview(erasure.Client))
	m.post("/clients/{id}/erasure", "datenschutz.verwalten", s.erase(erasure.Client))

	m.get("/employees", "", s.listEmployees)
	m.post("/employees", "mitarbeitende.bearbeiten", s.createEmployee)
	m.get("/employees/{id}", "", s.getEmployee)
	m.put("/employees/{id}", "mitarbeitende.bearbeiten", s.updateEmployee)
	m.get("/employees/{id}/export", "datenschutz.verwalten", s.exportPersonalData(erasure.Employee))
	m.get("/employees/{id}/erasure", "datenschutz.verwalten", s.erasurePreview(erasure.Employee))
	m.post("/employees/{id}/erasure", "datenschutz.verwalten", s.erase(erasure.Employee))

	m.get("/service-types", "", s.listServiceTypes)
	m.post("/service-types", "kataloge.bearbeiten", s.createServiceType)
	m.put("/service-types/{id}", "kataloge.bearbeiten", s.updateServiceType)
	m.delete("/service-types/{id}", "kataloge.bearbeiten", s.deleteServiceType)
	m.get("/payers", "", s.listPayers)
	m.post("/payers", "kataloge.bearbeiten", s.createPayer)
	m.put("/payers/{id}", "kataloge.bearbeiten", s.updatePayer)
	m.delete("/payers/{id}", "kataloge.bearbeiten", s.deletePayer)
	m.get("/budget-rates", "kataloge.bearbeiten", s.listBudgetRates)
	m.post("/budget-rates", "kataloge.bearbeiten", s.setBudgetRate)

	m.get("/tenant", "", s.getTenant)
	m.put("/tenant", "mandant.verwalten", s.updateTenant)
	m.put("/tenant/retention", "mandant.verwalten", s.updateRetention)
	m.put("/tenant/profile", "mandant.verwalten", s.updateTenantProfile)
	m.put("/tenant/device-approval", "mandant.verwalten", s.setDeviceApproval)

	m.get("/holidays", "", s.listHolidays)
}
