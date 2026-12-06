package api

import (
	"fmt"
	"net/http"
)

// userMessage is the German text the app shows for an English API error, plus
// a stable reason code for refusals the app may react to.
type userMessage struct {
	reason, text string
}

// userMessages maps the English message of each user-facing 4xx to its German
// text. TestUserFacingErrorsHaveGermanMessages keeps it complete.
var userMessages = map[string]userMessage{
	"a required module is not active":                                       {"module_prerequisite_inactive", "Erst die vorausgesetzten Module einschalten."},
	"active modules require this module":                                    {"module_in_use", "Andere eingeschaltete Module setzen dieses Modul voraus. Bitte sie zuerst ausschalten."},
	"enabled is required":                                                   {"", "Bitte angeben, ob das Modul ein- oder ausgeschaltet werden soll."},
	"module not found":                                                      {"", "Dieses Modul gibt es nicht."},
	"role is assigned":                                                      {"role_in_use", "Die Rolle ist noch Zugängen zugeordnet. Bitte sie dort zuerst entfernen."},
	"role not found":                                                        {"", "Diese Rolle gibt es nicht."},
	"system roles cannot be changed":                                        {"system_role", "Systemrollen lassen sich nicht ändern oder löschen."},
	"you may not grant these permissions":                                   {"beyond_own_rights", "Du kannst nur Berechtigungen vergeben, die du selbst in diesem Umfang hast."},
	"the core module cannot be switched off":                                {"core_module", "Der Kern lässt sich nicht ausschalten."},
	"a DATEV export must stay within one calendar year":                     {"", "Ein DATEV-Export darf nur Rechnungen aus einem Kalenderjahr enthalten."},
	"a correction reason is required":                                       {"", "Bitte einen Grund für die Korrektur angeben."},
	"a reason is required to exceed the budget":                             {"", "Bitte begründen, warum das Budget überschritten werden darf."},
	"a reason is required":                                                  {"", "Bitte einen Grund angeben."},
	"a carry-over only exists for the Entlastungsbetrag":                    {"", "Einen Übertrag gibt es nur beim Entlastungsbetrag."},
	"amountCents must be between 0 and 100000 EUR":                          {"", "Der Betrag muss zwischen 0 und 100.000 € liegen."},
	"fund must be entlastung or verhinderung":                               {"", "Bitte Entlastungsbetrag oder Verhinderungspflege wählen."},
	"kind must be carry_over or external_use":                               {"", "Bitte Übertrag oder Nutzung bei anderen Anbietern wählen."},
	"choose either to split or to override the budget":                      {"", "Bitte entweder aufteilen oder die Überschreitung freigeben, nicht beides."},
	"the budget covers nothing of this invoice":                             {"budget_nothing_covered", "Das verfügbare Budget deckt nichts von dieser Rechnung. Bitte die Überschreitung mit Begründung freigeben oder die Leistungen privat abrechnen."},
	"amount exceeds the open amount":                                        {"amount_exceeds_open", "Der Betrag übersteigt den offenen Betrag der Rechnung."},
	"amountCents must be positive":                                          {"", "Bitte einen Betrag größer als 0 € angeben."},
	"date must be YYYY-MM-DD":                                               {"", "Bitte ein gültiges Datum angeben."},
	"invalid payment method":                                                {"", "Bitte einen gültigen Zahlungsweg wählen."},
	"kind must be payment or cut":                                           {"", "Bitte Zahlung oder Kürzung wählen."},
	"only open invoices take payments":                                      {"not_open", "Zahlungen und Kürzungen lassen sich nur bei ausgestellten Rechnungen mit offenem Betrag buchen oder ändern."},
	"reference or reason is too long":                                       {"", "Verwendungszweck oder Grund sind zu lang."},
	"a rejection reason is required":                                        {"", "Bitte einen Grund für die Ablehnung angeben."},
	"a visit must not last longer than 24 hours":                            {"", "Ein Einsatz darf höchstens 24 Stunden dauern."},
	"actualEnd must be after a valid actualStart":                           {"", "Bitte Beginn und Ende prüfen. Das Ende muss nach dem Beginn liegen."},
	"clientId, employeeId and serviceTypeId are required":                   {"", "Bitte Kunde, Mitarbeiter:in und Leistung auswählen."},
	"status must be cancelled or missed":                                    {"", "Bitte „abgesagt“ oder „nicht stattgefunden“ wählen."},
	"the end must not lie in the future":                                    {"", "Das Ende darf nicht in der Zukunft liegen."},
	"a cancelled or missed visit cannot be corrected":                       {"not_open", "Ein abgesagter oder nicht stattgefundener Einsatz lässt sich nicht korrigieren."},
	"only planned or started visits can be cancelled":                       {"not_open", "Nur geplante oder begonnene Einsätze können abgesagt werden."},
	"visit is already invoiced":                                             {"invoiced", "Der Einsatz ist bereits abgerechnet und lässt sich nicht mehr ändern. Korrekturen gehen nur über eine Stornorechnung."},
	"visit is on a draft invoice":                                           {"on_draft_invoice", "Der Einsatz steht auf einem Rechnungsentwurf und lässt sich deshalb nicht mehr ändern."},
	"a visit can only move within the week of its series":                   {"", "Ein Einsatz einer Serie lässt sich nur innerhalb seiner Woche verschieben."},
	"absence range is too long":                                             {"", "Der Zeitraum ist zu lang."},
	"asOf must be a date (YYYY-MM-DD)":                                      {"", "Bitte ein gültiges Datum angeben."},
	"roles must exist and match the kind of the login":                      {"role_kind", "Bitte eine oder mehrere vorhandene Rollen wählen. Kundenzugänge erhalten nur Kundenrollen, alle anderen Zugänge nur Personalrollen."},
	"the last office login must stay":                                       {"last_office", "Mindestens ein aktiver Zugang muss die Rolle Büro behalten."},
	"client has assignment billing but no payer":                            {"", "Für die Abrechnung per Abtretung fehlt beim Kunden die Pflegekasse."},
	"clientIds must list up to 500 clients":                                 {"", "Bitte zwischen einem und 500 Kunden für die Abrechnung auswählen."},
	"format must be pdf or zip":                                             {"", "Bitte PDF oder ZIP als Format wählen."},
	"no issued invoices for this payer and month":                           {"", "Für diesen Kostenträger gibt es in diesem Monat keine ausgestellten Rechnungen."},
	"payer must be a payer id or private":                                   {"", "Bitte einen Kostenträger oder die Selbstzahler auswählen."},
	"clientId is required":                                                  {"", "Bitte einen Kunden auswählen."},
	"compare must be a positive version number":                             {"", "Bitte eine gültige Versionsnummer zum Vergleichen angeben."},
	"current password is wrong":                                             {"", "Das bisherige Passwort stimmt nicht."},
	"currentPassword and newPassword are required":                          {"", "Bitte aktuelles und neues Passwort eingeben."},
	"date must lie within the active series and not in the past":            {"", "Das Datum muss nach dem Beginn der aktiven Serie, innerhalb ihrer Laufzeit und nicht in der Vergangenheit liegen."},
	"date, startTime and endTime must be valid and the end after the start": {"", "Bitte Datum, Beginn und Ende prüfen. Das Ende muss nach dem Beginn liegen."},
	"distanceKm must be between 0 and 5000":                                 {"", "Die Strecke muss zwischen 0 und 5.000 km liegen."},
	"email and password are required":                                       {"", "Bitte E-Mail und Passwort eingeben."},
	"entity must be a name like client and id a UUID":                       {"", "Bitte einen gültigen Datensatz angeben."},
	"employeeId is required":                                                {"", "Bitte eine Mitarbeiter:in auswählen."},
	"endDate must be a date (YYYY-MM-DD)":                                   {"", "Bitte ein gültiges Enddatum angeben."},
	"endDate must not be before startDate":                                  {"", "Das Enddatum darf nicht vor dem Beginn liegen."},
	"feeCents must list one fee per dunning level":                          {"", "Bitte für jede Mahnstufe eine Gebühr angeben."},
	"fees must be between 0 and 1000 EUR":                                   {"", "Die Gebühren müssen zwischen 0 und 1.000 € liegen."},
	"version must be a positive number":                                     {"", "Bitte eine gültige Versionsnummer angeben."},
	"format must be csv or datev":                                           {"", "Bitte als Format CSV oder DATEV wählen."},
	"from and to must be YYYY-MM-DD":                                        {"", "Bitte einen gültigen Zeitraum angeben."},
	"fromLevel must be between 0 and 3":                                     {"", "Die Mahnstufe muss zwischen 0 und 3 liegen."},
	"id is required":                                                        {"", "Bitte einen Eintrag auswählen."},
	"invalid employmentType":                                                {"", "Bitte eine gültige Beschäftigungsart wählen."},
	"invalid or expired link":                                               {"", "Der Link ist ungültig, abgelaufen oder wurde schon benutzt. Bitte im Büro einen neuen anfordern."},
	"message is required":                                                   {"", "Bitte eine Nachricht eingeben."},
	"month must be YYYY-MM":                                                 {"", "Bitte einen gültigen Monat angeben."},
	"name is required":                                                      {"", "Bitte einen Namen angeben."},
	"no billable visits in this period":                                     {"", "In diesem Zeitraum gibt es keine abrechenbaren Einsätze."},
	"no uninvoiced trips in this month":                                     {"", "In diesem Monat gibt es keine Fahrten, die noch nicht abgerechnet sind."},
	"note is too long":                                                      {"", "Die Notiz ist zu lang."},
	"period is too long":                                                    {"", "Der Zeitraum ist zu lang."},
	"periodStart and periodEnd must be a valid date range":                  {"", "Bitte einen gültigen Abrechnungszeitraum angeben."},
	"rateCents must be between 1 and 500":                                   {"", "Die Kilometerpauschale muss zwischen 0,01 € und 5,00 € liegen."},
	"startDate and endDate must be YYYY-MM-DD":                              {"", "Bitte gültige Daten für Beginn und Ende angeben."},
	"the period contains no working days":                                   {"", "Der Zeitraum enthält keine Arbeitstage."},
	"to must not be before from":                                            {"", "Das Ende darf nicht vor dem Beginn liegen."},
	"token and password are required":                                       {"", "Bitte ein neues Passwort eingeben."},
	"type must be vacation, sick or other":                                  {"", "Bitte als Art Urlaub, Krankheit oder Sonstiges wählen."},
	"vacation must not span two calendar years, file one request per year":  {"", "Urlaub darf nicht über den Jahreswechsel gehen. Bitte je Jahr einen eigenen Antrag stellen."},
	"year must be YYYY":                                                     {"", "Bitte ein gültiges Jahr angeben."},
	"kind must be entlastung or verhinderung":                               {"", "Bitte Entlastungsbetrag oder Verhinderungspflege wählen."},
	"amountCents must be between 0 and 10000 EUR":                           {"", "Der Betrag muss zwischen 0 € und 10.000 € liegen."},
	"validFrom must be YYYY-MM-DD":                                          {"", "Bitte ein gültiges Datum für „Gültig ab“ angeben."},
	"visit is already assigned to this employee":                            {"", "Der Einsatz ist dieser Person bereits zugewiesen."},
	"weekStart must be a date (YYYY-MM-DD)":                                 {"", "Bitte eine gültige Woche angeben."},
	"year must be a four-digit year":                                        {"", "Bitte ein gültiges Jahr angeben."},
	"you cannot change your own login here":                                 {"", "Den eigenen Zugang kannst du hier nicht ändern."},
	"password must have at least 10 characters":                             {"", "Das Passwort braucht mindestens 10 Zeichen."},
	"password must not exceed 72 bytes":                                     {"", "Das Passwort ist zu lang. Bitte wähle ein kürzeres."},
	"password is too common":                                                {"", "Dieses Passwort ist zu verbreitet. Bitte wähle ein anderes."},
	"consultantNumber must be between 1001 and 9999999":                     {"", "Die Beraternummer muss zwischen 1001 und 9999999 liegen."},
	"clientNumber must be between 1 and 99999":                              {"", "Die Mandantennummer muss zwischen 1 und 99999 liegen."},
	"revenueAccount must have four digits":                                  {"", "Das Erlöskonto muss vierstellig sein."},
	"debtorAccount must have five digits":                                   {"", "Das Debitorenkonto muss fünfstellig sein."},
	"a travel statement for this month already exists":                      {"statement_exists", "Für diesen Monat gibt es bereits eine Fahrtkostenabrechnung."},
	"absence could not be approved":                                         {"state_changed", "Die Abwesenheit wurde inzwischen geändert. Bitte neu laden."},
	"absence could not be cancelled":                                        {"state_changed", "Die Abwesenheit wurde inzwischen geändert. Bitte neu laden."},
	"absence could not be rejected":                                         {"state_changed", "Die Abwesenheit wurde inzwischen geändert. Bitte neu laden."},
	"dunning level changed, reload and try again":                           {"state_changed", "Die Mahnstufe hat sich inzwischen geändert. Bitte neu laden und erneut versuchen."},
	"employee is not active":                                                {"employee_inactive", "Die Mitarbeiter:in ist nicht aktiv."},
	"substitute is not active":                                              {"employee_inactive", "Die Vertretung ist nicht aktiv."},
	"invoice has no lines":                                                  {"no_lines", "Die Rechnung enthält keine Positionen."},
	"invoice is not overdue":                                                {"not_overdue", "Die Rechnung ist noch nicht überfällig."},
	"login is blocked":                                                      {"login_blocked", "Dieser Zugang ist gesperrt. Bitte ihn zuerst entsperren."},
	"maximum dunning level reached":                                         {"max_dunning_level", "Die höchste Mahnstufe ist bereits erreicht."},
	"only approved statements can be exported":                              {"not_approved", "Nur freigegebene Abrechnungen können exportiert werden."},
	"only draft invoices can be issued":                                     {"not_draft", "Nur Rechnungsentwürfe können ausgestellt werden."},
	"only draft or rejected statements can be submitted":                    {"not_draft", "Nur Entwürfe und abgelehnte Abrechnungen können eingereicht werden."},
	"only incomplete trips can be discarded":                                {"not_incomplete", "Nur unvollständige Fahrten können verworfen werden."},
	"only issued invoices can be paid":                                      {"not_issued", "Nur ausgestellte Rechnungen können als bezahlt markiert werden."},
	"only issued or paid invoices can be cancelled":                         {"not_issued", "Nur ausgestellte oder bezahlte Rechnungen können storniert werden."},
	"only issued, unpaid invoices can be dunned":                            {"not_issued", "Nur ausgestellte, unbezahlte Rechnungen können gemahnt werden."},
	"only planned visits can be reassigned":                                 {"not_planned", "Nur geplante Einsätze können neu zugewiesen werden."},
	"only planned visits can be rescheduled":                                {"not_planned", "Nur geplante Einsätze können verschoben werden."},
	"only requested absences can be approved":                               {"not_requested", "Nur beantragte Abwesenheiten können genehmigt werden."},
	"only requested absences can be rejected":                               {"not_requested", "Nur beantragte Abwesenheiten können abgelehnt werden."},
	"only requested or approved absences can be cancelled":                  {"not_requested", "Nur beantragte oder genehmigte Abwesenheiten können storniert werden."},
	"only submitted statements can be approved":                             {"not_submitted", "Nur eingereichte Abrechnungen können freigegeben werden."},
	"only submitted statements can be rejected":                             {"not_submitted", "Nur eingereichte Abrechnungen können abgelehnt werden."},
	"the absence period is already over":                                    {"absence_over", "Der Zeitraum der Abwesenheit ist bereits vorbei."},
	"there is already an absence in this period":                            {"absence_overlap", "In diesem Zeitraum gibt es bereits eine Abwesenheit."},
	"webhook is paused":                                                     {"webhook_paused", "Das Abonnement ist pausiert. Bitte zuerst fortsetzen."},
	"delivery is already pending":                                           {"delivery_pending", "Diese Zustellung wartet bereits auf den nächsten Versuch."},
	"travel statement is locked":                                            {"statement_locked", "Die Fahrtkostenabrechnung ist bereits eingereicht und kann nicht mehr geändert werden."},
	"trip was discarded":                                                    {"trip_discarded", "Die Fahrt wurde verworfen."},
	"an archived client is read-only":                                       {"archived", "Der Kunde ist archiviert und lässt sich nicht mehr ändern."},
	"an archived employee is read-only":                                     {"archived", "Die Mitarbeiter:in ist archiviert und lässt sich nicht mehr ändern."},
	"erasure is blocked":                                                    {"erasure_blocked", "Löschen ist erst möglich, wenn keine Einsätze mehr geplant sind und keine Zuordnung mehr läuft."},
	"a signature is required":                                               {"", "Bitte unterschreiben."},
	"visit is not completed":                                                {"not_completed", "Der Einsatz ist noch nicht abgeschlossen. Unterschreiben lässt er sich erst danach."},
	"visit is already signed":                                               {"already_signed", "Der Einsatz ist bereits unterschrieben."},
	"month is locked":                                                       {"locked", "Der Monat ist bereits zur Abrechnung freigegeben und lässt sich nicht mehr ändern."},
	"no completed visits in this month":                                     {"no_visits", "In diesem Monat gibt es keine abgeschlossenen Einsätze."},
	"too many failed attempts, try again later":                             {"", "Zu viele Fehlversuche. Bitte später erneut versuchen."},
	"rate limit exceeded":                                                   {"", "Zu viele Anfragen. Bitte kurz warten und erneut versuchen."},
	"too many failed login attempts, try again later":                       {"", "Zu viele fehlgeschlagene Anmeldungen. Bitte später erneut versuchen."},
	"idempotency key was used for a different request":                      {"", "Diese Anfrage wurde bereits mit anderen Daten gesendet. Bitte neu laden."},
	"only JPEG, PNG and WebP photos and MP4, WebM, Ogg, MP3, AAC and WAV audio are accepted": {"", "Erlaubt sind Fotos (JPEG, PNG, WebP) und Audio (MP4, WebM, Ogg, MP3, AAC, WAV)."},
	"only PDF documents and JPEG or PNG scans are accepted":                                  {"", "Erlaubt sind PDF-Dokumente und Scans als JPEG oder PNG."},
}

func failInsufficientBalance(w http.ResponseWriter, requested, available float64) {
	writeJSON(w, http.StatusConflict, map[string]any{
		"error": fmt.Sprintf("insufficient vacation balance: %.1f requested, %.1f available", requested, available),
		"message": fmt.Sprintf("Nicht genug Resturlaub: %s beantragt, %s verfügbar.",
			germanDays(requested), germanDays(available)),
		"reason":        "insufficient_balance",
		"requestedDays": requested,
		"availableDays": available,
	})
}

func germanDays(days float64) string {
	if days == 1 {
		return "1 Tag"
	}
	return germanHours(days) + " Tage"
}

// writeGerman answers a refusal whose "error" already is German text for the
// user, so it doubles as "message".
func writeGerman(w http.ResponseWriter, status int, body map[string]any) {
	body["message"] = body["error"]
	writeJSON(w, status, body)
}
