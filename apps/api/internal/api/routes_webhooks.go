package api

func (s *Server) webhooksRoutes(m moduleRouter) {
	m.get("/webhooks", "webhooks.verwalten", s.listWebhooks)
	m.post("/webhooks", "webhooks.verwalten", s.createWebhook)
	m.get("/webhooks/event-types", "webhooks.verwalten", s.webhookEventTypes)
	m.get("/webhooks/{id}", "webhooks.verwalten", s.getWebhook)
	m.patch("/webhooks/{id}", "webhooks.verwalten", s.updateWebhook)
	m.delete("/webhooks/{id}", "webhooks.verwalten", s.deleteWebhook)
	m.post("/webhooks/{id}/rotate-secret", "webhooks.verwalten", s.rotateWebhookSecret)
	m.post("/webhooks/{id}/test", "webhooks.verwalten", s.testWebhook)
	m.get("/webhooks/{id}/deliveries", "webhooks.verwalten", s.listWebhookDeliveries)
	m.post("/webhooks/{id}/deliveries/{deliveryId}/retry", "webhooks.verwalten", s.retryWebhookDelivery)
}
