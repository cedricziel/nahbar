package api

import (
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"matthias/api/internal/csvimport"
	"matthias/api/internal/fieldcheck"
)

// importRequest carries the file as text plus the chosen mapping. The API
// never stores the content, neither here nor on the way to the preview.
type importRequest struct {
	FileName string `json:"fileName"`
	// Content is the CSV text of tests and scripts; ContentBase64 carries the
	// raw bytes of the app's file, so Windows-1252 and .xlsx survive the JSON
	// transport. Sheet names the worksheet of an .xlsx and defaults to the first.
	Content       string            `json:"content"`
	ContentBase64 string            `json:"contentBase64"`
	Sheet         string            `json:"sheet"`
	Mapping       map[string]string `json:"mapping"`
	PresetID      string            `json:"presetId"`
}

type importIssue struct {
	Row    int    `json:"row"`
	Column string `json:"column"`
	Reason string `json:"reason"`
}

type importLink struct {
	Name      string       `json:"name"`
	Email     string       `json:"email"`
	Token     string       `json:"token,omitempty"`
	ExpiresAt time.Time    `json:"expiresAt"`
	Delivery  linkDelivery `json:"delivery"`
}

type importFieldInfo struct {
	Key      string `json:"key"`
	Label    string `json:"label"`
	Required bool   `json:"required"`
}

type importPreview struct {
	Kind           string              `json:"kind"`
	Fields         []importFieldInfo   `json:"fields"`
	FileName       string              `json:"fileName"`
	Columns        []string            `json:"columns"`
	Input          string              `json:"input"`
	Delimiter      string              `json:"delimiter"`
	Sheets         []string            `json:"sheets,omitempty"`
	Sheet          string              `json:"sheet,omitempty"`
	Mapping        map[string]string   `json:"mapping"`
	MissingFields  []string            `json:"missingFields"`
	MissingColumns []string            `json:"missingColumns"`
	Message        string              `json:"message,omitempty"`
	Rows           []map[string]string `json:"rows"`
	TotalRows      int                 `json:"totalRows"`
	ErrorCount     int                 `json:"errorCount"`
	ErrorRows      int                 `json:"errorRows"`
	Errors         []importIssue       `json:"errors"`
}

type importResult struct {
	Kind            string        `json:"kind"`
	FileName        string        `json:"fileName"`
	Imported        int           `json:"imported"`
	Updated         int           `json:"updated"`
	Accounts        int           `json:"accounts"`
	Errors          []importIssue `json:"errors"`
	InvitationLinks []importLink  `json:"invitationLinks"`
}

const (
	importPreviewRows = 20
	importMaxIssues   = 200
	// importBodyBytes leaves room for the escaped 5 MB file inside JSON.
	importBodyBytes = 12 << 20
)

type plannedClient struct {
	row    int
	req    clientRequest
	number string // customer number brought along, "" for the next one
	// rest2026 is what is left of the Entlastungsbetrag of 2026; nil when the file names none.
	rest2026 *int
}

type plannedEmployee struct {
	row  int
	req  employeeRequest
	wage *plannedWage
}

// plannedWage is the first wage entry an imported employee gets.
type plannedWage struct {
	validFrom                  string
	hourly, allowance, monthly *int
}

type plannedAssignment struct {
	row          int
	req          assignmentRequest
	clientName   string
	employeeName string
	serviceName  string
}

// plannedSlot is a series already planned within the file, so overlaps inside
// the file are caught before anything is written.
type plannedSlot struct {
	employeeID string
	start, end string
	pattern    seriesPattern
	row        int
}

type importPlan struct {
	s              *Server
	kind           *importKind
	table          *csvimport.Table
	mapping        map[string]string
	missingFields  []string
	missingColumns []string
	message        string
	issues         []importIssue
	preview        []map[string]string

	clients []plannedClient
	// clientNumbers holds the first row of each customer number, 0 once a
	// second row was reported.
	clientNumbers map[string]int
	employees     []plannedEmployee
	assignments   []plannedAssignment
	slots         []plannedSlot
	payers        payerIndex
	// The following serve the import of the payers themselves. A planned payer
	// without an ID is new; payerRows holds the first row of each payer.
	plannedPayers []PayerDetail
	storedPayers  storedPayers
	payerRows     map[string]int
	services      serviceTypeIndex
	// reliefRate is the monthly Entlastungsbetrag valid on the import day.
	reliefRate int
	// fullTime is the tenant's full-time weekly hours, read with the first employee row.
	fullTime float64
}

func (p *importPlan) addIssue(row int, column, reason string) {
	for _, issue := range p.issues {
		if issue.Row == row && issue.Column == column {
			return
		}
	}
	if len(p.issues) < importMaxIssues {
		p.issues = append(p.issues, importIssue{Row: row, Column: column, Reason: reason})
	}
}

func (p *importPlan) addFieldIssues(row int, errs fieldErrors) {
	fields := make([]string, 0, len(errs))
	for field := range errs {
		fields = append(fields, field)
	}
	sortStrings(fields)
	for _, field := range fields {
		column, key := field, field
		switch field {
		case "contacts[0].name":
			column = "contactName"
		case "contacts[0].email":
			column, key = "contactEmail", "email"
		case "careDemand.rhythm":
			column = "careRhythm"
		case "careDemand.minutes":
			column = "careMinutes"
		}
		reason := importReason(key, errs[field])
		if message, ok := careDemandMessages[field]; ok {
			reason = message
		}
		p.addIssue(row, p.kind.column(p.mapping, column), reason)
	}
}

func importReason(field, code string) string {
	switch code {
	case "required":
		return "Pflichtfeld"
	case "duplicate":
		return "Wert bereits vergeben"
	case "email_missing":
		return "Für den Versand per E-Mail fehlt die E-Mail-Adresse"
	case "out_of_range":
		return "Wert außerhalb des erlaubten Bereichs"
	case "before_start":
		return "Liegt vor dem Eintrittsdatum"
	case "future":
		if field == "birthDate" {
			return futureBirthDateMessage
		}
	case "too_long":
		if field == "identifier" {
			return identifierLengthMessage
		}
	case "invalid":
		switch field {
		case "email":
			return "Ungültige E-Mail-Adresse"
		case "zip":
			return "Ungültige Postleitzahl"
		case "ikNumber":
			return "Ungültige IK-Nummer (erwartet 9 Ziffern)"
		case "insuranceNumber":
			return "Ungültige Versichertennummer"
		case "birthDate":
			return "Ungültiges Datum (erwartet TT.MM.JJJJ)"
		}
	}
	return "Ungültige Eingabe"
}

// planImport decodes the file, applies the preset and mapping, and checks every
// row with the rules of the manual entry. It writes nothing.
func (s *Server) planImport(r *http.Request, kind *importKind, req importRequest) (*importPlan, error) {
	wanted := map[string]string{}
	blocked := map[string]bool{}
	if req.PresetID != "" {
		preset, err := s.loadImportPreset(r, req.PresetID, kind.Key)
		if err != nil {
			return nil, err
		}
		for field, column := range preset.Mapping {
			wanted[field] = column
		}
	}
	data := []byte(req.Content)
	if req.ContentBase64 != "" {
		decoded, err := base64.StdEncoding.DecodeString(req.ContentBase64)
		if err != nil {
			return nil, errors.New("die Datei ist nicht lesbar")
		}
		data = decoded
	}
	table, err := csvimport.ReadSheet(data, strings.TrimSpace(req.Sheet))
	if err != nil {
		return nil, err
	}
	for field, column := range req.Mapping {
		if _, known := kind.field(field); known {
			wanted[field] = strings.TrimSpace(column)
			if wanted[field] == "" {
				// An empty column is the person's "Nicht zuordnen"; the
				// header match below must not map the field again.
				blocked[field] = true
			}
		}
	}
	mapping, missing := kind.resolveMapping(table.Columns, wanted)
	mayImportWages := can(claimsFrom(r.Context()), "verguetung.bearbeiten")
	if kind.Key == "employees" && !mayImportWages {
		for _, field := range wageImportFields {
			if mapping[field] != "" {
				return nil, errImportWageDenied
			}
		}
	}
	for _, field := range importSortedKeys(wanted) {
		if _, ok := mapping[field]; !ok && wanted[field] != "" {
			blocked[field] = true
		}
	}
	for field, column := range kind.suggestMapping(table.Columns) {
		if _, set := mapping[field]; set || blocked[field] || (isWageImportField(field) && !mayImportWages) {
			continue
		}
		mapping[field] = column
	}
	p := &importPlan{s: s, kind: kind, table: table, mapping: mapping, missingColumns: missing,
		issues: []importIssue{}, preview: []map[string]string{}}
	p.missingFields = kind.missingRequired(mapping)
	if len(p.missingFields) > 0 {
		parts := make([]string, 0, len(p.missingFields))
		for _, label := range p.missingFields {
			parts = append(parts, label+" ist keiner Spalte zugeordnet")
		}
		p.message = strings.Join(parts, "; ")
		return p, nil
	}
	if kind.Key == "clients" && mapping["payer"] != "" {
		if p.payers, err = s.loadPayerIndex(r); err != nil {
			return nil, err
		}
	}
	if kind.Key == "clients" && mapping["careServiceType"] != "" {
		if p.services, err = s.loadServiceTypeIndex(r); err != nil {
			return nil, err
		}
	}
	if kind.Key == "clients" && mapping["reliefAmount"] != "" {
		schedules, err := budgetSchedules(r.Context(), s.q(r), claimsFrom(r.Context()).TenantID)
		if err != nil {
			return nil, err
		}
		p.reliefRate = schedules["entlastung"].For(0).At(budgetToday())
	}
	if kind.Key == "payers" {
		if p.storedPayers, err = s.loadStoredPayers(r); err != nil {
			return nil, err
		}
		p.payerRows = map[string]int{}
	}
	for i, raw := range table.Rows {
		row := kind.readRow(i+1, raw, mapping, table.Columns)
		switch kind.Key {
		case "clients":
			p.planClient(r, row)
		case "employees":
			p.planEmployee(r, row)
		case "assignments":
			p.planAssignment(r, row)
		case "payers":
			if err := p.planPayer(r, row); err != nil {
				return nil, err
			}
		}
	}
	return p, nil
}

func (p *importPlan) keepPreview(row map[string]string) {
	if len(p.preview) < importPreviewRows {
		p.preview = append(p.preview, row)
	}
}

func (p *importPlan) planClient(r *http.Request, row importRow) {
	s := p.s
	req := clientRequest{
		FirstName:  row.get("firstName"),
		LastName:   row.get("lastName"),
		Street:     row.get("street"),
		Zip:        row.get("zip"),
		City:       row.get("city"),
		Phone:      row.get("phone"),
		Email:      row.get("email"),
		Notes:      row.get("notes"),
		Identifier: row.get("identifier"),
	}
	req.BillingMode, req.Status = "private", "active"
	if raw := row.get("birthDate"); raw != "" {
		if birth, err := csvimport.Date(raw); err != nil {
			p.addIssue(row.Number, p.kind.column(p.mapping, "birthDate"), "Ungültiges Datum (erwartet TT.MM.JJJJ)")
		} else {
			req.BirthDate = birth.Format(dayLayout)
		}
	}
	if raw := row.get("careLevel"); raw != "" {
		level, err := strconv.Atoi(strings.TrimSpace(raw))
		if err != nil {
			p.addIssue(row.Number, p.kind.column(p.mapping, "careLevel"), "Ungültiger Pflegegrad")
		}
		req.CareLevel = level
	}
	req.InsuranceNumber = strings.ToUpper(strings.TrimSpace(row.get("insuranceNumber")))
	if raw := row.get("careLevelSince"); raw != "" {
		since, err := csvimport.Date(raw)
		if err != nil {
			p.addIssue(row.Number, p.kind.column(p.mapping, "careLevelSince"), "Ungültiges Datum (erwartet TT.MM.JJJJ)")
		} else {
			day := since.Format(dayLayout)
			req.CareLevelSince = &day
		}
	}
	for field, key := range map[string]string{"startDate": "startDate", "endDate": "endDate"} {
		if raw := row.get(field); raw != "" {
			parsed, err := csvimport.Date(raw)
			if err != nil {
				p.addIssue(row.Number, p.kind.column(p.mapping, field), "Ungültiges Datum (erwartet TT.MM.JJJJ)")
				continue
			}
			value := parsed.Format(dayLayout)
			if key == "startDate" {
				req.StartDate = value
			} else {
				req.EndDate = &value
			}
		}
	}
	payerName := ""
	if p.payers != nil {
		// A named insurer is recorded as the client's payer. The billing mode
		// stays private: an assignment declaration cannot come from a CSV.
		id, name, reason := p.payers.resolve(row.get("payer"))
		if reason != "" {
			p.addIssue(row.Number, p.kind.column(p.mapping, "payer"), reason)
		} else if id != "" {
			req.PayerID, payerName = &id, name
		}
	}
	contactName := row.get("contactName")
	if contactName != "" {
		req.Contacts = []Contact{{Name: contactName, Relation: row.get("contactRelation"),
			Phone: row.get("contactPhone"), Email: row.get("contactEmail")}}
	} else if row.get("contactRelation")+row.get("contactPhone")+row.get("contactEmail") != "" {
		p.addIssue(row.Number, p.kind.column(p.mapping, "contactName"), "Name des Kontakts fehlt")
	}
	rhythm := row.get("careRhythm")
	req.CareDemand = p.careDemand(row, rhythm, row.get("careMinutes"))
	serviceName := ""
	if p.services != nil {
		id, name, reason := p.services.resolve(row.get("careServiceType"))
		if reason != "" {
			p.addIssue(row.Number, p.kind.column(p.mapping, "careServiceType"), reason)
		} else if id != "" {
			demand := CareDemand{ServiceTypeID: &id}
			if req.CareDemand != nil {
				demand = *req.CareDemand
				demand.ServiceTypeID = &id
			}
			req.CareDemand, serviceName = &demand, name
		}
	}
	p.planRelief(row, &req)
	rest := p.reliefRest2026(row)
	req.normalize()
	p.addFieldIssues(row.Number, validateClient(req))
	number := row.get("clientNumber")
	p.checkClientNumber(r, row.Number, number)

	if req.InsuranceNumber != "" || (req.FirstName != "" && req.LastName != "" && req.BirthDate != "") {
		exists, err := s.clientImportDuplicate(r, req)
		if err != nil {
			p.addIssue(row.Number, p.kind.column(p.mapping, "lastName"), "Prüfung auf Dubletten fehlgeschlagen")
		} else if exists {
			column := "insuranceNumber"
			if req.InsuranceNumber != "" {
				column = "insuranceNumber"
			} else {
				column = "lastName"
			}
			p.addIssue(row.Number, p.kind.column(p.mapping, column), "Kunde existiert bereits")
		}
		if inFile := p.clientFileDuplicate(req); inFile {
			p.addIssue(row.Number, p.kind.column(p.mapping, "lastName"), "Kunde existiert bereits")
		}
	}
	p.keepPreview(map[string]string{
		"Nachname":                  req.LastName,
		"Vorname":                   req.FirstName,
		"Geburtsdatum":              req.BirthDate,
		"Pflegegrad":                strconv.Itoa(req.CareLevel),
		"Pflegegrad seit":           derefString(req.CareLevelSince),
		"Straße":                    req.Street,
		"PLZ":                       req.Zip,
		"Ort":                       req.City,
		"Telefon":                   req.Phone,
		"E-Mail":                    req.Email,
		"Versichertennummer":        req.InsuranceNumber,
		"Kennung":                   req.Identifier,
		"Kundennummer":              number,
		"Kostenträger":              payerName,
		"Kontakt":                   contactName,
		"Beginn":                    req.StartDate,
		"Ende":                      derefString(req.EndDate),
		"Notizen":                   req.Notes,
		"Besuchsrhythmus":           careRhythmLabel(req.CareDemand),
		"Dauer je Besuch":           careMinutesLabel(req.CareDemand),
		"Leistungsart":              serviceName,
		"Entlastungsbetrag genutzt": reliefLabel(req.ReliefInUse),
		"Entlastungsbetrag":         reliefAmountLabel(req.BudgetCents),
		"Restbudget § 45b aus 2026": reliefAmountLabel(rest),
	})
	p.clients = append(p.clients, plannedClient{row: row.Number, req: req, number: number, rest2026: rest})
}

// checkClientNumber refuses a customer number that is malformed or already
// belongs to another client or row; every row with the same number is named.
func (p *importPlan) checkClientNumber(r *http.Request, row int, number string) {
	if number == "" {
		return
	}
	column := p.kind.column(p.mapping, "clientNumber")
	if !validClientNumber(number) {
		p.addIssue(row, column, clientNumberFormatMessage)
		return
	}
	if first, seen := p.clientNumbers[number]; seen {
		if first > 0 {
			p.addIssue(first, column, clientNumberTwiceMessage)
			p.clientNumbers[number] = 0
		}
		p.addIssue(row, column, clientNumberTwiceMessage)
		return
	}
	if p.clientNumbers == nil {
		p.clientNumbers = map[string]int{}
	}
	p.clientNumbers[number] = row
	var taken bool
	if err := p.s.q(r).QueryRow(r.Context(), `SELECT EXISTS (SELECT 1 FROM clients WHERE tenant_id=$1 AND client_number=$2)`,
		claimsFrom(r.Context()).TenantID, number).Scan(&taken); err != nil {
		p.addIssue(row, column, "Prüfung der Kundennummer fehlgeschlagen")
	} else if taken {
		p.addIssue(row, column, "Diese Kundennummer ist bereits vergeben")
	}
}

// planRelief reads the use of the Entlastungsbetrag and a monthly amount that
// differs from the rate valid today; an amount equal to the rate is no own amount.
func (p *importPlan) planRelief(row importRow, req *clientRequest) {
	if raw := strings.ToLower(row.get("reliefInUse")); raw != "" {
		switch raw {
		case "ja", "x", "true", "1":
			use := true
			req.ReliefInUse = &use
		case "nein", "false", "0":
			use := false
			req.ReliefInUse = &use
		default:
			p.addIssue(row.Number, p.kind.column(p.mapping, "reliefInUse"), "Bitte ja oder nein angeben")
		}
	}
	if raw := row.get("reliefAmount"); raw != "" {
		cents, err := csvimport.Euro(raw)
		switch {
		case err != nil:
			p.addIssue(row.Number, p.kind.column(p.mapping, "reliefAmount"), "Ungültiger Betrag (erwartet z. B. 131,00)")
		case cents != p.reliefRate:
			req.BudgetCents = &cents
		}
	}
}

// reliefRest2026 reads what is left of the Entlastungsbetrag of 2026; 0,00
// records that nothing is.
func (p *importPlan) reliefRest2026(row importRow) *int {
	raw := row.get("reliefRest2026")
	if raw == "" {
		return nil
	}
	cents, err := csvimport.EuroOrZero(raw)
	if err != nil || cents > maxAdjustmentCents {
		p.addIssue(row.Number, p.kind.column(p.mapping, "reliefRest2026"), "Ungültiger Betrag (erwartet z. B. 262,00)")
		return nil
	}
	return &cents
}

func (s *Server) clientImportDuplicate(r *http.Request, req clientRequest) (bool, error) {
	if req.InsuranceNumber == "" && (req.FirstName == "" || req.LastName == "" || req.BirthDate == "") {
		return false, nil
	}
	var exists bool
	err := s.q(r).QueryRow(r.Context(), `
		SELECT EXISTS (SELECT 1 FROM clients
			WHERE tenant_id=$1 AND archived_at IS NULL AND (
				($2 <> '' AND insurance_number = $2) OR
				(NULLIF($5,'') IS NOT NULL AND lower(first_name)=lower($3) AND lower(last_name)=lower($4) AND birth_date=NULLIF($5,'')::date)))`,
		claimsFrom(r.Context()).TenantID, req.InsuranceNumber, req.FirstName, req.LastName, req.BirthDate).Scan(&exists)
	return exists, err
}

func (p *importPlan) clientFileDuplicate(req clientRequest) bool {
	key := strings.ToLower(req.InsuranceNumber)
	if key == "" {
		key = strings.ToLower(req.FirstName) + "|" + strings.ToLower(req.LastName) + "|" + req.BirthDate
	}
	for _, planned := range p.clients {
		other := strings.ToLower(planned.req.InsuranceNumber)
		if other == "" {
			other = strings.ToLower(planned.req.FirstName) + "|" + strings.ToLower(planned.req.LastName) + "|" + planned.req.BirthDate
		}
		if other == key {
			return true
		}
	}
	return false
}

func (p *importPlan) planEmployee(r *http.Request, row importRow) {
	s := p.s
	req := employeeRequest{
		FirstName:      row.get("firstName"),
		LastName:       row.get("lastName"),
		Email:          strings.ToLower(row.get("email")),
		Phone:          row.get("phone"),
		EmploymentType: importEmploymentType(row.get("employmentType")),
		WeeklyHours:    20,
		Team:           row.get("team"),
		Location:       row.get("location"),
		Active:         true,
	}
	if raw := row.get("weeklyHours"); raw != "" {
		hours, err := csvimport.Number(raw)
		if err != nil {
			p.addIssue(row.Number, p.kind.column(p.mapping, "weeklyHours"), "Ungültige Wochenstunden")
		}
		req.WeeklyHours = hours
	}
	if raw := row.get("vacationDays"); raw != "" {
		days, err := csvimport.Number(raw)
		if err != nil {
			p.addIssue(row.Number, p.kind.column(p.mapping, "vacationDays"), "Ungültige Urlaubstage")
		}
		req.VacationDays = days
	}
	for _, field := range []string{"startDate", "exitDate", "contractEnd"} {
		raw := row.get(field)
		if raw == "" {
			continue
		}
		parsed, err := csvimport.Date(raw)
		if err != nil {
			p.addIssue(row.Number, p.kind.column(p.mapping, field), "Ungültiges Datum (erwartet TT.MM.JJJJ)")
			continue
		}
		value := parsed.Format(dayLayout)
		switch field {
		case "startDate":
			req.StartDate = value
		case "exitDate":
			req.ExitDate = &value
		default:
			req.ContractEnd = &value
		}
	}
	wage := p.plannedWage(row, req.StartDate)
	if req.Email == "" {
		p.addIssue(row.Number, p.kind.column(p.mapping, "email"), "Pflichtfeld")
	}
	if p.fullTime == 0 {
		var err error
		if p.fullTime, err = s.fullTimeHours(r); err != nil {
			p.fullTime = defaultFullTimeHours
		}
	}
	p.addFieldIssues(row.Number, req.check(p.fullTime))

	if req.Email != "" && fieldcheck.Email.MatchString(req.Email) {
		var used bool
		if err := s.q(r).QueryRow(r.Context(), `SELECT email_in_use($1)`, req.Email).Scan(&used); err != nil {
			p.addIssue(row.Number, p.kind.column(p.mapping, "email"), "Prüfung der E-Mail-Adresse fehlgeschlagen")
		} else if used || p.employeeFileDuplicate(req.Email) {
			p.addIssue(row.Number, p.kind.column(p.mapping, "email"), "E-Mail-Adresse schon vergeben")
		}
	}
	p.keepPreview(map[string]string{
		"Nachname":          req.LastName,
		"Vorname":           req.FirstName,
		"E-Mail":            req.Email,
		"Telefon":           req.Phone,
		"Beschäftigungsart": req.EmploymentType,
		"Wochenstunden":     strconv.FormatFloat(req.WeeklyHours, 'f', -1, 64),
		"Urlaubstage":       strconv.FormatFloat(req.VacationDays, 'f', -1, 64),
		"Team":              req.Team,
		"Standort":          req.Location,
		"Beginn":            req.StartDate,
		"Austrittsdatum":    derefString(req.ExitDate),
		"Befristet bis":     derefString(req.ContractEnd),
		"Stundenlohn":       wage.label(func(w *plannedWage) *int { return w.hourly }),
		"Zulage § 45b":      wage.label(func(w *plannedWage) *int { return w.allowance }),
		"Monatsgehalt":      wage.label(func(w *plannedWage) *int { return w.monthly }),
		"Lohn gültig ab":    wage.validFromLabel(),
	})
	p.employees = append(p.employees, plannedEmployee{row: row.Number, req: req, wage: wage})
}

// plannedWage reads the wage columns of a row. A wage without "Lohn gültig ab"
// counts from the start date, and without one from the day of the import.
func (p *importPlan) plannedWage(row importRow, startDate string) *plannedWage {
	wage := &plannedWage{}
	for _, field := range []struct {
		key    string
		target **int
	}{{"hourlyWage", &wage.hourly}, {"allowance45b", &wage.allowance}, {"monthlySalary", &wage.monthly}} {
		raw := row.get(field.key)
		if raw == "" {
			continue
		}
		cents, err := csvimport.Euro(raw)
		if err != nil {
			p.addIssue(row.Number, p.kind.column(p.mapping, field.key), "Ungültiger Betrag (erwartet z. B. 15,00)")
			continue
		}
		*field.target = &cents
	}
	wage.allowance = positive(wage.allowance)
	if wage.allowance != nil && wage.hourly == nil {
		p.addIssue(row.Number, p.kind.column(p.mapping, "allowance45b"), "Die Zulage § 45b gilt nur zusammen mit einem Stundenlohn")
		return nil
	}
	if wage.hourly == nil && wage.monthly == nil {
		return nil
	}
	wage.validFrom = startDate
	if wage.validFrom == "" {
		wage.validFrom = today()
	}
	if raw := row.get("wageValidFrom"); raw != "" {
		parsed, err := csvimport.Date(raw)
		if err != nil {
			p.addIssue(row.Number, p.kind.column(p.mapping, "wageValidFrom"), "Ungültiges Datum (erwartet TT.MM.JJJJ)")
		} else {
			wage.validFrom = parsed.Format(dayLayout)
		}
	}
	return wage
}

// label shows one amount of the wage in the preview, in euros.
func (w *plannedWage) label(amount func(*plannedWage) *int) string {
	if w == nil || amount(w) == nil {
		return ""
	}
	cents := *amount(w)
	return fmt.Sprintf("%d,%02d", cents/100, cents%100)
}

func (w *plannedWage) validFromLabel() string {
	if w == nil {
		return ""
	}
	return w.validFrom
}

func (p *importPlan) employeeFileDuplicate(email string) bool {
	for _, planned := range p.employees {
		if planned.req.Email != "" && strings.EqualFold(planned.req.Email, email) {
			return true
		}
	}
	return false
}

// importEmploymentType accepts the API keys and the German labels of the
// employment types; anything else stays as sent so validation reports it.
func importEmploymentType(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "", "teilzeit", "part_time", "part time", "part-time":
		return "part_time"
	case "vollzeit", "full_time", "full time", "full-time":
		return "full_time"
	case "minijob", "geringfügig", "geringfuegig":
		return "minijob"
	case "ehrenamt", "honorary":
		return "honorary"
	}
	return value
}

func (p *importPlan) planAssignment(r *http.Request, row importRow) {
	s := p.s
	req := assignmentRequest{Active: true, Notes: row.get("notes")}
	clientID, clientName, reason := s.resolveImportClient(r, row.get("client"))
	if reason != "" {
		p.addIssue(row.Number, p.kind.column(p.mapping, "client"), reason)
	}
	employeeID, employeeName, reason := s.resolveImportEmployee(r, row.get("employee"))
	if reason != "" {
		p.addIssue(row.Number, p.kind.column(p.mapping, "employee"), reason)
	}
	serviceID, serviceName, err := s.resolveImportServiceType(r, row.get("serviceType"))
	if err != nil {
		p.addIssue(row.Number, p.kind.column(p.mapping, "serviceType"), err.Error())
	}
	if weekday, err := csvimport.Weekday(row.get("weekday")); err != nil {
		p.addIssue(row.Number, p.kind.column(p.mapping, "weekday"), "Ungültiger Wochentag")
	} else {
		req.Weekday = weekday
	}
	if start, err := csvimport.Clock(row.get("startTime")); err != nil {
		p.addIssue(row.Number, p.kind.column(p.mapping, "startTime"), "Ungültige Uhrzeit (erwartet HH:MM)")
	} else {
		req.StartTime = start
	}
	if end, err := csvimport.Clock(row.get("endTime")); err != nil {
		p.addIssue(row.Number, p.kind.column(p.mapping, "endTime"), "Ungültige Uhrzeit (erwartet HH:MM)")
	} else {
		req.EndTime = end
	}
	if raw := row.get("validFrom"); raw != "" {
		if from, err := csvimport.Date(raw); err != nil {
			p.addIssue(row.Number, p.kind.column(p.mapping, "validFrom"), "Ungültiges Datum (erwartet TT.MM.JJJJ)")
		} else {
			req.ValidFrom = from.Format(dayLayout)
		}
	}
	if raw := row.get("validTo"); raw != "" {
		if to, err := csvimport.Date(raw); err != nil {
			p.addIssue(row.Number, p.kind.column(p.mapping, "validTo"), "Ungültiges Datum (erwartet TT.MM.JJJJ)")
		} else {
			value := to.Format(dayLayout)
			req.ValidTo = &value
		}
	}
	p.readRhythm(row, &req)
	p.keepPreview(map[string]string{
		"Kunde":          clientName,
		"Mitarbeiter:in": employeeName,
		"Wochentag":      weekdayLabel(req.Weekday),
		"Beginn":         req.StartTime,
		"Ende":           req.EndTime,
		"Gültig ab":      req.ValidFrom,
		"Gültig bis":     derefString(req.ValidTo),
		"Rhythmus":       rhythmLabel(req.IntervalWeeks),
		"Startwoche":     req.AnchorWeek,
		"Leistungsart":   serviceName,
		"Notizen":        req.Notes,
	})
	if clientID != "" {
		req.ClientID = clientID
	}
	if employeeID != "" {
		req.EmployeeID = employeeID
	}
	if serviceID != "" {
		req.ServiceTypeID = serviceID
	}
	p.assignments = append(p.assignments, plannedAssignment{row: row.Number, req: req, clientName: clientName,
		employeeName: employeeName, serviceName: serviceName})
	if clientID == "" || employeeID == "" || serviceID == "" || req.Weekday == 0 || req.StartTime == "" || req.EndTime == "" || req.ValidFrom == "" {
		return
	}
	pattern, _ := req.pattern()
	if p.slotOverlaps(req, pattern) {
		p.addIssue(row.Number, p.kind.column(p.mapping, "employee"), "Mitarbeiter:in hat bereits einen überschneidenden Einsatz in der Datei")
	}
	p.slots = append(p.slots, plannedSlot{employeeID: employeeID, start: req.StartTime, end: req.EndTime,
		pattern: pattern, row: row.Number})
	conflicts, _, err := s.validateAssignment(r, req, "")
	if err != nil {
		p.addIssue(row.Number, p.kind.column(p.mapping, "employee"), "Konfliktprüfung fehlgeschlagen")
		return
	}
	for _, conflict := range conflicts {
		p.addIssue(row.Number, p.kind.column(p.mapping, conflictColumn(conflict)), conflict)
	}
}

// readRhythm reads the rhythm and the start week of a series row into req. An
// empty rhythm is weekly; a row describes one weekday, so more than one visit
// per week is an error. The start week counts only for 14-day series and
// stands for the Monday of its week; without it rhythm() takes the week of
// validFrom.
func (p *importPlan) readRhythm(row importRow, req *assignmentRequest) {
	req.IntervalWeeks = 1
	if raw := row.get("rhythm"); raw != "" {
		visits, interval, err := csvimport.CareRhythm(raw)
		switch {
		case err != nil:
			p.addIssue(row.Number, p.kind.column(p.mapping, "rhythm"), err.Error())
			return
		case visits > 1:
			p.addIssue(row.Number, p.kind.column(p.mapping, "rhythm"), "Eine Serie läuft an einem Wochentag; bitte je Wochentag eine Zeile anlegen")
			return
		}
		req.IntervalWeeks = interval
	}
	if req.IntervalWeeks != 2 {
		return
	}
	if raw := row.get("anchorWeek"); raw != "" {
		anchor, err := csvimport.Date(raw)
		if err != nil {
			p.addIssue(row.Number, p.kind.column(p.mapping, "anchorWeek"), "Ungültiges Datum (erwartet TT.MM.JJJJ)")
			return
		}
		req.AnchorWeek = mondayOf(anchor).Format(dayLayout)
	}
}

func rhythmLabel(intervalWeeks int) string {
	if intervalWeeks == 2 {
		return "14-tägig"
	}
	return "wöchentlich"
}

func conflictColumn(conflict string) string {
	switch {
	case strings.Contains(conflict, "Kunde"), strings.Contains(conflict, "Einsatz beginnt"), strings.Contains(conflict, "Einsatz endet"):
		return "client"
	case strings.Contains(conflict, "Wochentag"):
		return "weekday"
	case strings.Contains(conflict, "Ende muss"):
		return "endTime"
	}
	return "employee"
}

func (p *importPlan) slotOverlaps(req assignmentRequest, pattern seriesPattern) bool {
	for _, slot := range p.slots {
		if slot.employeeID != req.EmployeeID || slot.start >= req.EndTime || slot.end <= req.StartTime {
			continue
		}
		if _, shared := firstSharedDay(pattern, slot.pattern); shared {
			return true
		}
	}
	return false
}

func parseDatePtr(value string) *time.Time {
	if value == "" {
		return nil
	}
	parsed, err := parseDate(value)
	if err != nil {
		return nil
	}
	return &parsed
}

func weekdayLabel(weekday int) string {
	names := []string{"", "Montag", "Dienstag", "Mittwoch", "Donnerstag", "Freitag", "Samstag", "Sonntag"}
	if weekday < 1 || weekday > 7 {
		return ""
	}
	return names[weekday]
}

func (s *Server) resolveImportClient(r *http.Request, value string) (string, string, string) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", "", "Pflichtfeld"
	}
	if mustUUID(value) {
		var name string
		err := s.q(r).QueryRow(r.Context(), `SELECT first_name || ' ' || last_name FROM clients
			WHERE tenant_id=$1 AND id=$2::uuid AND archived_at IS NULL`, claimsFrom(r.Context()).TenantID, value).Scan(&name)
		if errors.Is(err, pgx.ErrNoRows) {
			return "", "", "Kunde nicht gefunden"
		}
		if err != nil {
			return "", "", "Kunde nicht gefunden"
		}
		return value, name, ""
	}
	rows, err := s.q(r).Query(r.Context(), `
		SELECT id::text, first_name, last_name FROM clients
		WHERE tenant_id=$1 AND archived_at IS NULL AND (
			lower(first_name || ' ' || last_name)=lower($2) OR
			lower(last_name || ' ' || first_name)=lower($2) OR
			lower(last_name || ', ' || first_name)=lower($2))`,
		claimsFrom(r.Context()).TenantID, value)
	if err != nil {
		return "", "", "Kunde nicht gefunden"
	}
	defer rows.Close()
	type clientMatch struct{ id, first, last string }
	matches := []clientMatch{}
	for rows.Next() {
		var match clientMatch
		if err := rows.Scan(&match.id, &match.first, &match.last); err != nil {
			return "", "", "Kunde nicht gefunden"
		}
		matches = append(matches, match)
	}
	switch len(matches) {
	case 0:
		return "", "", "Kunde nicht gefunden"
	case 1:
		return matches[0].id, matches[0].first + " " + matches[0].last, ""
	default:
		return "", "", "Kunde nicht eindeutig"
	}
}

func (s *Server) resolveImportEmployee(r *http.Request, value string) (string, string, string) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", "", "Pflichtfeld"
	}
	if mustUUID(value) {
		var name string
		err := s.q(r).QueryRow(r.Context(), `SELECT first_name || ' ' || last_name FROM employees
			WHERE tenant_id=$1 AND id=$2::uuid AND archived_at IS NULL`, claimsFrom(r.Context()).TenantID, value).Scan(&name)
		if err != nil {
			return "", "", "Mitarbeiter:in nicht gefunden"
		}
		return value, name, ""
	}
	rows, err := s.q(r).Query(r.Context(), `
		SELECT id::text, first_name, last_name FROM employees
		WHERE tenant_id=$1 AND archived_at IS NULL AND (
			lower(first_name || ' ' || last_name)=lower($2) OR
			lower(last_name || ' ' || first_name)=lower($2) OR
			lower(last_name || ', ' || first_name)=lower($2) OR
			($3 AND lower(email)=lower($2)))`,
		claimsFrom(r.Context()).TenantID, value, strings.Contains(value, "@"))
	if err != nil {
		return "", "", "Mitarbeiter:in nicht gefunden"
	}
	defer rows.Close()
	type match struct{ id, first, last string }
	matches := []match{}
	for rows.Next() {
		var m match
		if err := rows.Scan(&m.id, &m.first, &m.last); err != nil {
			return "", "", "Mitarbeiter:in nicht gefunden"
		}
		matches = append(matches, m)
	}
	switch len(matches) {
	case 0:
		return "", "", "Mitarbeiter:in nicht gefunden"
	case 1:
		return matches[0].id, matches[0].first + " " + matches[0].last, ""
	default:
		return "", "", "Mitarbeiter:in nicht eindeutig"
	}
}

func (s *Server) resolveImportServiceType(r *http.Request, value string) (string, string, error) {
	tenantID := claimsFrom(r.Context()).TenantID
	value = strings.TrimSpace(value)
	var id, name string
	var err error
	if value == "" {
		err = s.q(r).QueryRow(r.Context(), `SELECT id::text, name FROM service_types
			WHERE tenant_id=$1 ORDER BY name, id LIMIT 1`, tenantID).Scan(&id, &name)
		if errors.Is(err, pgx.ErrNoRows) {
			return "", "", errors.New("Keine Leistungsart im Mandanten")
		}
		return id, name, err
	}
	err = s.q(r).QueryRow(r.Context(), `SELECT id::text, name FROM service_types
		WHERE tenant_id=$1 AND (lower(name)=lower($2) OR lower(code)=lower($2)) ORDER BY name, id LIMIT 1`,
		tenantID, value).Scan(&id, &name)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", "", errors.New("Leistungsart nicht gefunden")
	}
	return id, name, err
}

func sortStrings(values []string) { sort.Strings(values) }

func reliefLabel(use *bool) string {
	switch {
	case use == nil:
		return ""
	case *use:
		return "ja"
	}
	return "nein"
}

func reliefAmountLabel(cents *int) string {
	if cents == nil {
		return ""
	}
	return fmt.Sprintf("%d,%02d", *cents/100, *cents%100)
}
