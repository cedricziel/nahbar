package api

import (
	"errors"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"

	"matthias/api/internal/pdf"
)

// personnelSheetEntity is what the access log files the exports under.
const personnelSheetEntity = "personnel_sheet"

// The personnel sheet is what the tax adviser asks for: master data, contract,
// personnel details and wage of one employee. The PDF and the CSV print the
// same fields. It is built per request and never stored.
//
// Whoever exports needs personalbogen.exportieren and, for each employee, the
// right to read their personnel details and their wage: a sheet without either
// would reach the tax adviser incomplete, unnoticed.

// personnelSheet is the data of one employee's sheet. Wages are newest first.
type personnelSheet struct {
	Employee Employee
	Wages    []Wage
	AsOf     time.Time
	// FullTime is the tenant's full-time weekly hours.
	FullTime float64
}

// current is the wage valid on the day of the export, if any.
func (sh personnelSheet) current() *Wage {
	day := sh.AsOf.Format(dayLayout)
	for i := range sh.Wages {
		if sh.Wages[i].ValidFrom <= day {
			return &sh.Wages[i]
		}
	}
	return nil
}

var employmentLabels = map[string]string{"full_time": "Vollzeit", "part_time": "Teilzeit", "minijob": "Minijob", "honorary": "Ehrenamt"}

var genderLabels = map[string]string{"weiblich": "weiblich", "maennlich": "männlich", "divers": "divers", "ohne_angabe": "ohne Angabe"}

var maritalLabels = map[string]string{
	"ledig": "ledig", "verheiratet": "verheiratet", "eingetragene_partnerschaft": "eingetragene Partnerschaft",
	"geschieden": "geschieden", "verwitwet": "verwitwet", "ohne_angabe": "ohne Angabe",
}

func yesNo(v bool) string {
	if v {
		return "Ja"
	}
	return "Nein"
}

// moneyDE writes cents with a decimal comma: 1500 is "15,00".
func moneyDE(cents int) string { return strings.TrimSuffix(centsText(cents), " EUR") }

// joinNonEmpty joins the parts that are not empty.
func joinNonEmpty(sep string, parts ...string) string {
	return strings.Join(slices.DeleteFunc(slices.Clone(parts), func(p string) bool { return strings.TrimSpace(p) == "" }), sep)
}

// sheetField is one label and value; an empty value is an empty field.
type sheetField struct{ label, value string }

// sheetSection is a titled block of fields.
type sheetSection struct {
	title  string
	fields []sheetField
}

// sections are the fields of the sheet in print order. forCSV writes the wage as
// plain amounts and lists the minijob questions for everybody, so that every
// row has the same columns; the PDF prints "€/Std." with the date and leaves the
// minijob questions to employees in a minijob.
func (sh personnelSheet) sections(forCSV bool) []sheetSection {
	e := sh.Employee
	p := e.Personnel
	if p == nil {
		p = &Personnel{}
	}
	fullTime := ""
	if e.EmploymentType != "honorary" && sh.FullTime > 0 {
		fullTime = formatDecimal(round2(e.WeeklyHours/sh.FullTime*100)) + " %"
	}
	var exit, contractEnd string
	if e.ExitDate != nil {
		exit = deDay(*e.ExitDate)
	}
	if e.ContractEnd != nil {
		contractEnd = deDay(*e.ContractEnd)
	}
	basic := "Nein"
	for _, q := range e.Qualifications {
		if q.Name == basicQualificationName {
			basic = "Ja"
			if q.ValidUntil != nil && *q.ValidUntil != "" {
				basic += ", gültig bis " + deDate(*q.ValidUntil)
			}
		}
	}
	disability := "Nein"
	if p.SeverelyDisabled {
		disability = "Ja"
		if p.DisabilityDegree != nil {
			disability += ", Grad " + itoa(*p.DisabilityDegree)
		}
	}
	previous := "Nein"
	if p.PreviouslyEmployed {
		previous = joinNonEmpty(", ", "Ja", prefixed("bis ", deDate(p.PreviousEmploymentUntil)))
	}
	emergency := joinNonEmpty(", ", joinNonEmpty(" ", p.EmergencyContact.Name, parenthesised(p.EmergencyContact.Relation)), p.EmergencyContact.Phone)

	personnel := []sheetField{
		{"Geburtsname", p.BirthName},
		{"Geschlecht", genderLabels[p.Gender]},
		{"Familienstand", maritalLabels[p.MaritalStatus]},
		{"Geburtsort", p.BirthPlace},
		{"Staatsangehörigkeit", p.Nationality},
		{"Private Anschrift", joinNonEmpty(", ", p.Street, joinNonEmpty(" ", p.Zip, p.City))},
		{"Privates Telefon", p.PrivatePhone},
		{"Private E-Mail", p.PrivateEmail},
		{"Notfallkontakt", emergency},
		{"Schwerbehinderung", disability},
		{"Frühere Beschäftigung", previous},
		{"Krankenkasse", p.HealthInsurance},
		{"Sozialversicherungsnummer", p.SocialSecurityNumber},
		{"Steuer-ID", p.TaxID},
		{"IBAN", p.IBAN},
		{"Kontoinhaber", p.AccountHolder},
	}
	if e.EmploymentType == "minijob" || forCSV {
		other, waiver := "", ""
		if e.EmploymentType == "minijob" {
			other, waiver = yesNo(p.OtherMinijob), yesNo(p.PensionInsuranceWaiver)
		}
		personnel = append(personnel, sheetField{"Weiterer Minijob", other}, sheetField{"Befreiung von der Rentenversicherung", waiver})
	}

	return []sheetSection{
		{"Stammdaten", []sheetField{
			{"Vorname", e.FirstName},
			{"Nachname", e.LastName},
			{"Geburtsdatum", deDate(p.BirthDate)},
			{"Anschrift", e.HomeAddress},
			{"Telefon", e.Phone},
			{"E-Mail", e.Email},
			{"Team", e.Team},
			{"Standort", e.Location},
		}},
		{"Vertrag", []sheetField{
			{"Eintritt", deDay(e.StartDate)},
			{"Befristet bis", contractEnd},
			{"Austritt", exit},
			{"Beschäftigungsart", employmentLabels[e.EmploymentType]},
			{"Wochenstunden", formatDecimal(e.WeeklyHours)},
			{"Anteil an der Vollzeit", fullTime},
			{"Urlaubstage", formatDecimal(e.VacationDays)},
			{"Basisqualifikation", basic},
		}},
		{"Personalangaben", personnel},
		{"Lohn", sh.wageFields(forCSV)},
	}
}

func prefixed(prefix, s string) string {
	if s == "" {
		return ""
	}
	return prefix + s
}

func parenthesised(s string) string {
	if s == "" {
		return ""
	}
	return "(" + s + ")"
}

// wageFields are the fields of the wage valid on the day of the export.
func (sh personnelSheet) wageFields(forCSV bool) []sheetField {
	w := sh.current()
	if w == nil {
		w = &Wage{}
	}
	amount := func(cents *int, unit string) string {
		if cents == nil {
			return ""
		}
		if forCSV {
			return moneyDE(*cents)
		}
		return moneyDE(*cents) + " " + unit + " seit " + deDate(w.ValidFrom)
	}
	fields := []sheetField{
		{"Grundlohn", amount(w.HourlyCents, "€/Std.")},
		{"Zulage § 45b", amount(w.Allowance45bCents, "€/Std.")},
		{"Gesamtstundenlohn", amount(w.TotalHourlyCents, "€/Std.")},
		{"Monatsgehalt", amount(w.MonthlyCents, "€/Monat")},
	}
	if forCSV {
		fields = append(fields, sheetField{"Lohn gültig ab", deDate(w.ValidFrom)})
	}
	return fields
}

// pdfSheet is the sheet as the PDF package prints it: empty fields as "–", and
// the wage history below the sections.
func (sh personnelSheet) pdfSheet() pdf.PersonnelSheet {
	out := pdf.PersonnelSheet{Employee: sh.Employee.FirstName + " " + sh.Employee.LastName, AsOf: deDay(sh.AsOf)}
	for _, section := range sh.sections(false) {
		s := pdf.SheetSection{Title: section.title}
		for _, f := range section.fields {
			s.Fields = append(s.Fields, [2]string{f.label, dashIfEmpty(f.value)})
		}
		out.Sections = append(out.Sections, s)
	}
	cents := func(v *int) string {
		if v == nil {
			return "–"
		}
		return moneyDE(*v) + " €"
	}
	for _, w := range sh.Wages {
		out.Wages = append(out.Wages, pdf.SheetWage{
			ValidFrom: deDate(w.ValidFrom), Hourly: cents(w.HourlyCents), Allowance: cents(w.Allowance45bCents),
			Total: cents(w.TotalHourlyCents), Monthly: cents(w.MonthlyCents),
		})
	}
	return out
}

func dashIfEmpty(s string) string {
	if strings.TrimSpace(s) == "" {
		return "–"
	}
	return s
}

// errSheetForbidden is the refusal of an employee whose personnel details or
// wage the caller may not read.
var errSheetForbidden = errors.New("not allowed to export this personnel sheet")

// loadPersonnelSheets builds the sheets of the given employees in the order of
// the ids. It refuses the whole set with errSheetForbidden as soon as the
// caller may not read personnel details or the wage of one of them.
func (s *Server) loadPersonnelSheets(r *http.Request, ids []string) ([]personnelSheet, error) {
	c := claimsFrom(r.Context())
	if !can(c, "personalakte.lesen") {
		return nil, errSheetForbidden
	}
	rows, err := s.q(r).Query(r.Context(), employeeSelect+" WHERE e.tenant_id=$1 AND e.id = ANY($2::uuid[])", c.TenantID, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	byID := map[string]Employee{}
	for rows.Next() {
		e, err := scanEmployee(rows)
		if err != nil {
			return nil, err
		}
		byID[e.ID] = e
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	employees := make([]Employee, 0, len(ids))
	for _, id := range ids {
		if e, ok := byID[id]; ok {
			if !canReadWageOf(c, e.Team) {
				return nil, errSheetForbidden
			}
			employees = append(employees, e)
		}
	}
	fullTime, err := s.fullTimeHours(r)
	if err != nil {
		return nil, err
	}
	records, err := s.loadPersonnel(r.Context(), s.q(r), c, ids)
	if err != nil {
		return nil, err
	}
	wages, err := s.wageHistories(r, ids)
	if err != nil {
		return nil, err
	}
	asOf := time.Now()
	sheets := make([]personnelSheet, len(employees))
	for i, e := range employees {
		e.Personnel = records[e.ID]
		sheets[i] = personnelSheet{Employee: e, Wages: wages[e.ID], AsOf: asOf, FullTime: fullTime}
	}
	return sheets, nil
}

// wageHistories are the wage entries of the employees, newest first.
func (s *Server) wageHistories(r *http.Request, ids []string) (map[string][]Wage, error) {
	rows, err := s.q(r).Query(r.Context(), `
		SELECT employee_id::text, valid_from, hourly_cents, allowance_45b_cents, monthly_cents FROM employee_wages
		WHERE tenant_id=$1 AND employee_id = ANY($2::uuid[]) ORDER BY employee_id, valid_from DESC`,
		claimsFrom(r.Context()).TenantID, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string][]Wage{}
	for rows.Next() {
		var id string
		var from time.Time
		var w Wage
		if err := rows.Scan(&id, &from, &w.HourlyCents, &w.Allowance45bCents, &w.MonthlyCents); err != nil {
			return nil, err
		}
		w.ValidFrom = from.Format(dayLayout)
		w.withTotal()
		out[id] = append(out[id], w)
	}
	return out, rows.Err()
}

// fileNamePart keeps a name usable in a file name.
func fileNamePart(s string) string {
	return strings.Map(func(r rune) rune {
		switch r {
		case '/', '\\', '"', ':', '*', '?', '<', '>', '|', ';', ',', '\n', '\r', '\t':
			return '_'
		case ' ':
			return '_'
		}
		return r
	}, s)
}

// exportPersonnelSheetPDF is the sheet of one employee as a PDF.
func (s *Server) exportPersonnelSheetPDF(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if !mustUUID(id) {
		fail(w, http.StatusNotFound, "employee not found")
		return
	}
	sheets, err := s.loadPersonnelSheets(r, []string{id})
	switch {
	case errors.Is(err, errSheetForbidden):
		fail(w, http.StatusForbidden, "not allowed for this role")
		return
	case err != nil && !errors.Is(err, pgx.ErrNoRows):
		fail(w, http.StatusInternalServerError, "could not load the personnel sheet")
		return
	case len(sheets) == 0:
		fail(w, http.StatusNotFound, "employee not found")
		return
	}
	sh := sheets[0]
	var p pdf.Provider
	if err := s.q(r).QueryRow(r.Context(), `SELECT name, street, zip, city FROM tenants WHERE id=$1`, claimsFrom(r.Context()).TenantID).
		Scan(&p.Name, &p.Street, &p.Zip, &p.City); err != nil {
		fail(w, http.StatusInternalServerError, "could not load provider")
		return
	}
	out, err := pdf.PersonnelSheetPDF(p, sh.pdfSheet())
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not render pdf")
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writePDF(w, "Personalbogen_"+fileNamePart(sh.Employee.LastName)+"_"+fileNamePart(sh.Employee.FirstName)+"_"+sh.AsOf.Format(dayLayout), out)
}

// maxSheetCSVRows bounds one export; a tenant has a few dozen employees, the
// limit only keeps a malformed request from reading the whole table twice.
const maxSheetCSVRows = 2000

// sheetSelection lists the ids of the employees the personnel sheet CSV
// covers, ordered by name: the filter of the employee list plus the location
// and the employment type, and optionally only the given ids.
func (s *Server) sheetSelection(r *http.Request) ([]string, error) {
	c := claimsFrom(r.Context())
	where, args := employeeListFilter(r, c.TenantID)
	q := r.URL.Query()
	if v := q.Get("location"); v != "" {
		args = append(args, v)
		where = append(where, "e.location=$"+itoa(len(args)))
	}
	if v := q.Get("employmentType"); v != "" {
		args = append(args, v)
		where = append(where, "e.employment_type=$"+itoa(len(args)))
	}
	if v := q.Get("ids"); v != "" {
		var ids []string
		for _, id := range strings.Split(v, ",") {
			if mustUUID(id) {
				ids = append(ids, id)
			}
		}
		args = append(args, ids)
		where = append(where, "e.id = ANY($"+itoa(len(args))+"::uuid[])")
	}
	rows, err := s.q(r).Query(r.Context(), `SELECT e.id::text FROM employees e WHERE `+strings.Join(where, " AND ")+
		` ORDER BY e.last_name, e.first_name, e.id LIMIT `+itoa(maxSheetCSVRows), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

// exportPersonnelSheetsCSV is the sheets of the selected employees as one CSV
// file with a row for each. The access log names every selected employee, also
// when the export is refused.
func (s *Server) exportPersonnelSheetsCSV(w http.ResponseWriter, r *http.Request) {
	ids, err := s.sheetSelection(r)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load employees")
		return
	}
	noteAccessIDs(r.Context(), ids)
	var sheets []personnelSheet
	if len(ids) > 0 {
		sheets, err = s.loadPersonnelSheets(r, ids)
	} else if !can(claimsFrom(r.Context()), "personalakte.lesen") {
		err = errSheetForbidden
	}
	switch {
	case errors.Is(err, errSheetForbidden):
		fail(w, http.StatusForbidden, "not allowed for this role")
		return
	case err != nil:
		fail(w, http.StatusInternalServerError, "could not load the personnel sheets")
		return
	}
	now := time.Now()
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="Personalboegen_`+now.Format(dayLayout)+`.csv"`)
	w.Header().Set("Cache-Control", "no-store")
	cw := newCSVWriter(w)
	header := []string{"Stand"}
	var blank personnelSheet
	for _, section := range blank.sections(true) {
		for _, f := range section.fields {
			header = append(header, f.label)
		}
	}
	cw.write(header...)
	for _, sh := range sheets {
		row := []string{deDay(sh.AsOf)}
		for _, section := range sh.sections(true) {
			for _, f := range section.fields {
				row = append(row, f.value)
			}
		}
		cw.write(row...)
	}
	if err := cw.finish(); err != nil {
		fail(w, http.StatusInternalServerError, "could not write csv")
	}
}
